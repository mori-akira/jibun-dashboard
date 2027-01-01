import base64
import json
import os
from unittest.mock import MagicMock, patch

import http_ece
import pytest
import requests
from cryptography.hazmat.primitives.asymmetric import ec
from cryptography.hazmat.primitives.serialization import Encoding, PublicFormat

import index

ENV = {
    "AWS_REGION": "ap-northeast-1",
    "PUSH_SUBSCRIPTIONS_TABLE_NAME": "subscriptions",
    "VAPID_PRIVATE_KEY_PARAMETER_NAME": "/vapid",
    "VAPID_SUBJECT": "https://app.example.com",
}
MESSAGE = {"userId": "user-1", "title": "Weight", "body": "今日の体重が未入力です。", "url": "/m/weight", "tag": "weight-reminder"}
AUTH = bytes(range(16))


def b64(data):
    return base64.urlsafe_b64encode(data).rstrip(b"=").decode()


def decode_json(part):
    return json.loads(base64.urlsafe_b64decode(part + "=" * (-len(part) % 4)))


@pytest.fixture
def device_key():
    return ec.generate_private_key(ec.SECP256R1())


@pytest.fixture
def env(device_key):
    """購読のテーブルと、配信サービスへの送信 (requests.post) のモック"""
    vapid_key = ec.generate_private_key(ec.SECP256R1()).private_numbers().private_value.to_bytes(32, "big")
    session = MagicMock()
    session.client.return_value.get_parameter.return_value = {"Parameter": {"Value": b64(vapid_key)}}
    table = session.resource.return_value.Table.return_value
    p256dh = b64(device_key.public_key().public_bytes(Encoding.X962, PublicFormat.UncompressedPoint))
    table.query.return_value = {
        "Items": [
            {"userId": "user-1", "subscriptionId": name, "endpoint": f"https://{name}.push.apple.com/x", "p256dh": p256dh, "auth": b64(AUTH)}
            for name in ("s-1", "s-2")
        ]
    }
    index.get_vapid_private_key.cache_clear()
    with (
        patch.dict(os.environ, ENV),
        patch("index.boto3.Session", return_value=session),
        patch("pywebpush.requests.post", return_value=response(201)) as post,
    ):
        yield MagicMock(table=table, post=post, session=session)


def response(status):
    res = requests.Response()
    res.status_code = status
    res._content = b""
    return res


def run(message=None):
    return index.lambda_handler({"Records": [{"messageId": "m-1", "body": json.dumps(message or MESSAGE)}]}, None)


FAILED = {"batchItemFailures": [{"itemIdentifier": "m-1"}]}
SUCCEEDED = {"batchItemFailures": []}


def test_sends_encrypted_payload_to_every_device(env, device_key):
    assert run() == SUCCEEDED

    assert [c.args[0] for c in env.post.call_args_list] == ["https://s-1.push.apple.com/x", "https://s-2.push.apple.com/x"]
    for call, host in zip(env.post.call_args_list, ("s-1", "s-2")):
        payload = http_ece.decrypt(call.kwargs["data"], private_key=device_key, auth_secret=AUTH, version="aes128gcm")
        assert json.loads(payload) == {key: value for key, value in MESSAGE.items() if key != "userId"}
        headers = {key.lower(): value for key, value in call.kwargs["headers"].items()}
        assert headers["ttl"] == "3600"
        assert headers["urgency"] == "high"
        # 署名の宛先は、端末ごとの配信サービスになる
        claims = decode_json(headers["authorization"].split("t=")[1].split(",")[0].split(".")[1])
        assert claims["aud"] == f"https://{host}.push.apple.com"
        assert claims["sub"] == ENV["VAPID_SUBJECT"]
    env.table.delete_item.assert_not_called()
    # 鍵の取得は1回だけ
    env.session.client.return_value.get_parameter.assert_called_once_with(Name="/vapid", WithDecryption=True)


@pytest.mark.parametrize("status", [404, 410])
def test_deletes_expired_subscription(env, status):
    env.post.side_effect = [response(status), response(201)]
    assert run() == SUCCEEDED
    env.table.delete_item.assert_called_once_with(Key={"userId": "user-1", "subscriptionId": "s-1"})
    assert env.post.call_count == 2


@pytest.mark.parametrize("failure", [response(403), response(500), requests.ConnectionError()])
def test_retries_when_a_device_failed(env, failure):
    env.post.side_effect = [failure, response(201)]
    assert run() == FAILED
    env.table.delete_item.assert_not_called()
    # 残りの端末には送る
    assert env.post.call_count == 2


def test_user_without_devices(env):
    env.table.query.return_value = {"Items": []}
    assert run() == SUCCEEDED
    env.post.assert_not_called()


def test_invalid_message_fails(env):
    assert run({"userId": "user-1"}) == FAILED
    env.post.assert_not_called()


def test_missing_env(env):
    with patch.dict(os.environ, {"PUSH_SUBSCRIPTIONS_TABLE_NAME": ""}), pytest.raises(RuntimeError):
        run()
