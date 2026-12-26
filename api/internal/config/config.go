// Package config loads the runtime configuration from environment variables.
package config

import (
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config is the runtime configuration shared by every Lambda and the local server.
type Config struct {
	// AppName and EnvName form the DynamoDB table names: "<AppName>-<EnvName>-<table>".
	AppName string
	EnvName string
	// Region is set by the Lambda runtime as AWS_REGION.
	Region string
	// DynamoDBEndpoint overrides the DynamoDB endpoint. Set it only for DynamoDB Local.
	DynamoDBEndpoint string
	// BasePath is the path prefix of every route, matching the API Gateway route "/api/v1/...".
	BasePath string
	LogLevel slog.Level

	// ShareBaseURL is the origin of the front, used to build the URL of a shared link.
	ShareBaseURL string
	// S3Endpoint overrides the S3 endpoint and uses path-style URLs. Set it only for LocalStack.
	S3Endpoint string
	// UploadsBucket receives files from the browser through presigned URLs.
	UploadsBucket       string
	UploadsURLExpiresIn time.Duration
	// UserAssetsBucket keeps the files that belong to a record (e.g. a qualification certificate).
	UserAssetsBucket       string
	UserAssetsURLExpiresIn time.Duration

	// SalaryOcrQueueURL is the SQS queue that the salary-ocr batch reads.
	SalaryOcrQueueURL string
	// FinancialAssetPriceQueueURL is the SQS queue that the financial-asset-price-update batch reads.
	FinancialAssetPriceQueueURL string
	// SQSEndpoint overrides the SQS endpoint. Set it only for LocalStack.
	SQSEndpoint string
}

// Load reads the configuration. Every value has a default for local development.
func Load() Config {
	return Config{
		AppName:          getenv("APP_NAME", "jibun-dashboard"),
		EnvName:          getenv("ENV_NAME", "local"),
		Region:           getenv("AWS_REGION", "ap-northeast-1"),
		DynamoDBEndpoint: os.Getenv("DYNAMODB_ENDPOINT"),
		BasePath:         getenv("API_BASE_PATH", "/api/v1"),
		LogLevel:         parseLevel(os.Getenv("LOG_LEVEL")),

		ShareBaseURL:           getenv("SHARE_BASE_URL", "http://localhost:3333"),
		S3Endpoint:             os.Getenv("S3_ENDPOINT"),
		UploadsBucket:          os.Getenv("UPLOADS_BUCKET_NAME"),
		UploadsURLExpiresIn:    seconds("UPLOADS_BUCKET_DEFAULT_EXPIRES_IN", 3600),
		UserAssetsBucket:       os.Getenv("USER_ASSETS_BUCKET_NAME"),
		UserAssetsURLExpiresIn: seconds("USER_ASSETS_BUCKET_DEFAULT_EXPIRES_IN", 3600),

		SalaryOcrQueueURL:           os.Getenv("SALARY_OCR_QUEUE_URL"),
		FinancialAssetPriceQueueURL: os.Getenv("FINANCIAL_ASSET_PRICE_QUEUE_URL"),
		SQSEndpoint:                 os.Getenv("SQS_ENDPOINT"),
	}
}

// TableName returns the full DynamoDB table name, e.g. "jibun-dashboard-dev-salaries".
func (c Config) TableName(table string) string {
	return c.AppName + "-" + c.EnvName + "-" + table
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// seconds reads a positive number of seconds. It falls back when the value is missing or invalid.
func seconds(key string, fallback int) time.Duration {
	n, err := strconv.Atoi(os.Getenv(key))
	if err != nil || n <= 0 {
		n = fallback
	}
	return time.Duration(n) * time.Second
}

func parseLevel(s string) slog.Level {
	var level slog.Level
	if err := level.UnmarshalText([]byte(strings.ToUpper(s))); err != nil {
		return slog.LevelInfo
	}
	return level
}
