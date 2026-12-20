output "sqs_queue_url" {
  description = "起動に使うキューの URL。sqs_queue を渡さなければ null"
  value       = var.sqs_queue == null ? null : aws_sqs_queue.this[0].url
}

output "sqs_queue_arn" {
  description = "起動に使うキューの ARN。sqs_queue を渡さなければ null"
  value       = var.sqs_queue == null ? null : aws_sqs_queue.this[0].arn
}
