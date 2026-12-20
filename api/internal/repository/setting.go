package repository

import (
	"context"

	"github.com/mori-akira/jibun-dashboard/api/internal/config"
)

// SettingItem is an item of the settings table. Partition key: userId.
// Nested values are pointers because an attribute may be missing; callers fill in the defaults.
type SettingItem struct {
	UserID        string                `dynamodbav:"userId"`
	Salary        *SalarySetting        `dynamodbav:"salary"`
	Qualification *QualificationSetting `dynamodbav:"qualification"`
}

type SalarySetting struct {
	FinancialYearStartMonth *int     `dynamodbav:"financialYearStartMonth"`
	TransitionItemCount     *int     `dynamodbav:"transitionItemCount"`
	CompareDataColors       []string `dynamodbav:"compareDataColors"`
}

type QualificationSetting struct {
	RankAColor *string `dynamodbav:"rankAColor"`
	RankBColor *string `dynamodbav:"rankBColor"`
	RankCColor *string `dynamodbav:"rankCColor"`
	RankDColor *string `dynamodbav:"rankDColor"`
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
