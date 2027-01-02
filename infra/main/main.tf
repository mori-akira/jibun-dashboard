data "aws_caller_identity" "current" {}

module "application" {
  source = "./modules/application"
}

module "frontend" {
  source               = "./modules/frontend"
  application_tag      = module.application.application_tag
  frontend_bucket_name = "${var.app_name}-frontend-bucket"
}

module "uploads" {
  source          = "./modules/uploads"
  bucket_name     = "${var.app_name}-${var.env_name}-uploads-bucket"
  application_tag = module.application.application_tag
  allowed_origins = [var.api_gateway_origin]
}

module "user_assets" {
  source          = "./modules/user-assets"
  bucket_name     = "${var.app_name}-${var.env_name}-user-assets-bucket"
  application_tag = module.application.application_tag
  allowed_origins = [var.api_gateway_origin]
}

module "cognito" {
  source               = "./modules/cognito"
  region               = var.region
  application_tag      = module.application.application_tag
  domain_name          = "${var.app_name}-${var.env_name}"
  cognito_callback_url = var.cognito_callback_url
  cognito_logout_url   = var.cognito_logout_url
}

module "dynamodb" {
  source   = "./modules/dynamodb"
  for_each = local.dynamodb_specs

  application_tag          = module.application.application_tag
  table_name               = each.value.table_name
  hash_key                 = each.value.hash_key
  sort_key                 = try(each.value.sort_key, null)
  global_secondary_indexes = try(each.value.gsi, [])
  local_secondary_indexes  = try(each.value.lsi, [])
}

# Bedrock のモデル。バッチの権限と環境変数に使う
locals {
  bedrock_models = {
    sonnet = {
      inference_profile_id = "global.anthropic.claude-sonnet-4-6"
      foundation_model_id  = "anthropic.claude-sonnet-4-6"
    }
    haiku = {
      inference_profile_id = "global.anthropic.claude-haiku-4-5-20251001-v1:0"
      foundation_model_id  = "anthropic.claude-haiku-4-5-20251001-v1:0"
    }
  }
}

# 給与明細の画像を OCR する。api の Salary が OCR タスクをキューに送る
module "batch_salary_ocr" {
  source          = "./modules/batch-lambda"
  application_tag = module.application.application_tag
  app_name        = var.app_name
  env_name        = var.env_name
  batch_name      = "salary-ocr"

  lambda_timeout_seconds = 300
  lambda_memory_size     = 1024
  sqs_queue              = {}

  environment_variables = {
    UPLOADS_BUCKET_NAME         = module.uploads.bucket_name
    SALARIES_TABLE_NAME         = module.dynamodb["salaries"].table_name
    SALARY_OCR_TASKS_TABLE_NAME = module.dynamodb["salary_ocr_tasks"].table_name
    BEDROCK_MODEL_ID            = local.bedrock_models.sonnet.inference_profile_id
    BEDROCK_OCR_MAX_ATTEMPTS    = "3"
  }
  policy_statements = [
    {
      sid       = "ReadUploads"
      actions   = ["s3:GetObject"]
      resources = ["${module.uploads.bucket_arn}/*"]
    },
    {
      sid     = "UpdateSalaryTables"
      actions = ["dynamodb:GetItem", "dynamodb:PutItem", "dynamodb:UpdateItem"]
      resources = [
        module.dynamodb["salaries"].table_arn,
        module.dynamodb["salary_ocr_tasks"].table_arn,
      ]
    },
    {
      sid     = "InvokeBedrock"
      actions = ["bedrock:InvokeModel"]
      resources = [
        "arn:aws:bedrock:*::foundation-model/${local.bedrock_models.sonnet.foundation_model_id}",
        "arn:aws:bedrock:*:*:inference-profile/${local.bedrock_models.sonnet.inference_profile_id}",
      ]
    },
  ]
}

# キューとその DLQ を、作り直さずにモジュールの中へ移す
moved {
  from = module.batch_salary_ocr.aws_sqs_queue.salary_ocr_queue
  to   = module.batch_salary_ocr.aws_sqs_queue.this[0]
}

