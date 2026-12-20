package repository

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/mori-akira/jibun-dashboard/api/internal/config"
)

// SalaryItem is an item of the salaries table. Partition key: userId, sort key: targetDate.
// The GSI gsi_salary_id finds an item by salaryId.
type SalaryItem struct {
	SalaryID    string            `dynamodbav:"salaryId"`
	UserID      string            `dynamodbav:"userId"`
	TargetDate  string            `dynamodbav:"targetDate"` // yyyy-MM-dd
	Overview    SalaryOverview    `dynamodbav:"overview"`
	Structure   SalaryStructure   `dynamodbav:"structure"`
	PayslipData []PayslipCategory `dynamodbav:"payslipData"`
}

type SalaryOverview struct {
	GrossIncome   int32   `dynamodbav:"grossIncome"`
	NetIncome     int32   `dynamodbav:"netIncome"`
	OperatingTime float64 `dynamodbav:"operatingTime"`
	Overtime      float64 `dynamodbav:"overtime"`
	Bonus         int32   `dynamodbav:"bonus"`
	BonusTakeHome int32   `dynamodbav:"bonusTakeHome"`
}

type SalaryStructure struct {
	BasicSalary       int32 `dynamodbav:"basicSalary"`
	OvertimePay       int32 `dynamodbav:"overtimePay"`
	HousingAllowance  int32 `dynamodbav:"housingAllowance"`
	PositionAllowance int32 `dynamodbav:"positionAllowance"`
	Other             int32 `dynamodbav:"other"`
}

type PayslipCategory struct {
	Key  string         `dynamodbav:"key"`
	Data []PayslipEntry `dynamodbav:"data"`
}

type PayslipEntry struct {
	Key  string  `dynamodbav:"key"`
	Data float64 `dynamodbav:"data"`
}

type SalaryRepository struct {
	db    DynamoDB
	table string
}

func NewSalaryRepository(db DynamoDB, cfg config.Config) *SalaryRepository {
	return &SalaryRepository{db: db, table: cfg.TableName("salaries")}
}

// FindByUser returns every salary of the user, oldest targetDate first.
func (r *SalaryRepository) FindByUser(ctx context.Context, userID string) ([]SalaryItem, error) {
	return queryAll[SalaryItem](ctx, r.db, byPartitionKey(r.table, "", "userId", userID))
}

// FindByUserBetween returns the user's salaries whose targetDate is within [from, to], oldest first.
// A nil bound is open.
func (r *SalaryRepository) FindByUserBetween(ctx context.Context, userID string, from, to *string) ([]SalaryItem, error) {
	in := byPartitionKey(r.table, "", "userId", userID)
	in.ExpressionAttributeNames["#sk"] = "targetDate"
	cond := "#pk = :pk"
	switch {
	case from != nil && to != nil:
		cond += " AND #sk BETWEEN :from AND :to"
	case from != nil:
		cond += " AND #sk >= :from"
	case to != nil:
		cond += " AND #sk <= :to"
	default:
		delete(in.ExpressionAttributeNames, "#sk")
	}
	if from != nil {
		in.ExpressionAttributeValues[":from"] = &types.AttributeValueMemberS{Value: *from}
	}
	if to != nil {
		in.ExpressionAttributeValues[":to"] = &types.AttributeValueMemberS{Value: *to}
	}
	in.KeyConditionExpression = aws.String(cond)
	return queryAll[SalaryItem](ctx, r.db, in)
}

// GetByID returns nil when no salary has the ID.
func (r *SalaryRepository) GetByID(ctx context.Context, salaryID string) (*SalaryItem, error) {
	return queryFirst[SalaryItem](ctx, r.db, byPartitionKey(r.table, "gsi_salary_id", "salaryId", salaryID))
}

func (r *SalaryRepository) Put(ctx context.Context, item SalaryItem) error {
	return putItem(ctx, r.db, r.table, item)
}

func (r *SalaryRepository) Delete(ctx context.Context, userID, targetDate string) error {
	return deleteItem(ctx, r.db, r.table, map[string]any{"userId": userID, "targetDate": targetDate})
}
