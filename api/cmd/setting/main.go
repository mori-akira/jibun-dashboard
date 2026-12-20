// Command setting is the Lambda for the Setting API.
//
// Build it as a binary named "bootstrap" for the provided.al2023 runtime:
//
//	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o dist/setting/bootstrap ./cmd/setting
package main

import (
	"github.com/mori-akira/jibun-dashboard/api/internal/app"
	"github.com/mori-akira/jibun-dashboard/api/internal/feature/setting"
)

func main() {
	app.StartLambda(setting.Mount)
}
