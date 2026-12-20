package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/mori-akira/jibun-dashboard/api/internal/config"
)

// VocabularyTagItem is an item of the vocabulary-tags table.
// Partition key: userId, sort key: vocabularyTagId. The GSI gsi_user_order sorts by order.
type VocabularyTagItem struct {
	VocabularyTagID string `dynamodbav:"vocabularyTagId"`
	UserID          string `dynamodbav:"userId"`
	VocabularyTag   string `dynamodbav:"vocabularyTag"`
	Order           int32  `dynamodbav:"order"`
}

// BatchGetItem accepts at most 100 keys per request.
const batchGetLimit = 100

// maxBatchRetries bounds the retries of keys that DynamoDB returns as unprocessed.
const maxBatchRetries = 5

type VocabularyTagRepository struct {
	db    DynamoDB
	table string
}

func NewVocabularyTagRepository(db DynamoDB, cfg config.Config) *VocabularyTagRepository {
	return &VocabularyTagRepository{db: db, table: cfg.TableName("vocabulary-tags")}
}

// FindByUser returns every tag of the user, in ascending order.
func (r *VocabularyTagRepository) FindByUser(ctx context.Context, userID string) ([]VocabularyTagItem, error) {
	return queryAll[VocabularyTagItem](ctx, r.db, byPartitionKey(r.table, "gsi_user_order", "userId", userID))
}

// FindByUserMatching returns the user's tags that contain the substring, in ascending order.
// A nil substring does not filter.
func (r *VocabularyTagRepository) FindByUserMatching(ctx context.Context, userID string, tag *string) ([]VocabularyTagItem, error) {
	in := byPartitionKey(r.table, "gsi_user_order", "userId", userID)
	b := newFilterBuilder(in)
	b.contains("vocabularyTag", tag)
	b.apply()
	return queryAll[VocabularyTagItem](ctx, r.db, in)
}

// GetByID returns nil when no tag has the ID.
func (r *VocabularyTagRepository) GetByID(ctx context.Context, tagID string) (*VocabularyTagItem, error) {
	return queryFirst[VocabularyTagItem](ctx, r.db, byPartitionKey(r.table, "gsi_vocabulary_tag_id", "vocabularyTagId", tagID))
}

func (r *VocabularyTagRepository) Put(ctx context.Context, item VocabularyTagItem) error {
	return putItem(ctx, r.db, r.table, item)
}

func (r *VocabularyTagRepository) Delete(ctx context.Context, userID, tagID string) error {
	return deleteItem(ctx, r.db, r.table, map[string]any{"userId": userID, "vocabularyTagId": tagID})
}

// FindByIDs returns the tags that exist among tagIDs. The result is in no particular order.
func (r *VocabularyTagRepository) FindByIDs(ctx context.Context, userID string, tagIDs []string) ([]VocabularyTagItem, error) {
	var items []VocabularyTagItem
	for start := 0; start < len(tagIDs); start += batchGetLimit {
		end := min(start+batchGetLimit, len(tagIDs))
		keys := make([]map[string]types.AttributeValue, 0, end-start)
		for _, id := range tagIDs[start:end] {
			keys = append(keys, map[string]types.AttributeValue{
				"userId":          &types.AttributeValueMemberS{Value: userID},
				"vocabularyTagId": &types.AttributeValueMemberS{Value: id},
			})
		}
		chunk, err := r.batchGet(ctx, keys)
		if err != nil {
			return nil, err
		}
		items = append(items, chunk...)
	}
	return items, nil
}

func (r *VocabularyTagRepository) batchGet(ctx context.Context, keys []map[string]types.AttributeValue) ([]VocabularyTagItem, error) {
	var items []VocabularyTagItem
	request := map[string]types.KeysAndAttributes{r.table: {Keys: keys}}
	for attempt := 0; len(request) > 0; attempt++ {
		if attempt > maxBatchRetries {
			return nil, fmt.Errorf("batch get %s: unprocessed keys remain after %d retries", r.table, maxBatchRetries)
		}
		if attempt > 0 {
			// Back off before retrying throttled keys.
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Duration(attempt*attempt) * 50 * time.Millisecond):
			}
		}
		out, err := r.db.BatchGetItem(ctx, &dynamodb.BatchGetItemInput{RequestItems: request})
		if err != nil {
			return nil, fmt.Errorf("batch get %s: %w", r.table, err)
		}
		var decoded []VocabularyTagItem
		if err := attributevalue.UnmarshalListOfMaps(out.Responses[r.table], &decoded); err != nil {
			return nil, fmt.Errorf("decode %s: %w", r.table, err)
		}
		items = append(items, decoded...)
		request = out.UnprocessedKeys
	}
	return items, nil
}
