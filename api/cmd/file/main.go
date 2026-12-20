// Command file is the Lambda for the File API (/api/v1/files/...).
//
// Build it as a binary named "bootstrap" for the provided.al2023 runtime:
//
//	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o dist/file/bootstrap ./cmd/file
package main

import (
	"github.com/mori-akira/jibun-dashboard/api/internal/app"
	"github.com/mori-akira/jibun-dashboard/api/internal/feature/file"
)

func main() {
	app.StartLambda(file.Mount)
}
