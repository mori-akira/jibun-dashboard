# E2E テストコード

## Playwright のインストール

※DevContainer から起動する場合は、自動インストールされるため対応不要

```sh
npx playwright install --with-deps chromium
```

## 依存関係のインストール

```sh
npm install
```

## OpenAPI 定義から API クライアントを自動生成

```sh
npm run generate:api
```

生成したコードは Git で管理しているため、OpenAPI 定義を変更したときだけ実行し、結果をコミットする（Java が必要）。

## 設定ファイル

ローカルで動作確認する場合、 `.env.example` をコピーし、 `.env` にローカルの設定を記述する。

## テストの実行

```sh
npm run test
```

## テストレポートの確認

```sh
npm run report
```

## コードジェネレータを起動

```sh
npm run codegen
```
