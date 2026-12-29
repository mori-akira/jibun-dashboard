# ResourceApi

All URIs are relative to *http://localhost:4011*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**getResourcesI18n**](ResourceApi.md#getResourcesI18n) | **GET** /resources/i18n/{localeCode} | 国際化リソース取得 |


<a name="getResourcesI18n"></a>
# **getResourcesI18n**
> i18n getResourcesI18n(localeCode)

国際化リソース取得

    国際化リソースを取得する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **localeCode** | **String**| ロケールコード | [default to null] |

### Return type

[**i18n**](../Models/i18n.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

