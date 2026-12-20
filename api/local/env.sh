#!/usr/bin/env bash
# Local environment for cmd/local: DynamoDB Local (:8000), dynamodb-admin (:8001) and LocalStack S3/SQS (:4566).
#
#   ./env.sh up    start the containers, create the tables, buckets and queues, and load the seed data
#   ./env.sh seed  load the seed data again
#   ./env.sh down  stop the containers and delete the Terraform state (the data is lost)
#
# Needs Docker, Terraform and the AWS CLI.
set -euo pipefail

cd "$(dirname "$0")"
export AWS_ACCESS_KEY_ID=dummy AWS_SECRET_ACCESS_KEY=dummy AWS_REGION=ap-northeast-1

# Wait until DynamoDB Local and LocalStack answer (the dynamodb-local image has no curl for a healthcheck)
wait_ready() {
  for _ in $(seq 60); do
    if aws dynamodb list-tables --endpoint-url http://localhost:8000 >/dev/null 2>&1 &&
      curl -sf http://localhost:4566/_localstack/health >/dev/null; then
      return 0
    fi
    sleep 1
  done
  echo "DynamoDB Local or LocalStack did not start" >&2
  return 1
}

seed() {
  for f in seed/*.json; do
    echo "seed: ${f}"
    aws dynamodb batch-write-item --endpoint-url http://localhost:8000 --request-items "file://${f}" >/dev/null
  done
}

case "${1:-}" in
  up)
    docker compose -f docker-compose.local.yml up -d
    wait_ready
    terraform -chdir=terraform init -input=false >/dev/null
    terraform -chdir=terraform apply -auto-approve -input=false
    seed
    ;;
  seed)
    seed
    ;;
  down)
    docker compose -f docker-compose.local.yml down -v
    # The containers keep nothing, so a state left behind would not match them at the next "up"
    rm -f terraform/terraform.tfstate terraform/terraform.tfstate.backup
    ;;
  *)
    echo "usage: $0 up|seed|down" >&2
    exit 2
    ;;
esac
