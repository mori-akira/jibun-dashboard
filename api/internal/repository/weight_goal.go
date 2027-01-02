package repository

import (
	"context"

	"github.com/mori-akira/jibun-dashboard/api/internal/config"
)

// WeightGoalItem is an item of the weight-goals table. Partition key: userId, so a user has at most one goal.
type WeightGoalItem struct {
	UserID string  `dynamodbav:"userId"`
	Weight float64 `dynamodbav:"weight"` // kg
}

type WeightGoalRepository struct {
	db    DynamoDB
	table string
}

func NewWeightGoalRepository(db DynamoDB, cfg config.Config) *WeightGoalRepository {
	return &WeightGoalRepository{db: db, table: cfg.TableName("weight-goals")}
}

// Get returns nil when the user has no goal.
func (r *WeightGoalRepository) Get(ctx context.Context, userID string) (*WeightGoalItem, error) {
	return getItem[WeightGoalItem](ctx, r.db, r.table, map[string]any{"userId": userID})
}

func (r *WeightGoalRepository) Put(ctx context.Context, item WeightGoalItem) error {
	return putItem(ctx, r.db, r.table, item)
}

func (r *WeightGoalRepository) Delete(ctx context.Context, userID string) error {
	return deleteItem(ctx, r.db, r.table, map[string]any{"userId": userID})
}
