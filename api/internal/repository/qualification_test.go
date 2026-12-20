package repository

import (
	"context"
	"reflect"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/mori-akira/jibun-dashboard/api/internal/config"
)

// recordingDB records the query and returns no items.
type recordingDB struct {
	DynamoDB
	query *dynamodb.QueryInput
}

func (d *recordingDB) Query(_ context.Context, in *dynamodb.QueryInput, _ ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
	d.query = in
	return &dynamodb.QueryOutput{}, nil
}

func s(v string) types.AttributeValue { return &types.AttributeValueMemberS{Value: v} }

func TestFindByUserMatching(t *testing.T) {
	str := func(v string) *string { return &v }
	tests := []struct {
		name       string
		filter     QualificationFilter
		wantFilter *string
		wantValues map[string]types.AttributeValue
	}{
		{"no filter", QualificationFilter{}, nil, map[string]types.AttributeValue{":pk": s("user-1")}},
		{
			"every filter",
			QualificationFilter{
				QualificationName: str("Go"), Organization: str("Org"),
				Statuses: []string{"acquired", "dream"}, Ranks: []string{"A"},
				AcquiredDateFrom: str("2025-01-01"), AcquiredDateTo: str("2025-12-31"),
				ExpirationDateTo: str("2030-01-01"),
			},
			str("contains(#qualificationName, :qualificationName) AND contains(#organization, :organization)" +
				" AND #status IN (:status0,:status1) AND #rank IN (:rank0)" +
				" AND #acquiredDate BETWEEN :acquiredDateFrom AND :acquiredDateTo AND #expirationDate <= :expirationDateTo"),
			map[string]types.AttributeValue{
				":pk": s("user-1"), ":qualificationName": s("Go"), ":organization": s("Org"),
				":status0": s("acquired"), ":status1": s("dream"), ":rank0": s("A"),
				":acquiredDateFrom": s("2025-01-01"), ":acquiredDateTo": s("2025-12-31"), ":expirationDateTo": s("2030-01-01"),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := &recordingDB{}
			r := NewQualificationRepository(db, config.Config{AppName: "app", EnvName: "test"})
			if _, err := r.FindByUserMatching(context.Background(), "user-1", tt.filter); err != nil {
				t.Fatal(err)
			}
			if got := db.query; aws.ToString(got.IndexName) != "lsi_order" || aws.ToString(got.TableName) != "app-test-qualifications" {
				t.Errorf("table %s index %s", aws.ToString(got.TableName), aws.ToString(got.IndexName))
			}
			if !reflect.DeepEqual(db.query.FilterExpression, tt.wantFilter) {
				t.Errorf("filter %v\nwant   %v", aws.ToString(db.query.FilterExpression), aws.ToString(tt.wantFilter))
			}
			if !reflect.DeepEqual(db.query.ExpressionAttributeValues, tt.wantValues) {
				t.Errorf("values %v\nwant   %v", db.query.ExpressionAttributeValues, tt.wantValues)
			}
		})
	}
}
