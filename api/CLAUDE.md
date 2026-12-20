# CLAUDE.md — api

Go implementation of the REST API, running on AWS Lambda behind API Gateway (HTTP API).
This module is replacing `back/` (Kotlin / Spring Boot on App Runner) resource by resource. See Issue #97.

## Policy

- Runtime: Lambda `provided.al2023` on arm64. Each Lambda is a binary named `bootstrap`.
- One Lambda per resource (share, qualifications, vocabularies, ...). All Lambdas live in this single Go module.
- Server stubs are generated from `openapi/openapi.yaml` with oapi-codegen (strict server mode). Never edit generated code.
- JWT is verified by the API Gateway JWT authorizer (Cognito). Handlers only read claims (`sub`, `email`) from the request context.
- Routes not yet migrated keep falling through to App Runner via `ANY /api/v1/{proxy+}`.

## Development

Go 1.27.5. Develop either on the host (Go installed under `~/.local/go`) or in the devcontainer (`.devcontainer/`).
Keep the host Go, `go.mod` and the devcontainer image on the same version.
The devcontainer mounts the repository root so that `../openapi` is reachable.
