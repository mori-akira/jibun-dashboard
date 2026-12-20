# CLAUDE.md — infra

AWS infrastructure defined with Terraform. Split into `bootstrap/` (one-time setup) and `main/` (application resources).

## Common Commands

```sh
# Bootstrap (first time only — creates S3 backend for Terraform state)
cd bootstrap
terraform init && terraform plan && terraform apply -auto-approve

# Main infrastructure
cd main
terraform init
terraform fmt *.tf
terraform plan
terraform apply -auto-approve
terraform destroy -auto-approve  # teardown
```

## Directory Structure

```
bootstrap/   # S3 remote state backend setup (apply once)
main/
  main.tf            # Module composition
  variables.tf       # Input variables (app_name, env_name, region, etc.)
  terraform.tfvars   # region, app_name, env_name (no secrets)
  dynamodb_tables.tf # DynamoDB table definitions (also used by api/local through a symlink)
  modules/
    api-lambda/    # Lambda function for one api/ resource
    apigateway/    # API Gateway (HTTP API)
    application/   # Application tag / metadata
    batch-lambda/  # Lambda function for one batch/ job (schedule or SQS trigger by parameters)
    codebuild/     # CodeBuild that runs the E2E tests, its EventBridge trigger and failure alerts
    cognito/       # Cognito User Pool & App Client
    dynamodb/      # DynamoDB tables
    frontend/      # S3 static website for front (served through API Gateway)
    uploads/       # S3 bucket for payslip uploads
    user-assets/   # S3 bucket for user assets
```

## Key Notes

- Terraform state is stored remotely in S3 (configured in `bootstrap/`).
- `region`, `app_name` and `env_name` come from `terraform.tfvars`. The other required variables (`github_url`,
  `cognito_domain`, `api_gateway_origin`, `e2e_username`, `e2e_password`) are passed as `TF_VAR_*` env vars;
  in GitHub Actions they come from the `dev` environment's variables and secrets.
- `cd.yaml` (job `infra`) applies `main/` on every push to `infra/**`. `ci-infra.yaml` plans it and regenerates
  `doc/04.infra/terraform-doc.md`.
