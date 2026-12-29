# financialAssetSnapshotHolding
## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
| **code** | **String** | 銘柄コード（投資信託などコードがない場合は省略） | [optional] [default to null] |
| **name** | **String** | 銘柄名 | [default to null] |
| **assetType** | [**financialAssetType**](financialAssetType.md) |  | [default to null] |
| **depositType** | [**financialAssetDepositType**](financialAssetDepositType.md) |  | [default to null] |
| **quantity** | **Double** | 保有数量（株または口） | [default to null] |
| **unitCost** | **Double** | 取得単価（株式・ETFは1株、投資信託は10000口あたり、円） | [default to null] |
| **price** | **Double** | CSVの現在値または基準価額（単位は取得単価と同じ、円） | [default to null] |
| **priceDate** | **date** | 価格の日付（省略時は取込の基準日） | [optional] [default to null] |

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

