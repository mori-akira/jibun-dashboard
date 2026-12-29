# SettingApi

All URIs are relative to *http://localhost:4011*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**getSettings**](SettingApi.md#getSettings) | **GET** /settings | 設定情報取得 |
| [**putSettings**](SettingApi.md#putSettings) | **PUT** /settings | 設定情報登録 |


<a name="getSettings"></a>
# **getSettings**
> setting getSettings()

設定情報取得

    アクセストークンを用いて、現在ログイン中のユーザの設定を取得する

### Parameters
This endpoint does not need any parameter.

### Return type

[**setting**](../Models/setting.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="putSettings"></a>
# **putSettings**
> putSettings(setting)

設定情報登録

    アクセストークンを用いて、現在ログイン中のユーザの設定を登録(登録済みの場合は情報を置き換え)する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **setting** | [**setting**](../Models/setting.md)|  | [optional] |

### Return type

null (empty response body)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

