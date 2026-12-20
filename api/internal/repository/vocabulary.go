package repository

import (
	"context"

	"github.com/mori-akira/jibun-dashboard/api/internal/config"
)

// VocabularyItem is an item of the vocabularies table. Partition key: userId, sort key: vocabularyId.
type VocabularyItem struct {
	VocabularyID    string   `dynamodbav:"vocabularyId"`
	UserID          string   `dynamodbav:"userId"`
	Name            string   `dynamodbav:"name"`
	Description     *string  `dynamodbav:"description,omitempty"`
	TagIDs          []string `dynamodbav:"tagIds"`
	CreatedDateTime string   `dynamodbav:"createdDateTime"` // ISO 8601 with offset
	UpdatedDateTime string   `dynamodbav:"updatedDateTime"` // ISO 8601 with offset
}

type VocabularyRepository struct {
	db    DynamoDB
	table string
}

func NewVocabularyRepository(db DynamoDB, cfg config.Config) *VocabularyRepository {
	return &VocabularyRepository{db: db, table: cfg.TableName("vocabularies")}
}

// FindByUser returns every vocabulary of the user, in sort key order.
func (r *VocabularyRepository) FindByUser(ctx context.Context, userID string) ([]VocabularyItem, error) {
	return queryAll[VocabularyItem](ctx, r.db, byPartitionKey(r.table, "", "userId", userID))
}

// FindByUserMatching returns the user's vocabularies whose name and description contain the given substrings.
// A nil substring does not filter.
func (r *VocabularyRepository) FindByUserMatching(ctx context.Context, userID string, name, description *string) ([]VocabularyItem, error) {
	in := byPartitionKey(r.table, "", "userId", userID)
	b := newFilterBuilder(in)
	b.contains("name", name)
	b.contains("description", description)
	b.apply()
	return queryAll[VocabularyItem](ctx, r.db, in)
}

// GetByID returns nil when no vocabulary has the ID.
func (r *VocabularyRepository) GetByID(ctx context.Context, vocabularyID string) (*VocabularyItem, error) {
	return queryFirst[VocabularyItem](ctx, r.db, byPartitionKey(r.table, "gsi_vocabulary_id", "vocabularyId", vocabularyID))
}

func (r *VocabularyRepository) Put(ctx context.Context, item VocabularyItem) error {
	return putItem(ctx, r.db, r.table, item)
}

func (r *VocabularyRepository) Delete(ctx context.Context, userID, vocabularyID string) error {
	return deleteItem(ctx, r.db, r.table, map[string]any{"userId": userID, "vocabularyId": vocabularyID})
}
