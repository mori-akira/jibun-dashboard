// Command cardbook is the Lambda for the Cardbook API (/api/v1/cardbooks, /cardbook-quiz-histories, ...).
//
// Build it as a binary named "bootstrap" for the provided.al2023 runtime:
//
//	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o dist/cardbook/bootstrap ./cmd/cardbook
package main

import (
	"github.com/mori-akira/jibun-dashboard/api/internal/app"
	"github.com/mori-akira/jibun-dashboard/api/internal/feature/cardbook"
)

func main() {
	app.StartLambda(cardbook.Mount)
}
