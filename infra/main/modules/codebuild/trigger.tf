resource "aws_iam_role" "events_to_codebuild" {
  name = "${var.project_name}-e2e-events-to-codebuild"
  assume_role_policy = jsonencode({
    Version = "2012-10-17",
    Statement = [{
      Effect    = "Allow",
      Principal = { Service = "events.amazonaws.com" },
      Action    = "sts:AssumeRole"
    }]
  })
  tags = var.application_tag
}

resource "aws_iam_role_policy" "events_to_codebuild" {
  role = aws_iam_role.events_to_codebuild.id
  policy = jsonencode({
    Version = "2012-10-17",
    Statement = [{
      Effect   = "Allow",
      Action   = ["codebuild:StartBuild"],
      Resource = aws_codebuild_project.this.arn
    }]
  })
}

resource "aws_cloudwatch_event_rule" "apprunner_deploy_succeeded" {
  count = var.enable_trigger_apprunner ? 1 : 0
  name  = "${var.project_name}-e2e-apprunner-deploy-succeeded"
  event_pattern = jsonencode({
    "source" : ["aws.apprunner"],
    "detail-type" : ["AppRunner Service Operation Status Change"],
    "resources" : [var.apprunner_service_arn],
    "detail" : {
      "operationStatus" : ["DeploymentCompletedSuccessfully"],
    }
  })

  tags = var.application_tag
}

resource "aws_cloudwatch_event_target" "apprunner_to_codebuild" {
  count    = var.enable_trigger_apprunner ? 1 : 0
  rule     = aws_cloudwatch_event_rule.apprunner_deploy_succeeded[0].name
  arn      = aws_codebuild_project.this.arn
  role_arn = aws_iam_role.events_to_codebuild.arn
}

# cd.yaml が front と api/ の Lambda をデプロイし終えたときに、1度だけ送るカスタムイベント。
# デプロイ先ごとのイベント (S3 の更新、Lambda の更新) を拾うと、更新した数だけ E2E が起動してしまうため
resource "aws_cloudwatch_event_rule" "cd_deployed" {
  count = var.enable_trigger_cd ? 1 : 0
  name  = "${var.project_name}-e2e-cd-deployed"
  event_pattern = jsonencode({
    "source" : ["${var.project_name}.cd"],
    "detail-type" : ["Deployment Completed"],
  })

  tags = var.application_tag
}

resource "aws_cloudwatch_event_target" "cd_to_codebuild" {
  count    = var.enable_trigger_cd ? 1 : 0
  rule     = aws_cloudwatch_event_rule.cd_deployed[0].name
  arn      = aws_codebuild_project.this.arn
  role_arn = aws_iam_role.events_to_codebuild.arn
}
