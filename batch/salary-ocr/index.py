import json
import logging
import os
import time
import uuid
from dataclasses import dataclass
from datetime import datetime, timezone
from pathlib import Path
from typing import Any, Dict, List, Tuple
from decimal import Decimal

import boto3
from botocore.exceptions import BotoCoreError, ClientError


# ログ設定
logging.basicConfig(
    level=logging.DEBUG,
    format="%(asctime)s [%(levelname)s] %(name)s - %(message)s",
    force=True,
)
logger = logging.getLogger(__name__)

BASE_DIR = Path(__file__).resolve().parent
PROMPTS_DIR = BASE_DIR / "prompts"


@dataclass
class OcrTaskMessage:
    """SQSメッセージ"""
    ocr_task_id: str
    user_id: str
    target_date: str
    file_id: str


def now_iso() -> str:
    return datetime.now(timezone.utc).isoformat()


def parse_sqs_message(body: str) -> OcrTaskMessage:
    """SQSメッセージをドメインオブジェクトに変換"""
    data = json.loads(body)
    return OcrTaskMessage(
        ocr_task_id=data["ocrTaskId"],
        user_id=data["userId"],
        target_date=data["targetDate"],
        file_id=data["fileId"],
    )


def build_s3_key(user_id: str, file_id: str) -> str:
    """S3オブジェクトキーを生成"""
    return f"uploads/{user_id}/{file_id}"


def get_boto3_clients() -> Dict[str, Any]:
    """AWSクライアントを取得"""
    region = get_env_or_raise("AWS_REGION")
    session = boto3.Session(region_name=region)
    return {
        "sqs": session.client("sqs"),
        "s3": session.client("s3"),
        "dynamodb": session.resource("dynamodb"),
        "bedrock": session.client("bedrock-runtime"),
    }


def get_env_or_raise(name: str) -> str:
    """環境変数を取得"""
    value = os.getenv(name)
    if not value:
        raise RuntimeError(
            f"Environment variable {name} is required but not set")
    return value


def update_task_status(
    dynamodb,
    table_name: str,
    task_id: str,
    status: str,
) -> None:
    """salary_ocr_tasksテーブルを更新"""
    table = dynamodb.Table(table_name)
    logger.info("Updating task %s status to %s", task_id, status)
    table.update_item(
        Key={"taskId": task_id},
        UpdateExpression="SET #s = :s, updatedAt = :u",
        ExpressionAttributeNames={"#s": "status"},
        ExpressionAttributeValues={
            ":s": status,
            ":u": now_iso(),
        },
    )


def download_pdf_from_s3(s3, bucket_name: str, key: str) -> bytes:
    """S3からPDFバイナリを取得"""
    logger.info("Downloading payslip from S3 bucket=%s key=%s",
                bucket_name, key)
    try:
        resp = s3.get_object(Bucket=bucket_name, Key=key)
        return resp["Body"].read()
    except (BotoCoreError, ClientError) as e:
        logger.exception("Failed to download file from S3")
        raise RuntimeError("Failed to download file from S3") from e


def load_prompts() -> Tuple[str, str]:
    """
    prompts/system.md, prompts/user.md, prompts/sample.json を読み込み、
    user.md 内の {{ONE_SHOT_JSON}} を sample.json で置換した文字列を返す。
    """
    system_path = PROMPTS_DIR / "system.md"
    user_path = PROMPTS_DIR / "user.md"
    sample_path = PROMPTS_DIR / "sample.json"

    try:
        system_prompt = system_path.read_text(encoding="utf-8")
        user_template = user_path.read_text(encoding="utf-8")
        sample_json = sample_path.read_text(encoding="utf-8").strip()
    except OSError as e:
        logger.exception("Failed to load prompt files from %s", PROMPTS_DIR)
        raise RuntimeError("Failed to load prompt files") from e

    user_prompt = user_template.replace("{{ONE_SHOT_JSON}}", sample_json)
    return system_prompt, user_prompt


def extract_text(response: Dict[str, Any]) -> str:
    """応答からテキストだけを取り出す（思考が有効なモデルは先頭に reasoningContent を返す）"""
    content = response["output"]["message"]["content"]
    return "".join(block["text"] for block in content if "text" in block)


def call_bedrock_ocr(
    bedrock,
    pdf_bytes: bytes,
    model_id: str,
) -> Dict[str, Any]:
    """Bedrock Converse API に対してOCRを呼び出し、構造化JSONを取得"""
    logger.info("Calling Bedrock OCR with model=%s", model_id)

    system_prompt, user_prompt = load_prompts()
    max_attempts = int(get_env_or_raise("BEDROCK_OCR_MAX_ATTEMPTS"))

    last_exc: Exception = RuntimeError("Bedrock OCR failed")
    for attempt in range(1, max_attempts + 1):
        try:
            response = bedrock.converse(
                modelId=model_id,
                system=[{"text": system_prompt}],
                messages=[
                    {
                        "role": "user",
                        "content": [
                            {
                                "document": {
                                    "format": "pdf",
                                    "name": "payslip",
                                    "source": {
                                        "bytes": pdf_bytes,
                                    },
                                }
                            },
                            {"text": user_prompt},
                        ],
                    }
                ],
            )
            raw_json = extract_text(response)
            result: Dict[str, Any] = json.loads(raw_json, parse_float=Decimal)
            return result
        except (BotoCoreError, ClientError) as e:
            last_exc = e
            logger.warning(
                "Bedrock OCR attempt %d/%d failed: %s", attempt, max_attempts, e
            )
            if attempt < max_attempts:
                time.sleep(2 ** (attempt - 1))

    raise RuntimeError("Bedrock OCR failed after max attempts") from last_exc


