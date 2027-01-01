// Command local serves every migrated resource as one HTTP server for local development.
//
//	DYNAMODB_ENDPOINT=http://localhost:8000 go run ./cmd/local
//
// It does not verify JWTs: in AWS, the API Gateway JWT authorizer does that before the Lambda runs.
// It reads the claims of the Bearer token as they are, so a token from tool/dev-jwt works.
package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/mori-akira/jibun-dashboard/api/internal/app"
	"github.com/mori-akira/jibun-dashboard/api/internal/auth"
	"github.com/mori-akira/jibun-dashboard/api/internal/feature/cardbook"
	"github.com/mori-akira/jibun-dashboard/api/internal/feature/file"
	"github.com/mori-akira/jibun-dashboard/api/internal/feature/financialasset"
	"github.com/mori-akira/jibun-dashboard/api/internal/feature/notification"
	"github.com/mori-akira/jibun-dashboard/api/internal/feature/qualification"
	"github.com/mori-akira/jibun-dashboard/api/internal/feature/resource"
	"github.com/mori-akira/jibun-dashboard/api/internal/feature/salary"
	"github.com/mori-akira/jibun-dashboard/api/internal/feature/setting"
	"github.com/mori-akira/jibun-dashboard/api/internal/feature/share"
	"github.com/mori-akira/jibun-dashboard/api/internal/feature/sharedlink"
	"github.com/mori-akira/jibun-dashboard/api/internal/feature/user"
	"github.com/mori-akira/jibun-dashboard/api/internal/feature/vocabulary"
	"github.com/mori-akira/jibun-dashboard/api/internal/feature/weight"
)

func main() {
	deps := app.Init()
	h := app.Handler(deps, auth.UnverifiedBearer,
		cardbook.Mount,
		file.Mount,
		financialasset.Mount,
		notification.Mount,
		qualification.Mount,
		resource.Mount,
		salary.Mount,
		setting.Mount,
		share.Mount,
		sharedlink.Mount,
		user.Mount,
		vocabulary.Mount,
		weight.Mount,
	)

	addr := ":" + getenv("PORT", "8081")
	slog.Info("listening", "addr", addr, "basePath", deps.Config.BasePath)
	if err := http.ListenAndServe(addr, h); err != nil {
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
