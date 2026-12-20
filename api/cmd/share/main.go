// Command share is the Lambda for the Share API (GET /api/v1/share/...).
//
// Build it as a binary named "bootstrap" for the provided.al2023 runtime:
//
//	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o dist/share/bootstrap ./cmd/share
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"

	"github.com/mori-akira/jibun-dashboard/api/internal/config"
	"github.com/mori-akira/jibun-dashboard/api/internal/feature/share"
	"github.com/mori-akira/jibun-dashboard/api/internal/middleware"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

func main() {
	cfg := config.Load()
	config.SetupLogger(cfg)

	// Everything here runs once per cold start and is reused by later invocations.
	db, err := repository.NewDynamoDBClient(context.Background(), cfg)
	if err != nil {
		slog.Error("init failed", "error", err)
		os.Exit(1)
	}
	mux := http.NewServeMux()
	share.Register(mux, cfg.BasePath, share.NewFromDynamoDB(db, cfg))

	// API Gateway HTTP API sends payload format 2.0. The adapter turns it into an *http.Request.
	lambda.Start(httpadapter.NewV2(middleware.Wrap(mux)).ProxyWithContext)
}
