resource "aws_ecr_repository" "this" {
  name = var.app_name
  # back/ の削除に伴い、イメージごとリポジトリを削除するため
  force_delete = true
  image_scanning_configuration {
    scan_on_push = true
  }
  encryption_configuration {
    encryption_type = "AES256"
  }
  tags = var.application_tag
}

resource "aws_ecr_lifecycle_policy" "keep_latest" {
  repository = aws_ecr_repository.this.name
  policy = jsonencode({
    rules = [{
      rulePriority = 1
      description  = "Keep some images"
      selection = {
        tagStatus   = "any"
        countType   = "imageCountMoreThan"
        countNumber = var.keep_count
      }
      action = { type = "expire" }
    }]
  })
}
