output "login_url" {
  value = module.cognito.cognito_login_url
}

output "apigateway_url" {
  value = module.apigateway.apigw_url
}
