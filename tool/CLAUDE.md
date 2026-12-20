# CLAUDE.md — tool

Go development utilities. Each tool is a standalone `go run .` command.

## Tools

### `dev-jwt/`
Generates a JWT for `api/cmd/local`, which reads the claims of the Bearer token without verifying it.
```sh
cd dev-jwt && go run .
```

### `payslip-data-generator/`
Generates random salary records and writes them as the salary examples of the OpenAPI spec
(`openapi/examples/salaries/`) and the front mock API (`front/public/mock-api/salaries*`).
Run it from its directory: the output paths are relative.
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
