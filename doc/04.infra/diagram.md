## インフラ全体図

```mermaid
%%{init: {'flowchart': {'htmlLabels': false}} }%%
flowchart LR

  U["ユーザー<br>(ブラウザ)"]

  AGW["API Gateway v2<br>HTTP API"]

  S3_FRONT["S3 Static Website<br>Bucket: jibun-dashboard-frontend-bucket"]
  S3_UP["S3 Uploads Bucket<br>Bucket: jibun-dashboard-*-uploads-bucket"]

  subgraph COG["Cognito (IdP)"]
    CPool["User Pool"]
    CClient["User Pool Client"]
    CDomain["Hosted UI Domain<br>(app-env)"]
  end

  MUFG["三菱UFJアセット<br>ファンド情報API (外部)"]
  PUSH["ブラウザの配信サービス (外部)<br>Apple / Google / Mozilla / Microsoft"]

  subgraph API["API (Lambda)"]
    ARS["Lambda: api-&lt;resource&gt;<br>リソースごとに1つ"]
  end

  subgraph DDB["DynamoDB"]
    DDBU["User<br>users"]
    DDBC["Common<br>resources-i18n / settings / shared-links"]
    DDBS["Salary<br>salaries / salary-ocr-tasks"]
    DDBQ["Qualification<br>qualifications"]
    DDBV["Vocabulary<br>vocabularies / vocabulary-tags<br>vocabulary-quiz-histories / vocabulary-check-results"]
    DDBCB["Cardbook<br>cardbooks / cardbook-cards<br>cardbook-quiz-histories / cardbook-check-results"]
    DDBFA["Financial Asset<br>financial-asset-snapshots / financial-asset-securities<br>financial-asset-prices / financial-asset-price-tasks"]
    DDBW["Weight<br>weights / weight-goals"]
    DDBN["Notification<br>push-subscriptions"]
  end

  subgraph BATCH["Batch Processing"]
    Q_DLQ["SQS DLQ<br>salary-ocr-dlq"]
    Q_MAIN["SQS Queue<br>salary-ocr-queue"]
    L_SAL["Lambda: salary-ocr"]
    SCH_EXP["EventBridge Scheduler<br>cron: 00:00 JST"]
    L_EXP["Lambda: qualification-expiry-check"]
    SCH_VOCAB["EventBridge Scheduler<br>cron: 00:00 JST"]
    L_VOCAB["Lambda: vocabulary-check"]
    SCH_PRICE["EventBridge Scheduler<br>cron: 06:00 JST"]
    Q_PRICE_DLQ["SQS DLQ<br>financial-asset-price-update-dlq"]
    Q_PRICE["SQS Queue<br>financial-asset-price-update-queue"]
    L_PRICE["Lambda: financial-asset-price-update"]
    SCH_REM["EventBridge Scheduler<br>cron: 毎分"]
    L_REM["Lambda: weight-reminder"]
    Q_PUSH_DLQ["SQS DLQ<br>push-notification-dlq"]
    Q_PUSH["SQS Queue<br>push-notification-queue"]
    L_PUSH["Lambda: push-notification"]
    SSM_VAPID["SSM Parameter<br>VAPID 秘密鍵"]
    BED["Amazon Bedrock<br>(Claude)"]
  end

  %% ルーティング（リンクラベル無し）
  U --> AGW
  AGW --> S3_FRONT
  AGW --> ARS

  %% 認証フロー（概略）
  U --> CDomain
  CDomain --- CClient
  CClient --- CPool
  AGW --> CPool

  %% API 依存 (JWT は API Gateway が検証する)
  ARS --> CPool
  ARS --> DDBU
  ARS --> DDBC
  ARS --> DDBS
  ARS --> DDBQ
  ARS --> DDBV
  ARS --> DDBCB
  ARS --> DDBFA
  ARS --> DDBW
  ARS --> DDBN
  ARS --> S3_UP

  %% 給与OCRバッチフロー
  ARS --> Q_MAIN
  Q_MAIN --> L_SAL
  Q_DLQ -. DLQ .- Q_MAIN

  L_SAL --> S3_UP
  L_SAL --> DDBS
  L_SAL --> BED

  %% 資格期限確認バッチフロー
  SCH_EXP --> L_EXP
  L_EXP --> DDBQ

  %% ボキャブラリーチェックバッチフロー
  SCH_VOCAB --> L_VOCAB
  L_VOCAB --> DDBU
  L_VOCAB --> DDBV
  L_VOCAB --> BED

  %% 価格更新バッチフロー
  SCH_PRICE --> L_PRICE
  ARS --> Q_PRICE
  Q_PRICE --> L_PRICE
  Q_PRICE_DLQ -. DLQ .- Q_PRICE
  L_PRICE --> DDBFA
  L_PRICE --> MUFG

  %% 体重リマインダーとプッシュ通知のバッチフロー
  SCH_REM --> L_REM
  L_REM --> DDBC
  L_REM --> DDBW
  L_REM --> Q_PUSH
  Q_PUSH --> L_PUSH
  Q_PUSH_DLQ -. DLQ .- Q_PUSH
  L_PUSH --> DDBN
  L_PUSH --> SSM_VAPID
  L_PUSH --> PUSH
  PUSH --> U
```

## E2Eテスト

```mermaid
%%{init: {'flowchart': {'htmlLabels': false}} }%%
flowchart LR

  subgraph SRC["デプロイ完了イベント"]
    CD["GitHub Actions cd.yaml<br>e2e-trigger (front・api デプロイ後)"]
  end

  subgraph EV["EventBridge ルール"]
    EV_CD["Rule: CD Deployed<br>jibun-dashboard-e2e-cd-deployed"]
  end

  subgraph CB["CodeBuild Project<br>jibun-dashboard"]
    CB_PJT["aws_codebuild_project.this<br>Execute PlayWright"]
    SSM_E2E["SSM Parameter<br>/jibun-dashboard/e2e/password"]
    S3_ART["S3 Artifacts Bucket<br>jibun-dashboard-codebuild-artifacts"]
  end

  subgraph NOTIFY["失敗時通知"]
    EV_CB_FAIL["EventBridge Rule<br>jibun-dashboard-codebuild-failed"]
    SNS["SNS Topic<br>jibun-dashboard-codebuild-failed"]
    EMAIL["Alert Email<br>(var.e2e_alert_email)"]
  end

  %% トリガー: cd.yaml → CodeBuild
  CD --> EV_CD
  EV_CD --> CB_PJT

  %% CodeBuild 実行・依存
  SSM_E2E --> CB_PJT
  CB_PJT --> S3_ART

  %% 失敗時通知フロー
  CB_PJT --> EV_CB_FAIL
  EV_CB_FAIL --> SNS
  SNS --> EMAIL
```
