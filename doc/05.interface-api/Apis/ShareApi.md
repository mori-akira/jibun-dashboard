# ShareApi

All URIs are relative to *http://localhost:4011*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**getShareFinancialAssetHoldings**](ShareApi.md#getShareFinancialAssetHoldings) | **GET** /share/{token}/financial-asset-holdings | 共有保有銘柄取得 |
| [**getShareFinancialAssetTransitions**](ShareApi.md#getShareFinancialAssetTransitions) | **GET** /share/{token}/financial-asset-transitions | 共有資産推移取得 |
| [**getShareInfo**](ShareApi.md#getShareInfo) | **GET** /share/{token} | 共有リンク情報取得 |
| [**getShareQualifications**](ShareApi.md#getShareQualifications) | **GET** /share/{token}/qualifications | 共有資格情報取得 |
| [**getShareSalaries**](ShareApi.md#getShareSalaries) | **GET** /share/{token}/salaries | 共有給与情報取得 |
| [**getShareSetting**](ShareApi.md#getShareSetting) | **GET** /share/{token}/setting | 共有リンク発行者の設定情報取得 |
| [**getShareVocabularies**](ShareApi.md#getShareVocabularies) | **GET** /share/{token}/vocabularies | 共有ボキャブラリー情報取得 |
| [**getShareVocabularyTags**](ShareApi.md#getShareVocabularyTags) | **GET** /share/{token}/vocabulary-tags | 共有ボキャブラリータグ取得 |


<a name="getShareFinancialAssetHoldings"></a>
# **getShareFinancialAssetHoldings**
> List getShareFinancialAssetHoldings(token, baseDate)

共有保有銘柄取得

    トークンを指定して共有された保有銘柄と評価額を取得する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **token** | **UUID**| トークン | [default to null] |
| **baseDate** | **date**| 基準日（この日以前で最新の保有数量と価格を使う。省略時は現時点） | [optional] [default to null] |

### Return type

[**List**](../Models/financialAssetHolding.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getShareFinancialAssetTransitions"></a>
# **getShareFinancialAssetTransitions**
> List getShareFinancialAssetTransitions(token)

共有資産推移取得

    トークンを指定して共有された月ごとの取得額と評価額を、対象年月の昇順で取得する。最初の取込より前の月は含まない

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **token** | **UUID**| トークン | [default to null] |

### Return type

[**List**](../Models/financialAssetTransition.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getShareInfo"></a>
# **getShareInfo**
> sharedLinkBase getShareInfo(token)

共有リンク情報取得

    トークンを指定して、共有リンクの共有対象種別と有効期限を取得する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **token** | **UUID**| トークン | [default to null] |

### Return type

[**sharedLinkBase**](../Models/sharedLinkBase.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getShareQualifications"></a>
# **getShareQualifications**
> List getShareQualifications(token)

共有資格情報取得

    トークンを指定して共有された資格情報を取得する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **token** | **UUID**| トークン | [default to null] |

### Return type

[**List**](../Models/qualification.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getShareSalaries"></a>
# **getShareSalaries**
> List getShareSalaries(token)

共有給与情報取得

    トークンを指定して共有された給与情報を取得する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **token** | **UUID**| トークン | [default to null] |

### Return type

[**List**](../Models/salary.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getShareSetting"></a>
# **getShareSetting**
> setting getShareSetting(token)

共有リンク発行者の設定情報取得

    トークンを指定して、共有リンクを発行したユーザの設定情報を取得する。体重設定は含めない

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **token** | **UUID**| トークン | [default to null] |

### Return type

[**setting**](../Models/setting.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getShareVocabularies"></a>
# **getShareVocabularies**
> List getShareVocabularies(token)

共有ボキャブラリー情報取得

    トークンを指定して共有されたボキャブラリー情報を取得する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **token** | **UUID**| トークン | [default to null] |

### Return type

[**List**](../Models/vocabulary.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getShareVocabularyTags"></a>
# **getShareVocabularyTags**
> List getShareVocabularyTags(token)

共有ボキャブラリータグ取得

    トークンを指定して共有されたボキャブラリータグ一覧を取得する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **token** | **UUID**| トークン | [default to null] |

### Return type

[**List**](../Models/vocabularyTag.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

