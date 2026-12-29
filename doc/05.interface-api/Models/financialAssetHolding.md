# financialAssetHolding
## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
| **securityId** | **UUID** | 銘柄ID | [default to null] |
| **code** | **String** | 銘柄コード（投資信託などコードがない場合は省略） | [optional] [default to null] |
| **name** | **String** | 銘柄名 | [default to null] |
| **assetType** | [**financialAssetType**](financialAssetType.md) |  | [default to null] |
| **account** | [**financialAssetAccount**](financialAssetAccount.md) |  | [default to null] |
| **baseDate** | **date** | 保有数量の基準日（取込の基準日） | [default to null] |
| **depositType** | [**financialAssetDepositType**](financialAssetDepositType.md) |  | [default to null] |
| **quantity** | **Double** | 保有数量（株または口） | [default to null] |
| **unitCost** | **Double** | 取得単価（priceUnitあたり、円） | [default to null] |
| **priceUnit** | **Integer** | 単価の基準となる数量（株式・ETFは1、投資信託は10000） | [default to null] |
| **price** | **Double** | 最新価格（priceUnitあたり、円） | [default to null] |
| **priceDate** | **date** | 最新価格の日付 | [default to null] |
| **priceSource** | [**financialAssetPriceSource**](financialAssetPriceSource.md) |  | [default to null] |
| **costAmount** | **Long** | 取得額（円、小数点以下切り捨て） | [default to null] |
| **valuationAmount** | **Long** | 評価額（円、小数点以下切り捨て） | [default to null] |
| **profitLoss** | **Long** | 評価損益（評価額 - 取得額、円） | [default to null] |

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

