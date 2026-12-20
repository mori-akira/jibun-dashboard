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
├ openapi/  — API contract (OpenAPI YAML split by path/schema); source of truth for front & back
├ front/    — Nuxt 4 / Vue 3 / TypeScript SPA (SSR off); see front/CLAUDE.md
├ back/     — Kotlin / Spring Boot 4 REST API; see back/CLAUDE.md
├ api/      — Go REST API on AWS Lambda, replacing back/ resource by resource (Issue #97); see api/CLAUDE.md
├ batch/    — Python AWS Lambda functions
│   ├ salary-ocr/               — OCR processing for payslip images
│   ├ vocabulary-check/         — Vocabulary quiz batch
│   ├ qualification-expiry-check/ — Qualification expiry notifications
│   └ apprunner-ops/            — AppRunner start/stop operations
├ e2e/      — Playwright end-to-end tests (TypeScript)
└ tool/     — Go development utilities
    ├ dev-jwt/               — Generate local JWT for back development
    ├ payslip-data-generator/ — Generate test payslip data
    └ llmmd/                 — Aggregate source files for LLM prompts
```

## OpenAPI-First Contract

`openapi/openapi.yaml` is the single source of truth for the API.

- **back**: auto-generates API interfaces & models via `./gradlew openApiGenerate`
- **front**: auto-generates API client via `npm run generate:api`
- **e2e**: auto-generates API client via `npm run generate:api`
- **api**: generates models & server interfaces via `go generate ./internal/openapi` (generated code is committed)
- Never edit generated files under `back/build/generated/` or `front/generated/api/`
- After changing the spec, regenerate in `back/`, `front/` and `api/`

## CI/CD

GitHub Actions workflows in `.github/workflows/`. Push triggers fire only on `main`.

| File | Trigger |
| --- | --- |
| `ci-back.yaml` | Push to back/** |
| `ci-front.yaml` | Push to front/** |
| `ci-api.yaml` | Push to api/** or openapi/** — fails if the committed generated code is out of date |
| `ci-batch.yaml` | Push to batch/** |
| `ci-infra.yaml` | Push to infra/** |
| `ci-openapi.yaml` | Push to openapi/** — also regenerates the API doc and pushes it to main as an "Automatically Generated" commit |
| `cd.yaml` | Push to infra/**, openapi/**, front/**, back/**, api/** or batch/** — deploys to the dev environment |
| `dependency-submission-back.yaml` | Push to back Gradle build files / manual |
| `rebuild-back-image.yaml` | Weekly (Mon 09:00 JST) / manual — rebuilds the back image to pick up base image patches |

`cd.yaml` deploys each `api/` resource to its Lambda `<app>-<env>-api-<resource>` (created by `infra/main/modules/api-lambda`). The E2E tests started by its `e2e-trigger` job verify the deployment.

## Per-Module Details

For module-specific commands, architecture, and conventions, see:
- [back/CLAUDE.md](back/CLAUDE.md)
- [api/CLAUDE.md](api/CLAUDE.md)
- [front/CLAUDE.md](front/CLAUDE.md)
