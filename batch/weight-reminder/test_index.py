import json
import os
from datetime import datetime, timezone
from unittest.mock import MagicMock, patch

import pytest
from boto3.dynamodb.conditions import ConditionExpressionBuilder

import index

ENV = {
    "AWS_REGION": "ap-northeast-1",
    "SETTINGS_TABLE_NAME": "settings",
    "WEIGHTS_TABLE_NAME": "weights",
    "PUSH_NOTIFICATION_QUEUE_URL": "https://sqs.example.com/queue",
}
# 日本時間では 2027-01-02 07:00
SCHEDULED = "2027-01-01T22:00:00Z"


@pytest.fixture
def env():
    """設定に user-1 と user-2 がいて、体重はどちらも未記録"""
    tables = {"settings": MagicMock(), "weights": MagicMock()}
    tables["settings"].scan.return_value = {"Items": [{"userId": "user-1"}, {"userId": "user-2"}]}
    tables["weights"].get_item.return_value = {}
    session = MagicMock()
    session.resource.return_value.Table.side_effect = tables.__getitem__
    with (
        patch.dict(os.environ, ENV),
        patch("index.boto3.Session", return_value=session),
        patch("index.datetime", wraps=datetime) as clock,
    ):
        # 起動が予定より70秒遅れ、次の分になっている
        clock.now.return_value = datetime(2027, 1, 1, 22, 1, 10, tzinfo=timezone.utc)
        yield MagicMock(**tables, send=session.client.return_value.send_message, clock=clock)


def run():
    return index.lambda_handler({"scheduledTime": SCHEDULED}, None)


def sent_messages(env):
    return [json.loads(c.kwargs["MessageBody"]) for c in env.send.call_args_list]


def test_reminds_users_by_scheduled_time_in_jst(env):
    assert run() == {"sent": 2, "recorded": 0, "errors": 0}

    condition = ConditionExpressionBuilder().build_expression(env.settings.scan.call_args.kwargs["FilterExpression"])
    assert list(condition.attribute_name_placeholders.values()) == ["weight", "reminderTimes"]
    assert list(condition.attribute_value_placeholders.values()) == ["07:00"]
    assert env.weights.get_item.call_args_list[0].kwargs["Key"] == {"userId": "user-1", "targetDate": "2027-01-02"}
    assert sent_messages(env) == [
        {"userId": user, "title": "Weight", "body": "今日の体重が未入力です。", "url": "/m/weight", "tag": "weight-reminder"}
        for user in ("user-1", "user-2")
    ]


def test_skips_users_who_recorded(env):
    env.weights.get_item.side_effect = [{"Item": {"weight": 65}}, {}]
    assert run() == {"sent": 1, "recorded": 1, "errors": 0}
    assert [m["userId"] for m in sent_messages(env)] == ["user-2"]


def test_reads_every_page(env):
    env.settings.scan.side_effect = [
        {"Items": [], "LastEvaluatedKey": {"userId": "x"}},
        {"Items": [{"userId": "user-3"}]},
    ]
    assert run()["sent"] == 1
    assert env.settings.scan.call_args.kwargs["ExclusiveStartKey"] == {"userId": "x"}


def test_no_users_at_the_time(env):
    env.settings.scan.return_value = {"Items": []}
    assert run() == {"sent": 0, "recorded": 0, "errors": 0}
    env.send.assert_not_called()


def test_skips_when_too_late(env):
    env.clock.now.return_value = datetime(2027, 1, 1, 22, 10, 1, tzinfo=timezone.utc)
    assert run()["sent"] == 0
    env.settings.scan.assert_not_called()


def test_continues_after_an_error_and_fails(env):
    env.send.side_effect = [RuntimeError("boom"), {}]
    with pytest.raises(RuntimeError, match="1 users"):
        run()
    assert env.send.call_count == 2


def test_missing_env(env):
    with patch.dict(os.environ, {"PUSH_NOTIFICATION_QUEUE_URL": ""}), pytest.raises(RuntimeError):
        run()
