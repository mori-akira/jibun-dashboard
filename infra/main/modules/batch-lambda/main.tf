# batch/ の Python 実装を動かす Lambda。1バッチにつき1つ作る。
# 起動方法 (スケジュール・SQS) と権限は、呼び出し側のパラメータで決める
locals {
  function_name = "${var.app_name}-${var.env_name}-batch-${var.batch_name}"
  # キューの名前は、モジュールにまとめる前のもの (<app>-<env>-<batch>-queue) を引き継ぐ
  queue_prefix = "${var.app_name}-${var.env_name}-${var.batch_name}"
}

data "aws_iam_policy_document" "lambda_assume_role" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["lambda.amazonaws.com"]
    }
  }
}

resource "aws_iam_role" "this" {
  name               = "${local.function_name}-role"
  assume_role_policy = data.aws_iam_policy_document.lambda_assume_role.json
  tags               = var.application_tag
}

resource "aws_iam_role_policy_attachment" "lambda_basic_execution" {
  role       = aws_iam_role.this.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

data "aws_iam_policy_document" "this" {
  dynamic "statement" {
    for_each = var.sqs_queue == null ? [] : [1]
    content {
      sid = "ReceiveFromQueue"
      actions = [
        "sqs:ReceiveMessage",
        "sqs:DeleteMessage",
        "sqs:GetQueueAttributes",
        "sqs:ChangeMessageVisibility",
      ]
      resources = [aws_sqs_queue.this[0].arn]
    }
  }

  dynamic "statement" {
    for_each = var.policy_statements
    content {
      sid       = statement.value.sid
      actions   = statement.value.actions
      resources = statement.value.resources
    }
  }
}

resource "aws_iam_role_policy" "this" {
  name   = "${local.function_name}-policy"
  role   = aws_iam_role.this.id
  policy = data.aws_iam_policy_document.this.json
}

resource "aws_cloudwatch_log_group" "this" {
  name              = "/aws/lambda/${local.function_name}"
  retention_in_days = var.log_retention_in_days
  tags              = var.application_tag
}

# 関数を作るための仮のコード。本物のコードは cd.yaml がデプロイする
data "archive_file" "placeholder" {
  type        = "zip"
  output_path = "${path.module}/placeholder-${var.batch_name}.zip"

  source {
    filename = "index.py"
    content  = "def lambda_handler(event, context):\n    raise RuntimeError('Placeholder. Deploy the code with cd.yaml.')\n"
  }
}

resource "aws_lambda_function" "this" {
  function_name    = local.function_name
  role             = aws_iam_role.this.arn
  runtime          = var.runtime
  handler          = var.handler
  filename         = data.archive_file.placeholder.output_path
  source_code_hash = data.archive_file.placeholder.output_base64sha256
  timeout          = var.lambda_timeout_seconds
  memory_size      = var.lambda_memory_size
  tags             = var.application_tag

  environment {
    variables = merge(var.environment_variables, {
      APP_NAME = var.app_name
      ENV_NAME = var.env_name
    })
  }

  depends_on = [
    aws_iam_role_policy_attachment.lambda_basic_execution,
    aws_cloudwatch_log_group.this,
  ]

  lifecycle {
    ignore_changes = [
      filename,
      source_code_hash,
    ]
  }
}
