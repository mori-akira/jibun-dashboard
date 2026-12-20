package repository

import (
	"context"

	"github.com/mori-akira/jibun-dashboard/api/internal/config"
)

// QualificationItem is an item of the qualifications table.
// Partition key: userId, sort key: qualificationId. The LSI lsi_order sorts by order,
// and the GSI gsi_qualification_id finds an item by qualificationId alone.
// Optional attributes are omitted when nil, as back/ does.
type QualificationItem struct {
	QualificationID      string  `dynamodbav:"qualificationId"`
	UserID               string  `dynamodbav:"userId"`
	Order                int32   `dynamodbav:"order"`
	QualificationName    string  `dynamodbav:"qualificationName"`
	Abbreviation         *string `dynamodbav:"abbreviation,omitempty"`
	Version              *string `dynamodbav:"version,omitempty"`
	Status               string  `dynamodbav:"status"`
	Rank                 string  `dynamodbav:"rank"`
	Organization         string  `dynamodbav:"organization"`
	AcquiredDate         *string `dynamodbav:"acquiredDate,omitempty"`   // yyyy-MM-dd
	ExpirationDate       *string `dynamodbav:"expirationDate,omitempty"` // yyyy-MM-dd
	OfficialURL          string  `dynamodbav:"officialUrl"`
	CertificationURL     *string `dynamodbav:"certificationUrl,omitempty"`
	BadgeURL             *string `dynamodbav:"badgeUrl,omitempty"`
	CertificationAssetID *string `dynamodbav:"certificationAssetId,omitempty"`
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

// QualificationFilter narrows FindByUserMatching. Nil and empty fields do not filter.
type QualificationFilter struct {
	// QualificationName and Organization match a substring.
	QualificationName  *string
	Organization       *string
	Statuses           []string
	Ranks              []string
	AcquiredDateFrom   *string // yyyy-MM-dd, inclusive
	AcquiredDateTo     *string
	ExpirationDateFrom *string
	ExpirationDateTo   *string
}

// FindByUserMatching returns the user's qualifications that match the filter, in ascending order.
// An item without the date attribute does not match a date filter.
func (r *QualificationRepository) FindByUserMatching(ctx context.Context, userID string, f QualificationFilter) ([]QualificationItem, error) {
	in := byPartitionKey(r.table, "lsi_order", "userId", userID)
	b := newFilterBuilder(in)
	b.contains("qualificationName", f.QualificationName)
	b.contains("organization", f.Organization)
	b.in("status", f.Statuses)
	b.in("rank", f.Ranks)
	b.between("acquiredDate", f.AcquiredDateFrom, f.AcquiredDateTo)
	b.between("expirationDate", f.ExpirationDateFrom, f.ExpirationDateTo)
	b.apply()
	return queryAll[QualificationItem](ctx, r.db, in)
}

// GetByID returns nil when no qualification has the ID.
func (r *QualificationRepository) GetByID(ctx context.Context, qualificationID string) (*QualificationItem, error) {
	return queryFirst[QualificationItem](ctx, r.db, byPartitionKey(r.table, "gsi_qualification_id", "qualificationId", qualificationID))
}

func (r *QualificationRepository) Put(ctx context.Context, item QualificationItem) error {
	return putItem(ctx, r.db, r.table, item)
}

func (r *QualificationRepository) Delete(ctx context.Context, userID, qualificationID string) error {
	return deleteItem(ctx, r.db, r.table, map[string]any{"userId": userID, "qualificationId": qualificationID})
}
