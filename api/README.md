# api

AWS Lambda (Go) で動作する Jibun Dashboard の REST API。
App Runner 上の `back/` (Kotlin / Spring Boot) からリソース単位で移行し、移行後に `back/` は削除した (Issue #97)。

## ディレクトリ構成

- `cmd/<リソース>/`: リソースごとの Lambda のエントリポイント
- `cmd/local/`: 全リソースをまとめて起動するローカル開発用の HTTP サーバー
- `internal/feature/<リソース>/`: リソースごとのハンドラとビジネスロジック
- `internal/openapi/`: oapi-codegen の生成コード。`*.gen.go` は手で編集しない
- `internal/repository/`: DynamoDB へのアクセス。テーブルごとに1ファイルで、全リソースから共有する
- `internal/storage/`: S3 へのアクセス。署名付き URL の発行と、ユーザーアセットのコピー・削除
- `internal/convert/`: DynamoDB のアイテムから API のモデルへの変換。複数のリソースで共有する
- `internal/queue/`: SQS へのメッセージ送信。給与OCRバッチと価格更新バッチへの依頼に使う
- `internal/testutil/`: ハンドラのテスト用ヘルパー (リクエスト検証付きのサーバー、リクエストの送信、レスポンスの比較)
- `internal/auth/`: JWT のクレームの取得
- `internal/apperror/`: アプリケーションのエラーと HTTP レスポンスへの変換
- `internal/middleware/`: 全リクエスト共通のミドルウェア。アクセスログとパニックからの復帰
- `internal/config/`: 環境変数からの設定の読み込みと、ロガーの設定
- `tools/`: go generate から使う開発用のコマンド。デプロイはしない
- `local/`: ローカル環境。Docker Compose、テーブル等を作る Terraform、シードデータ

リソースは OpenAPI のタグに対応する。
cardbook、file、financialasset、notification、qualification、resource、salary、setting、share、sharedlink、user、vocabulary、weight の13個。

## コード生成

生成コードはコミットする。OpenAPI のスペックを変えたら、次のコマンドで再生成する。
バンドルに Redocly CLI を使うので、Node.js が必要。

```sh
go generate ./internal/openapi
```

CI (`.github/workflows/ci-api.yaml`) でも再生成し、コミット済みの生成コードと差分があれば失敗する。

## ローカルでの起動

DynamoDB Local (ポート 8000) と LocalStack (S3・SQS、ポート 4566) を使う。Docker、Terraform、AWS CLI が必要。

```sh
# コンテナの起動、テーブル・バケット・キューの作成、シードデータの投入
./local/env.sh up
# 終了 (データは破棄される)
./local/env.sh down
```

テーブルの定義は `local/terraform/dynamodb_tables.tf` (`infra/main/dynamodb_tables.tf` へのシンボリックリンク) で本番と共有する。
dynamodb-admin (http://localhost:8001) でテーブルの中身を見られる。

全リソースを1つのサーバーとして、ポート 8081 で起動する。JWT は検証せず、Bearer トークンのクレームをそのまま読む。
トークンは `tool/dev-jwt` で作れる。

```sh
AWS_ACCESS_KEY_ID=dummy AWS_SECRET_ACCESS_KEY=dummy \
  DYNAMODB_ENDPOINT=http://localhost:8000 S3_ENDPOINT=http://localhost:4566 SQS_ENDPOINT=http://localhost:4566 \
  SALARY_OCR_QUEUE_URL=http://localhost:4566/000000000000/jibun-dashboard-local-salary-ocr-queue \
  FINANCIAL_ASSET_PRICE_QUEUE_URL=http://localhost:4566/000000000000/jibun-dashboard-local-financial-asset-price-update-queue \
  UPLOADS_BUCKET_NAME=jibun-dashboard-local-uploads-bucket \
  USER_ASSETS_BUCKET_NAME=jibun-dashboard-local-user-assets-bucket \
  go run ./cmd/local
curl http://localhost:8081/api/v1/share/<トークン>
```

## テスト

```sh
go test ./...
```

## デプロイ

リソースごとに Lambda `<APP_NAME>-<ENV_NAME>-api-<リソース>` がある。
Lambda 自体は `infra/main/modules/api-lambda` が仮のコードで作り、本物のコードは `cd.yaml` の `api` ジョブが、`cmd/` の全リソース (`local` を除く) をビルドしてデプロイする。
front と全リソースのデプロイが終わると `e2e-trigger` ジョブが EventBridge にイベントを1件送り、E2E (CodeBuild) を1度だけ起動する。

## 開発環境

Go 1.27.5 を使う。ホストで直接開発しても、devcontainer で開発してもよい。
ホストの Go、`go.mod`、devcontainer のイメージはバージョンを揃える。

devcontainer を使う場合は、VS Code で `api/` を開き、「Reopen in Container」を実行する。
devcontainer はリポジトリのルートをマウントするので、`../openapi` を参照できる。
