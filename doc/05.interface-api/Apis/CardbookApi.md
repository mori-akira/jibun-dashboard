# CardbookApi

All URIs are relative to *http://localhost:4011*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**deleteCardbookCardsById**](CardbookApi.md#deleteCardbookCardsById) | **DELETE** /cardbooks/{cardbookId}/cards/{cardId} | カード削除(ID) |
| [**deleteCardbookQuizHistoriesById**](CardbookApi.md#deleteCardbookQuizHistoriesById) | **DELETE** /cardbook-quiz-histories/{quizHistoryId} | カード帳クイズ履歴削除(ID) |
| [**deleteCardbooksById**](CardbookApi.md#deleteCardbooksById) | **DELETE** /cardbooks/{cardbookId} | カード帳削除(ID) |
| [**getCardbookCards**](CardbookApi.md#getCardbookCards) | **GET** /cardbooks/{cardbookId}/cards | カード取得 |
| [**getCardbookCheckResults**](CardbookApi.md#getCardbookCheckResults) | **GET** /cardbook-check-results | カードチェック結果取得 |
| [**getCardbookQuizHistories**](CardbookApi.md#getCardbookQuizHistories) | **GET** /cardbook-quiz-histories | カード帳クイズ履歴取得 |
| [**getCardbooks**](CardbookApi.md#getCardbooks) | **GET** /cardbooks | カード帳取得 |
| [**getCardbooksById**](CardbookApi.md#getCardbooksById) | **GET** /cardbooks/{cardbookId} | カード帳取得(ID) |
| [**postCardbookCards**](CardbookApi.md#postCardbookCards) | **POST** /cardbooks/{cardbookId}/cards | カード登録 |
| [**postCardbookQuizHistories**](CardbookApi.md#postCardbookQuizHistories) | **POST** /cardbook-quiz-histories | カード帳クイズ履歴登録 |
| [**postCardbooks**](CardbookApi.md#postCardbooks) | **POST** /cardbooks | カード帳登録 |
| [**putCardbookCardsById**](CardbookApi.md#putCardbookCardsById) | **PUT** /cardbooks/{cardbookId}/cards/{cardId} | カード更新(ID) |
| [**putCardbookCheckResultStatusById**](CardbookApi.md#putCardbookCheckResultStatusById) | **PUT** /cardbook-check-results/{checkResultId}/status | カードチェック結果ステータス更新(ID) |
| [**putCardbooksById**](CardbookApi.md#putCardbooksById) | **PUT** /cardbooks/{cardbookId} | カード帳更新(ID) |


<a name="deleteCardbookCardsById"></a>
# **deleteCardbookCardsById**
> deleteCardbookCardsById(cardbookId, cardId)

カード削除(ID)

    IDを指定してカードを削除する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **cardbookId** | **UUID**| カード帳ID | [default to null] |
| **cardId** | **UUID**| カードID | [default to null] |

### Return type

null (empty response body)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="deleteCardbookQuizHistoriesById"></a>
# **deleteCardbookQuizHistoriesById**
> deleteCardbookQuizHistoriesById(quizHistoryId)

カード帳クイズ履歴削除(ID)

    IDを指定してカード帳クイズ履歴を削除する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **quizHistoryId** | **UUID**| クイズ履歴ID | [default to null] |

### Return type

null (empty response body)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="deleteCardbooksById"></a>
# **deleteCardbooksById**
> deleteCardbooksById(cardbookId)

カード帳削除(ID)

    IDを指定してカード帳を削除する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **cardbookId** | **UUID**| カード帳ID | [default to null] |

### Return type

null (empty response body)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getCardbookCards"></a>
# **getCardbookCards**
> List getCardbookCards(cardbookId)

カード取得

    カード帳に含まれるカードの一覧を取得する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **cardbookId** | **UUID**| カード帳ID | [default to null] |

### Return type

[**List**](../Models/cardbookCard.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getCardbookCheckResults"></a>
# **getCardbookCheckResults**
> List getCardbookCheckResults(cardbookId, checkedAtFrom, checkedAtTo, severities, statuses)

カードチェック結果取得

    カードチェック結果一覧を取得する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **cardbookId** | **UUID**| カード帳ID | [optional] [default to null] |
| **checkedAtFrom** | **date**| チェック日時From | [optional] [default to null] |
| **checkedAtTo** | **date**| チェック日時To | [optional] [default to null] |
| **severities** | [**List**](../Models/String.md)| 重要度 | [optional] [default to null] [enum: HIGH, MEDIUM, LOW] |
| **statuses** | [**List**](../Models/String.md)| 確認ステータス | [optional] [default to null] [enum: UNCHECKED, CHECKED] |

### Return type

[**List**](../Models/cardbookCheckResult.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getCardbookQuizHistories"></a>
# **getCardbookQuizHistories**
> List getCardbookQuizHistories(cardbookId)

カード帳クイズ履歴取得

    カード帳クイズ履歴の一覧を取得する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **cardbookId** | **UUID**| カード帳ID | [optional] [default to null] |

### Return type

[**List**](../Models/cardbookQuizHistory.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getCardbooks"></a>
# **getCardbooks**
> List getCardbooks()

カード帳取得

    カード帳の一覧を取得する

### Parameters
This endpoint does not need any parameter.

### Return type

[**List**](../Models/cardbook.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getCardbooksById"></a>
# **getCardbooksById**
> cardbook getCardbooksById(cardbookId)

カード帳取得(ID)

    IDを指定してカード帳を取得する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **cardbookId** | **UUID**| カード帳ID | [default to null] |

### Return type

[**cardbook**](../Models/cardbook.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="postCardbookCards"></a>
# **postCardbookCards**
> cardbookCardId postCardbookCards(cardbookId, cardbookCardBase)

カード登録

    カード帳にカードを登録する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **cardbookId** | **UUID**| カード帳ID | [default to null] |
| **cardbookCardBase** | [**cardbookCardBase**](../Models/cardbookCardBase.md)|  | [optional] |

### Return type

[**cardbookCardId**](../Models/cardbookCardId.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

<a name="postCardbookQuizHistories"></a>
# **postCardbookQuizHistories**
> cardbookQuizHistoryId postCardbookQuizHistories(cardbookQuizHistoryBase)

カード帳クイズ履歴登録

    カード帳クイズの回答結果を登録する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **cardbookQuizHistoryBase** | [**cardbookQuizHistoryBase**](../Models/cardbookQuizHistoryBase.md)|  | [optional] |

### Return type

[**cardbookQuizHistoryId**](../Models/cardbookQuizHistoryId.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

<a name="postCardbooks"></a>
# **postCardbooks**
> cardbookId postCardbooks(cardbookBase)

カード帳登録

    カード帳を登録する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **cardbookBase** | [**cardbookBase**](../Models/cardbookBase.md)|  | [optional] |

### Return type

[**cardbookId**](../Models/cardbookId.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

<a name="putCardbookCardsById"></a>
# **putCardbookCardsById**
> cardbookCardId putCardbookCardsById(cardbookId, cardId, cardbookCardBase)

カード更新(ID)

    カードを更新する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **cardbookId** | **UUID**| カード帳ID | [default to null] |
| **cardId** | **UUID**| カードID | [default to null] |
| **cardbookCardBase** | [**cardbookCardBase**](../Models/cardbookCardBase.md)|  | [optional] |

### Return type

[**cardbookCardId**](../Models/cardbookCardId.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

<a name="putCardbookCheckResultStatusById"></a>
# **putCardbookCheckResultStatusById**
> putCardbookCheckResultStatusById(checkResultId, cardbookCheckResultStatus)

カードチェック結果ステータス更新(ID)

    カードチェック結果の確認ステータスを更新する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **checkResultId** | **UUID**| カードチェック結果ID | [default to null] |
| **cardbookCheckResultStatus** | [**cardbookCheckResultStatus**](../Models/cardbookCheckResultStatus.md)|  | [optional] |

### Return type

null (empty response body)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

<a name="putCardbooksById"></a>
# **putCardbooksById**
> cardbookId putCardbooksById(cardbookId, cardbookBase)

カード帳更新(ID)

    カード帳を更新する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **cardbookId** | **UUID**| カード帳ID | [default to null] |
| **cardbookBase** | [**cardbookBase**](../Models/cardbookBase.md)|  | [optional] |

### Return type

[**cardbookId**](../Models/cardbookId.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

