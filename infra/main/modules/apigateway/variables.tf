variable "region" {
  description = "リージョン"
  type        = string
}

variable "application_tag" {
  description = "自分ダッシュボード用のアプリケーションタグ"
  type        = map(string)
}

variable "apigateway_logging_enabled" {
  type    = bool
  default = false
}

variable "frontend_bucket_name" {
  description = "フロントエンドのS3バケット名"
  type        = string
}

variable "user_pool_id" {
  description = "CognitoユーザープールID"
  type        = string
}

variable "user_pool_client_id" {
  description = "CognitoユーザープールクライアントID"
  type        = string
}

variable "lambda_routes" {
  description = "api/ の Lambda に振り分けるルート。キーはリソース名、authorization は JWT か NONE"
  type = map(object({
    function_name = string
    invoke_arn    = string
    route_keys    = list(string)
    authorization = string
  }))

  validation {
    condition     = alltrue([for r in values(var.lambda_routes) : contains(["JWT", "NONE"], r.authorization)])
    error_message = "authorization must be JWT or NONE."
  }
}
