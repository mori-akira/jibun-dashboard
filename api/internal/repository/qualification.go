package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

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
	b := filterBuilder{names: in.ExpressionAttributeNames, values: in.ExpressionAttributeValues}
	b.contains("qualificationName", f.QualificationName)
	b.contains("organization", f.Organization)
	b.in("status", f.Statuses)
	b.in("rank", f.Ranks)
	b.between("acquiredDate", f.AcquiredDateFrom, f.AcquiredDateTo)
	b.between("expirationDate", f.ExpirationDateFrom, f.ExpirationDateTo)
	if len(b.conditions) > 0 {
		in.FilterExpression = aws.String(strings.Join(b.conditions, " AND "))
	}
	return queryAll[QualificationItem](ctx, r.db, in)
}

// GetByID returns nil when no qualification has the ID.
func (r *QualificationRepository) GetByID(ctx context.Context, qualificationID string) (*QualificationItem, error) {
	in := byPartitionKey(r.table, "gsi_qualification_id", "qualificationId", qualificationID)
	in.Limit = aws.Int32(1)
	out, err := r.db.Query(ctx, in)
	if err != nil {
		return nil, fmt.Errorf("query %s: %w", r.table, err)
	}
	if len(out.Items) == 0 {
		return nil, nil
	}
	var item QualificationItem
	if err := attributevalue.UnmarshalMap(out.Items[0], &item); err != nil {
		return nil, fmt.Errorf("decode %s: %w", r.table, err)
	}
	return &item, nil
}

func (r *QualificationRepository) Put(ctx context.Context, item QualificationItem) error {
	return putItem(ctx, r.db, r.table, item)
}

func (r *QualificationRepository) Delete(ctx context.Context, userID, qualificationID string) error {
	return deleteItem(ctx, r.db, r.table, map[string]any{"userId": userID, "qualificationId": qualificationID})
}

// filterBuilder collects the conditions of a FilterExpression and their placeholders.
type filterBuilder struct {
	names      map[string]string
	values     map[string]types.AttributeValue
	conditions []string
}

func (b *filterBuilder) value(key, v string) string {
	k := ":" + key
	b.values[k] = &types.AttributeValueMemberS{Value: v}
	return k
}

func (b *filterBuilder) name(attr string) string {
	n := "#" + attr
	b.names[n] = attr
	return n
}

func (b *filterBuilder) contains(attr string, v *string) {
	if v == nil {
		return
	}
	b.conditions = append(b.conditions, fmt.Sprintf("contains(%s, %s)", b.name(attr), b.value(attr, *v)))
}

func (b *filterBuilder) in(attr string, vs []string) {
	if len(vs) == 0 {
		return
	}
	placeholders := make([]string, len(vs))
	for i, v := range vs {
		placeholders[i] = b.value(fmt.Sprintf("%s%d", attr, i), v)
	}
	b.conditions = append(b.conditions, fmt.Sprintf("%s IN (%s)", b.name(attr), strings.Join(placeholders, ",")))
}

func (b *filterBuilder) between(attr string, from, to *string) {
	switch {
	case from != nil && to != nil:
		b.conditions = append(b.conditions, fmt.Sprintf("%s BETWEEN %s AND %s",
			b.name(attr), b.value(attr+"From", *from), b.value(attr+"To", *to)))
	case from != nil:
		b.conditions = append(b.conditions, fmt.Sprintf("%s >= %s", b.name(attr), b.value(attr+"From", *from)))
	case to != nil:
		b.conditions = append(b.conditions, fmt.Sprintf("%s <= %s", b.name(attr), b.value(attr+"To", *to)))
	}
}
