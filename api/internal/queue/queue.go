// Package queue sends messages to SQS.
package queue

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

// Queue sends JSON messages to one SQS queue.
type Queue struct {
	client *sqs.Client
	url    string
}

// New returns a queue for url. A non-empty endpoint overrides the SQS endpoint (LocalStack only).
func New(awsCfg aws.Config, url, endpoint string) *Queue {
	client := sqs.NewFromConfig(awsCfg, func(o *sqs.Options) {
		if endpoint != "" {
			o.BaseEndpoint = aws.String(endpoint)
		}
	})
	return &Queue{client: client, url: url}
}

// SendJSON sends v encoded as JSON.
func (q *Queue) SendJSON(ctx context.Context, v any) error {
	body, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("encode message: %w", err)
	}
	if _, err := q.client.SendMessage(ctx, &sqs.SendMessageInput{QueueUrl: aws.String(q.url), MessageBody: aws.String(string(body))}); err != nil {
		return fmt.Errorf("send message: %w", err)
	}
	return nil
}