moved {
  from = module.batch_salary_ocr.aws_sqs_queue.salary_ocr_dlq
  to   = module.batch_salary_ocr.aws_sqs_queue.dlq[0]
}

# 有効期限を過ぎた資格の状態を、期限切れにする
module "batch_qualification_expiry_check" {
  source          = "./modules/batch-lambda"
  application_tag = module.application.application_tag
  app_name        = var.app_name
  env_name        = var.env_name
  batch_name      = "qualification-expiry-check"

  schedule = {
    expression  = "cron(0 0 * * ? *)"
    description = "Check qualification expiry dates and update status to expired at 00:00 daily"
  }

  environment_variables = {
    QUALIFICATIONS_TABLE_NAME = module.dynamodb["qualifications"].table_name
  }
  policy_statements = [
    {
      sid       = "UpdateQualifications"
      actions   = ["dynamodb:Scan", "dynamodb:UpdateItem"]
      resources = [module.dynamodb["qualifications"].table_arn]
    },
  ]
}

# ボキャブラリーの内容を Bedrock で確認し、結果を保存する
module "batch_vocabulary_check" {
  source          = "./modules/batch-lambda"
  application_tag = module.application.application_tag
  app_name        = var.app_name
  env_name        = var.env_name
  batch_name      = "vocabulary-check"

  lambda_timeout_seconds = 900
  lambda_memory_size     = 512
  schedule = {
    expression  = "cron(0 0 * * ? *)"
    description = "Check vocabularies for issues and generate reports at 00:00 daily"
  }

  environment_variables = {
    USERS_TABLE_NAME                    = module.dynamodb["users"].table_name
    VOCABULARIES_TABLE_NAME             = module.dynamodb["vocabularies"].table_name
    VOCABULARY_TAGS_TABLE_NAME          = module.dynamodb["vocabulary_tags"].table_name
    VOCABULARY_CHECK_RESULTS_TABLE_NAME = module.dynamodb["vocabulary_check_results"].table_name
    BEDROCK_MODEL_ID                    = local.bedrock_models.haiku.inference_profile_id
  }
  policy_statements = [
    {
      sid       = "ScanUsers"
      actions   = ["dynamodb:Scan"]
      resources = [module.dynamodb["users"].table_arn]
    },
    {
      sid     = "ReadVocabularies"
      actions = ["dynamodb:Query"]
      resources = [
        module.dynamodb["vocabularies"].table_arn,
        "${module.dynamodb["vocabularies"].table_arn}/index/*",
        module.dynamodb["vocabulary_tags"].table_arn,
        "${module.dynamodb["vocabulary_tags"].table_arn}/index/*",
      ]
    },
    {
      sid     = "ReadWriteCheckResults"
      actions = ["dynamodb:GetItem", "dynamodb:PutItem", "dynamodb:Query"]
      resources = [
        module.dynamodb["vocabulary_check_results"].table_arn,
        "${module.dynamodb["vocabulary_check_results"].table_arn}/index/*",
      ]
    },
    {
      sid     = "InvokeBedrock"
      actions = ["bedrock:InvokeModel"]
      resources = [
        "arn:aws:bedrock:*::foundation-model/${local.bedrock_models.haiku.foundation_model_id}",
        "arn:aws:bedrock:*:*:inference-profile/${local.bedrock_models.haiku.inference_profile_id}",
      ]
    },
  ]
}

# カードの内容を Bedrock で確認し、結果を保存する
module "batch_cardbook_check" {
  source          = "./modules/batch-lambda"
  application_tag = module.application.application_tag
  app_name        = var.app_name
  env_name        = var.env_name
  batch_name      = "cardbook-check"

  lambda_timeout_seconds = 900
  lambda_memory_size     = 512
  schedule = {
    expression  = "cron(30 0 * * ? *)"
    description = "Check cardbook cards for issues and generate reports at 00:30 daily"
  }

