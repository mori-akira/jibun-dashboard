variable "application_tag" {
  description = "自分ダッシュボード用のアプリケーションタグ"
  type        = map(string)
}

variable "app_name" {
  type = string
}

variable "env_name" {
  type = string
}

variable "resource_name" {
  description = "api/cmd/<resource> のリソース名 (OpenAPI のタグ)"
  type        = string
}

variable "dynamodb_table_arns" {
  description = "アクセスする DynamoDB テーブルの ARN。インデックスへのアクセスも許可する"
  type        = list(string)
  default     = []
}

variable "dynamodb_actions" {
  description = "DynamoDB に許可するアクション。空なら DynamoDB の権限を付けない"
  type        = list(string)
  default     = []
}

variable "policy_statements" {
  description = "DynamoDB 以外に許可する権限 (S3 など)"
  type = list(object({
    sid       = string
    actions   = list(string)
    resources = list(string)
  }))
  default = []
}

variable "environment_variables" {
  description = "Lambda に渡す環境変数。APP_NAME・ENV_NAME・LOG_LEVEL はモジュールが設定する"
  type        = map(string)
  default     = {}
}

variable "lambda_timeout_seconds" {
  type    = number
  default = 10
}

variable "lambda_memory_size" {
  type    = number
  default = 128
}

variable "log_level" {
  type    = string
  default = "info"
}

variable "log_retention_in_days" {
  type    = number
  default = 14
}
