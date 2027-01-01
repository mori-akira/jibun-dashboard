package repository

import (
	"context"

	"github.com/mori-akira/jibun-dashboard/api/internal/config"
)

// PushSubscriptionItem is an item of the push-subscriptions table: a device that receives the user's push notifications.
// Partition key: userId, sort key: subscriptionId.
// The push-notification batch reads the items, and deletes those that the push service no longer accepts.
type PushSubscriptionItem struct {
	UserID          string `dynamodbav:"userId"`
	SubscriptionID  string `dynamodbav:"subscriptionId"` // SHA-256 of endpoint, in hex
	Endpoint        string `dynamodbav:"endpoint"`
	P256dh          string `dynamodbav:"p256dh"`          // base64url without padding
	Auth            string `dynamodbav:"auth"`            // base64url without padding
	CreatedDateTime string `dynamodbav:"createdDateTime"` // ISO 8601 with offset
	UpdatedDateTime string `dynamodbav:"updatedDateTime"`
}

type PushSubscriptionRepository struct {
	db    DynamoDB
	table string
}

func NewPushSubscriptionRepository(db DynamoDB, cfg config.Config) *PushSubscriptionRepository {
	return &PushSubscriptionRepository{db: db, table: cfg.TableName("push-subscriptions")}
}

// Get returns nil when the user has no such subscription.
func (r *PushSubscriptionRepository) Get(ctx context.Context, userID, subscriptionID string) (*PushSubscriptionItem, error) {
	return getItem[PushSubscriptionItem](ctx, r.db, r.table, pushSubscriptionKey(userID, subscriptionID))
}

func (r *PushSubscriptionRepository) Put(ctx context.Context, item PushSubscriptionItem) error {
	return putItem(ctx, r.db, r.table, item)
}

// Delete does nothing when the user has no such subscription.
func (r *PushSubscriptionRepository) Delete(ctx context.Context, userID, subscriptionID string) error {
	return deleteItem(ctx, r.db, r.table, pushSubscriptionKey(userID, subscriptionID))
}

func pushSubscriptionKey(userID, subscriptionID string) map[string]any {
	return map[string]any{"userId": userID, "subscriptionId": subscriptionID}
}
