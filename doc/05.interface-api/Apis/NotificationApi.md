# NotificationApi

All URIs are relative to *http://localhost:4011*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**deleteNotificationSubscriptions**](NotificationApi.md#deleteNotificationSubscriptions) | **DELETE** /notifications/subscriptions/{subscriptionId} | プッシュ通知購読解除 |
| [**putNotificationSubscriptions**](NotificationApi.md#putNotificationSubscriptions) | **PUT** /notifications/subscriptions | プッシュ通知購読登録 |


<a name="deleteNotificationSubscriptions"></a>
# **deleteNotificationSubscriptions**
> deleteNotificationSubscriptions(subscriptionId)

プッシュ通知購読解除

    端末をプッシュ通知の宛先から外す。無効な購読は送信時にも消えるため、購読がない場合も正常とする

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **subscriptionId** | **String**| 購読ID | [default to null] |

### Return type

null (empty response body)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="putNotificationSubscriptions"></a>
# **putNotificationSubscriptions**
> pushSubscriptionId putNotificationSubscriptions(pushSubscriptionBase)

プッシュ通知購読登録

    この端末をプッシュ通知の宛先に登録する。同じ endpoint の購読がある場合は置き換える。 endpoint のホストが、ブラウザのプッシュ通知の配信サービスのものでない場合は 400 を返す 

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **pushSubscriptionBase** | [**pushSubscriptionBase**](../Models/pushSubscriptionBase.md)|  | |

### Return type

[**pushSubscriptionId**](../Models/pushSubscriptionId.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

