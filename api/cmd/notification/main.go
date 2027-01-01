// Command notification is the Lambda for the Notification API (/api/v1/notifications...).
//
// Build it as a binary named "bootstrap" for the provided.al2023 runtime:
//
//	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o dist/notification/bootstrap ./cmd/notification
package main

import (
	"github.com/mori-akira/jibun-dashboard/api/internal/app"
	"github.com/mori-akira/jibun-dashboard/api/internal/feature/notification"
)

func main() {
	app.StartLambda(notification.Mount)
}
