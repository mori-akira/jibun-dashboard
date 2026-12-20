package repository

import (
	"context"

	"github.com/mori-akira/jibun-dashboard/api/internal/config"
)

// VocabularyQuizHistoryItem is an item of the vocabulary-quiz-histories table.
// Partition key: userId, sort key: quizHistoryId.
type VocabularyQuizHistoryItem struct {
	QuizHistoryID  string                        `dynamodbav:"quizHistoryId"`
	UserID         string                        `dynamodbav:"userId"`
	AnsweredAt     string                        `dynamodbav:"answeredAt"` // ISO 8601 with offset
	TagIDs         []string                      `dynamodbav:"tagIds"`
	QuestionCount  int                           `dynamodbav:"questionCount"`
	Direction      string                        `dynamodbav:"direction"`
	CorrectCount   int                           `dynamodbav:"correctCount"`
	IncorrectCount int                           `dynamodbav:"incorrectCount"`
	Answers        []VocabularyQuizHistoryAnswer `dynamodbav:"answers"`
}

type VocabularyQuizHistoryAnswer struct {
	VocabularyID string `dynamodbav:"vocabularyId"`
	Result       string `dynamodbav:"result"` // CORRECT or INCORRECT
}

// CardbookQuizHistoryItem is an item of the cardbook-quiz-histories table.
// Partition key: userId, sort key: quizHistoryId.
type CardbookQuizHistoryItem struct {
	QuizHistoryID  string                      `dynamodbav:"quizHistoryId"`
	UserID         string                      `dynamodbav:"userId"`
	CardbookID     string                      `dynamodbav:"cardbookId"`
	AnsweredAt     string                      `dynamodbav:"answeredAt"`
	QuestionCount  int                         `dynamodbav:"questionCount"`
	Direction      string                      `dynamodbav:"direction"`
	CorrectCount   int                         `dynamodbav:"correctCount"`
	IncorrectCount int                         `dynamodbav:"incorrectCount"`
	Answers        []CardbookQuizHistoryAnswer `dynamodbav:"answers"`
}

type CardbookQuizHistoryAnswer struct {
	CardID string `dynamodbav:"cardId"`
	Result string `dynamodbav:"result"`
}

// QuizHistoryRepository reads and writes one quiz history table. T is the item type of the table.
type QuizHistoryRepository[T any] struct {
	db    DynamoDB
	table string
}

func NewVocabularyQuizHistoryRepository(db DynamoDB, cfg config.Config) *QuizHistoryRepository[VocabularyQuizHistoryItem] {
	return &QuizHistoryRepository[VocabularyQuizHistoryItem]{db: db, table: cfg.TableName("vocabulary-quiz-histories")}
}

func NewCardbookQuizHistoryRepository(db DynamoDB, cfg config.Config) *QuizHistoryRepository[CardbookQuizHistoryItem] {
	return &QuizHistoryRepository[CardbookQuizHistoryItem]{db: db, table: cfg.TableName("cardbook-quiz-histories")}
}

// Get returns nil when the user has no quiz history with the ID.
func (r *QuizHistoryRepository[T]) Get(ctx context.Context, userID, quizHistoryID string) (*T, error) {
	return getItem[T](ctx, r.db, r.table, map[string]any{"userId": userID, "quizHistoryId": quizHistoryID})
}

// FindByUser returns every quiz history of the user, in sort key (random ID) order.
func (r *QuizHistoryRepository[T]) FindByUser(ctx context.Context, userID string) ([]T, error) {
	return queryAll[T](ctx, r.db, byPartitionKey(r.table, "", "userId", userID))
}

func (r *QuizHistoryRepository[T]) Put(ctx context.Context, item T) error {
	return putItem(ctx, r.db, r.table, item)
}

func (r *QuizHistoryRepository[T]) Delete(ctx context.Context, userID, quizHistoryID string) error {
	return deleteItem(ctx, r.db, r.table, map[string]any{"userId": userID, "quizHistoryId": quizHistoryID})
}
