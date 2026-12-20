package repository

import (
	"context"

	"github.com/mori-akira/jibun-dashboard/api/internal/config"
)

// SharedLinkItem is an item of the shared-links table. Partition key: token.
// The GSI gsi_user_id has the partition key userId.
type SharedLinkItem struct {
	Token     string   `dynamodbav:"token"`
	UserID    string   `dynamodbav:"userId"`
	DataTypes []string `dynamodbav:"dataTypes"`
	ExpiresAt string   `dynamodbav:"expiresAt"` // yyyy-MM-dd
}

type SharedLinkRepository struct {
	db    DynamoDB
	table string
}

func NewSharedLinkRepository(db DynamoDB, cfg config.Config) *SharedLinkRepository {
	return &SharedLinkRepository{db: db, table: cfg.TableName("shared-links")}
}

// GetByToken returns nil when the token does not exist.
func (r *SharedLinkRepository) GetByToken(ctx context.Context, token string) (*SharedLinkItem, error) {
	return getItem[SharedLinkItem](ctx, r.db, r.table, map[string]any{"token": token})
}

// FindByUserID returns every shared link of the user.
func (r *SharedLinkRepository) FindByUserID(ctx context.Context, userID string) ([]SharedLinkItem, error) {
	return queryAll[SharedLinkItem](ctx, r.db, byPartitionKey(r.table, "gsi_user_id", "userId", userID))
}

func (r *SharedLinkRepository) Put(ctx context.Context, item SharedLinkItem) error {
	return putItem(ctx, r.db, r.table, item)
}

func (r *SharedLinkRepository) Delete(ctx context.Context, token string) error {
	return deleteItem(ctx, r.db, r.table, map[string]any{"token": token})
}