  environment_variables = {
    USERS_TABLE_NAME                  = module.dynamodb["users"].table_name
    CARDBOOK_CARDS_TABLE_NAME         = module.dynamodb["cardbook_cards"].table_name
    CARDBOOK_CHECK_RESULTS_TABLE_NAME = module.dynamodb["cardbook_check_results"].table_name
    BEDROCK_MODEL_ID                  = local.bedrock_models.haiku.inference_profile_id
  }
  policy_statements = [
    {
      sid       = "ScanUsers"
      actions   = ["dynamodb:Scan"]
      resources = [module.dynamodb["users"].table_arn]
    },
    {
      sid     = "ReadCardbookCards"
      actions = ["dynamodb:Query"]
      resources = [
        module.dynamodb["cardbook_cards"].table_arn,
        "${module.dynamodb["cardbook_cards"].table_arn}/index/*",
      ]
    },
    {
      sid     = "ReadWriteCheckResults"
      actions = ["dynamodb:GetItem", "dynamodb:PutItem", "dynamodb:Query"]
      resources = [
        module.dynamodb["cardbook_check_results"].table_arn,
        "${module.dynamodb["cardbook_check_results"].table_arn}/index/*",
      ]
    },
    {
      sid     = "InvokeBedrock"
      actions = ["bedrock:InvokeModel"]
      resources = [
        "arn:aws:bedrock:*::foundation-model/${local.bedrock_models.haiku.foundation_model_id}",
        "arn:aws:bedrock:*:*:inference-profile/${local.bedrock_models.haiku.inference_profile_id}",
      ]
    },
  ]
}

# 三菱UFJアセットの API から基準価額を取得し、eMAXIS の価格を更新する。
# 毎日の定期実行と、画面からの依頼 (API が SQS に送る) の両方で動く。
# API の利用規約に、提供が深夜や早朝まで遅れる場合があるとあるので、定期実行は早朝にする
module "batch_financial_asset_price_update" {
  source          = "./modules/batch-lambda"
  application_tag = module.application.application_tag
  app_name        = var.app_name
  env_name        = var.env_name
  batch_name      = "financial-asset-price-update"

  lambda_timeout_seconds = 60
  sqs_queue              = {}
  schedule = {
    expression  = "cron(0 6 * * ? *)"
    description = "Update the prices of eMAXIS funds at 06:00 daily"
  }

  environment_variables = {
    FINANCIAL_ASSET_SECURITIES_TABLE_NAME  = module.dynamodb["financial_asset_securities"].table_name
    FINANCIAL_ASSET_PRICES_TABLE_NAME      = module.dynamodb["financial_asset_prices"].table_name
    FINANCIAL_ASSET_PRICE_TASKS_TABLE_NAME = module.dynamodb["financial_asset_price_tasks"].table_name
  }
  policy_statements = [
    {
      sid       = "ReadLinkSecurities"
      actions   = ["dynamodb:Scan", "dynamodb:Query", "dynamodb:UpdateItem"]
      resources = [module.dynamodb["financial_asset_securities"].table_arn]
    },
    {
      sid       = "SavePrices"
      actions   = ["dynamodb:PutItem"]
      resources = [module.dynamodb["financial_asset_prices"].table_arn]
    },
    {
      sid       = "UpdateTasks"
      actions   = ["dynamodb:UpdateItem"]
      resources = [module.dynamodb["financial_asset_price_tasks"].table_arn]
    },
  ]
}

# プッシュ通知 (Web Push) の送信者を示す VAPID の秘密鍵。公開鍵は front のビルドに渡す。
# 値は state に残さない。鍵を替えるときは value_wo_version を上げる (全端末で購読のやり直しが要る)
resource "aws_ssm_parameter" "vapid_private_key" {
  name             = "/${var.app_name}/${var.env_name}/push-notification/vapid-private-key"
  description      = "プッシュ通知の VAPID 秘密鍵"
  type             = "SecureString"
  value_wo         = var.vapid_private_key
  value_wo_version = 1
  tags             = module.application.application_tag
}

