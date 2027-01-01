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

variable "batch_name" {
  description = "batch/<batch_name> のバッチ名"
  type        = string
}

variable "policy_statements" {
  description = "Lambda に許可する権限 (DynamoDB・S3・Bedrock など)。キューの受信権限は sqs_queue からモジュールが付ける"
  type = list(object({
    sid       = string
    actions   = list(string)
    resources = list(string)
  }))
  default = []
}

variable "environment_variables" {
  description = "Lambda に渡す環境変数。APP_NAME・ENV_NAME はモジュールが設定する"
  type        = map(string)
  default     = {}
}

variable "schedule" {
  description = "定期的に起動するときのスケジュール。null なら作らない"
  type = object({
    expression  = string
    description = string
    timezone    = optional(string, "Asia/Tokyo")
    enabled     = optional(bool, true)
    # Lambda に渡す JSON。null なら EventBridge Scheduler の既定のイベントを渡す
    input = optional(string)
  })
  default = null
}

variable "sqs_queue" {
  description = "キューのメッセージで起動するときの設定。null ならキューを作らない"
  type = object({
    batch_size        = optional(number, 1)
    max_receive_count = optional(number, 3)
    # ハンドラが {"batchItemFailures": [...]} を返すとき true
    report_batch_item_failures = optional(bool, true)
  })
  default = null
}

variable "runtime" {
  type    = string
  default = "python3.12"
}

variable "handler" {
  type    = string
  default = "index.lambda_handler"
}

variable "lambda_timeout_seconds" {
  type    = number
  default = 300
}

variable "lambda_memory_size" {
  type    = number
  default = 256
}

variable "log_retention_in_days" {
  type    = number
  default = 14
}
