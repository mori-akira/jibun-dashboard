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
	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"

	"github.com/mori-akira/jibun-dashboard/api/internal/auth"
	"github.com/mori-akira/jibun-dashboard/api/internal/config"
	"github.com/mori-akira/jibun-dashboard/api/internal/middleware"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

// Deps is what the features are built from.
type Deps struct {
	Config config.Config
	// AWS is the shared AWS configuration, for the clients a feature creates itself (Cognito, ...).
	AWS      aws.Config
	DynamoDB *dynamodb.Client
}

// RegisterFunc mounts the routes of one feature.
type RegisterFunc func(mux *http.ServeMux, deps Deps)

// Init loads the configuration and creates the AWS clients. It exits when that fails.
// In a Lambda, it runs once per cold start and later invocations reuse the result.
func Init() Deps {
	cfg := config.Load()
	config.SetupLogger(cfg)
	opts := []func(*awsconfig.LoadOptions) error{awsconfig.WithRegion(cfg.Region)}
	if cfg.DynamoDBEndpoint != "" {
		// DynamoDB Local accepts any credentials.
		opts = append(opts, awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("dummy", "dummy", "")))
	}
	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background(), opts...)
	if err != nil {
		fatal("load aws config", err)
	}
	return Deps{Config: cfg, AWS: awsCfg, DynamoDB: repository.NewDynamoDBClient(awsCfg, cfg)}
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
