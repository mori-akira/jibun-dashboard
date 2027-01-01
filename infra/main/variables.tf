variable "region" {
  description = "リージョン"
  type        = string
}

variable "app_name" {
  description = "アプリケーション名"
  type        = string
}

variable "env_name" {
  description = "環境名"
  type        = string
  validation {
    condition     = contains(["dev", "stg", "prod"], var.env_name)
    error_message = "env_name must be one of 'dev', 'stg', or 'prod'."
  }
}

variable "github_url" {
  description = "GitHubリポジトリURL"
  type        = string
  validation {
    condition     = can(regex("^https://github.com/.+/.+\\.git$", var.github_url))
    error_message = "Invalid GitHub URL format."
  }
}

# 循環参照を避けるため、直接指定が必要
variable "cognito_domain" {
  description = "Cognitoドメイン"
  type        = string
}

# 循環参照を避けるため、直接指定が必要
variable "cognito_callback_url" {
  description = "CognitoコールバックURL"
  type        = string
  default     = "http://localhost:3000/callback"
  validation {
    condition     = can(regex("^https?://", var.cognito_callback_url))
    error_message = "Protocol must be http or https."
  }
}

# 循環参照を避けるため、直接指定が必要
variable "cognito_logout_url" {
  description = "CognitoログアウトURL"
  type        = string
  default     = "http://localhost:3000/logout"
  validation {
    condition     = can(regex("^https?://", var.cognito_logout_url))
    error_message = "Protocol must be http or https."
  }
}

variable "api_gateway_origin" {
  description = "API GatewayのオリジンURL"
  type        = string
  validation {
    condition     = can(regex("^https://", var.api_gateway_origin))
    error_message = "Protocol must be https."
  }
}


variable "e2e_username" {
  description = "E2Eテスト用のユーザ名"
  type        = string
}

variable "e2e_password" {
  description = "E2Eテスト用のパスワード"
  type        = string
  sensitive   = true
}

variable "e2e_alert_email" {
  description = "E2Eテスト エラー通知先メールアドレス"
  type        = string
  validation {
    condition     = can(regex("^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\\.[a-zA-Z]{2,}$", var.e2e_alert_email))
    error_message = "Invalid email address format."
  }
  default = null
}

variable "vapid_private_key" {
  description = "プッシュ通知の VAPID 秘密鍵 (P-256 の秘密鍵 32 バイトを base64url で表したもの)"
  type        = string
  sensitive   = true
  ephemeral   = true
  validation {
    condition     = can(regex("^[A-Za-z0-9_-]{43}$", var.vapid_private_key))
    error_message = "vapid_private_key must be 32 bytes in base64url without padding."
  }
}
