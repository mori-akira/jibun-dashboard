// Package repository reads and writes the DynamoDB tables. Each file covers one table.
//
// The *Item types keep the attributes of the items already stored, which the batches also read and write.
package repository

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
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
	DeleteItem(ctx context.Context, in *dynamodb.DeleteItemInput, opts ...func(*dynamodb.Options)) (*dynamodb.DeleteItemOutput, error)
	UpdateItem(ctx context.Context, in *dynamodb.UpdateItemInput, opts ...func(*dynamodb.Options)) (*dynamodb.UpdateItemOutput, error)
	TransactWriteItems(ctx context.Context, in *dynamodb.TransactWriteItemsInput, opts ...func(*dynamodb.Options)) (*dynamodb.TransactWriteItemsOutput, error)
}

// NewDynamoDBClient creates a client from the shared AWS configuration.
// When DYNAMODB_ENDPOINT is set (DynamoDB Local), it sends the requests there.
func NewDynamoDBClient(awsCfg aws.Config, cfg config.Config) *dynamodb.Client {
	return dynamodb.NewFromConfig(awsCfg, func(o *dynamodb.Options) {
		if cfg.DynamoDBEndpoint != "" {
			o.BaseEndpoint = aws.String(cfg.DynamoDBEndpoint)
		}
	})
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

// queryFirst returns the first item of the query, or nil when there is none.
// Use it to find an item by a GSI key that is unique, such as an ID.
func queryFirst[T any](ctx context.Context, db DynamoDB, in *dynamodb.QueryInput) (*T, error) {
	in.Limit = aws.Int32(1)
	out, err := db.Query(ctx, in)
	if err != nil {
		return nil, fmt.Errorf("query %s: %w", aws.ToString(in.TableName), err)
	}
	if len(out.Items) == 0 {
		return nil, nil
	}
	var item T
	if err := attributevalue.UnmarshalMap(out.Items[0], &item); err != nil {
		return nil, fmt.Errorf("decode %s: %w", aws.ToString(in.TableName), err)
	}
	return &item, nil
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

// deleteItem deletes the item with the key. Deleting a missing item is not an error.
func deleteItem(ctx context.Context, db DynamoDB, table string, key map[string]any) error {
	k, err := attributevalue.MarshalMap(key)
	if err != nil {
		return fmt.Errorf("encode key: %w", err)
	}
	if _, err := db.DeleteItem(ctx, &dynamodb.DeleteItemInput{TableName: aws.String(table), Key: k}); err != nil {
		return fmt.Errorf("delete %s: %w", table, err)
	}
	return nil
}

// setAttribute sets one string attribute of an existing item, keeping its other attributes.
// It does nothing when the item does not exist.
func setAttribute(ctx context.Context, db DynamoDB, table string, key map[string]any, attr, value string) error {
	return setAttributes(ctx, db, table, key, map[string]string{attr: value})
}

// setAttributes is setAttribute for several attributes.
func setAttributes(ctx context.Context, db DynamoDB, table string, key map[string]any, attrs map[string]string) error {
	k, err := attributevalue.MarshalMap(key)
	if err != nil {
		return fmt.Errorf("encode key: %w", err)
	}
	names := map[string]string{}
	values := map[string]types.AttributeValue{}
	set := make([]string, 0, len(attrs))
	for name, value := range attrs {
		names["#attr_"+name] = name
		values[":"+name] = &types.AttributeValueMemberS{Value: value}
		set = append(set, "#attr_"+name+" = :"+name)
	}
	condition := make([]string, 0, len(key))
	for name := range key {
		names["#key_"+name] = name
		condition = append(condition, "attribute_exists(#key_"+name+")")
	}
	sort.Strings(set)
	sort.Strings(condition)
	_, err = db.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                 aws.String(table),
		Key:                       k,
		UpdateExpression:          aws.String("SET " + strings.Join(set, ", ")),
		ConditionExpression:       aws.String(strings.Join(condition, " AND ")),
		ExpressionAttributeNames:  names,
		ExpressionAttributeValues: values,
	})
	var missing *types.ConditionalCheckFailedException
	if errors.As(err, &missing) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("update %s: %w", table, err)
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

// maxTransactItems is the most writes that DynamoDB accepts in one transaction.
const maxTransactItems = 100

// transactWrite applies the writes in order, atomically when they fit in one transaction.
// Beyond that it runs several transactions and stops at the first failure, so order the writes
// such that the ones already applied do no harm on their own.
func transactWrite(ctx context.Context, db DynamoDB, writes []types.TransactWriteItem) error {
	for chunk := range slices.Chunk(writes, maxTransactItems) {
		if _, err := db.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{TransactItems: chunk}); err != nil {
			return fmt.Errorf("transact write: %w", err)
		}
	}
	return nil
}

func transactPut(table string, item any) (types.TransactWriteItem, error) {
	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return types.TransactWriteItem{}, fmt.Errorf("encode %s: %w", table, err)
	}
	return types.TransactWriteItem{Put: &types.Put{TableName: aws.String(table), Item: av}}, nil
}

func transactDelete(table string, key map[string]any) (types.TransactWriteItem, error) {
	k, err := attributevalue.MarshalMap(key)
	if err != nil {
		return types.TransactWriteItem{}, fmt.Errorf("encode key: %w", err)
	}
	return types.TransactWriteItem{Delete: &types.Delete{TableName: aws.String(table), Key: k}}, nil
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
