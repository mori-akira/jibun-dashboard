// Package app wires what every entry point shares: configuration, AWS clients and the middlewares.
//
// A Lambda (cmd/<resource>) and the local server (cmd/local) differ only in how they read the
// user's claims and how they serve the handler.
package app

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"

	"github.com/mori-akira/jibun-dashboard/api/internal/auth"
	"github.com/mori-akira/jibun-dashboard/api/internal/config"
	"github.com/mori-akira/jibun-dashboard/api/internal/middleware"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

// Deps is what the features are built from.
type Deps struct {
	Config   config.Config
	DynamoDB *dynamodb.Client
}

// RegisterFunc mounts the routes of one feature.
type RegisterFunc func(mux *http.ServeMux, deps Deps)

// Init loads the configuration and creates the AWS clients. It exits when that fails.
// In a Lambda, it runs once per cold start and later invocations reuse the result.
func Init() Deps {
	cfg := config.Load()
	config.SetupLogger(cfg)
	db, err := repository.NewDynamoDBClient(context.Background(), cfg)
	if err != nil {
		fatal("create dynamodb client", err)
	}
	return Deps{Config: cfg, DynamoDB: db}
}

// Handler mounts the features and wraps them with the middlewares, outermost first:
// logging, panic recovery, claims, request validation.
func Handler(deps Deps, claims auth.Source, registers ...RegisterFunc) http.Handler {
	mux := http.NewServeMux()
	for _, register := range registers {
		register(mux, deps)
	}
	validated, err := middleware.ValidateRequest(deps.Config.BasePath, mux)
	if err != nil {
		fatal("build request validator", err)
	}
	return middleware.Wrap(auth.Middleware(claims, validated))
}

// StartLambda serves the features as a Lambda behind the API Gateway HTTP API (payload format 2.0).
func StartLambda(registers ...RegisterFunc) {
	h := Handler(Init(), auth.APIGateway, registers...)
	lambda.Start(httpadapter.NewV2(h).ProxyWithContext)
}

func fatal(msg string, err error) {
	slog.Error(msg, "error", err)
	os.Exit(1)
}
