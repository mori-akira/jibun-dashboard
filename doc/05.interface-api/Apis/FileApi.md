# FileApi

All URIs are relative to *http://localhost:4011*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**getUserAssetsDownloadUrl**](FileApi.md#getUserAssetsDownloadUrl) | **GET** /files/user-assets/download-url | ユーザーアセットダウンロードURL取得 |
| [**postUploadUrl**](FileApi.md#postUploadUrl) | **POST** /files/upload-url | アップロードURL取得 |
| [**uploadFilesMock**](FileApi.md#uploadFilesMock) | **PUT** /files/upload-mock | ローカル環境用Mock API |


<a name="getUserAssetsDownloadUrl"></a>
# **getUserAssetsDownloadUrl**
> downloadUrl getUserAssetsDownloadUrl(assetType, assetId)

ユーザーアセットダウンロードURL取得

    ユーザーアセットのダウンロード用署名付きURLを取得する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **assetType** | **String**| アセット種別 | [default to null] [enum: qualification-certifications] |
| **assetId** | **UUID**| アセットID | [default to null] |

### Return type

[**downloadUrl**](../Models/downloadUrl.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="postUploadUrl"></a>
# **postUploadUrl**
> uploadUrl postUploadUrl(postUploadUrl\_request)

アップロードURL取得

    ファイルアップロード用の署名付きURLを発行し、取得する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **postUploadUrl\_request** | [**postUploadUrl_request**](../Models/postUploadUrl_request.md)|  | [optional] |

### Return type

[**uploadUrl**](../Models/uploadUrl.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

<a name="uploadFilesMock"></a>
# **uploadFilesMock**
> String uploadFilesMock(body)

ローカル環境用Mock API

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **body** | **File**|  | |

### Return type

**String**

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/pdf
- **Accept**: application/pdf

