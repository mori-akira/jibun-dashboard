import json
import logging
import os
import time
import unicodedata
import urllib.request
from datetime import datetime, timezone
from decimal import Decimal
from typing import Any, Callable, Dict, List, Optional

import boto3
from boto3.dynamodb.conditions import Attr, Key

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s [%(levelname)s] %(name)s - %(message)s",
    force=True,
)
logger = logging.getLogger(__name__)

# 三菱UFJアセットマネジメントのファンド情報API。全ファンドの最新の基準価額を1回で返す
FUND_API_URL = "https://developer.am.mufg.jp/fund_information_all_latest/"
FUND_API_MAX_ATTEMPTS = 3
FUND_API_TIMEOUT_SECONDS = 15
# 価格を自動取得する対象は、名称がこれで始まる投資信託
TARGET_NAME_PREFIX = "eMAXIS"
PRICE_SOURCE = "mufg"


def now_iso() -> str:
    return datetime.now(timezone.utc).isoformat()


def get_env_or_raise(name: str) -> str:
    """環境変数を取得"""
    value = os.getenv(name)
    if not value:
        raise RuntimeError(f"Environment variable {name} is required but not set")
    return value


def normalize_name(name: str) -> str:
    """全角・半角と空白の違いをなくす（api の importer.go の normalize と同じ規則）"""
    return "".join(unicodedata.normalize("NFKC", name).split())


def fetch_funds() -> List[Dict[str, Any]]:
    """全ファンドの最新の基準価額を取得"""
    for attempt in range(1, FUND_API_MAX_ATTEMPTS + 1):
        try:
            with urllib.request.urlopen(FUND_API_URL, timeout=FUND_API_TIMEOUT_SECONDS) as response:
                body = json.load(response)
            # エラーでも HTTP ステータスは 200 で、本文の status が変わる
            status = body["result"]["status"]
            if status != 200 or not body["datasets"]:
                raise ValueError(f"Fund API returned status {status}: {body.get('errors')}")
            return body["datasets"]
        except Exception:
            if attempt == FUND_API_MAX_ATTEMPTS:
                raise
            logger.warning("Fund API failed (attempt %d)", attempt, exc_info=True)
            time.sleep(2**attempt)
    raise AssertionError("unreachable")


def find_all(operation: Callable[..., Dict[str, Any]], **kwargs: Any) -> List[Dict[str, Any]]:
    """query / scan の全ページを取得"""
    items: List[Dict[str, Any]] = []
    while True:
        response = operation(**kwargs)
        items.extend(response.get("Items", []))
        last_key = response.get("LastEvaluatedKey")
        if not last_key:
            return items
        kwargs["ExclusiveStartKey"] = last_key


def find_targets(table, user_id: Optional[str]) -> List[Dict[str, Any]]:
    """価格を自動取得する銘柄を取得。user_id が None なら全ユーザーが対象"""
    is_fund = Attr("assetType").eq("fund")
    if user_id is None:
        items = find_all(table.scan, FilterExpression=is_fund)
    else:
        items = find_all(
            table.query,
            KeyConditionExpression=Key("userId").eq(user_id),
            FilterExpression=is_fund,
        )
    return [item for item in items if normalize_name(item["name"]).startswith(TARGET_NAME_PREFIX)]


def link_fund(table, security: Dict[str, Any], fund_code: str) -> None:
    """銘柄にファンドコードを設定し、価格の取得元を API にする"""
    logger.info("Linking security %s to fund %s", security["securityId"], fund_code)
    table.update_item(
        Key={"userId": security["userId"], "securityId": security["securityId"]},
        UpdateExpression="SET externalCode = :c, priceSource = :p, updatedAt = :u",
        ConditionExpression=Attr("securityId").exists(),
        ExpressionAttributeValues={":c": fund_code, ":p": PRICE_SOURCE, ":u": now_iso()},
    )