# キューのメッセージ (宛先のユーザー・件名・本文・開く画面) を、そのユーザーの全端末にプッシュ通知で送る。
# 通知を出したい機能は、このキューに送る。無効になった購読は消す
module "batch_push_notification" {
  source          = "./modules/batch-lambda"
  application_tag = module.application.application_tag
  app_name        = var.app_name
  env_name        = var.env_name
  batch_name      = "push-notification"

  lambda_timeout_seconds = 60
  sqs_queue              = {}

  environment_variables = {
    PUSH_SUBSCRIPTIONS_TABLE_NAME    = module.dynamodb["push_subscriptions"].table_name
    VAPID_PRIVATE_KEY_PARAMETER_NAME = aws_ssm_parameter.vapid_private_key.name
    # 配信サービスに伝える送信者の連絡先。メールアドレスを渡さないよう、アプリの URL にする
    VAPID_SUBJECT = var.api_gateway_origin
  }
  policy_statements = [
    {
      sid       = "ReadDeleteSubscriptions"
      actions   = ["dynamodb:Query", "dynamodb:DeleteItem"]
      resources = [module.dynamodb["push_subscriptions"].table_arn]
    },
    {
      sid       = "ReadVapidPrivateKey"
      actions   = ["ssm:GetParameter"]
      resources = [aws_ssm_parameter.vapid_private_key.arn]
    },
  ]
}

# 設定した時刻に、その日の体重が未記録のユーザーへ通知する。時刻は1分単位で設定できるので、毎分動かす
module "batch_weight_reminder" {
  source          = "./modules/batch-lambda"
  application_tag = module.application.application_tag
  app_name        = var.app_name
  env_name        = var.env_name
  batch_name      = "weight-reminder"

  lambda_timeout_seconds = 60
  schedule = {
    expression  = "cron(* * * * ? *)"
    description = "Remind users to record their weight at the times they set"
    # 起動が遅れても設定時刻を逃さないよう、予定の時刻を渡す。jsonencode は < と > を置き換えるので使わない
    input = "{\"scheduledTime\":\"<aws.scheduler.scheduled-time>\"}"
  }

  environment_variables = {
    SETTINGS_TABLE_NAME         = module.dynamodb["settings"].table_name
    WEIGHTS_TABLE_NAME          = module.dynamodb["weights"].table_name
    PUSH_NOTIFICATION_QUEUE_URL = module.batch_push_notification.sqs_queue_url
  }
  policy_statements = [
    {
      sid       = "ReadReminderTimes"
      actions   = ["dynamodb:Scan"]
      resources = [module.dynamodb["settings"].table_arn]
    },
    {
      sid       = "ReadWeights"
      actions   = ["dynamodb:GetItem"]
      resources = [module.dynamodb["weights"].table_arn]
    },
    {
      sid       = "SendPushNotificationQueue"
      actions   = ["sqs:SendMessage"]
      resources = [module.batch_push_notification.sqs_queue_arn]
    },
  ]
}

module "api_share" {
  source          = "./modules/api-lambda"
  application_tag = module.application.application_tag
  app_name        = var.app_name
  env_name        = var.env_name
  resource_name   = "share"

  dynamodb_actions = [
    "dynamodb:GetItem",
    "dynamodb:Query",
    "dynamodb:BatchGetItem",
  ]
  dynamodb_table_arns = [
    module.dynamodb["shared_links"].table_arn,
    module.dynamodb["settings"].table_arn,
    module.dynamodb["salaries"].table_arn,
    module.dynamodb["financial_asset_snapshots"].table_arn,
    module.dynamodb["financial_asset_securities"].table_arn,
    module.dynamodb["financial_asset_prices"].table_arn,
    module.dynamodb["qualifications"].table_arn,
    module.dynamodb["vocabularies"].table_arn,
    module.dynamodb["vocabulary_tags"].table_arn,
  ]
}

