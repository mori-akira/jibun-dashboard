# VocabularyApi

All URIs are relative to *http://localhost:4011*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**deleteVocabulariesById**](VocabularyApi.md#deleteVocabulariesById) | **DELETE** /vocabularies/{vocabularyId} | ボキャブラリー削除(ID) |
| [**deleteVocabularyQuizHistoriesById**](VocabularyApi.md#deleteVocabularyQuizHistoriesById) | **DELETE** /vocabulary-quiz-histories/{quizHistoryId} | ボキャブラリークイズ履歴削除 (ID) |
| [**deleteVocabularyTagsById**](VocabularyApi.md#deleteVocabularyTagsById) | **DELETE** /vocabulary-tags/{vocabularyTagId} | ボキャブラリータグ削除(ID) |
| [**getVocabularies**](VocabularyApi.md#getVocabularies) | **GET** /vocabularies | ボキャブラリー取得 |
| [**getVocabulariesById**](VocabularyApi.md#getVocabulariesById) | **GET** /vocabularies/{vocabularyId} | ボキャブラリー取得(ID) |
| [**getVocabularyCheckResults**](VocabularyApi.md#getVocabularyCheckResults) | **GET** /vocabulary-check-results | ボキャブラリーチェック結果取得 |
| [**getVocabularyQuizHistories**](VocabularyApi.md#getVocabularyQuizHistories) | **GET** /vocabulary-quiz-histories | ボキャブラリークイズ履歴取得 |
| [**getVocabularyTags**](VocabularyApi.md#getVocabularyTags) | **GET** /vocabulary-tags | ボキャブラリータグ取得 |
| [**getVocabularyTagsById**](VocabularyApi.md#getVocabularyTagsById) | **GET** /vocabulary-tags/{vocabularyTagId} | ボキャブラリータグ取得(ID) |
| [**postVocabularies**](VocabularyApi.md#postVocabularies) | **POST** /vocabularies | ボキャブラリー登録 |
| [**postVocabularyQuizHistories**](VocabularyApi.md#postVocabularyQuizHistories) | **POST** /vocabulary-quiz-histories | ボキャブラリークイズ履歴登録 |
| [**postVocabularyTags**](VocabularyApi.md#postVocabularyTags) | **POST** /vocabulary-tags | ボキャブラリータグ登録 |
| [**putVocabulariesById**](VocabularyApi.md#putVocabulariesById) | **PUT** /vocabularies/{vocabularyId} | ボキャブラリー更新(ID) |
| [**putVocabularyCheckResultStatusById**](VocabularyApi.md#putVocabularyCheckResultStatusById) | **PUT** /vocabulary-check-results/{checkResultId}/status | ボキャブラリーチェック結果ステータス更新(ID) |
| [**putVocabularyTagsById**](VocabularyApi.md#putVocabularyTagsById) | **PUT** /vocabulary-tags/{vocabularyTagId} | ボキャブラリータグ更新(ID) |


<a name="deleteVocabulariesById"></a>
# **deleteVocabulariesById**
> deleteVocabulariesById(vocabularyId)

ボキャブラリー削除(ID)

    IDを指定してボキャブラリーを削除する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **vocabularyId** | **UUID**| ボキャブラリーID | [default to null] |

### Return type

null (empty response body)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="deleteVocabularyQuizHistoriesById"></a>
# **deleteVocabularyQuizHistoriesById**
> deleteVocabularyQuizHistoriesById(quizHistoryId)

ボキャブラリークイズ履歴削除 (ID)

    IDを指定してボキャブラリークイズ履歴を削除する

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

<a name="deleteVocabularyTagsById"></a>
# **deleteVocabularyTagsById**
> deleteVocabularyTagsById(vocabularyTagId)

ボキャブラリータグ削除(ID)

    IDを指定してボキャブラリータグを削除する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **vocabularyTagId** | **UUID**| ボキャブラリータグID | [default to null] |

### Return type

null (empty response body)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getVocabularies"></a>
# **getVocabularies**
> List getVocabularies(vocabularyName, description, tagIds)

ボキャブラリー取得

    検索条件を指定してボキャブラリーを取得する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **vocabularyName** | **String**| ボキャブラリー名 | [optional] [default to null] |
| **description** | **String**| 説明 | [optional] [default to null] |
| **tagIds** | [**List**](../Models/UUID.md)| ボキャブラリータグIDリスト | [optional] [default to null] |

### Return type

[**List**](../Models/vocabulary.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getVocabulariesById"></a>
# **getVocabulariesById**
> vocabulary getVocabulariesById(vocabularyId)

ボキャブラリー取得(ID)

    IDを指定してボキャブラリーを取得する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **vocabularyId** | **UUID**| ボキャブラリーID | [default to null] |

### Return type

[**vocabulary**](../Models/vocabulary.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getVocabularyCheckResults"></a>
# **getVocabularyCheckResults**
> List getVocabularyCheckResults(checkedAtFrom, checkedAtTo, severities, statuses)

ボキャブラリーチェック結果取得

    ボキャブラリーチェック結果一覧を取得する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **checkedAtFrom** | **date**| チェック日時From | [optional] [default to null] |
| **checkedAtTo** | **date**| チェック日時To | [optional] [default to null] |
| **severities** | [**List**](../Models/String.md)| 重要度 | [optional] [default to null] [enum: HIGH, MEDIUM, LOW] |
| **statuses** | [**List**](../Models/String.md)| 確認ステータス | [optional] [default to null] [enum: UNCHECKED, CHECKED] |

### Return type

[**List**](../Models/vocabularyCheckResult.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getVocabularyQuizHistories"></a>
# **getVocabularyQuizHistories**
> List getVocabularyQuizHistories()

ボキャブラリークイズ履歴取得

    ボキャブラリークイズ履歴の一覧を取得する

### Parameters
This endpoint does not need any parameter.

### Return type

[**List**](../Models/vocabularyQuizHistory.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getVocabularyTags"></a>
# **getVocabularyTags**
> List getVocabularyTags(vocabularyTag)

ボキャブラリータグ取得

    検索条件を指定してボキャブラリータグを取得する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **vocabularyTag** | **String**| ボキャブラリータグ | [optional] [default to null] |

### Return type

[**List**](../Models/vocabularyTag.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getVocabularyTagsById"></a>
# **getVocabularyTagsById**
> vocabularyTag getVocabularyTagsById(vocabularyTagId)

ボキャブラリータグ取得(ID)

    IDを指定してボキャブラリータグを取得する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **vocabularyTagId** | **UUID**| ボキャブラリータグID | [default to null] |

### Return type

[**vocabularyTag**](../Models/vocabularyTag.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="postVocabularies"></a>
# **postVocabularies**
> vocabularyId postVocabularies(postVocabularies\_request)

ボキャブラリー登録

    ボキャブラリーを登録する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **postVocabularies\_request** | [**postVocabularies_request**](../Models/postVocabularies_request.md)|  | [optional] |

### Return type

[**vocabularyId**](../Models/vocabularyId.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

<a name="postVocabularyQuizHistories"></a>
# **postVocabularyQuizHistories**
> vocabularyQuizHistoryId postVocabularyQuizHistories(vocabularyQuizHistoryBase)

ボキャブラリークイズ履歴登録

    ボキャブラリークイズの回答結果を登録する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **vocabularyQuizHistoryBase** | [**vocabularyQuizHistoryBase**](../Models/vocabularyQuizHistoryBase.md)|  | [optional] |

### Return type

[**vocabularyQuizHistoryId**](../Models/vocabularyQuizHistoryId.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

<a name="postVocabularyTags"></a>
# **postVocabularyTags**
> vocabularyTagId postVocabularyTags(vocabularyTagBase)

ボキャブラリータグ登録

    ボキャブラリータグを登録する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **vocabularyTagBase** | [**vocabularyTagBase**](../Models/vocabularyTagBase.md)|  | [optional] |

### Return type

[**vocabularyTagId**](../Models/vocabularyTagId.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

<a name="putVocabulariesById"></a>
# **putVocabulariesById**
> vocabularyId putVocabulariesById(vocabularyId, postVocabularies\_request)

ボキャブラリー更新(ID)

    ボキャブラリーを更新する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **vocabularyId** | **UUID**| ボキャブラリーID | [default to null] |
| **postVocabularies\_request** | [**postVocabularies_request**](../Models/postVocabularies_request.md)|  | [optional] |

### Return type

[**vocabularyId**](../Models/vocabularyId.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

<a name="putVocabularyCheckResultStatusById"></a>
# **putVocabularyCheckResultStatusById**
> putVocabularyCheckResultStatusById(checkResultId, vocabularyCheckResultStatus)

ボキャブラリーチェック結果ステータス更新(ID)

    ボキャブラリーチェック結果の確認ステータスを更新する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **checkResultId** | **UUID**| ボキャブラリーチェック結果ID | [default to null] |
| **vocabularyCheckResultStatus** | [**vocabularyCheckResultStatus**](../Models/vocabularyCheckResultStatus.md)|  | [optional] |

### Return type

null (empty response body)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

<a name="putVocabularyTagsById"></a>
# **putVocabularyTagsById**
> vocabularyTagId putVocabularyTagsById(vocabularyTagId, vocabularyTagBase)

ボキャブラリータグ更新(ID)

    ボキャブラリータグを更新する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **vocabularyTagId** | **UUID**| ボキャブラリータグID | [default to null] |
| **vocabularyTagBase** | [**vocabularyTagBase**](../Models/vocabularyTagBase.md)|  | [optional] |

### Return type

[**vocabularyTagId**](../Models/vocabularyTagId.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

