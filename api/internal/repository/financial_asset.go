package repository

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/mori-akira/jibun-dashboard/api/internal/config"
)

// FinancialAssetSnapshotItem is an item of the financial-asset-snapshots table: what an account held on a date.
// Partition key: userId, sort key: snapshotKey.
type FinancialAssetSnapshotItem struct {
	UserID      string                  `dynamodbav:"userId"`
	SnapshotKey string                  `dynamodbav:"snapshotKey"` // <account>#<baseDate>
	Account     string                  `dynamodbav:"account"`     // sbi or nomura
	BaseDate    string                  `dynamodbav:"baseDate"`    // yyyy-MM-dd
	Holdings    []FinancialAssetHolding `dynamodbav:"holdings"`
	CreatedAt   string                  `dynamodbav:"createdAt"` // ISO 8601 with offset
	UpdatedAt   string                  `dynamodbav:"updatedAt"`
}

type FinancialAssetHolding struct {
	SecurityID  string  `dynamodbav:"securityId"`
	DepositType string  `dynamodbav:"depositType"` // specific, nisa_growth or nisa_tsumitate
	Quantity    float64 `dynamodbav:"quantity"`
	UnitCost    float64 `dynamodbav:"unitCost"`  // per priceUnit of the security
	PriceDate   string  `dynamodbav:"priceDate"` // date of the price imported with the holding
}

// FinancialAssetSecurityItem is an item of the financial-asset-securities table.
// Partition key: userId, sort key: securityId.
// The financial-asset-price-update batch sets priceSource and externalCode.
type FinancialAssetSecurityItem struct {
	UserID       string  `dynamodbav:"userId"`
	SecurityID   string  `dynamodbav:"securityId"`
	MatchKey     string  `dynamodbav:"matchKey"` // code:<code> or name:<normalized name>
	Code         *string `dynamodbav:"code,omitempty"`
	Name         string  `dynamodbav:"name"`
	AssetType    string  `dynamodbav:"assetType"`   // stock, etf or fund
	PriceUnit    int     `dynamodbav:"priceUnit"`   // quantity that a price is for: 1, or 10000 for a fund
	PriceSource  string  `dynamodbav:"priceSource"` // csv or mufg
	ExternalCode *string `dynamodbav:"externalCode,omitempty"`
	CreatedAt    string  `dynamodbav:"createdAt"`
	UpdatedAt    string  `dynamodbav:"updatedAt"`
}

// FinancialAssetPriceItem is an item of the financial-asset-prices table.
// Partition key: userId, sort key: priceKey.
type FinancialAssetPriceItem struct {
	UserID     string  `dynamodbav:"userId"`
	PriceKey   string  `dynamodbav:"priceKey"` // <securityId>#<priceDate>
	SecurityID string  `dynamodbav:"securityId"`
	PriceDate  string  `dynamodbav:"priceDate"` // yyyy-MM-dd
	Price      float64 `dynamodbav:"price"`
	Source     string  `dynamodbav:"source"` // csv, mufg or manual
	UpdatedAt  string  `dynamodbav:"updatedAt"`
}

func FinancialAssetSnapshotKey(account, baseDate string) string { return account + "#" + baseDate }

func FinancialAssetPriceKey(securityID, priceDate string) string { return securityID + "#" + priceDate }

// FinancialAssetRepository covers the tables that an import writes together in one transaction.
type FinancialAssetRepository struct {
	db         DynamoDB
	snapshots  string
	securities string
	prices     string
}

func NewFinancialAssetRepository(db DynamoDB, cfg config.Config) *FinancialAssetRepository {
	return &FinancialAssetRepository{
		db:         db,
		snapshots:  cfg.TableName("financial-asset-snapshots"),
		securities: cfg.TableName("financial-asset-securities"),
		prices:     cfg.TableName("financial-asset-prices"),
	}
}

// FindSnapshots returns every snapshot of the user, ordered by account, then oldest baseDate first.
func (r *FinancialAssetRepository) FindSnapshots(ctx context.Context, userID string) ([]FinancialAssetSnapshotItem, error) {
	return queryAll[FinancialAssetSnapshotItem](ctx, r.db, byPartitionKey(r.snapshots, "", "userId", userID))
}

