// Command sharedlink is the Lambda for the SharedLink API (/api/v1/shared-links...).
//
// Build it as a binary named "bootstrap" for the provided.al2023 runtime:
//
//	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o dist/sharedlink/bootstrap ./cmd/sharedlink
package main

import (
	"github.com/mori-akira/jibun-dashboard/api/internal/app"
	"github.com/mori-akira/jibun-dashboard/api/internal/feature/sharedlink"
)

func main() {
	app.StartLambda(sharedlink.Mount)
}
