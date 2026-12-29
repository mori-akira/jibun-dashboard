# SharedLinkApi

All URIs are relative to *http://localhost:4011*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**deleteSharedLinksById**](SharedLinkApi.md#deleteSharedLinksById) | **DELETE** /shared-links/{token} | 共有リンク削除 |
| [**getSharedLinks**](SharedLinkApi.md#getSharedLinks) | **GET** /shared-links | 共有リンク一覧取得 |
| [**postSharedLinks**](SharedLinkApi.md#postSharedLinks) | **POST** /shared-links | 共有リンク作成 |


<a name="deleteSharedLinksById"></a>
# **deleteSharedLinksById**
> deleteSharedLinksById(token)

共有リンク削除

    指定したトークンの共有リンクを削除する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **token** | **UUID**| トークン | [default to null] |

### Return type

null (empty response body)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getSharedLinks"></a>
# **getSharedLinks**
> List getSharedLinks()

共有リンク一覧取得

    自分が作成した共有リンクの一覧を取得する

### Parameters
This endpoint does not need any parameter.

### Return type

[**List**](../Models/sharedLink.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="postSharedLinks"></a>
# **postSharedLinks**
> sharedLink postSharedLinks(sharedLinkBase)

共有リンク作成

    共有リンクを作成する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **sharedLinkBase** | [**sharedLinkBase**](../Models/sharedLinkBase.md)|  | [optional] |

### Return type

[**sharedLink**](../Models/sharedLink.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

