// Package repository reads and writes the DynamoDB tables. Each file covers one table.
//
// The *Item types mirror the attributes stored by back/ (see back/.../repository/*Repository.kt),
// so both implementations can share the tables during the migration.
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/mori-akira/jibun-dashboard/api/internal/config"
)

// DynamoDB is the subset of the DynamoDB client used by the repositories.
// Tests can replace it with a fake.
type DynamoDB interface {
	GetItem(ctx context.Context, in *dynamodb.GetItemInput, opts ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error)
	Query(ctx context.Context, in *dynamodb.QueryInput, opts ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error)
	BatchGetItem(ctx context.Context, in *dynamodb.BatchGetItemInput, opts ...func(*dynamodb.Options)) (*dynamodb.BatchGetItemOutput, error)
	PutItem(ctx context.Context, in *dynamodb.PutItemInput, opts ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error)
}

// NewDynamoDBClient creates a client from the default AWS configuration.
// When DYNAMODB_ENDPOINT is set (DynamoDB Local), it uses dummy credentials.
func NewDynamoDBClient(ctx context.Context, cfg config.Config) (*dynamodb.Client, error) {
	opts := []func(*awsconfig.LoadOptions) error{awsconfig.WithRegion(cfg.Region)}
	if cfg.DynamoDBEndpoint != "" {
		opts = append(opts, awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("dummy", "dummy", "")))
	}
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("load aws config: %w", err)
	}
	return dynamodb.NewFromConfig(awsCfg, func(o *dynamodb.Options) {
		if cfg.DynamoDBEndpoint != "" {
			o.BaseEndpoint = aws.String(cfg.DynamoDBEndpoint)
		}
	}), nil
}

// queryAll runs a query through every page and decodes the items into T.
func queryAll[T any](ctx context.Context, db DynamoDB, in *dynamodb.QueryInput) ([]T, error) {
	var items []T
	paginator := dynamodb.NewQueryPaginator(db, in)
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("query %s: %w", aws.ToString(in.TableName), err)
		}
		var decoded []T
		if err := attributevalue.UnmarshalListOfMaps(page.Items, &decoded); err != nil {
			return nil, fmt.Errorf("decode %s: %w", aws.ToString(in.TableName), err)
		}
		items = append(items, decoded...)
	}
	return items, nil
}

// getItem fetches one item by key. It returns nil when the item does not exist.
func getItem[T any](ctx context.Context, db DynamoDB, table string, key map[string]any) (*T, error) {
	k, err := attributevalue.MarshalMap(key)
	if err != nil {
		return nil, fmt.Errorf("encode key: %w", err)
	}
	out, err := db.GetItem(ctx, &dynamodb.GetItemInput{TableName: aws.String(table), Key: k})
	if err != nil {
		return nil, fmt.Errorf("get %s: %w", table, err)
	}
	if out.Item == nil {
		return nil, nil
	}
	var item T
	if err := attributevalue.UnmarshalMap(out.Item, &item); err != nil {
		return nil, fmt.Errorf("decode %s: %w", table, err)
	}
	return &item, nil
}

// putItem writes item, replacing any item with the same key.
func putItem(ctx context.Context, db DynamoDB, table string, item any) error {
	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return fmt.Errorf("encode %s: %w", table, err)
	}
	if _, err := db.PutItem(ctx, &dynamodb.PutItemInput{TableName: aws.String(table), Item: av}); err != nil {
		return fmt.Errorf("put %s: %w", table, err)
	}
	return nil
}

// putItemIfAbsent writes item only when no item has the same partition key (attr).
// It returns false, without an error, when one already exists.
func putItemIfAbsent(ctx context.Context, db DynamoDB, table, attr string, item any) (bool, error) {
	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return false, fmt.Errorf("encode %s: %w", table, err)
	}
	_, err = db.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:                aws.String(table),
		Item:                     av,
		ConditionExpression:      aws.String("attribute_not_exists(#pk)"),
		ExpressionAttributeNames: map[string]string{"#pk": attr},
	})
	var exists *types.ConditionalCheckFailedException
	if errors.As(err, &exists) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("put %s: %w", table, err)
	}
	return true, nil
}

// byPartitionKey builds a query for every item that has the given partition key value.
func byPartitionKey(table, index, attr, value string) *dynamodb.QueryInput {
	in := &dynamodb.QueryInput{
		TableName:                 aws.String(table),
		KeyConditionExpression:    aws.String("#pk = :pk"),
		ExpressionAttributeNames:  map[string]string{"#pk": attr},
		ExpressionAttributeValues: map[string]types.AttributeValue{":pk": &types.AttributeValueMemberS{Value: value}},
		ScanIndexForward:          aws.Bool(true),
	}
	if index != "" {
		in.IndexName = aws.String(index)
	}
	return in
}