module "api_setting" {
  source          = "./modules/api-lambda"
  application_tag = module.application.application_tag
  app_name        = var.app_name
  env_name        = var.env_name
  resource_name   = "setting"

  dynamodb_actions = [
    "dynamodb:GetItem",
    "dynamodb:PutItem",
  ]
  dynamodb_table_arns = [
    module.dynamodb["settings"].table_arn,
  ]
}

module "api_resource" {
  source          = "./modules/api-lambda"
  application_tag = module.application.application_tag
  app_name        = var.app_name
  env_name        = var.env_name
  resource_name   = "resource"

  dynamodb_actions = [
    "dynamodb:Query",
  ]
  dynamodb_table_arns = [
    module.dynamodb["resources_i18n"].table_arn,
  ]
}

# Cognito の API (GetUser, UpdateUserAttributes, ChangePassword) はユーザーのアクセストークンで呼ぶので、
# IAM の権限は要らない
module "api_user" {
  source          = "./modules/api-lambda"
  application_tag = module.application.application_tag
  app_name        = var.app_name
  env_name        = var.env_name
  resource_name   = "user"

  dynamodb_actions = [
    "dynamodb:GetItem",
    "dynamodb:PutItem",
  ]
  dynamodb_table_arns = [
    module.dynamodb["users"].table_arn,
  ]
}

module "api_sharedlink" {
  source          = "./modules/api-lambda"
  application_tag = module.application.application_tag
  app_name        = var.app_name
  env_name        = var.env_name
  resource_name   = "sharedlink"

  environment_variables = {
    SHARE_BASE_URL = var.api_gateway_origin
  }
  dynamodb_actions = [
    "dynamodb:GetItem",
    "dynamodb:Query",
    "dynamodb:PutItem",
    "dynamodb:DeleteItem",
  ]
  dynamodb_table_arns = [
    module.dynamodb["shared_links"].table_arn,
  ]
}

# 証明書ファイルを uploads バケットから user-assets バケットへコピーし、差し替え・削除で消す
module "api_qualification" {
  source          = "./modules/api-lambda"
  application_tag = module.application.application_tag
  app_name        = var.app_name
  env_name        = var.env_name
  resource_name   = "qualification"

  environment_variables = {
    UPLOADS_BUCKET_NAME     = module.uploads.bucket_name
    USER_ASSETS_BUCKET_NAME = module.user_assets.bucket_name
  }
  dynamodb_actions = [
    "dynamodb:GetItem",
    "dynamodb:Query",
    "dynamodb:PutItem",
    "dynamodb:DeleteItem",
  ]
  dynamodb_table_arns = [
    module.dynamodb["qualifications"].table_arn,
  ]
  policy_statements = [
    {
      sid       = "ReadUploads"
      actions   = ["s3:GetObject"]
      resources = ["${module.uploads.bucket_arn}/*"]
    },
    {
      sid       = "WriteUserAssets"
      actions   = ["s3:PutObject", "s3:DeleteObject"]
      resources = ["${module.user_assets.bucket_arn}/*"]
    },
  ]
}

# 署名付き URL を発行するだけで、DynamoDB は使わない。
# URL でのアップロード・ダウンロードは、発行した Lambda の権限で許可される
module "api_file" {
  source          = "./modules/api-lambda"
  application_tag = module.application.application_tag
  app_name        = var.app_name
  env_name        = var.env_name
  resource_name   = "file"

  environment_variables = {
    UPLOADS_BUCKET_NAME     = module.uploads.bucket_name
    USER_ASSETS_BUCKET_NAME = module.user_assets.bucket_name
  }
  policy_statements = [
    {
      sid       = "PutUploads"
      actions   = ["s3:PutObject"]
      resources = ["${module.uploads.bucket_arn}/*"]
    },
    {
      sid       = "GetUserAssets"
      actions   = ["s3:GetObject"]
      resources = ["${module.user_assets.bucket_arn}/*"]
    },
  ]
}

