// Command vocabulary is the Lambda for the Vocabulary API (/api/v1/vocabularies, /vocabulary-tags, ...).
//
// Build it as a binary named "bootstrap" for the provided.al2023 runtime:
//
//	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o dist/vocabulary/bootstrap ./cmd/vocabulary
package main

import (
	"github.com/mori-akira/jibun-dashboard/api/internal/app"
	"github.com/mori-akira/jibun-dashboard/api/internal/feature/vocabulary"
)

func main() {
	app.StartLambda(vocabulary.Mount)
}
