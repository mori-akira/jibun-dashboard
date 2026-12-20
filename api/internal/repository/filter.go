package repository

import (
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// filterBuilder collects the conditions of a FilterExpression and their placeholders.
type filterBuilder struct {
	query      *dynamodb.QueryInput
	names      map[string]string
	values     map[string]types.AttributeValue
	conditions []string
}

func newFilterBuilder(in *dynamodb.QueryInput) *filterBuilder {
	return &filterBuilder{query: in, names: in.ExpressionAttributeNames, values: in.ExpressionAttributeValues}
}

// apply sets the collected conditions as the query's FilterExpression.
func (b *filterBuilder) apply() {
	if len(b.conditions) > 0 {
		b.query.FilterExpression = aws.String(strings.Join(b.conditions, " AND "))
	}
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
