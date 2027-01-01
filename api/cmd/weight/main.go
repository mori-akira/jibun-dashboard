// Command weight is the Lambda for the Weight API (/api/v1/weights...).
//
// Build it as a binary named "bootstrap" for the provided.al2023 runtime:
//
//	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o dist/weight/bootstrap ./cmd/weight
package main

import (
	"github.com/mori-akira/jibun-dashboard/api/internal/app"
	"github.com/mori-akira/jibun-dashboard/api/internal/feature/weight"
)

func main() {
	app.StartLambda(weight.Mount)
}
