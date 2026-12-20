// Package config loads the runtime configuration from environment variables.
package config

import (
	"log/slog"
	"os"
	"strings"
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

func parseLevel(s string) slog.Level {
	var level slog.Level
	if err := level.UnmarshalText([]byte(strings.ToUpper(s))); err != nil {
		return slog.LevelInfo
	}
	return level
}