# OCR タスクを登録し、給与OCRバッチの SQS キューに送る
module "api_salary" {
  source          = "./modules/api-lambda"
  application_tag = module.application.application_tag
  app_name        = var.app_name
  env_name        = var.env_name
  resource_name   = "salary"

  environment_variables = {
    SALARY_OCR_QUEUE_URL = module.batch_salary_ocr.sqs_queue_url
  }
  dynamodb_actions = [
    "dynamodb:GetItem",
    "dynamodb:Query",
    "dynamodb:PutItem",
    "dynamodb:DeleteItem",
  ]
  dynamodb_table_arns = [
    module.dynamodb["salaries"].table_arn,
    module.dynamodb["salary_ocr_tasks"].table_arn,
  ]
  policy_statements = [
    {
      sid       = "SendSalaryOcrQueue"
      actions   = ["sqs:SendMessage"]
      resources = [module.batch_salary_ocr.sqs_queue_arn]
    },
  ]
}

module "api_vocabulary" {
  source          = "./modules/api-lambda"
  application_tag = module.application.application_tag
  app_name        = var.app_name
  env_name        = var.env_name
  resource_name   = "vocabulary"

  dynamodb_actions = [
    "dynamodb:GetItem",
    "dynamodb:BatchGetItem",
    "dynamodb:Query",
    "dynamodb:PutItem",
    "dynamodb:UpdateItem",
    "dynamodb:DeleteItem",
  ]
  dynamodb_table_arns = [
    module.dynamodb["vocabularies"].table_arn,
    module.dynamodb["vocabulary_tags"].table_arn,
    module.dynamodb["vocabulary_quiz_histories"].table_arn,
    module.dynamodb["vocabulary_check_results"].table_arn,
  ]
}

module "api_cardbook" {
  source          = "./modules/api-lambda"
  application_tag = module.application.application_tag
  app_name        = var.app_name
  env_name        = var.env_name
  resource_name   = "cardbook"

  dynamodb_actions = [
    "dynamodb:GetItem",
    "dynamodb:Query",
    "dynamodb:PutItem",
    "dynamodb:UpdateItem",
    "dynamodb:DeleteItem",
  ]
  dynamodb_table_arns = [
    module.dynamodb["cardbooks"].table_arn,
    module.dynamodb["cardbook_cards"].table_arn,
    module.dynamodb["cardbook_quiz_histories"].table_arn,
    module.dynamodb["cardbook_check_results"].table_arn,
  ]
}

# 価格更新タスクを登録し、価格更新バッチの SQS キューに送る
module "api_financialasset" {
  source          = "./modules/api-lambda"
  application_tag = module.application.application_tag
  app_name        = var.app_name
  env_name        = var.env_name
  resource_name   = "financialasset"

  environment_variables = {
    FINANCIAL_ASSET_PRICE_QUEUE_URL = module.batch_financial_asset_price_update.sqs_queue_url
  }
  dynamodb_actions = [
    "dynamodb:GetItem",
    "dynamodb:Query",
    "dynamodb:PutItem",
    "dynamodb:UpdateItem",
    "dynamodb:DeleteItem",
  ]
  dynamodb_table_arns = [
    module.dynamodb["financial_asset_snapshots"].table_arn,
    module.dynamodb["financial_asset_securities"].table_arn,
    module.dynamodb["financial_asset_prices"].table_arn,
    module.dynamodb["financial_asset_price_tasks"].table_arn,
  ]
  policy_statements = [
    {
      sid       = "SendPriceUpdateQueue"
      actions   = ["sqs:SendMessage"]
      resources = [module.batch_financial_asset_price_update.sqs_queue_arn]
    },
  ]
}

module "api_weight" {
  source          = "./modules/api-lambda"
  application_tag = module.application.application_tag
  app_name        = var.app_name
  env_name        = var.env_name
  resource_name   = "weight"

