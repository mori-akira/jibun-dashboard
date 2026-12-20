package repository

import (
	"context"

	"github.com/mori-akira/jibun-dashboard/api/internal/config"
)

// CardbookItem is an item of the cardbooks table. Partition key: userId, sort key: cardbookId.
type CardbookItem struct {
	CardbookID      string `dynamodbav:"cardbookId"`
	UserID          string `dynamodbav:"userId"`
	Name            string `dynamodbav:"name"`
	CreatedDateTime string `dynamodbav:"createdDateTime"` // ISO 8601 with offset
	UpdatedDateTime string `dynamodbav:"updatedDateTime"`
}

// CardbookCardItem is an item of the cardbook-cards table. Partition key: userId, sort key: cardId.
// The GSI gsi_cardbook_id has the partition key cardbookId and the sort key createdDateTime.
// Cards created before updatedDateTime existed do not have it.
type CardbookCardItem struct {
	CardID          string  `dynamodbav:"cardId"`
	CardbookID      string  `dynamodbav:"cardbookId"`
	UserID          string  `dynamodbav:"userId"`
	Front           string  `dynamodbav:"front"`
	Back            *string `dynamodbav:"back,omitempty"`
	CreatedDateTime string  `dynamodbav:"createdDateTime"`
	UpdatedDateTime string  `dynamodbav:"updatedDateTime,omitempty"`
}

type CardbookRepository struct {
	db    DynamoDB
	table string
}

func NewCardbookRepository(db DynamoDB, cfg config.Config) *CardbookRepository {
	return &CardbookRepository{db: db, table: cfg.TableName("cardbooks")}
}

// Get returns nil when the user has no cardbook with the ID.
func (r *CardbookRepository) Get(ctx context.Context, userID, cardbookID string) (*CardbookItem, error) {
	return getItem[CardbookItem](ctx, r.db, r.table, map[string]any{"userId": userID, "cardbookId": cardbookID})
}

func (r *CardbookRepository) FindByUser(ctx context.Context, userID string) ([]CardbookItem, error) {
	return queryAll[CardbookItem](ctx, r.db, byPartitionKey(r.table, "", "userId", userID))
}

func (r *CardbookRepository) Put(ctx context.Context, item CardbookItem) error {
	return putItem(ctx, r.db, r.table, item)
}

func (r *CardbookRepository) Delete(ctx context.Context, userID, cardbookID string) error {
	return deleteItem(ctx, r.db, r.table, map[string]any{"userId": userID, "cardbookId": cardbookID})
}

type CardbookCardRepository struct {
	db    DynamoDB
	table string
}

func NewCardbookCardRepository(db DynamoDB, cfg config.Config) *CardbookCardRepository {
	return &CardbookCardRepository{db: db, table: cfg.TableName("cardbook-cards")}
}

// Get returns nil when the user has no card with the ID.
func (r *CardbookCardRepository) Get(ctx context.Context, userID, cardID string) (*CardbookCardItem, error) {
	return getItem[CardbookCardItem](ctx, r.db, r.table, map[string]any{"userId": userID, "cardId": cardID})
}

// FindByCardbookID returns every card of the cardbook, oldest first.
func (r *CardbookCardRepository) FindByCardbookID(ctx context.Context, cardbookID string) ([]CardbookCardItem, error) {
	return queryAll[CardbookCardItem](ctx, r.db, byPartitionKey(r.table, "gsi_cardbook_id", "cardbookId", cardbookID))
}

func (r *CardbookCardRepository) Put(ctx context.Context, item CardbookCardItem) error {
	return putItem(ctx, r.db, r.table, item)
}

func (r *CardbookCardRepository) Delete(ctx context.Context, userID, cardID string) error {
	return deleteItem(ctx, r.db, r.table, map[string]any{"userId": userID, "cardId": cardID})
}
