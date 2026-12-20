package repository

import (
	"context"
	"sort"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/mori-akira/jibun-dashboard/api/internal/config"
)

// SalaryOcrTaskItem is an item of the salary-ocr-tasks table. Partition key: taskId.
// The GSI gsi_user_target_date has the partition key userId and the sort key targetDate.
// The salary-ocr batch updates status and updatedAt.
type SalaryOcrTaskItem struct {
	TaskID     string `dynamodbav:"taskId"`
	UserID     string `dynamodbav:"userId"`
	TargetDate string `dynamodbav:"targetDate"` // yyyy-MM-dd
	Status     string `dynamodbav:"status"`     // PENDING, RUNNING, COMPLETED or FAILED
	CreatedAt  string `dynamodbav:"createdAt"`  // ISO 8601 with offset
	UpdatedAt  string `dynamodbav:"updatedAt"`
}

type SalaryOcrTaskRepository struct {
	db    DynamoDB
	table string
}

func NewSalaryOcrTaskRepository(db DynamoDB, cfg config.Config) *SalaryOcrTaskRepository {
	return &SalaryOcrTaskRepository{db: db, table: cfg.TableName("salary-ocr-tasks")}
}

// GetByID returns nil when the task does not exist.
func (r *SalaryOcrTaskRepository) GetByID(ctx context.Context, taskID string) (*SalaryOcrTaskItem, error) {
	return getItem[SalaryOcrTaskItem](ctx, r.db, r.table, map[string]any{"taskId": taskID})
}

// FindByUserAndDate returns the user's tasks for the date, ordered by updatedAt as back/ does
// (a string comparison, which is chronological for timestamps in the same format).
func (r *SalaryOcrTaskRepository) FindByUserAndDate(ctx context.Context, userID, targetDate string) ([]SalaryOcrTaskItem, error) {
	in := byPartitionKey(r.table, "gsi_user_target_date", "userId", userID)
	in.KeyConditionExpression = aws.String("#pk = :pk AND #sk = :sk")
	in.ExpressionAttributeNames["#sk"] = "targetDate"
	in.ExpressionAttributeValues[":sk"] = &types.AttributeValueMemberS{Value: targetDate}
	items, err := queryAll[SalaryOcrTaskItem](ctx, r.db, in)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].UpdatedAt < items[j].UpdatedAt })
	return items, nil
}

func (r *SalaryOcrTaskRepository) Put(ctx context.Context, item SalaryOcrTaskItem) error {
	return putItem(ctx, r.db, r.table, item)
}