OVERVIEW_INT_FIELDS = ("grossIncome", "netIncome", "bonus", "bonusTakeHome")
OVERVIEW_NUMBER_FIELDS = ("operatingTime", "overtime")
STRUCTURE_INT_FIELDS = ("basicSalary", "overtimePay", "housingAllowance", "positionAllowance", "other")


def _is_number(value: Any) -> bool:
    return isinstance(value, (int, Decimal)) and not isinstance(value, bool)


def _is_int(value: Any) -> bool:
    return _is_number(value) and value == int(value)


def validate_ocr_result(result: Any) -> None:
    """back が読み込めない形（欠損・型違い）の OCR 結果を保存前に弾く"""
    if not isinstance(result, dict):
        raise ValueError("OCR result must be an object")

    overview = result.get("overview")
    structure = result.get("structure")
    payslip_data = result.get("payslipData")
    if not isinstance(overview, dict) or not isinstance(structure, dict) or not isinstance(payslip_data, list):
        raise ValueError("OCR result must have overview, structure and payslipData")

    for field in OVERVIEW_INT_FIELDS:
        if not _is_int(overview.get(field)):
            raise ValueError(f"overview.{field} must be an integer")
    for field in OVERVIEW_NUMBER_FIELDS:
        if not _is_number(overview.get(field)):
            raise ValueError(f"overview.{field} must be a number")
    for field in STRUCTURE_INT_FIELDS:
        if not _is_int(structure.get(field)):
            raise ValueError(f"structure.{field} must be an integer")

    for i, category in enumerate(payslip_data):
        if not isinstance(category, dict) or not isinstance(category.get("key"), str):
            raise ValueError(f"payslipData[{i}].key must be a string")
        entries = category.get("data")
        if not isinstance(entries, list):
            raise ValueError(f"payslipData[{i}].data must be an array")
        for j, entry in enumerate(entries):
            if not isinstance(entry, dict) or not isinstance(entry.get("key"), str):
                raise ValueError(f"payslipData[{i}].data[{j}].key must be a string")
            if not _is_number(entry.get("data")):
                raise ValueError(f"payslipData[{i}].data[{j}].data must be a number")


def save_salary(
    dynamodb,
    table_name: str,
    user_id: str,
    target_date: str,
    ocr_result: Dict[str, Any],
) -> str:
    """OCR結果をsalariesテーブルに登録"""
    table = dynamodb.Table(table_name)
    salary_id = str(uuid.uuid4())
    item: Dict[str, Any] = {
        "salaryId": salary_id,
        "userId": user_id,
        "targetDate": target_date,
        "overview": ocr_result.get("overview", {}),
        "structure": ocr_result.get("structure", {}),
        "payslipData": ocr_result.get("payslipData", []),
    }
    logger.info("Saving salary: salaryId=%s userId=%s targetDate=%s", salary_id, user_id, target_date)
    table.put_item(Item=item)
    return salary_id


def process_ocr_task(msg: OcrTaskMessage) -> None:
    """1件のOCRタスクメッセージを処理するメインフロー"""
    clients = get_boto3_clients()
    dynamodb = clients["dynamodb"]
    s3 = clients["s3"]
    bedrock = clients["bedrock"]

    salary_table_name = get_env_or_raise("SALARIES_TABLE_NAME")
    ocr_task_table_name = get_env_or_raise("SALARY_OCR_TASKS_TABLE_NAME")
    uploads_bucket_name = get_env_or_raise("UPLOADS_BUCKET_NAME")
    bedrock_model_id = get_env_or_raise("BEDROCK_MODEL_ID")

    # RUNNING に更新
    try:
        update_task_status(dynamodb, ocr_task_table_name, msg.ocr_task_id, "RUNNING")
    except Exception:
        logger.exception("Failed to update task status to RUNNING")
        raise

    try:
        # PDFダウンロード
        s3_key = build_s3_key(msg.user_id, msg.file_id)
        pdf_bytes = download_pdf_from_s3(s3, uploads_bucket_name, s3_key)

        # OCR実行
        ocr_result = call_bedrock_ocr(bedrock, pdf_bytes, model_id=bedrock_model_id)
        validate_ocr_result(ocr_result)

        # salariesに登録
        save_salary(
            dynamodb=dynamodb,
            table_name=salary_table_name,
            user_id=msg.user_id,
            target_date=msg.target_date,
            ocr_result=ocr_result,
        )

        # COMPLETEDに更新
        update_task_status(dynamodb, ocr_task_table_name, msg.ocr_task_id, "COMPLETED")
    except Exception as e:
        logger.exception("Failed to process OCR task %s", msg.ocr_task_id)
        # FAILEDに更新
        try:
            update_task_status(dynamodb, ocr_task_table_name, msg.ocr_task_id, "FAILED")
        except Exception:
            logger.exception("Failed to update task status to FAILED")
        raise e


def lambda_handler(event, _):
    records: List[Dict[str, Any]] = event.get("Records", [])
    if not records:
        logger.info("No Records in event.")
        return {"batchItemFailures": []}

    failures: List[Dict[str, str]] = []

    for record in records:
        message_id = record.get("messageId")
        body = record.get("body", "")
        logger.info("Received SQS messageId=%s body=%s", message_id, body)

        try:
            msg: OcrTaskMessage = parse_sqs_message(body)
            process_ocr_task(msg)
        except Exception:
            logger.exception("Failed to process messageId=%s", message_id)
            if message_id:
                # 失敗したメッセージだけ再実行対象にする
                failures.append({"itemIdentifier": message_id})

    # ReportBatchItemFailures形式のレスポンス
    return {"batchItemFailures": failures}
