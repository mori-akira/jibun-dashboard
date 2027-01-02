# WeightApi

All URIs are relative to *http://localhost:4011*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**deleteWeightGoals**](WeightApi.md#deleteWeightGoals) | **DELETE** /weight-goals | 目標体重削除 |
| [**deleteWeights**](WeightApi.md#deleteWeights) | **DELETE** /weights/{targetDate} | 体重記録削除 |
| [**getWeightGoals**](WeightApi.md#getWeightGoals) | **GET** /weight-goals | 目標体重取得 |
| [**getWeights**](WeightApi.md#getWeights) | **GET** /weights | 体重記録取得 |
| [**putWeightGoals**](WeightApi.md#putWeightGoals) | **PUT** /weight-goals | 目標体重登録 |
| [**putWeights**](WeightApi.md#putWeights) | **PUT** /weights/{targetDate} | 体重記録登録 |


<a name="deleteWeightGoals"></a>
# **deleteWeightGoals**
> deleteWeightGoals()

目標体重削除

    目標体重を未設定に戻す。未設定の場合も正常とする

### Parameters
This endpoint does not need any parameter.

### Return type

null (empty response body)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: Not defined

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

<a name="getWeightGoals"></a>
# **getWeightGoals**
> weightGoal getWeightGoals()

目標体重取得

    現在の目標体重を取得する。未設定の場合は、空のオブジェクトを返す

### Parameters
This endpoint does not need any parameter.

### Return type

[**weightGoal**](../Models/weightGoal.md)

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

<a name="putWeightGoals"></a>
# **putWeightGoals**
> putWeightGoals(weightGoalBase)

目標体重登録

    目標体重を設定する。設定済みの場合は置き換える

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **weightGoalBase** | [**weightGoalBase**](../Models/weightGoalBase.md)|  | |

### Return type

null (empty response body)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/json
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

