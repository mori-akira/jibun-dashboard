# Resources of the local environment, on DynamoDB Local and LocalStack. Run by ../env.sh.
terraform {
  required_version = ">= 1.6.0"
  required_providers {
    aws = { source = "hashicorp/aws", version = "~> 5.50" }
  }
}

provider "aws" {
  region                      = "ap-northeast-1"
  access_key                  = "dummy"
  secret_key                  = "dummy"
  skip_credentials_validation = true
  skip_requesting_account_id  = true
  skip_metadata_api_check     = true
  s3_use_path_style           = true
  endpoints {
    dynamodb = "http://localhost:8000"
    s3       = "http://localhost:4566"
    sqs      = "http://localhost:4566"
  }
}

# Read by dynamodb_tables.tf
variable "app_name" {
  type    = string
  default = "jibun-dashboard"
}

variable "env_name" {
  type    = string
  default = "local"
}

locals {
  tag = { app = var.app_name, env = var.env_name }
}

# dynamodb_tables.tf is a link to the table definitions of infra/main, so that both have the same tables
module "dynamodb" {
  source   = "../../../infra/main/modules/dynamodb"
  for_each = local.dynamodb_specs

  point_in_time_recovery_enabled = false
  application_tag                = local.tag
  table_name                     = each.value.table_name
  hash_key                       = each.value.hash_key
  sort_key                       = try(each.value.sort_key, null)
  global_secondary_indexes       = try(each.value.gsi, [])
  local_secondary_indexes        = try(each.value.lsi, [])
}

module "uploads_local" {
  source                  = "../../../infra/main/modules/uploads"
  bucket_name             = "${var.app_name}-${var.env_name}-uploads-bucket"
  application_tag         = local.tag
  expire_after_days       = 0
  enable_force_tls_policy = false
  allowed_origins         = ["*"]
}

module "user_assets_local" {
  source                  = "../../../infra/main/modules/user-assets"
  bucket_name             = "${var.app_name}-${var.env_name}-user-assets-bucket"
  application_tag         = local.tag
  enable_force_tls_policy = false
  allowed_origins         = ["*"]
}

resource "aws_sqs_queue" "salary_ocr_dlq" {
  name                       = "${var.app_name}-${var.env_name}-salary-ocr-dlq"
  message_retention_seconds  = 1209600 # 14日
  visibility_timeout_seconds = 60
  tags                       = local.tag
}

resource "aws_sqs_queue" "salary_ocr_queue" {
  name                       = "${var.app_name}-${var.env_name}-salary-ocr-queue"
  visibility_timeout_seconds = 300
  tags                       = local.tag

  redrive_policy = jsonencode({
    deadLetterTargetArn = aws_sqs_queue.salary_ocr_dlq.arn
    maxReceiveCount     = 3
  })
}

resource "aws_sqs_queue" "financial_asset_price_update_queue" {
  name                       = "${var.app_name}-${var.env_name}-financial-asset-price-update-queue"
  visibility_timeout_seconds = 120
  tags                       = local.tag
}

output "salary_ocr_queue_url" {
  value       = aws_sqs_queue.salary_ocr_queue.id
  description = "Local salary OCR SQS queue URL"
}