def save_price(table, security: Dict[str, Any], fund: Dict[str, Any]) -> None:
    """基準価額を、API が返した基準日の価格として保存（同じ日の CSV の価格は上書きする）"""
    price_date = datetime.strptime(fund["base_date"], "%Y%m%d").date().isoformat()
    price = Decimal(str(fund["nav"]))
    if price <= 0:
        raise ValueError(f"Invalid price {price} of fund {fund['fund_cd']}")
    table.put_item(
        Item={
            "userId": security["userId"],
            "priceKey": f"{security['securityId']}#{price_date}",
            "securityId": security["securityId"],
            "priceDate": price_date,
            "price": price,
            "source": PRICE_SOURCE,
            "updatedAt": now_iso(),
        }
    )


def update_prices(dynamodb, user_id: Optional[str] = None) -> Dict[str, int]:
    """対象の銘柄の最新価格を保存"""
    securities_table = dynamodb.Table(get_env_or_raise("FINANCIAL_ASSET_SECURITIES_TABLE_NAME"))
    prices_table = dynamodb.Table(get_env_or_raise("FINANCIAL_ASSET_PRICES_TABLE_NAME"))
    result = {"updated": 0, "unmatched": 0, "errors": 0}

    targets = find_targets(securities_table, user_id)
    logger.info("Found %d target securities", len(targets))
    if not targets:
        return result

    funds = fetch_funds()
    by_code = {fund["fund_cd"]: fund for fund in funds}
    by_name = {normalize_name(fund["fund_name"]): fund for fund in funds}

    for security in targets:
        try:
            code = security.get("externalCode")
            fund = by_code.get(code) if code else by_name.get(normalize_name(security["name"]))
            if fund is None:
                logger.warning("No fund matches security %s (externalCode=%s)", security["securityId"], code)
                result["unmatched"] += 1
                continue
            if not code:
                link_fund(securities_table, security, fund["fund_cd"])
            save_price(prices_table, security, fund)
            result["updated"] += 1
        except Exception:
            logger.exception("Failed to update the price of security %s", security["securityId"])
            result["errors"] += 1

    logger.info("Completed. %s", result)
    if result["errors"]:
        raise RuntimeError(f"Failed to update {result['errors']} prices")
    return result


def update_task_status(table, task_id: str, status: str) -> None:
    """価格更新タスクのステータスを更新"""
    logger.info("Updating task %s status to %s", task_id, status)
    table.update_item(
        Key={"taskId": task_id},
        UpdateExpression="SET #s = :s, updatedAt = :u",
        ConditionExpression=Attr("taskId").exists(),
        ExpressionAttributeNames={"#s": "status"},
        ExpressionAttributeValues={":s": status, ":u": now_iso()},
    )


def process_task(dynamodb, body: str) -> None:
    """画面からの依頼を1件処理

    価格の更新に失敗したら、タスクを FAILED にして終える（利用者が画面から依頼し直せるため、キューでは再試行しない）。
    """
    message = json.loads(body)
    task_id, user_id = message["taskId"], message["userId"]
    tasks_table = dynamodb.Table(get_env_or_raise("FINANCIAL_ASSET_PRICE_TASKS_TABLE_NAME"))

    update_task_status(tasks_table, task_id, "RUNNING")
    try:
        update_prices(dynamodb, user_id)
        status = "COMPLETED"
    except Exception:
        logger.exception("Failed to process task %s", task_id)
        status = "FAILED"
    update_task_status(tasks_table, task_id, status)


def lambda_handler(event, _):
    dynamodb = boto3.Session(region_name=get_env_or_raise("AWS_REGION")).resource("dynamodb")

    # SQS のメッセージがなければ、スケジュールによる起動
    if "Records" not in event:
        return update_prices(dynamodb)

    failures: List[Dict[str, str]] = []
    for record in event["Records"]:
        try:
            process_task(dynamodb, record["body"])
        except Exception:
            logger.exception("Failed to process messageId=%s", record["messageId"])
            failures.append({"itemIdentifier": record["messageId"]})
    return {"batchItemFailures": failures}