  dynamodb_actions = [
    "dynamodb:GetItem",
    "dynamodb:Query",
    "dynamodb:PutItem",
    "dynamodb:DeleteItem",
  ]
  dynamodb_table_arns = [
    module.dynamodb["weights"].table_arn,
    module.dynamodb["weight_goals"].table_arn,
  ]
}

module "api_notification" {
  source          = "./modules/api-lambda"
  application_tag = module.application.application_tag
  app_name        = var.app_name
  env_name        = var.env_name
  resource_name   = "notification"

  dynamodb_actions = [
    "dynamodb:GetItem",
    "dynamodb:PutItem",
    "dynamodb:DeleteItem",
  ]
  dynamodb_table_arns = [
    module.dynamodb["push_subscriptions"].table_arn,
  ]
}

module "apigateway" {
  source               = "./modules/apigateway"
  region               = var.region
  application_tag      = module.application.application_tag
  frontend_bucket_name = module.frontend.bucket_name
  user_pool_id         = module.cognito.user_pool_id
  user_pool_client_id  = module.cognito.user_pool_client_id

  lambda_routes = {
    share = {
      function_name = module.api_share.function_name
      invoke_arn    = module.api_share.invoke_arn
      route_keys    = ["GET /api/v1/share/{proxy+}"]
      authorization = "NONE"
    }
    setting = {
      function_name = module.api_setting.function_name
      invoke_arn    = module.api_setting.invoke_arn
      route_keys    = ["GET /api/v1/settings", "PUT /api/v1/settings"]
      authorization = "JWT"
    }
    resource = {
      function_name = module.api_resource.function_name
      invoke_arn    = module.api_resource.invoke_arn
      route_keys    = ["GET /api/v1/resources/{proxy+}"]
      authorization = "JWT"
    }
    user = {
      function_name = module.api_user.function_name
      invoke_arn    = module.api_user.invoke_arn
      route_keys    = ["GET /api/v1/users", "PUT /api/v1/users", "PUT /api/v1/users/password"]
      authorization = "JWT"
    }
    sharedlink = {
      function_name = module.api_sharedlink.function_name
      invoke_arn    = module.api_sharedlink.invoke_arn
      route_keys    = ["GET /api/v1/shared-links", "POST /api/v1/shared-links", "DELETE /api/v1/shared-links/{token}"]
      authorization = "JWT"
    }
    qualification = {
      function_name = module.api_qualification.function_name
      invoke_arn    = module.api_qualification.invoke_arn
      route_keys = [
        "GET /api/v1/qualifications",
        "POST /api/v1/qualifications",
        "GET /api/v1/qualifications/{qualificationId}",
        "PUT /api/v1/qualifications/{qualificationId}",
        "DELETE /api/v1/qualifications/{qualificationId}",
      ]
      authorization = "JWT"
    }
    # upload-mock はローカルの front のモックだけが使うので、ルートを作らない
    file = {
      function_name = module.api_file.function_name
      invoke_arn    = module.api_file.invoke_arn
      route_keys    = ["POST /api/v1/files/upload-url", "GET /api/v1/files/user-assets/download-url"]
      authorization = "JWT"
    }
    salary = {
      function_name = module.api_salary.function_name
      invoke_arn    = module.api_salary.invoke_arn
      route_keys = [
        "GET /api/v1/salaries",
        "POST /api/v1/salaries",
        "GET /api/v1/salaries/{salaryId}",
        "PUT /api/v1/salaries/{salaryId}",
        "DELETE /api/v1/salaries/{salaryId}",
        "GET /api/v1/salaries/ocr-tasks",
        "POST /api/v1/salaries/ocr-tasks",
        "GET /api/v1/salaries/ocr-tasks/{ocrTaskId}",
      ]
      authorization = "JWT"
    }
    vocabulary = {
      function_name = module.api_vocabulary.function_name
      invoke_arn    = module.api_vocabulary.invoke_arn
      route_keys = [
        "GET /api/v1/vocabularies",
        "POST /api/v1/vocabularies",
        "GET /api/v1/vocabularies/{vocabularyId}",
        "PUT /api/v1/vocabularies/{vocabularyId}",
        "DELETE /api/v1/vocabularies/{vocabularyId}",
        "GET /api/v1/vocabulary-tags",
        "POST /api/v1/vocabulary-tags",
        "GET /api/v1/vocabulary-tags/{vocabularyTagId}",
        "PUT /api/v1/vocabulary-tags/{vocabularyTagId}",
        "DELETE /api/v1/vocabulary-tags/{vocabularyTagId}",
        "GET /api/v1/vocabulary-quiz-histories",
        "POST /api/v1/vocabulary-quiz-histories",
        "DELETE /api/v1/vocabulary-quiz-histories/{quizHistoryId}",
        "GET /api/v1/vocabulary-check-results",
        "PUT /api/v1/vocabulary-check-results/{checkResultId}/status",
      ]
      authorization = "JWT"
    }
    cardbook = {
      function_name = module.api_cardbook.function_name
      invoke_arn    = module.api_cardbook.invoke_arn
      route_keys = [
        "GET /api/v1/cardbooks",
        "POST /api/v1/cardbooks",
        "GET /api/v1/cardbooks/{cardbookId}",
        "PUT /api/v1/cardbooks/{cardbookId}",
        "DELETE /api/v1/cardbooks/{cardbookId}",
        "GET /api/v1/cardbooks/{cardbookId}/cards",
        "POST /api/v1/cardbooks/{cardbookId}/cards",
        "PUT /api/v1/cardbooks/{cardbookId}/cards/{cardId}",
        "DELETE /api/v1/cardbooks/{cardbookId}/cards/{cardId}",
        "GET /api/v1/cardbook-quiz-histories",
        "POST /api/v1/cardbook-quiz-histories",
        "DELETE /api/v1/cardbook-quiz-histories/{quizHistoryId}",
        "GET /api/v1/cardbook-check-results",
        "PUT /api/v1/cardbook-check-results/{checkResultId}/status",
      ]
      authorization = "JWT"
    }
    financialasset = {
      function_name = module.api_financialasset.function_name
      invoke_arn    = module.api_financialasset.invoke_arn
      route_keys = [
        "GET /api/v1/financial-assets/holdings",
        "PUT /api/v1/financial-assets/holdings/{securityId}",
        "GET /api/v1/financial-assets/transitions",
        "GET /api/v1/financial-assets/snapshots",
        "PUT /api/v1/financial-assets/snapshots/{account}/{baseDate}",
        "DELETE /api/v1/financial-assets/snapshots/{account}/{baseDate}",
        "PUT /api/v1/financial-assets/securities/{securityId}",
        "POST /api/v1/financial-assets/price-tasks",
        "GET /api/v1/financial-assets/price-tasks/{taskId}",
      ]
      authorization = "JWT"
    }
    weight = {
      function_name = module.api_weight.function_name
      invoke_arn    = module.api_weight.invoke_arn
      route_keys = [
        "GET /api/v1/weights",
        "PUT /api/v1/weights/{targetDate}",
        "DELETE /api/v1/weights/{targetDate}",
        "GET /api/v1/weight-goals",
        "PUT /api/v1/weight-goals",
        "DELETE /api/v1/weight-goals",
      ]
      authorization = "JWT"
    }
    notification = {
      function_name = module.api_notification.function_name
      invoke_arn    = module.api_notification.invoke_arn
      route_keys = [
        "PUT /api/v1/notifications/subscriptions",
        "DELETE /api/v1/notifications/subscriptions/{subscriptionId}",
      ]
      authorization = "JWT"
    }
  }
}

module "codebuild" {
  region          = var.region
  source          = "./modules/codebuild"
  project_name    = var.app_name
  application_tag = module.application.application_tag
  github_url      = var.github_url
  app_url         = module.apigateway.apigw_url
  cognito_domain  = "${var.cognito_domain}.auth.${var.region}.amazoncognito.com"
  username        = var.e2e_username
  password        = var.e2e_password
  alert_email     = var.e2e_alert_email
}
