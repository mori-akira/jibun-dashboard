# CLAUDE.md — openapi

OpenAPI 3.0 spec — the single source of truth for the API contract between `front/` and `api/`.

## Structure

```
openapi.yaml        # Root spec (references paths/ and schemas/ via $ref)
paths/              # One file per resource group
  files/
  financial-assets/
  notifications/
  qualifications/
  resources/
  salaries/
  settings/
  share/
  shared-links/
  users/
  vocabularies/
  vocabulary-check-results/
  vocabulary-quiz-histories/
  vocabulary-tags/
  weight-goals/
  weights/
schemas/            # Reusable schema objects
  common/           # Schemas shared across resources (e.g. enums)
  error/
  file/
  financial-asset/
  notification/
  qualification/
  resource/
  salary/
  setting/
  shared-link/
  user/
  vocabulary/
  weight/
```

## How Consumers Use This Spec

| Consumer | Command | Output |
| --- | --- | --- |
| `front/` | `npm run generate:api` | `front/generated/api/` — TypeScript API client |
| `e2e/` | `npm run generate:api` | `e2e/generated/api/` — TypeScript API client |
| `api/` | `go generate ./internal/openapi` | `api/internal/openapi/` — Go models & strict server per tag |

**The generated code is committed. After editing the spec, regenerate in all consumers and commit the results.**

## Viewing

Open `openapi.yaml` in VSCode → `Alt + Shift + P` (Swagger Viewer).

## Conventions

- Add new endpoints by creating a file under `paths/<resource>/` and `$ref`-ing it from `openapi.yaml`.
- Add new models under `schemas/<model>/` and `$ref`-ing them from path files.
- Security: all endpoints use `CognitoJwtAuth` by default (defined at the root level).

## Schema Design: `*Base` vs `*Request`

schemas は paths から独立したレイヤーとして定義する。

- **`*Base`**: リソースの基本フィールドを定義するスキーマ。POST/PUT の requestBody に直接使用する。
- **`*Id`**: 作成・更新レスポンスで返す ID のみのスキーマ。
- **`*`** (サフィックスなし): `*Id` + `*Base` + タイムスタンプ等を `allOf` で合成した完全なレスポンススキーマ。

**`*Request` スキーマは作らない。** requestBody には `*Base` を直接 `$ref` する。  
リクエストにレスポンスと異なるフィールドが必要な場合（例: レスポンスは `tags: VocabularyTag[]`、リクエストは `tagIds: UUID[]`）は、paths ファイル内で `allOf: [*Base, { properties: { ... } }]` として inline で定義する。

## Enum

新しく enum を定義するときは、プロパティにインラインで書かず、名前付きのスキーマとして `schemas/` に切り出して `$ref` する。

インラインの enum は、`allOf` で合成するスキーマごとに別の型として生成される（例: Kotlin の `Qualification.Rank` と `QualificationBase.Rank`）。
さらに Go (oapi-codegen) は enum の型名を「親スキーマ名 + プロパティ名」で自動生成するため、既存のスキーマ名と衝突して生成に失敗することがある。
既存のインラインの enum は順次切り出す。複数のリソースで共有する enum は `schemas/common/` に置く（例: `CheckResultStatusValue`）。
