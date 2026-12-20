# 開発用ユーティリティツール

## 使用方法

### 給与データ作成
OpenAPI のサンプル (`openapi/examples/salaries/`) と front のモック API (`front/public/mock-api/salaries*`) に書き出す
```
cd payslip-data-generator
go run .
```

### ローカルの API (api/cmd/local) 用の JWT 生成
```
cd dev-jwt
go run .
```
