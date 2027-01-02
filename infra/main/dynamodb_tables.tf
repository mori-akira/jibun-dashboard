locals {
  dynamodb_specs = {
    users = {
      table_name = "${var.app_name}-${var.env_name}-users"
      hash_key   = { name = "userId", type = "S" }
    }
    resources_i18n = {
      table_name = "${var.app_name}-${var.env_name}-resources-i18n"
      hash_key   = { name = "localeCode", type = "S" }
      sort_key   = { name = "messageKey", type = "S" }
    }
    settings = {
      table_name = "${var.app_name}-${var.env_name}-settings"
      hash_key   = { name = "userId", type = "S" }
    }
    salaries = {
      table_name = "${var.app_name}-${var.env_name}-salaries"
      hash_key   = { name = "userId", type = "S" }
      sort_key   = { name = "targetDate", type = "S" }
      gsi = [
        {
          name            = "gsi_salary_id",
          hash_key_name   = "salaryId",
          hash_key_type   = "S",
          projection_type = "ALL"
        }
      ]
    }
    salary_ocr_tasks = {
      table_name = "${var.app_name}-${var.env_name}-salary-ocr-tasks"
      hash_key   = { name = "taskId", type = "S" }
      gsi = [
        {
          name            = "gsi_user_target_date"
          hash_key_name   = "userId"
          hash_key_type   = "S"
          range_key_name  = "targetDate"
          range_key_type  = "S"
          projection_type = "ALL"
        }
      ]
    }
    qualifications = {
      table_name = "${var.app_name}-${var.env_name}-qualifications"
      hash_key   = { name = "userId", type = "S" }
      sort_key   = { name = "qualificationId", type = "S" }
      gsi = [
        {
          name            = "gsi_qualification_id",
          hash_key_name   = "qualificationId",
          hash_key_type   = "S",
          projection_type = "ALL"
        }
      ]
      lsi = [
        {
          name            = "lsi_order",
          range_key_name  = "order",
          range_key_type  = "N",
          projection_type = "ALL"
        }
      ]
    }
    vocabularies = {
      table_name = "${var.app_name}-${var.env_name}-vocabularies"
      hash_key   = { name = "userId", type = "S" }
      sort_key   = { name = "vocabularyId", type = "S" }
      gsi = [
        {
          name            = "gsi_vocabulary_id",
          hash_key_name   = "vocabularyId",
          hash_key_type   = "S",
          projection_type = "ALL"
        }
      ]
    }
    vocabulary_tags = {
      table_name = "${var.app_name}-${var.env_name}-vocabulary-tags"
      hash_key   = { name = "userId", type = "S" }
      sort_key   = { name = "vocabularyTagId", type = "S" }
      gsi = [
        {
          name            = "gsi_vocabulary_tag_id",
          hash_key_name   = "vocabularyTagId",
          hash_key_type   = "S",
          projection_type = "ALL"
        },
        {
          name            = "gsi_user_order",
          hash_key_name   = "userId",
          hash_key_type   = "S",
          range_key_name  = "order",
          range_key_type  = "N",
          projection_type = "ALL"
        }
      ]
    }
    vocabulary_quiz_histories = {
      table_name = "${var.app_name}-${var.env_name}-vocabulary-quiz-histories"
      hash_key   = { name = "userId", type = "S" }
      sort_key   = { name = "quizHistoryId", type = "S" }
    }
    vocabulary_check_results = {
      table_name = "${var.app_name}-${var.env_name}-vocabulary-check-results"
      hash_key   = { name = "userId", type = "S" }
      sort_key   = { name = "vocabularyId", type = "S" }
      gsi = [
        {
          name            = "gsi_vocabulary_check_result_id"
          hash_key_name   = "vocabularyCheckResultId"
          hash_key_type   = "S"
          projection_type = "ALL"
        }
      ]
    }
    cardbooks = {
      table_name = "${var.app_name}-${var.env_name}-cardbooks"
      hash_key   = { name = "userId", type = "S" }
      sort_key   = { name = "cardbookId", type = "S" }
    }
    cardbook_cards = {
      table_name = "${var.app_name}-${var.env_name}-cardbook-cards"
      hash_key   = { name = "userId", type = "S" }
      sort_key   = { name = "cardId", type = "S" }
      gsi = [
        {
          name            = "gsi_cardbook_id"
          hash_key_name   = "cardbookId"
          hash_key_type   = "S"
          range_key_name  = "createdDateTime"
          range_key_type  = "S"
          projection_type = "ALL"
        }
      ]
    }
    cardbook_quiz_histories = {
      table_name = "${var.app_name}-${var.env_name}-cardbook-quiz-histories"
      hash_key   = { name = "userId", type = "S" }
      sort_key   = { name = "quizHistoryId", type = "S" }
    }
    cardbook_check_results = {
      table_name = "${var.app_name}-${var.env_name}-cardbook-check-results"
      hash_key   = { name = "userId", type = "S" }
      sort_key   = { name = "cardId", type = "S" }
      gsi = [
        {
          name            = "gsi_cardbook_check_result_id"
          hash_key_name   = "cardbookCheckResultId"
          hash_key_type   = "S"
          projection_type = "ALL"
        }
      ]
    }
    financial_asset_snapshots = {
      table_name = "${var.app_name}-${var.env_name}-financial-asset-snapshots"
      hash_key   = { name = "userId", type = "S" }
      sort_key   = { name = "snapshotKey", type = "S" } # <account>#<baseDate>
    }
    financial_asset_securities = {
      table_name = "${var.app_name}-${var.env_name}-financial-asset-securities"
      hash_key   = { name = "userId", type = "S" }
      sort_key   = { name = "securityId", type = "S" }
    }
    financial_asset_prices = {
      table_name = "${var.app_name}-${var.env_name}-financial-asset-prices"
      hash_key   = { name = "userId", type = "S" }
      sort_key   = { name = "priceKey", type = "S" } # <securityId>#<priceDate>
    }
    financial_asset_price_tasks = {
      table_name = "${var.app_name}-${var.env_name}-financial-asset-price-tasks"
      hash_key   = { name = "taskId", type = "S" }
      gsi = [
        {
          name            = "gsi_user_created_at"
          hash_key_name   = "userId"
          hash_key_type   = "S"
          range_key_name  = "createdAt"
          range_key_type  = "S"
          projection_type = "ALL"
        }
      ]
    }
    weights = {
      table_name = "${var.app_name}-${var.env_name}-weights"
      hash_key   = { name = "userId", type = "S" }
      sort_key   = { name = "targetDate", type = "S" }
    }
    weight_goals = {
      table_name = "${var.app_name}-${var.env_name}-weight-goals"
      hash_key   = { name = "userId", type = "S" } # 1ユーザー1件。変更の履歴は持たない
    }
    push_subscriptions = {
      table_name = "${var.app_name}-${var.env_name}-push-subscriptions"
      hash_key   = { name = "userId", type = "S" }
      sort_key   = { name = "subscriptionId", type = "S" } # endpoint の SHA-256
    }
    shared_links = {
      table_name = "${var.app_name}-${var.env_name}-shared-links"
      hash_key   = { name = "token", type = "S" }
      gsi = [
        {
          name            = "gsi_user_id",
          hash_key_name   = "userId",
          hash_key_type   = "S",
          projection_type = "ALL"
        }
      ]
    }
  }
}
