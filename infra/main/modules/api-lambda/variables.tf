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
}

variable "dynamodb_actions" {
  description = "DynamoDB に許可するアクション"
  type        = list(string)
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
