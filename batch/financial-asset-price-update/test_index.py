import io
import json
import os
from decimal import Decimal
from unittest.mock import MagicMock, patch

import pytest

import index

ENV = {
    "AWS_REGION": "ap-northeast-1",
    "FINANCIAL_ASSET_SECURITIES_TABLE_NAME": "securities",
    "FINANCIAL_ASSET_PRICES_TABLE_NAME": "prices",
    "FINANCIAL_ASSET_PRICE_TASKS_TABLE_NAME": "tasks",
}
TOPIX = {"fund_cd": "252634", "fund_name": "ｅＭＡＸＩＳ Ｓｌｉｍ 国内株式（ＴＯＰＩＸ）", "base_date": "20261225", "nav": 31422}
NIKKEI = {"fund_cd": "253144", "fund_name": "ｅＭＡＸＩＳ Ｓｌｉｍ 国内株式（日経平均）", "base_date": "20261225", "nav": 30011}


def security(security_id, name, **attrs):
    return {"userId": "user-1", "securityId": security_id, "name": name, "assetType": "fund", **attrs}


@pytest.fixture
def tables():
    """テーブル名ごとのモック。銘柄は tables["securities"].scan / query の戻り値で決める"""
    tables = {name: MagicMock(name=name) for name in ("securities", "prices", "tasks")}
    dynamodb = MagicMock()
    dynamodb.Table.side_effect = tables.__getitem__
    with (
        patch.dict(os.environ, ENV),
        patch("index.boto3.Session") as session,
        patch("index.time.sleep"),
        patch("index.fetch_funds", return_value=[TOPIX, NIKKEI]) as fetch,
    ):
        session.return_value.resource.return_value = dynamodb
        tables["fetch"] = fetch
        yield tables


def saved_prices(tables):
    return [c.kwargs["Item"] for c in tables["prices"].put_item.call_args_list]


def statuses(tables):
    return [c.kwargs["ExpressionAttributeValues"][":s"] for c in tables["tasks"].update_item.call_args_list]


def sqs_event(body='{"taskId":"task-1","userId":"user-1"}'):
    return {"Records": [{"messageId": "m-1", "body": body}]}


class TestSchedule:
    def test_links_new_security_by_name_and_saves_price(self, tables):
        # CSV の名称は全角の空白で区切られ、API は半角の空白
        tables["securities"].scan.return_value = {"Items": [security("s-1", "ｅＭＡＸＩＳ　Ｓｌｉｍ　国内株式（ＴＯＰＩＸ）")]}

        assert index.lambda_handler({}, None) == {"updated": 1, "unmatched": 0, "errors": 0}

        link = tables["securities"].update_item.call_args.kwargs
        assert link["Key"] == {"userId": "user-1", "securityId": "s-1"}
        assert link["ExpressionAttributeValues"][":c"] == "252634"
        price = saved_prices(tables)[0]
        assert price.pop("updatedAt")
        assert price == {
            "userId": "user-1",
            "priceKey": "s-1#2026-12-25",
            "securityId": "s-1",
            "priceDate": "2026-12-25",
            "price": Decimal("31422"),
            "source": "mufg",
        }

    def test_uses_external_code_once_linked(self, tables):
        tables["securities"].scan.return_value = {"Items": [security("s-1", "eMAXIS 旧名称", externalCode="253144")]}
        index.lambda_handler({}, None)
        assert saved_prices(tables)[0]["price"] == Decimal("30011")
        tables["securities"].update_item.assert_not_called()

    def test_ignores_other_funds_without_calling_the_api(self, tables):
        tables["securities"].scan.return_value = {"Items": [security("s-1", "ノムラ・ジャパン・オープン")]}
        assert index.lambda_handler({}, None)["updated"] == 0
        tables["fetch"].assert_not_called()

    def test_reads_every_page(self, tables):
        tables["securities"].scan.side_effect = [
            {"Items": [security("s-1", TOPIX["fund_name"])], "LastEvaluatedKey": {"k": 1}},
            {"Items": [security("s-2", NIKKEI["fund_name"])]},
        ]
        assert index.lambda_handler({}, None)["updated"] == 2

    def test_unknown_fund_is_not_an_error(self, tables):
        tables["securities"].scan.return_value = {"Items": [security("s-1", "eMAXIS Unknown")]}
        assert index.lambda_handler({}, None) == {"updated": 0, "unmatched": 1, "errors": 0}

    def test_updates_the_others_then_raises_when_one_fails(self, tables):
        tables["securities"].scan.return_value = {
            "Items": [security("s-1", TOPIX["fund_name"]), security("s-2", NIKKEI["fund_name"])]
        }
        tables["prices"].put_item.side_effect = [RuntimeError("boom"), None]
        with pytest.raises(RuntimeError, match="Failed to update 1 prices"):
            index.lambda_handler({}, None)
        assert len(saved_prices(tables)) == 2


class TestTask:
    def test_updates_only_the_requesting_user(self, tables):
        tables["securities"].query.return_value = {"Items": [security("s-1", TOPIX["fund_name"])]}
        assert index.lambda_handler(sqs_event(), None) == {"batchItemFailures": []}
        tables["securities"].scan.assert_not_called()
        assert statuses(tables) == ["RUNNING", "COMPLETED"]
        assert len(saved_prices(tables)) == 1

    def test_api_failure_fails_the_task_without_a_retry(self, tables):
        tables["securities"].query.return_value = {"Items": [security("s-1", TOPIX["fund_name"])]}
        tables["fetch"].side_effect = RuntimeError("down")
        assert index.lambda_handler(sqs_event(), None) == {"batchItemFailures": []}
        assert statuses(tables) == ["RUNNING", "FAILED"]

    def test_retries_when_the_status_cannot_be_saved(self, tables):
        tables["tasks"].update_item.side_effect = RuntimeError("boom")
        assert index.lambda_handler(sqs_event(), None) == {"batchItemFailures": [{"itemIdentifier": "m-1"}]}

    def test_retries_an_invalid_message(self, tables):
        assert index.lambda_handler(sqs_event("{}"), None) == {"batchItemFailures": [{"itemIdentifier": "m-1"}]}


class TestFetchFunds:
    @staticmethod
    def response(status, datasets):
        return io.BytesIO(json.dumps({"result": {"status": status}, "errors": {}, "datasets": datasets}).encode())

    @patch("index.time.sleep")
    @patch("index.urllib.request.urlopen")
    def test_retries(self, urlopen, _):
        urlopen.side_effect = [OSError("timeout"), self.response(500, None), self.response(200, [TOPIX])]
        assert index.fetch_funds() == [TOPIX]

    @patch("index.time.sleep")
    @patch("index.urllib.request.urlopen")
    def test_raises_after_the_last_attempt(self, urlopen, _):
        urlopen.side_effect = OSError("timeout")
        with pytest.raises(OSError):
            index.fetch_funds()
        assert urlopen.call_count == index.FUND_API_MAX_ATTEMPTS


def test_get_env_or_raise():
    with patch.dict(os.environ, {}, clear=True), pytest.raises(RuntimeError, match="AWS_REGION"):
        index.get_env_or_raise("AWS_REGION")
