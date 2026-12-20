# api

AWS Lambda (Go) で動作する Jibun Dashboard の REST API。
App Runner 上の `back/` から、リソース単位で段階的に移行している (Issue #97)。

## 開発環境

Go 1.27.5 を使う。ホストで直接開発しても、devcontainer で開発してもよい。
ホストの Go、`go.mod`、devcontainer のイメージはバージョンを揃える。

devcontainer を使う場合は、VS Code で `api/` を開き、「Reopen in Container」を実行する。
devcontainer はリポジトリのルートをマウントするので、`../openapi` を参照できる。
