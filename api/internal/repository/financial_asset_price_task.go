package repository

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"

	"github.com/mori-akira/jibun-dashboard/api/internal/config"
)

// FinancialAssetPriceTaskItem is an item of the financial-asset-price-tasks table. Partition key: taskId.
// The GSI gsi_user_created_at has the partition key userId and the sort key createdAt.
// The financial-asset-price-update batch updates status and updatedAt.
type FinancialAssetPriceTaskItem struct {
	TaskID    string `dynamodbav:"taskId"`
	UserID    string `dynamodbav:"userId"`
	Status    string `dynamodbav:"status"`    // PENDING, RUNNING, COMPLETED or FAILED
	CreatedAt string `dynamodbav:"createdAt"` // ISO 8601 with offset
	UpdatedAt string `dynamodbav:"updatedAt"`
}

type FinancialAssetPriceTaskRepository struct {
	db    DynamoDB
	table string
}

func NewFinancialAssetPriceTaskRepository(db DynamoDB, cfg config.Config) *FinancialAssetPriceTaskRepository {
	return &FinancialAssetPriceTaskRepository{db: db, table: cfg.TableName("financial-asset-price-tasks")}
}

// GetByID returns nil when the task does not exist.
func (r *FinancialAssetPriceTaskRepository) GetByID(ctx context.Context, taskID string) (*FinancialAssetPriceTaskItem, error) {
	return getItem[FinancialAssetPriceTaskItem](ctx, r.db, r.table, map[string]any{"taskId": taskID})
}

// GetLatest returns the user's most recently created task, or nil when there is none.
func (r *FinancialAssetPriceTaskRepository) GetLatest(ctx context.Context, userID string) (*FinancialAssetPriceTaskItem, error) {
	in := byPartitionKey(r.table, "gsi_user_created_at", "userId", userID)
	in.ScanIndexForward = aws.Bool(false)
	return queryFirst[FinancialAssetPriceTaskItem](ctx, r.db, in)
}

func (r *FinancialAssetPriceTaskRepository) Put(ctx context.Context, item FinancialAssetPriceTaskItem) error {
	return putItem(ctx, r.db, r.table, item)
}
