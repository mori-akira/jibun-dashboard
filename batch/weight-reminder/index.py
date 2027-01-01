import json
import logging
import os
from datetime import datetime, timedelta, timezone
from typing import Any, Callable, Dict, List

import boto3
from boto3.dynamodb.conditions import Attr

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s [%(levelname)s] %(name)s - %(message)s",
    force=True,
)
logger = logging.getLogger(__name__)

JST = timezone(timedelta(hours=9))
# 起動がこれより遅れたら通知しない（EventBridge Scheduler は、起動に失敗すると最長24時間まで再試行する）
MAX_DELAY = timedelta(minutes=10)
# push-notification に渡す通知の内容
NOTIFICATION = {
    "title": "Weight",
    "body": "今日の体重が未入力です。",
    "url": "/m/weight",
    "tag": "weight-reminder",
}


def get_env_or_raise(name: str) -> str:
    """環境変数を取得"""
    value = os.getenv(name)
    if not value:
        raise RuntimeError(f"Environment variable {name} is required but not set")
    return value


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


def find_user_ids(table, time: str) -> List[str]:
    """time (HH:mm) をリマインダーの時刻に設定しているユーザーを取得"""
    items = find_all(
        table.scan,
        FilterExpression=Attr("weight.reminderTimes").contains(time),
        ProjectionExpression="userId",
    )
    return [item["userId"] for item in items]


def is_recorded(table, user_id: str, date: str) -> bool:
    """その日の体重が記録済みか。直前の記録も反映されるよう、強い整合性で読む"""
    response = table.get_item(Key={"userId": user_id, "targetDate": date}, ConsistentRead=True)
    return "Item" in response


def lambda_handler(event, _):
    """event は {"scheduledTime": "2027-01-01T22:00:00Z"}。実際の時刻ではなく、予定の時刻を設定と比べる"""
    session = boto3.Session(region_name=get_env_or_raise("AWS_REGION"))
    dynamodb = session.resource("dynamodb")
    settings_table = dynamodb.Table(get_env_or_raise("SETTINGS_TABLE_NAME"))
    weights_table = dynamodb.Table(get_env_or_raise("WEIGHTS_TABLE_NAME"))
    queue_url = get_env_or_raise("PUSH_NOTIFICATION_QUEUE_URL")
    result = {"sent": 0, "recorded": 0, "errors": 0}

    scheduled = datetime.fromisoformat(event["scheduledTime"]).astimezone(JST)
    if datetime.now(timezone.utc) - scheduled > MAX_DELAY:
        logger.warning("Skipped the reminder of %s because it is too late", scheduled.isoformat())
        return result

    user_ids = find_user_ids(settings_table, scheduled.strftime("%H:%M"))
    if not user_ids:
        return result

    sqs = session.client("sqs")
    for user_id in user_ids:
        try:
            if is_recorded(weights_table, user_id, scheduled.date().isoformat()):
                result["recorded"] += 1
                continue
            sqs.send_message(
                QueueUrl=queue_url,
                MessageBody=json.dumps({"userId": user_id, **NOTIFICATION}, ensure_ascii=False),
            )
            result["sent"] += 1
        except Exception:
            logger.exception("Failed to remind the user %s", user_id)
            result["errors"] += 1

    logger.info("Completed the reminder of %s. %s", scheduled.isoformat(), result)
    if result["errors"]:
        raise RuntimeError(f"Failed to remind {result['errors']} users")
    return result
