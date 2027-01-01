# CLAUDE.md — batch

Python AWS Lambda functions. Each job is self-contained under its own subdirectory.

## Jobs

| Directory | Trigger | Summary |
| --- | --- | --- |
| `salary-ocr/` | SQS (ReportBatchItemFailures) | Download payslip PDF from S3 → OCR via Bedrock Converse API → save to `salaries` DynamoDB table; track task status in `salary_ocr_tasks` |
| `vocabulary-check/` | Scheduled (EventBridge) | Scan all users' vocabularies → check quality via Bedrock → save results to `vocabulary_check_results` |
| `cardbook-check/` | Scheduled (EventBridge) | Scan all users' cardbook cards → check quality via Bedrock (duplicates scoped per cardbook) → save results to `cardbook_check_results` |
| `qualification-expiry-check/` | Scheduled (EventBridge) | Scan `qualifications` table for `expirationDate < today` → set `status = "expired"` |
| `financial-asset-price-update/` | Scheduled (EventBridge) and SQS (ReportBatchItemFailures) | Fetch the latest fund prices from the Mitsubishi UFJ Asset Management API → save those of the eMAXIS funds to `financial_asset_prices`: of every user on schedule, or of the requesting user for a task in `financial_asset_price_tasks` |
| `push-notification/` | SQS (ReportBatchItemFailures) | Send a message `{"userId", "title", "body", "url", "tag"}` of the queue to every device of the user in `push_subscriptions` by Web Push → delete the subscriptions that have expired. To send a notification from another feature, put a message in this queue |
| `weight-reminder/` | Scheduled (EventBridge, every minute) | Find the users whose `weight.reminderTimes` in `settings` has the scheduled time → put a message in the queue of `push-notification` for those without a weight of the day |

## Deployment

- Each job has a Lambda `<APP_NAME>-<ENV_NAME>-batch-<job>`, created by `infra/main/modules/batch-lambda` with
  placeholder code. `cd.yaml` (job `batch`) tests the job and uploads the real code on every push to `batch/<job>/**`.
- The trigger, permissions and environment variables are parameters of `module "batch_<job>"` in `infra/main/main.tf`:
  `schedule` for a scheduled job, `sqs_queue` for a job started by a queue (the module creates the queue and its DLQ).

## Per-Job Structure

```
<job>/
  index.py          # lambda_handler entry point
  test_index.py     # unit tests (pytest)
  requirements.in   # direct dependencies (boto3; pywebpush in push-notification)
  requirements.txt  # pinned with uv pip compile from requirements.in
  prompts/          # Bedrock prompt files (salary-ocr, vocabulary-check only)
```

## Common Commands

```sh
# Install dependencies (run inside each job directory)
pip install -r requirements.txt

# Run tests
pytest test_index.py
```

## Key Conventions

- Each job's `lambda_handler` uses `get_env_or_raise()` to enforce required environment variables at startup.
- Bedrock calls use `converse()` with exponential backoff retry.
- `salary-ocr` uses `ReportBatchItemFailures` response format — partial batch failures re-queue only failed messages.
- Prompt files (`prompts/system.md`, `prompts/user.md`) are loaded at runtime from the Lambda package.