func (r *FinancialAssetRepository) FindSecurities(ctx context.Context, userID string) ([]FinancialAssetSecurityItem, error) {
	return queryAll[FinancialAssetSecurityItem](ctx, r.db, byPartitionKey(r.securities, "", "userId", userID))
}

// FindPrices returns every price of the user, ordered by securityId, then oldest priceDate first.
func (r *FinancialAssetRepository) FindPrices(ctx context.Context, userID string) ([]FinancialAssetPriceItem, error) {
	return queryAll[FinancialAssetPriceItem](ctx, r.db, byPartitionKey(r.prices, "", "userId", userID))
}

// GetSecurity returns nil when the user has no such security.
func (r *FinancialAssetRepository) GetSecurity(ctx context.Context, userID, securityID string) (*FinancialAssetSecurityItem, error) {
	return getItem[FinancialAssetSecurityItem](ctx, r.db, r.securities, map[string]any{"userId": userID, "securityId": securityID})
}

// SetSecurityAssetType keeps the other attributes, which the batch may be updating at the same time.
func (r *FinancialAssetRepository) SetSecurityAssetType(ctx context.Context, userID, securityID, assetType, updatedAt string) error {
	key := map[string]any{"userId": userID, "securityId": securityID}
	return setAttributes(ctx, r.db, r.securities, key, map[string]string{"assetType": assetType, "updatedAt": updatedAt})
}

// FinancialAssetImport is what registering a snapshot writes.
type FinancialAssetImport struct {
	Snapshot      FinancialAssetSnapshotItem
	NewSecurities []FinancialAssetSecurityItem
	Prices        []FinancialAssetPriceItem
	// StalePrices are the prices that only the replaced snapshot used.
	StalePrices []FinancialAssetPriceItem
}

// SaveImport writes the import atomically when it has up to 100 writes. A larger one is split, and the snapshot
// goes after the securities and the prices, so that a failure never leaves a snapshot without them.
func (r *FinancialAssetRepository) SaveImport(ctx context.Context, in FinancialAssetImport) error {
	var writes []types.TransactWriteItem
	put := func(table string, item any) error {
		w, err := transactPut(table, item)
		writes = append(writes, w)
		return err
	}
	for _, item := range in.NewSecurities {
		if err := put(r.securities, item); err != nil {
			return err
		}
	}
	for _, item := range in.Prices {
		if err := put(r.prices, item); err != nil {
			return err
		}
	}
	if err := put(r.snapshots, in.Snapshot); err != nil {
		return err
	}
	stale, err := r.deletePrices(in.StalePrices)
	if err != nil {
		return err
	}
	return transactWrite(ctx, r.db, append(writes, stale...))
}

// SaveHoldings writes corrected snapshots and, when given, a price in one transaction.
func (r *FinancialAssetRepository) SaveHoldings(ctx context.Context, snapshots []FinancialAssetSnapshotItem, price *FinancialAssetPriceItem) error {
	writes := make([]types.TransactWriteItem, 0, len(snapshots)+1)
	for _, item := range snapshots {
		w, err := transactPut(r.snapshots, item)
		if err != nil {
			return err
		}
		writes = append(writes, w)
	}
	if price != nil {
		w, err := transactPut(r.prices, *price)
		if err != nil {
			return err
		}
		writes = append(writes, w)
	}
	return transactWrite(ctx, r.db, writes)
}

// DeleteSnapshot deletes the snapshot together with the prices that only it used.
func (r *FinancialAssetRepository) DeleteSnapshot(ctx context.Context, userID, snapshotKey string, stalePrices []FinancialAssetPriceItem) error {
	w, err := transactDelete(r.snapshots, map[string]any{"userId": userID, "snapshotKey": snapshotKey})
	if err != nil {
		return err
	}
	stale, err := r.deletePrices(stalePrices)
	if err != nil {
		return err
	}
	return transactWrite(ctx, r.db, append([]types.TransactWriteItem{w}, stale...))
}

func (r *FinancialAssetRepository) deletePrices(items []FinancialAssetPriceItem) ([]types.TransactWriteItem, error) {
	writes := make([]types.TransactWriteItem, 0, len(items))
	for _, item := range items {
		w, err := transactDelete(r.prices, map[string]any{"userId": item.UserID, "priceKey": item.PriceKey})
		if err != nil {
			return nil, err
		}
		writes = append(writes, w)
	}
	return writes, nil
}
