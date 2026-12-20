<!-- BEGIN_TF_DOCS -->
## Requirements

| Name | Version |
|------|---------|
| <a name="requirement_terraform"></a> [terraform](#requirement\_terraform) | ~> 1.11.0 |
| <a name="requirement_aws"></a> [aws](#requirement\_aws) | ~> 6.5 |
| <a name="requirement_random"></a> [random](#requirement\_random) | ~> 3.7 |

## Providers

| Name | Version |
|------|---------|
| <a name="provider_aws"></a> [aws](#provider\_aws) | 6.5.0 |

## Modules

| Name | Source | Version |
|------|--------|---------|
| <a name="module_api_cardbook"></a> [api\_cardbook](#module\_api\_cardbook) | ./modules/api-lambda | n/a |
| <a name="module_api_file"></a> [api\_file](#module\_api\_file) | ./modules/api-lambda | n/a |
| <a name="module_api_qualification"></a> [api\_qualification](#module\_api\_qualification) | ./modules/api-lambda | n/a |
| <a name="module_api_resource"></a> [api\_resource](#module\_api\_resource) | ./modules/api-lambda | n/a |
| <a name="module_api_salary"></a> [api\_salary](#module\_api\_salary) | ./modules/api-lambda | n/a |
| <a name="module_api_setting"></a> [api\_setting](#module\_api\_setting) | ./modules/api-lambda | n/a |
| <a name="module_api_share"></a> [api\_share](#module\_api\_share) | ./modules/api-lambda | n/a |
| <a name="module_api_sharedlink"></a> [api\_sharedlink](#module\_api\_sharedlink) | ./modules/api-lambda | n/a |
| <a name="module_api_user"></a> [api\_user](#module\_api\_user) | ./modules/api-lambda | n/a |
| <a name="module_api_vocabulary"></a> [api\_vocabulary](#module\_api\_vocabulary) | ./modules/api-lambda | n/a |
| <a name="module_apigateway"></a> [apigateway](#module\_apigateway) | ./modules/apigateway | n/a |
| <a name="module_application"></a> [application](#module\_application) | ./modules/application | n/a |
| <a name="module_apprunner"></a> [apprunner](#module\_apprunner) | ./modules/apprunner | n/a |
| <a name="module_batch_apprunner_ops"></a> [batch\_apprunner\_ops](#module\_batch\_apprunner\_ops) | ./modules/batch/apprunner-ops | n/a |
| <a name="module_batch_cardbook_check"></a> [batch\_cardbook\_check](#module\_batch\_cardbook\_check) | ./modules/batch/cardbook-check | n/a |
| <a name="module_batch_qualification_expiry_check"></a> [batch\_qualification\_expiry\_check](#module\_batch\_qualification\_expiry\_check) | ./modules/batch/qualification-expiry-check | n/a |
| <a name="module_batch_salary_ocr"></a> [batch\_salary\_ocr](#module\_batch\_salary\_ocr) | ./modules/batch/salary-ocr | n/a |
| <a name="module_batch_vocabulary_check"></a> [batch\_vocabulary\_check](#module\_batch\_vocabulary\_check) | ./modules/batch/vocabulary-check | n/a |
| <a name="module_codebuild"></a> [codebuild](#module\_codebuild) | ./modules/codebuild | n/a |
| <a name="module_cognito"></a> [cognito](#module\_cognito) | ./modules/cognito | n/a |
| <a name="module_dynamodb"></a> [dynamodb](#module\_dynamodb) | ./modules/dynamodb | n/a |
| <a name="module_ecr"></a> [ecr](#module\_ecr) | ./modules/ecr | n/a |
| <a name="module_frontend"></a> [frontend](#module\_frontend) | ./modules/frontend | n/a |
| <a name="module_uploads"></a> [uploads](#module\_uploads) | ./modules/uploads | n/a |
| <a name="module_user_assets"></a> [user\_assets](#module\_user\_assets) | ./modules/user-assets | n/a |

## Resources

| Name | Type |
|------|------|
| [aws_caller_identity.current](https://registry.terraform.io/providers/hashicorp/aws/latest/docs/data-sources/caller_identity) | data source |

## Inputs

| Name | Description | Type | Default | Required |
|------|-------------|------|---------|:--------:|
| <a name="input_api_gateway_origin"></a> [api\_gateway\_origin](#input\_api\_gateway\_origin) | API GatewayのオリジンURL | `string` | n/a | yes |
| <a name="input_app_name"></a> [app\_name](#input\_app\_name) | アプリケーション名 | `string` | n/a | yes |
| <a name="input_cognito_callback_url"></a> [cognito\_callback\_url](#input\_cognito\_callback\_url) | CognitoコールバックURL | `string` | `"http://localhost:3000/callback"` | no |
| <a name="input_cognito_client_id"></a> [cognito\_client\_id](#input\_cognito\_client\_id) | CognitoクライアントID | `string` | n/a | yes |
| <a name="input_cognito_domain"></a> [cognito\_domain](#input\_cognito\_domain) | Cognitoドメイン | `string` | n/a | yes |
| <a name="input_cognito_logout_url"></a> [cognito\_logout\_url](#input\_cognito\_logout\_url) | CognitoログアウトURL | `string` | `"http://localhost:3000/logout"` | no |
| <a name="input_cognito_user_pool_id"></a> [cognito\_user\_pool\_id](#input\_cognito\_user\_pool\_id) | CognitoユーザープールID | `string` | n/a | yes |
| <a name="input_e2e_alert_email"></a> [e2e\_alert\_email](#input\_e2e\_alert\_email) | E2Eテスト エラー通知先メールアドレス | `string` | `null` | no |
| <a name="input_e2e_password"></a> [e2e\_password](#input\_e2e\_password) | E2Eテスト用のパスワード | `string` | n/a | yes |
| <a name="input_e2e_username"></a> [e2e\_username](#input\_e2e\_username) | E2Eテスト用のユーザ名 | `string` | n/a | yes |
| <a name="input_env_name"></a> [env\_name](#input\_env\_name) | 環境名 | `string` | n/a | yes |
| <a name="input_github_url"></a> [github\_url](#input\_github\_url) | GitHubリポジトリURL | `string` | n/a | yes |
| <a name="input_region"></a> [region](#input\_region) | リージョン | `string` | n/a | yes |

## Outputs

| Name | Description |
|------|-------------|
| <a name="output_apigateway_url"></a> [apigateway\_url](#output\_apigateway\_url) | n/a |
| <a name="output_apprunner_url"></a> [apprunner\_url](#output\_apprunner\_url) | n/a |
| <a name="output_login_url"></a> [login\_url](#output\_login\_url) | n/a |
<!-- END_TF_DOCS -->