package repository

import (
	"context"

	"github.com/mori-akira/jibun-dashboard/api/internal/config"
)

// UserItem is an item of the users table. Partition key: userId.
type UserItem struct {
	UserID       string `dynamodbav:"userId"`
	UserName     string `dynamodbav:"userName"`
	EmailAddress string `dynamodbav:"emailAddress"`
}

type UserRepository struct {
	db    DynamoDB
	table string
}

func NewUserRepository(db DynamoDB, cfg config.Config) *UserRepository {
	return &UserRepository{db: db, table: cfg.TableName("users")}
}

// Get returns nil when the user has no item yet.
func (r *UserRepository) Get(ctx context.Context, userID string) (*UserItem, error) {
	return getItem[UserItem](ctx, r.db, r.table, map[string]any{"userId": userID})
}

// Put saves the user, replacing the current item.
func (r *UserRepository) Put(ctx context.Context, item UserItem) error {
	return putItem(ctx, r.db, r.table, item)
}

// PutIfAbsent saves item only when the user has no item yet, and returns whether it did.
func (r *UserRepository) PutIfAbsent(ctx context.Context, item UserItem) (bool, error) {
	return putItemIfAbsent(ctx, r.db, r.table, "userId", item)
}
