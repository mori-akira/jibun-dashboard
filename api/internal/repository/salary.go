package repository

import (
	"context"

	"github.com/mori-akira/jibun-dashboard/api/internal/config"
)

// SalaryItem is an item of the salaries table. Partition key: userId, sort key: targetDate.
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
