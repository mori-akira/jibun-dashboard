import json
import logging
import os
from functools import lru_cache
from typing import Any, Callable, Dict, List

import boto3
from boto3.dynamodb.conditions import Key
from pywebpush import WebPushException, webpush

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s [%(levelname)s] %(name)s - %(message)s",
    force=True,
)
logger = logging.getLogger(__name__)

# 端末が通信できないとき、配信サービスが通知を預かる時間。過ぎた通知は届かない
TTL_SECONDS = 3600
SEND_TIMEOUT_SECONDS = 10
# 配信サービスが、購読が無効になったことを表すステータス
GONE_STATUSES = (404, 410)


def get_env_or_raise(name: str) -> str:
    """環境変数を取得"""
    value = os.getenv(name)
    if not value:
        raise RuntimeError(f"Environment variable {name} is required but not set")
    return value


@lru_cache(maxsize=1)
def get_vapid_private_key() -> str:
    """VAPID の秘密鍵を取得（Lambda の実行環境が続く間は使い回す）"""
    ssm = boto3.Session(region_name=get_env_or_raise("AWS_REGION")).client("ssm")
    name = get_env_or_raise("VAPID_PRIVATE_KEY_PARAMETER_NAME")
    return ssm.get_parameter(Name=name, WithDecryption=True)["Parameter"]["Value"]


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


def send(subscription: Dict[str, Any], payload: str) -> bool:
    """1つの端末に送信。購読が無効になっていたら False を返す"""
    try:
        webpush(
            subscription_info={
                "endpoint": subscription["endpoint"],
                "keys": {"p256dh": subscription["p256dh"], "auth": subscription["auth"]},
            },
            data=payload,
            vapid_private_key=get_vapid_private_key(),
            # webpush が宛先を書き込むため、送信のたびに作る
            vapid_claims={"sub": get_env_or_raise("VAPID_SUBJECT")},
            ttl=TTL_SECONDS,
            # 省電力中の端末にも、すぐに届ける
            headers={"Urgency": "high"},
            timeout=SEND_TIMEOUT_SECONDS,
        )
        return True
    except WebPushException as e:
        if e.response is not None and e.response.status_code in GONE_STATUSES:
            return False
        raise


def process_message(table, body: str) -> None:
    """メッセージの宛先のユーザーの、全端末に送信

    メッセージは {"userId", "title", "body", "url", "tag"}。url は通知を開いたときの画面のパス。
    一部の端末で失敗したら、例外を投げてメッセージごと再試行させる。届いた端末にも再び送ることになるが、
    tag が同じ通知は端末で1つにまとまる。
    """
    message = json.loads(body)
    user_id = message["userId"]
    payload = json.dumps({key: message[key] for key in ("title", "body", "url", "tag")}, ensure_ascii=False)

    sent = deleted = errors = 0
    for subscription in find_all(table.query, KeyConditionExpression=Key("userId").eq(user_id)):
        subscription_id = subscription["subscriptionId"]
        try:
            if send(subscription, payload):
                sent += 1
            else:
                logger.info("Deleting the expired subscription %s", subscription_id)
                table.delete_item(Key={"userId": user_id, "subscriptionId": subscription_id})
                deleted += 1
        except Exception:
            logger.exception("Failed to send to the subscription %s", subscription_id)
            errors += 1

    logger.info("Completed %s. sent=%d deleted=%d errors=%d", message["tag"], sent, deleted, errors)
    if errors:
        raise RuntimeError(f"Failed to send to {errors} subscriptions")


def lambda_handler(event, _):
    dynamodb = boto3.Session(region_name=get_env_or_raise("AWS_REGION")).resource("dynamodb")
    table = dynamodb.Table(get_env_or_raise("PUSH_SUBSCRIPTIONS_TABLE_NAME"))

    failures: List[Dict[str, str]] = []
    for record in event["Records"]:
        try:
            process_message(table, record["body"])
        except Exception:
            logger.exception("Failed to process messageId=%s", record["messageId"])
            failures.append({"itemIdentifier": record["messageId"]})
    return {"batchItemFailures": failures}
