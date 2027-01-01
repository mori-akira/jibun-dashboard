# WeightApi

All URIs are relative to *http://localhost:4011*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**deleteWeights**](WeightApi.md#deleteWeights) | **DELETE** /weights/{targetDate} | 体重記録削除 |
| [**getWeights**](WeightApi.md#getWeights) | **GET** /weights | 体重記録取得 |
| [**putWeights**](WeightApi.md#putWeights) | **PUT** /weights/{targetDate} | 体重記録登録 |


<a name="deleteWeights"></a>
# **deleteWeights**
> deleteWeights(targetDate)

体重記録削除

    対象年月日を指定して体重記録を削除する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **targetDate** | **date**| 対象年月日 | [default to null] |

### Return type

null (empty response body)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getWeights"></a>
# **getWeights**
> List getWeights()

体重記録取得

    体重記録を、対象年月日の昇順ですべて取得する

### Parameters
This endpoint does not need any parameter.

### Return type

[**List**](../Models/weight.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="putWeights"></a>
# **putWeights**
> weightId putWeights(targetDate, weightBase)

体重記録登録

    体重を記録する。同じ対象年月日の記録がある場合は置き換える

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **targetDate** | **date**| 対象年月日 | [default to null] |
| **weightBase** | [**weightBase**](../Models/weightBase.md)|  | |

### Return type

[**weightId**](../Models/weightId.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

