package repository

import (
	"context"

	"github.com/mori-akira/jibun-dashboard/api/internal/config"
)

// SharedLinkItem is an item of the shared-links table. Partition key: token.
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
