output "function_name" {
  description = "Lambda 関数名"
  value       = aws_lambda_function.this.function_name
}

output "invoke_arn" {
  description = "API Gateway の統合に指定する呼び出し ARN"
  value       = aws_lambda_function.this.invoke_arn
}
