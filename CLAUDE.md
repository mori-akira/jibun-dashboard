# CLAUDE.md

This file provides guidance to Claude Code when working with this repository.

## Project Overview

**Jibun Dashboard** — a personal-data management web app (salary records, qualifications, vocabulary, etc.).
Monorepo containing frontend, backend, batch jobs, infrastructure, and supporting tools.

## Directory Structure

```
/
├ doc/      — Design docs (Markdown + draw.io)
├ infra/    — AWS infrastructure (Terraform); CLAUDE.md: see infra/README.md
├ openapi/  — API contract (OpenAPI YAML split by path/schema); source of truth for front & api
├ front/    — Nuxt 4 / Vue 3 / TypeScript SPA (SSR off); see front/CLAUDE.md
├ api/      — Go REST API on AWS Lambda (one Lambda per resource); see api/CLAUDE.md
├ batch/    — Python AWS Lambda functions
│   ├ salary-ocr/               — OCR processing for payslip images
│   ├ vocabulary-check/         — Vocabulary quiz batch
│   ├ qualification-expiry-check/ — Qualification expiry notifications
│   ├ cardbook-check/           — Cardbook check batch
│   ├ financial-asset-price-update/ — Fund price update (daily and on request)
│   ├ push-notification/        — Send push notifications (Web Push) for the other features
│   └ weight-reminder/          — Remind users to record their weight
├ e2e/      — Playwright end-to-end tests (TypeScript)
└ tool/     — Go development utilities
    ├ dev-jwt/               — Generate a local JWT for api/cmd/local
    └ payslip-data-generator/ — Generate test payslip data
```

## OpenAPI-First Contract

`openapi/openapi.yaml` is the single source of truth for the API.

- **front**, **e2e**: generate the API client via `npm run generate:api` (OpenAPI Generator; needs Java)
- **api**: generates models & server interfaces via `go generate ./internal/openapi`
- Never edit generated files under `front/generated/api/`, `e2e/generated/api/` or `api/internal/openapi/*.gen.go`
- The generated code is committed. After changing the spec, regenerate in `front/`, `e2e/` and `api/` and commit the results; CI fails if they are out of date

## CI/CD

GitHub Actions workflows in `.github/workflows/`. Push triggers fire only on `main`.

| File | Trigger |
| --- | --- |
| `ci-front.yaml` | Push to front/** or openapi/** — fails if the committed generated code is out of date |
| `ci-e2e.yaml` | Push to e2e/** or openapi/** — type check only; fails if the committed generated code is out of date |
| `ci-api.yaml` | Push to api/** or openapi/** — fails if the committed generated code is out of date |
| `ci-batch.yaml` | Push to batch/** |
| `ci-infra.yaml` | Push to infra/** |
| `ci-openapi.yaml` | Push to openapi/** — also regenerates the API doc (Markdown, `doc/05.interface-api/`) and pushes it to main as an "Automatically Generated" commit |
| `govulncheck.yaml` | Weekly (Monday 09:07 JST) or manual — checks `api/` and `tool/` for known Go vulnerabilities; fails if the code calls a vulnerable function |
| `cd.yaml` | Push to infra/**, openapi/**, front/**, api/** or batch/** — deploys to the dev environment |

`cd.yaml` deploys each `api/` resource to its Lambda `<app>-<env>-api-<resource>` (created by `infra/main/modules/api-lambda`). The E2E tests started by its `e2e-trigger` job verify the deployment.

## Per-Module Details

For module-specific commands, architecture, and conventions, see:
- [api/CLAUDE.md](api/CLAUDE.md)
- [front/CLAUDE.md](front/CLAUDE.md)
