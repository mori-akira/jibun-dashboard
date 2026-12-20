package repository

import (
	"context"

	"github.com/mori-akira/jibun-dashboard/api/internal/config"
)

// The check result tables are written by the vocabulary-check and cardbook-check batches.
// A result without issues has no severity and no report. The API only changes the status.

// VocabularyCheckResultItem is an item of the vocabulary-check-results table.
// Partition key: userId, sort key: vocabularyId. The GSI gsi_vocabulary_check_result_id finds it by its ID.
type VocabularyCheckResultItem struct {
	UserID                  string  `dynamodbav:"userId"`
	VocabularyID            string  `dynamodbav:"vocabularyId"`
	VocabularyCheckResultID string  `dynamodbav:"vocabularyCheckResultId"`
	VocabularyName          string  `dynamodbav:"vocabularyName"`
	Severity                *string `dynamodbav:"severity"`
	Status                  string  `dynamodbav:"status"`
	Report                  string  `dynamodbav:"report"`
	VocabularyUpdatedAt     string  `dynamodbav:"vocabularyUpdatedAt"`
	CheckedAt               string  `dynamodbav:"checkedAt"`
}

// CardbookCheckResultItem is an item of the cardbook-check-results table.
// Partition key: userId, sort key: cardId. The GSI gsi_cardbook_check_result_id finds it by its ID.
type CardbookCheckResultItem struct {
	UserID                string  `dynamodbav:"userId"`
	CardID                string  `dynamodbav:"cardId"`
	CardbookCheckResultID string  `dynamodbav:"cardbookCheckResultId"`
	CardbookID            string  `dynamodbav:"cardbookId"`
	Front                 string  `dynamodbav:"front"`
	Severity              *string `dynamodbav:"severity"`
	Status                string  `dynamodbav:"status"`
	Report                string  `dynamodbav:"report"`
	CardUpdatedAt         string  `dynamodbav:"cardUpdatedAt"`
	CheckedAt             string  `dynamodbav:"checkedAt"`
}

// CheckResultRepository reads one check result table. T is the item type of the table.
type CheckResultRepository[T any] struct {
	db    DynamoDB
	table string
	// sortKey is the sort key attribute, idIndex and idAttr find a result by its ID.
	sortKey, idIndex, idAttr string
}

func NewVocabularyCheckResultRepository(db DynamoDB, cfg config.Config) *CheckResultRepository[VocabularyCheckResultItem] {
	return &CheckResultRepository[VocabularyCheckResultItem]{
		db: db, table: cfg.TableName("vocabulary-check-results"),
		sortKey: "vocabularyId", idIndex: "gsi_vocabulary_check_result_id", idAttr: "vocabularyCheckResultId",
	}
}

func NewCardbookCheckResultRepository(db DynamoDB, cfg config.Config) *CheckResultRepository[CardbookCheckResultItem] {
	return &CheckResultRepository[CardbookCheckResultItem]{
		db: db, table: cfg.TableName("cardbook-check-results"),
		sortKey: "cardId", idIndex: "gsi_cardbook_check_result_id", idAttr: "cardbookCheckResultId",
	}
}

func (r *CheckResultRepository[T]) FindByUser(ctx context.Context, userID string) ([]T, error) {
	return queryAll[T](ctx, r.db, byPartitionKey(r.table, "", "userId", userID))
}

// GetByID returns nil when no result has the ID.
func (r *CheckResultRepository[T]) GetByID(ctx context.Context, checkResultID string) (*T, error) {
	return queryFirst[T](ctx, r.db, byPartitionKey(r.table, r.idIndex, r.idAttr, checkResultID))
}

// SetStatus changes the status of the result for the vocabulary or card (sortKeyValue).
// It keeps the other attributes and does nothing when the result does not exist.
func (r *CheckResultRepository[T]) SetStatus(ctx context.Context, userID, sortKeyValue, status string) error {
	return setAttribute(ctx, r.db, r.table, map[string]any{"userId": userID, r.sortKey: sortKeyValue}, "status", status)
}

// Delete deletes the result for the vocabulary or card (sortKeyValue).
func (r *CheckResultRepository[T]) Delete(ctx context.Context, userID, sortKeyValue string) error {
	return deleteItem(ctx, r.db, r.table, map[string]any{"userId": userID, r.sortKey: sortKeyValue})
}
