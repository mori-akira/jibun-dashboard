# var.sqs_queue を渡したときだけ、キュー (と DLQ) を作り、そのメッセージで起動する
resource "aws_sqs_queue" "dlq" {
  count                      = var.sqs_queue == null ? 0 : 1
  name                       = "${local.queue_prefix}-dlq"
  message_retention_seconds  = 1209600 # 14日
  visibility_timeout_seconds = 60
  tags                       = var.application_tag
}

resource "aws_sqs_queue" "this" {
  count = var.sqs_queue == null ? 0 : 1
  name  = "${local.queue_prefix}-queue"
  # 処理中のメッセージが、タイムアウトまで他の起動に渡らないようにする
  visibility_timeout_seconds = var.lambda_timeout_seconds + 60
  tags                       = var.application_tag

  redrive_policy = jsonencode({
    deadLetterTargetArn = aws_sqs_queue.dlq[0].arn
    maxReceiveCount     = var.sqs_queue.max_receive_count
  })
}

resource "aws_lambda_event_source_mapping" "this" {
  count                              = var.sqs_queue == null ? 0 : 1
  event_source_arn                   = aws_sqs_queue.this[0].arn
  function_name                      = aws_lambda_function.this.arn
  batch_size                         = var.sqs_queue.batch_size
  maximum_batching_window_in_seconds = 0
  enabled                            = true
  # ハンドラが batchItemFailures で返した失敗だけを、キューに戻して再試行させる。
  # これがないと戻り値は無視され、失敗したメッセージも成功として消える
  function_response_types = var.sqs_queue.report_batch_item_failures ? ["ReportBatchItemFailures"] : []

  # キューの権限が付いてから、受信を始める
  depends_on = [aws_iam_role_policy.this]
}
