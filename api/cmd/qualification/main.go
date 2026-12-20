// Command qualification is the Lambda for the Qualification API (/api/v1/qualifications...).
//
// Build it as a binary named "bootstrap" for the provided.al2023 runtime:
//
//	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o dist/qualification/bootstrap ./cmd/qualification
package main

import (
	"github.com/mori-akira/jibun-dashboard/api/internal/app"
	"github.com/mori-akira/jibun-dashboard/api/internal/feature/qualification"
)

func main() {
	app.StartLambda(qualification.Mount)
}
