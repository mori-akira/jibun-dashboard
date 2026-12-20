# CLAUDE.md — tool

Go development utilities. Each tool is a standalone `go run .` command.

## Tools

### `dev-jwt/`
Generates a JWT for `api/cmd/local`, which reads the claims of the Bearer token without verifying it.
```sh
cd dev-jwt && go run .
```

### `payslip-data-generator/`
Generates test payslip data and seeds it into a local DynamoDB (LocalStack).
Useful for populating salary records without uploading real PDFs.
```sh
cd payslip-data-generator && go run .
```

## Common Commands

```sh
# Run any tool
cd <tool-dir> && go run .

# Update dependencies
go mod tidy
```
