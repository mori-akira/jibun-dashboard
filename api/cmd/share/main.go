// Command share is the Lambda for the Share API (GET /api/v1/share/...).
//
// Build it as a binary named "bootstrap" for the provided.al2023 runtime:
//
//	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o dist/share/bootstrap ./cmd/share
package main

import (
	"github.com/mori-akira/jibun-dashboard/api/internal/app"
	"github.com/mori-akira/jibun-dashboard/api/internal/feature/share"
)

func main() {
	app.StartLambda(share.Mount)
}
