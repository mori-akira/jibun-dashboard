package repository

import (
	"context"

	"github.com/mori-akira/jibun-dashboard/api/internal/config"
)

// QualificationItem is an item of the qualifications table.
// Partition key: userId, sort key: qualificationId. The LSI lsi_order sorts by order.
type QualificationItem struct {
	QualificationID      string  `dynamodbav:"qualificationId"`
	UserID               string  `dynamodbav:"userId"`
	Order                int32   `dynamodbav:"order"`
	QualificationName    string  `dynamodbav:"qualificationName"`
	Abbreviation         *string `dynamodbav:"abbreviation"`
	Version              *string `dynamodbav:"version"`
	Status               string  `dynamodbav:"status"`
	Rank                 string  `dynamodbav:"rank"`
	Organization         string  `dynamodbav:"organization"`
	AcquiredDate         *string `dynamodbav:"acquiredDate"`   // yyyy-MM-dd
	ExpirationDate       *string `dynamodbav:"expirationDate"` // yyyy-MM-dd
	OfficialURL          string  `dynamodbav:"officialUrl"`
	CertificationURL     *string `dynamodbav:"certificationUrl"`
	BadgeURL             *string `dynamodbav:"badgeUrl"`
	CertificationAssetID *string `dynamodbav:"certificationAssetId"`
}

type QualificationRepository struct {
	db    DynamoDB
	table string
}

func NewQualificationRepository(db DynamoDB, cfg config.Config) *QualificationRepository {
	return &QualificationRepository{db: db, table: cfg.TableName("qualifications")}
}

// FindByUser returns every qualification of the user, in ascending order.
func (r *QualificationRepository) FindByUser(ctx context.Context, userID string) ([]QualificationItem, error) {
	return queryAll[QualificationItem](ctx, r.db, byPartitionKey(r.table, "lsi_order", "userId", userID))
}
