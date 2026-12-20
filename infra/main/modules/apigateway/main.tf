resource "aws_apigatewayv2_api" "http_api" {
  name          = "jibun-dashboard-http-api"
  protocol_type = "HTTP"
  tags          = var.application_tag
}

resource "aws_apigatewayv2_integration" "frontend_integration" {
  api_id             = aws_apigatewayv2_api.http_api.id
  integration_type   = "HTTP_PROXY"
  integration_method = "GET"
  integration_uri    = "http://${var.frontend_bucket_name}.s3-website-${var.region}.amazonaws.com"
}

resource "aws_apigatewayv2_integration" "apprunner_integration" {
  api_id             = aws_apigatewayv2_api.http_api.id
  integration_type   = "HTTP_PROXY"
  integration_method = "ANY"
  integration_uri    = "${var.apprunner_url}${var.apprunner_context_path}/{proxy}"
  request_parameters = {
    "overwrite:header.X-Origin-Verify" = var.origin_verify_secret
  }
}

resource "aws_apigatewayv2_authorizer" "cognito_auth" {
  name             = "CognitoAuth"
  api_id           = aws_apigatewayv2_api.http_api.id
  authorizer_type  = "JWT"
  identity_sources = ["$request.header.Authorization"]
  jwt_configuration {
    issuer   = "https://cognito-idp.${var.region}.amazonaws.com/${var.user_pool_id}"
    audience = [var.user_pool_client_id]
  }
}

resource "aws_apigatewayv2_route" "default_route" {
  api_id             = aws_apigatewayv2_api.http_api.id
  route_key          = "$default"
  target             = "integrations/${aws_apigatewayv2_integration.frontend_integration.id}"
  authorization_type = "NONE"
}

# api/ の Lambda に振り分けるルート。リソース (Lambda) ごとに統合と実行許可を1つずつ作る。
# ここにないルートは api_v1_proxy で App Runner に流れる
locals {
  lambda_route_list = flatten([
    for name, r in var.lambda_routes : [
      for key in r.route_keys : {
        resource      = name
        route_key     = key
        authorization = r.authorization
      }
    ]
  ])
  lambda_route_map = { for r in local.lambda_route_list : r.route_key => r }
}

resource "aws_apigatewayv2_integration" "lambda" {
  for_each               = var.lambda_routes
  api_id                 = aws_apigatewayv2_api.http_api.id
  integration_type       = "AWS_PROXY"
  integration_uri        = each.value.invoke_arn
  payload_format_version = "2.0"
}

resource "aws_lambda_permission" "lambda" {
  for_each      = var.lambda_routes
  statement_id  = "AllowInvokeFromApiGateway-${each.key}"
  action        = "lambda:InvokeFunction"
  function_name = each.value.function_name
  principal     = "apigateway.amazonaws.com"
  source_arn    = "${aws_apigatewayv2_api.http_api.execution_arn}/*/*"

  # 置き換えるときは新しい許可を先に作り、呼び出せない時間を作らない
  lifecycle {
    create_before_destroy = true
  }
}

resource "aws_apigatewayv2_route" "lambda" {
  for_each           = local.lambda_route_map
  api_id             = aws_apigatewayv2_api.http_api.id
  route_key          = each.key
  target             = "integrations/${aws_apigatewayv2_integration.lambda[each.value.resource].id}"
  authorization_type = each.value.authorization
  authorizer_id      = each.value.authorization == "JWT" ? aws_apigatewayv2_authorizer.cognito_auth.id : null

  # Lambda の呼び出しを許可してから、ルートを切り替える
  depends_on = [aws_lambda_permission.lambda]
}

# share 専用に定義していたリソースを、作り直さずに上の for_each へ移す
moved {
  from = aws_apigatewayv2_integration.share_lambda_integration
  to   = aws_apigatewayv2_integration.lambda["share"]
}

moved {
  from = aws_lambda_permission.share
  to   = aws_lambda_permission.lambda["share"]
}

moved {
  from = aws_apigatewayv2_route.share_proxy
  to   = aws_apigatewayv2_route.lambda["GET /api/v1/share/{proxy+}"]
}

resource "aws_apigatewayv2_route" "api_v1_proxy" {
  api_id             = aws_apigatewayv2_api.http_api.id
  route_key          = "ANY /api/v1/{proxy+}"
  target             = "integrations/${aws_apigatewayv2_integration.apprunner_integration.id}"
  authorization_type = "JWT"
  authorizer_id      = aws_apigatewayv2_authorizer.cognito_auth.id
}

resource "aws_cloudwatch_log_group" "http_api_access" {
  name              = "/aws/apigwv2/${aws_apigatewayv2_api.http_api.id}/access"
  retention_in_days = 7
}

resource "aws_apigatewayv2_stage" "default" {
  api_id      = aws_apigatewayv2_api.http_api.id
  name        = "$default"
  auto_deploy = true

  default_route_settings {
    logging_level          = var.apigateway_logging_enabled ? "INFO" : "OFF"
    throttling_rate_limit  = 1000
    throttling_burst_limit = 500
  }

  tags = var.application_tag
}
