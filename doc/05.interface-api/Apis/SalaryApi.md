# SalaryApi

All URIs are relative to *http://localhost:4011*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**deleteSalariesById**](SalaryApi.md#deleteSalariesById) | **DELETE** /salaries/{salaryId} | 給与情報削除(ID) |
| [**getSalaries**](SalaryApi.md#getSalaries) | **GET** /salaries | 給与情報取得 |
| [**getSalariesById**](SalaryApi.md#getSalariesById) | **GET** /salaries/{salaryId} | 給与情報取得(ID) |
| [**getSalaryOcrTasks**](SalaryApi.md#getSalaryOcrTasks) | **GET** /salaries/ocr-tasks | 給与OCRタスク取得 |
| [**getSalaryOcrTasksById**](SalaryApi.md#getSalaryOcrTasksById) | **GET** /salaries/ocr-tasks/{ocrTaskId} | 給与OCRタスク取得(ID) |
| [**postSalaries**](SalaryApi.md#postSalaries) | **POST** /salaries | 給与情報登録 |
| [**postSalaryOcrTasks**](SalaryApi.md#postSalaryOcrTasks) | **POST** /salaries/ocr-tasks | 給与OCRタスク開始 |
| [**putSalariesById**](SalaryApi.md#putSalariesById) | **PUT** /salaries/{salaryId} | 給与情報更新(ID) |


<a name="deleteSalariesById"></a>
# **deleteSalariesById**
> deleteSalariesById(salaryId)

給与情報削除(ID)

    IDを指定して給与情報を削除する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **salaryId** | **UUID**| 給与ID | [default to null] |

### Return type

null (empty response body)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getSalaries"></a>
# **getSalaries**
> List getSalaries(targetDate, targetDateFrom, targetDateTo)

給与情報取得

    検索条件を指定して給与情報を取得する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **targetDate** | **date**| 対象年月日 | [optional] [default to null] |
| **targetDateFrom** | **date**| 対象年月日From | [optional] [default to null] |
| **targetDateTo** | **date**| 対象年月日To | [optional] [default to null] |

### Return type

[**List**](../Models/salary.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getSalariesById"></a>
# **getSalariesById**
> salary getSalariesById(salaryId)

給与情報取得(ID)

    IDを指定して給与情報を取得する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **salaryId** | **UUID**| 給与ID | [default to null] |

### Return type

[**salary**](../Models/salary.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getSalaryOcrTasks"></a>
# **getSalaryOcrTasks**
> List getSalaryOcrTasks(targetDate)

給与OCRタスク取得

    給与OCRタスクを取得する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **targetDate** | **date**| 対象年月日 | [default to null] |

### Return type

[**List**](../Models/salaryOcrTask.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getSalaryOcrTasksById"></a>
# **getSalaryOcrTasksById**
> salaryOcrTask getSalaryOcrTasksById(ocrTaskId)

給与OCRタスク取得(ID)

    IDを指定して給与OCRタスクを取得する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **ocrTaskId** | **UUID**| OCRタスクID | [default to null] |

### Return type

[**salaryOcrTask**](../Models/salaryOcrTask.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="postSalaries"></a>
# **postSalaries**
> salaryId postSalaries(salaryBase)

給与情報登録

    給与情報を登録する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **salaryBase** | [**salaryBase**](../Models/salaryBase.md)|  | [optional] |

### Return type

[**salaryId**](../Models/salaryId.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

<a name="postSalaryOcrTasks"></a>
# **postSalaryOcrTasks**
> salaryOcrTaskId postSalaryOcrTasks(postSalaryOcrTasks\_request)

給与OCRタスク開始

    給与OCRタスクを開始する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **postSalaryOcrTasks\_request** | [**postSalaryOcrTasks_request**](../Models/postSalaryOcrTasks_request.md)|  | [optional] |

### Return type

[**salaryOcrTaskId**](../Models/salaryOcrTaskId.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

<a name="putSalariesById"></a>
# **putSalariesById**
> salaryId putSalariesById(salaryId, salaryBase)

給与情報更新(ID)

    給与情報を更新する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **salaryId** | **UUID**| 給与ID | [default to null] |
| **salaryBase** | [**salaryBase**](../Models/salaryBase.md)|  | [optional] |

### Return type

[**salaryId**](../Models/salaryId.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

