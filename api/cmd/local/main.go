// Command local serves every migrated resource as one HTTP server for local development.
//
//	DYNAMODB_ENDPOINT=http://localhost:8000 go run ./cmd/local
//
// It does not verify JWTs: in AWS, the API Gateway JWT authorizer does that before the Lambda runs.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/mori-akira/jibun-dashboard/api/internal/config"
	"github.com/mori-akira/jibun-dashboard/api/internal/feature/share"
	"github.com/mori-akira/jibun-dashboard/api/internal/middleware"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

func main() {
	cfg := config.Load()
	config.SetupLogger(cfg)

	db, err := repository.NewDynamoDBClient(context.Background(), cfg)
	if err != nil {
		slog.Error("init failed", "error", err)
		os.Exit(1)
	}
	mux := http.NewServeMux()
	share.Register(mux, cfg.BasePath, share.NewFromDynamoDB(db, cfg))

	// 8081 avoids a clash with back/ (8080) while both run.
	addr := ":" + getenv("PORT", "8081")
	slog.Info("listening", "addr", addr, "basePath", cfg.BasePath)
	if err := http.ListenAndServe(addr, middleware.Wrap(mux)); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
