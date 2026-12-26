// Command financialasset is the Lambda for the FinancialAsset API (/api/v1/financial-assets...).
//
// Build it as a binary named "bootstrap" for the provided.al2023 runtime:
//
//	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o dist/financialasset/bootstrap ./cmd/financialasset
package main

import (
	"github.com/mori-akira/jibun-dashboard/api/internal/app"
	"github.com/mori-akira/jibun-dashboard/api/internal/feature/financialasset"
)

func main() {
	app.StartLambda(financialasset.Mount)
}
