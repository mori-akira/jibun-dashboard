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
	Description     *string  `dynamodbav:"description"`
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
