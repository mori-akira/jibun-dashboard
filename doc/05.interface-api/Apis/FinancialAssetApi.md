# FinancialAssetApi

All URIs are relative to *http://localhost:4011*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**deleteFinancialAssetSnapshots**](FinancialAssetApi.md#deleteFinancialAssetSnapshots) | **DELETE** /financial-assets/snapshots/{account}/{baseDate} | 取込削除 |
| [**getFinancialAssetHoldings**](FinancialAssetApi.md#getFinancialAssetHoldings) | **GET** /financial-assets/holdings | 保有銘柄取得 |
| [**getFinancialAssetPriceTasksById**](FinancialAssetApi.md#getFinancialAssetPriceTasksById) | **GET** /financial-assets/price-tasks/{taskId} | 価格更新タスク取得(ID) |
| [**getFinancialAssetSnapshots**](FinancialAssetApi.md#getFinancialAssetSnapshots) | **GET** /financial-assets/snapshots | 取込履歴取得 |
| [**getFinancialAssetTransitions**](FinancialAssetApi.md#getFinancialAssetTransitions) | **GET** /financial-assets/transitions | 資産推移取得 |
| [**postFinancialAssetPriceTasks**](FinancialAssetApi.md#postFinancialAssetPriceTasks) | **POST** /financial-assets/price-tasks | 価格更新タスク開始 |
| [**putFinancialAssetHoldingsById**](FinancialAssetApi.md#putFinancialAssetHoldingsById) | **PUT** /financial-assets/holdings/{securityId} | 保有更新(銘柄ID) |
| [**putFinancialAssetSecuritiesById**](FinancialAssetApi.md#putFinancialAssetSecuritiesById) | **PUT** /financial-assets/securities/{securityId} | 銘柄更新(ID) |
| [**putFinancialAssetSnapshots**](FinancialAssetApi.md#putFinancialAssetSnapshots) | **PUT** /financial-assets/snapshots/{account}/{baseDate} | 取込登録 |


<a name="deleteFinancialAssetSnapshots"></a>
# **deleteFinancialAssetSnapshots**
> deleteFinancialAssetSnapshots(account, baseDate)

取込削除

    取込と、その取込で登録したCSV由来の価格を削除する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **account** | [**financialAssetAccount**](../Models/.md)| 証券口座 | [default to null] [enum: sbi, nomura] |
| **baseDate** | **date**| 基準日 | [default to null] |

### Return type

null (empty response body)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getFinancialAssetHoldings"></a>
# **getFinancialAssetHoldings**
> List getFinancialAssetHoldings(baseDate)

保有銘柄取得

    口座ごとの最新の保有数量と最新価格から、評価額を計算して取得する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **baseDate** | **date**| 基準日（この日以前で最新の保有数量と価格を使う。省略時は現時点） | [optional] [default to null] |

### Return type

[**List**](../Models/financialAssetHolding.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getFinancialAssetPriceTasksById"></a>
# **getFinancialAssetPriceTasksById**
> financialAssetPriceTask getFinancialAssetPriceTasksById(taskId)

価格更新タスク取得(ID)

    IDを指定して価格更新タスクを取得する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **taskId** | **UUID**| 価格更新タスクID | [default to null] |

### Return type

[**financialAssetPriceTask**](../Models/financialAssetPriceTask.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getFinancialAssetSnapshots"></a>
# **getFinancialAssetSnapshots**
> List getFinancialAssetSnapshots()

取込履歴取得

    保有銘柄の取込履歴を、基準日の降順で取得する

### Parameters
This endpoint does not need any parameter.

### Return type

[**List**](../Models/financialAssetSnapshot.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="getFinancialAssetTransitions"></a>
# **getFinancialAssetTransitions**
> List getFinancialAssetTransitions(targetMonthFrom, targetMonthTo, securityId)

資産推移取得

    月ごとの取得額と評価額を、対象年月の昇順で取得する。最初の取込より前の月は含まない

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **targetMonthFrom** | **String**| 対象年月From（yyyy-MM） | [optional] [default to null] |
| **targetMonthTo** | **String**| 対象年月To（yyyy-MM） | [optional] [default to null] |
| **securityId** | **UUID**| 銘柄ID（指定時はその銘柄だけを集計する） | [optional] [default to null] |

### Return type

[**List**](../Models/financialAssetTransition.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="postFinancialAssetPriceTasks"></a>
# **postFinancialAssetPriceTasks**
> financialAssetPriceTaskId postFinancialAssetPriceTasks()

価格更新タスク開始

    最新価格の取得を開始する。実行中のタスクがある場合は、新しく作らずそのIDを返す

### Parameters
This endpoint does not need any parameter.

### Return type

[**financialAssetPriceTaskId**](../Models/financialAssetPriceTaskId.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="putFinancialAssetHoldingsById"></a>
# **putFinancialAssetHoldingsById**
> financialAssetSecurityId putFinancialAssetHoldingsById(securityId, financialAssetHoldingBase)

保有更新(銘柄ID)

    銘柄の保有明細と現在価格を更新する。保有明細は口座ごとの最新の取込の内容を置き換え、価格は変更がある場合だけ当日の価格として登録する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **securityId** | **UUID**| 銘柄ID | [default to null] |
| **financialAssetHoldingBase** | [**financialAssetHoldingBase**](../Models/financialAssetHoldingBase.md)|  | |

### Return type

[**financialAssetSecurityId**](../Models/financialAssetSecurityId.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

<a name="putFinancialAssetSecuritiesById"></a>
# **putFinancialAssetSecuritiesById**
> financialAssetSecurityId putFinancialAssetSecuritiesById(securityId, financialAssetSecurityBase)

銘柄更新(ID)

    銘柄の種別を更新する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **securityId** | **UUID**| 銘柄ID | [default to null] |
| **financialAssetSecurityBase** | [**financialAssetSecurityBase**](../Models/financialAssetSecurityBase.md)|  | |

### Return type

[**financialAssetSecurityId**](../Models/financialAssetSecurityId.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

<a name="putFinancialAssetSnapshots"></a>
# **putFinancialAssetSnapshots**
> financialAssetSnapshotId putFinancialAssetSnapshots(account, baseDate, financialAssetSnapshotBase)

取込登録

    保有銘柄と価格を登録する。同じ口座と基準日の取込がある場合は置き換える

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **account** | [**financialAssetAccount**](../Models/.md)| 証券口座 | [default to null] [enum: sbi, nomura] |
| **baseDate** | **date**| 基準日 | [default to null] |
| **financialAssetSnapshotBase** | [**financialAssetSnapshotBase**](../Models/financialAssetSnapshotBase.md)|  | |

### Return type

[**financialAssetSnapshotId**](../Models/financialAssetSnapshotId.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

