# QualificationApi

All URIs are relative to *http://localhost:4011*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**deleteQualificationsById**](QualificationApi.md#deleteQualificationsById) | **DELETE** /qualifications/{qualificationId} | 資格情報削除(ID) |
| [**getQualifications**](QualificationApi.md#getQualifications) | **GET** /qualifications | 資格情報取得 |
| [**getQualificationsById**](QualificationApi.md#getQualificationsById) | **GET** /qualifications/{qualificationId} | 資格情報取得(ID) |
| [**postQualifications**](QualificationApi.md#postQualifications) | **POST** /qualifications | 資格情報登録 |
| [**putQualificationsById**](QualificationApi.md#putQualificationsById) | **PUT** /qualifications/{qualificationId} | 資格情報更新(ID) |


<a name="deleteQualificationsById"></a>
# **deleteQualificationsById**
> deleteQualificationsById(qualificationId)

資格情報削除(ID)

    IDを指定して資格情報を削除する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **qualificationId** | **UUID**| 資格ID | [default to null] |

### Return type

null (empty response body)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getQualifications"></a>
# **getQualifications**
> List getQualifications(qualificationName, status, rank, organization, acquiredDateFrom, acquiredDateTo, expirationDateFrom, expirationDateTo)

資格情報取得

    検索条件を指定して資格情報を取得する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **qualificationName** | **String**| 資格名 | [optional] [default to null] |
| **status** | [**List**](../Models/String.md)| ステータス | [optional] [default to null] [enum: dream, planning, acquired, expired] |
| **rank** | [**List**](../Models/String.md)| ランク | [optional] [default to null] [enum: D, C, B, A] |
| **organization** | **String**| 発行組織 | [optional] [default to null] |
| **acquiredDateFrom** | **date**| 取得年月日From | [optional] [default to null] |
| **acquiredDateTo** | **date**| 取得年月日To | [optional] [default to null] |
| **expirationDateFrom** | **date**| 有効期限From | [optional] [default to null] |
| **expirationDateTo** | **date**| 有効期限To | [optional] [default to null] |

### Return type

[**List**](../Models/qualification.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getQualificationsById"></a>
# **getQualificationsById**
> qualification getQualificationsById(qualificationId)

資格情報取得(ID)

    IDを指定して資格情報を取得する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **qualificationId** | **UUID**| 資格ID | [default to null] |

### Return type

[**qualification**](../Models/qualification.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="postQualifications"></a>
# **postQualifications**
> qualificationId postQualifications(qualificationBase)

資格情報登録

    資格情報を登録する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **qualificationBase** | [**qualificationBase**](../Models/qualificationBase.md)|  | [optional] |

### Return type

[**qualificationId**](../Models/qualificationId.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

<a name="putQualificationsById"></a>
# **putQualificationsById**
> qualificationId putQualificationsById(qualificationId, qualificationBase)

資格情報更新(ID)

    資格情報を更新する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **qualificationId** | **UUID**| 資格ID | [default to null] |
| **qualificationBase** | [**qualificationBase**](../Models/qualificationBase.md)|  | [optional] |

### Return type

[**qualificationId**](../Models/qualificationId.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

