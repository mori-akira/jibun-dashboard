<!-- BEGIN_TF_DOCS -->
## Requirements

| Name | Version |
|------|---------|
| <a name="requirement_terraform"></a> [terraform](#requirement\_terraform) | ~> 1.17.0 |
| <a name="requirement_aws"></a> [aws](#requirement\_aws) | ~> 6.5 |

## Providers

| Name | Version |
|------|---------|
| <a name="provider_aws"></a> [aws](#provider\_aws) | 6.5.0 |

## Modules

| Name | Source | Version |
|------|--------|---------|
| <a name="module_api_cardbook"></a> [api\_cardbook](#module\_api\_cardbook) | ./modules/api-lambda | n/a |
| <a name="module_api_file"></a> [api\_file](#module\_api\_file) | ./modules/api-lambda | n/a |
| <a name="module_api_financialasset"></a> [api\_financialasset](#module\_api\_financialasset) | ./modules/api-lambda | n/a |
| <a name="module_api_notification"></a> [api\_notification](#module\_api\_notification) | ./modules/api-lambda | n/a |
| <a name="module_api_qualification"></a> [api\_qualification](#module\_api\_qualification) | ./modules/api-lambda | n/a |
| <a name="module_api_resource"></a> [api\_resource](#module\_api\_resource) | ./modules/api-lambda | n/a |
| <a name="module_api_salary"></a> [api\_salary](#module\_api\_salary) | ./modules/api-lambda | n/a |
| <a name="module_api_setting"></a> [api\_setting](#module\_api\_setting) | ./modules/api-lambda | n/a |
| <a name="module_api_share"></a> [api\_share](#module\_api\_share) | ./modules/api-lambda | n/a |
| <a name="module_api_sharedlink"></a> [api\_sharedlink](#module\_api\_sharedlink) | ./modules/api-lambda | n/a |
| <a name="module_api_user"></a> [api\_user](#module\_api\_user) | ./modules/api-lambda | n/a |
| <a name="module_api_vocabulary"></a> [api\_vocabulary](#module\_api\_vocabulary) | ./modules/api-lambda | n/a |
| <a name="module_api_weight"></a> [api\_weight](#module\_api\_weight) | ./modules/api-lambda | n/a |
| <a name="module_apigateway"></a> [apigateway](#module\_apigateway) | ./modules/apigateway | n/a |
| <a name="module_application"></a> [application](#module\_application) | ./modules/application | n/a |
| <a name="module_batch_cardbook_check"></a> [batch\_cardbook\_check](#module\_batch\_cardbook\_check) | ./modules/batch-lambda | n/a |
| <a name="module_batch_financial_asset_price_update"></a> [batch\_financial\_asset\_price\_update](#module\_batch\_financial\_asset\_price\_update) | ./modules/batch-lambda | n/a |
| <a name="module_batch_push_notification"></a> [batch\_push\_notification](#module\_batch\_push\_notification) | ./modules/batch-lambda | n/a |
| <a name="module_batch_qualification_expiry_check"></a> [batch\_qualification\_expiry\_check](#module\_batch\_qualification\_expiry\_check) | ./modules/batch-lambda | n/a |
| <a name="module_batch_salary_ocr"></a> [batch\_salary\_ocr](#module\_batch\_salary\_ocr) | ./modules/batch-lambda | n/a |
| <a name="module_batch_vocabulary_check"></a> [batch\_vocabulary\_check](#module\_batch\_vocabulary\_check) | ./modules/batch-lambda | n/a |
| <a name="module_batch_weight_reminder"></a> [batch\_weight\_reminder](#module\_batch\_weight\_reminder) | ./modules/batch-lambda | n/a |
| <a name="module_codebuild"></a> [codebuild](#module\_codebuild) | ./modules/codebuild | n/a |
| <a name="module_cognito"></a> [cognito](#module\_cognito) | ./modules/cognito | n/a |
| <a name="module_dynamodb"></a> [dynamodb](#module\_dynamodb) | ./modules/dynamodb | n/a |
| <a name="module_frontend"></a> [frontend](#module\_frontend) | ./modules/frontend | n/a |
| <a name="module_uploads"></a> [uploads](#module\_uploads) | ./modules/uploads | n/a |
| <a name="module_user_assets"></a> [user\_assets](#module\_user\_assets) | ./modules/user-assets | n/a |

## Resources

| Name | Type |
|------|------|
| [aws_ssm_parameter.vapid_private_key](https://registry.terraform.io/providers/hashicorp/aws/latest/docs/resources/ssm_parameter) | resource |
| [aws_caller_identity.current](https://registry.terraform.io/providers/hashicorp/aws/latest/docs/data-sources/caller_identity) | data source |

## Inputs

| Name | Description | Type | Default | Required |
|------|-------------|------|---------|:--------:|
| <a name="input_api_gateway_origin"></a> [api\_gateway\_origin](#input\_api\_gateway\_origin) | API GatewayのオリジンURL | `string` | n/a | yes |
| <a name="input_app_name"></a> [app\_name](#input\_app\_name) | アプリケーション名 | `string` | n/a | yes |
| <a name="input_cognito_callback_url"></a> [cognito\_callback\_url](#input\_cognito\_callback\_url) | CognitoコールバックURL | `string` | `"http://localhost:3000/callback"` | no |
| <a name="input_cognito_domain"></a> [cognito\_domain](#input\_cognito\_domain) | Cognitoドメイン | `string` | n/a | yes |
| <a name="input_cognito_logout_url"></a> [cognito\_logout\_url](#input\_cognito\_logout\_url) | CognitoログアウトURL | `string` | `"http://localhost:3000/logout"` | no |
| <a name="input_e2e_alert_email"></a> [e2e\_alert\_email](#input\_e2e\_alert\_email) | E2Eテスト エラー通知先メールアドレス | `string` | `null` | no |
| <a name="input_e2e_password"></a> [e2e\_password](#input\_e2e\_password) | E2Eテスト用のパスワード | `string` | n/a | yes |
| <a name="input_e2e_username"></a> [e2e\_username](#input\_e2e\_username) | E2Eテスト用のユーザ名 | `string` | n/a | yes |
| <a name="input_env_name"></a> [env\_name](#input\_env\_name) | 環境名 | `string` | n/a | yes |
| <a name="input_github_url"></a> [github\_url](#input\_github\_url) | GitHubリポジトリURL | `string` | n/a | yes |
| <a name="input_region"></a> [region](#input\_region) | リージョン | `string` | n/a | yes |
| <a name="input_vapid_private_key"></a> [vapid\_private\_key](#input\_vapid\_private\_key) | プッシュ通知の VAPID 秘密鍵 (P-256 の秘密鍵 32 バイトを base64url で表したもの) | `string` | n/a | yes |

## Outputs

| Name | Description |
|------|-------------|
| <a name="output_apigateway_url"></a> [apigateway\_url](#output\_apigateway\_url) | n/a |
| <a name="output_login_url"></a> [login\_url](#output\_login\_url) | n/a |
<!-- END_TF_DOCS -->