data "aws_caller_identity" "current" {}

module "application" {
  source = "./modules/application"
}

module "frontend" {
  source               = "./modules/frontend"
  region               = var.region
  application_tag      = module.application.application_tag
  frontend_bucket_name = "${var.app_name}-frontend-bucket"
}

module "uploads" {
  source          = "./modules/uploads"
  bucket_name     = "${var.app_name}-${var.env_name}-uploads-bucket"
  application_tag = module.application.application_tag
  allowed_origins = [
    "http://localhost:8080",
    var.api_gateway_origin,
  ]
}

module "user_assets" {
  source          = "./modules/user-assets"
  bucket_name     = "${var.app_name}-${var.env_name}-user-assets-bucket"
  application_tag = module.application.application_tag
  allowed_origins = [
    "http://localhost:8080",
    var.api_gateway_origin,
  ]
}

module "cognito" {
  source               = "./modules/cognito"
  region               = var.region
  application_tag      = module.application.application_tag
  domain_name          = "${var.app_name}-${var.env_name}"
  cognito_callback_url = var.cognito_callback_url
  cognito_logout_url   = var.cognito_logout_url
}

module "ecr" {
  source          = "./modules/ecr"
  app_name        = var.app_name
  application_tag = module.application.application_tag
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

module "batch_salary_ocr" {
  source                      = "./modules/batch/salary-ocr"
  application_tag             = module.application.application_tag
  app_name                    = var.app_name
  env_name                    = var.env_name
  uploads_bucket_name         = module.uploads.bucket_name
  uploads_bucket_arn          = module.uploads.bucket_arn
  salaries_table_name         = module.dynamodb["salaries"].table_name
  salaries_table_arn          = module.dynamodb["salaries"].table_arn
  salary_ocr_tasks_table_name = module.dynamodb["salary_ocr_tasks"].table_name
  salary_ocr_tasks_table_arn  = module.dynamodb["salary_ocr_tasks"].table_arn
}

module "apprunner" {
  source             = "./modules/apprunner"
  region             = var.region
  app_name           = var.app_name
  env_name           = var.env_name
  application_tag    = module.application.application_tag
  ecr_repository_url = module.ecr.repository_url
  ecr_repository_arn = module.ecr.repository_arn

  dynamodb_table_arns = [
    for k, m in module.dynamodb : m.table_arn
  ]

  cognito_user_pool_id = var.cognito_user_pool_id
  cognito_client_id    = var.cognito_client_id
  cognito_domain       = var.cognito_domain

  uploads_bucket_name = module.uploads.bucket_name
  uploads_bucket_arn  = module.uploads.bucket_arn

  user_assets_bucket_name = module.user_assets.bucket_name
  user_assets_bucket_arn  = module.user_assets.bucket_arn

  sqs_queue_arns       = [module.batch_salary_ocr.sqs_queue_arn]
  salary_ocr_queue_url = module.batch_salary_ocr.sqs_queue_url

  app_share_base_url = var.api_gateway_origin
}

module "batch_apprunner_ops" {
  source                = "./modules/batch/apprunner-ops"
  application_tag       = module.application.application_tag
  app_name              = var.app_name
  env_name              = var.env_name
  apprunner_service_arn = module.apprunner.apprunner_service_arn
}

module "batch_qualification_expiry_check" {
  source                    = "./modules/batch/qualification-expiry-check"
  application_tag           = module.application.application_tag
  app_name                  = var.app_name
  env_name                  = var.env_name
  qualifications_table_name = module.dynamodb["qualifications"].table_name
  qualifications_table_arn  = module.dynamodb["qualifications"].table_arn
}

module "batch_vocabulary_check" {
  source                              = "./modules/batch/vocabulary-check"
  application_tag                     = module.application.application_tag
  app_name                            = var.app_name
  env_name                            = var.env_name
  users_table_name                    = module.dynamodb["users"].table_name
  users_table_arn                     = module.dynamodb["users"].table_arn
  vocabularies_table_name             = module.dynamodb["vocabularies"].table_name
  vocabularies_table_arn              = module.dynamodb["vocabularies"].table_arn
  vocabulary_tags_table_name          = module.dynamodb["vocabulary_tags"].table_name
  vocabulary_tags_table_arn           = module.dynamodb["vocabulary_tags"].table_arn
  vocabulary_check_results_table_name = module.dynamodb["vocabulary_check_results"].table_name
  vocabulary_check_results_table_arn  = module.dynamodb["vocabulary_check_results"].table_arn
}

module "batch_cardbook_check" {
  source                            = "./modules/batch/cardbook-check"
  application_tag                   = module.application.application_tag
  app_name                          = var.app_name
  env_name                          = var.env_name
  users_table_name                  = module.dynamodb["users"].table_name
  users_table_arn                   = module.dynamodb["users"].table_arn
  cardbook_cards_table_name         = module.dynamodb["cardbook_cards"].table_name
  cardbook_cards_table_arn          = module.dynamodb["cardbook_cards"].table_arn
  cardbook_check_results_table_name = module.dynamodb["cardbook_check_results"].table_name
  cardbook_check_results_table_arn  = module.dynamodb["cardbook_check_results"].table_arn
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

module "apigateway" {
  source                 = "./modules/apigateway"
  region                 = var.region
  application_tag        = module.application.application_tag
  frontend_bucket_name   = module.frontend.bucket_name
  user_pool_id           = module.cognito.user_pool_id
  user_pool_client_id    = module.cognito.user_pool_client_id
  apprunner_url          = "https://${module.apprunner.apprunner_service_url}"
  apprunner_context_path = "/api/v1"
  origin_verify_secret   = module.apprunner.origin_verify_secret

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
  }
}

module "codebuild" {
  region                = var.region
  source                = "./modules/codebuild"
  project_name          = var.app_name
  application_tag       = module.application.application_tag
  github_url            = var.github_url
  app_url               = module.apigateway.apigw_url
  cognito_domain        = "${var.cognito_domain}.auth.${var.region}.amazoncognito.com"
  username              = var.e2e_username
  password              = var.e2e_password
  apprunner_service_arn = module.apprunner.apprunner_service_arn
  alert_email           = var.e2e_alert_email
}
