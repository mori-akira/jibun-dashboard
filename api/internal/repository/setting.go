package repository

import (
	"context"

	"github.com/mori-akira/jibun-dashboard/api/internal/config"
)

// SettingItem is an item of the settings table. Partition key: userId.
// Nested values are pointers because an attribute may be missing; callers fill in the defaults.
type SettingItem struct {
	UserID         string                 `dynamodbav:"userId"`
	Salary         *SalarySetting         `dynamodbav:"salary"`
	FinancialAsset *FinancialAssetSetting `dynamodbav:"financialAsset"`
	Qualification  *QualificationSetting  `dynamodbav:"qualification"`
	Weight         *WeightSetting         `dynamodbav:"weight,omitempty"`
}

type SalarySetting struct {
	FinancialYearStartMonth *int     `dynamodbav:"financialYearStartMonth"`
	TransitionItemCount     *int     `dynamodbav:"transitionItemCount"`
	CompareDataColors       []string `dynamodbav:"compareDataColors"`
}

type FinancialAssetSetting struct {
	StockColor *string `dynamodbav:"stockColor"`
	EtfColor   *string `dynamodbav:"etfColor"`
	FundColor  *string `dynamodbav:"fundColor"`
}

type QualificationSetting struct {
	RankAColor *string `dynamodbav:"rankAColor"`
	RankBColor *string `dynamodbav:"rankBColor"`
	RankCColor *string `dynamodbav:"rankCColor"`
	RankDColor *string `dynamodbav:"rankDColor"`
}

// WeightSetting is also read by the weight-reminder batch.
type WeightSetting struct {
	ReminderTimes []string `dynamodbav:"reminderTimes"` // HH:mm in JST
}

type SettingRepository struct {
	db    DynamoDB
	table string
}

func NewSettingRepository(db DynamoDB, cfg config.Config) *SettingRepository {
	return &SettingRepository{db: db, table: cfg.TableName("settings")}
}

// Get returns nil when the user has no setting yet.
func (r *SettingRepository) Get(ctx context.Context, userID string) (*SettingItem, error) {
	return getItem[SettingItem](ctx, r.db, r.table, map[string]any{"userId": userID})
}

// Put saves the setting of item.UserID, replacing the current one.
func (r *SettingRepository) Put(ctx context.Context, item SettingItem) error {
	return putItem(ctx, r.db, r.table, item)
}

// PutIfAbsent saves item only when the user has no setting yet, and returns whether it did.
func (r *SettingRepository) PutIfAbsent(ctx context.Context, item SettingItem) (bool, error) {
	return putItemIfAbsent(ctx, r.db, r.table, "userId", item)
}
