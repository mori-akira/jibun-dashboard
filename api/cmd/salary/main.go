// Command salary is the Lambda for the Salary API (/api/v1/salaries...).
//
// Build it as a binary named "bootstrap" for the provided.al2023 runtime:
//
//	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o dist/salary/bootstrap ./cmd/salary
package main

import (
	"github.com/mori-akira/jibun-dashboard/api/internal/app"
	"github.com/mori-akira/jibun-dashboard/api/internal/feature/salary"
)

func main() {
	app.StartLambda(salary.Mount)
}
