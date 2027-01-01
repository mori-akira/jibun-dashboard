package repository

import (
	"context"

	"github.com/mori-akira/jibun-dashboard/api/internal/config"
)

// WeightItem is an item of the weights table. Partition key: userId, sort key: targetDate,
// so a user has at most one record a day.
type WeightItem struct {
	UserID     string  `dynamodbav:"userId"`
	TargetDate string  `dynamodbav:"targetDate"` // yyyy-MM-dd
	Weight     float64 `dynamodbav:"weight"`     // kg
}

type WeightRepository struct {
	db    DynamoDB
	table string
}

func NewWeightRepository(db DynamoDB, cfg config.Config) *WeightRepository {
	return &WeightRepository{db: db, table: cfg.TableName("weights")}
}

// FindByUser returns every weight of the user, oldest targetDate first.
func (r *WeightRepository) FindByUser(ctx context.Context, userID string) ([]WeightItem, error) {
	return queryAll[WeightItem](ctx, r.db, byPartitionKey(r.table, "", "userId", userID))
}

// Get returns nil when the user has no weight on targetDate.
func (r *WeightRepository) Get(ctx context.Context, userID, targetDate string) (*WeightItem, error) {
	return getItem[WeightItem](ctx, r.db, r.table, weightKey(userID, targetDate))
}

func (r *WeightRepository) Put(ctx context.Context, item WeightItem) error {
	return putItem(ctx, r.db, r.table, item)
}

func (r *WeightRepository) Delete(ctx context.Context, userID, targetDate string) error {
	return deleteItem(ctx, r.db, r.table, weightKey(userID, targetDate))
}

func weightKey(userID, targetDate string) map[string]any {
	return map[string]any{"userId": userID, "targetDate": targetDate}
}
