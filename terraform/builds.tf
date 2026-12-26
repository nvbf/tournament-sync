locals {
  beta_build_config            = yamldecode(file("${path.module}/../cloudbuild/${var.environment}-deploy.yaml"))
  beta_build_service_account   = "tournament-sync-build@${var.project_id}.iam.gserviceaccount.com"
  beta_runtime_service_account = "tournament-sync-runtime@${var.project_id}.iam.gserviceaccount.com"
}

resource "google_cloudbuild_trigger" "deploy" {
  name = "tournament-sync-${var.environment}-deploy-pubsub"
  #   description     = "Deploy tournament-sync beta when an Artifact Registry release tag is inserted."
  project         = var.project_id
  location        = "global"
  service_account = "projects/${var.project_id}/serviceAccounts/${local.beta_build_service_account}"

  pubsub_config {
    topic = "projects/${var.project_id}/topics/gcr"
  }

  source_to_build {
    uri       = "https://github.com/nvbf/tournament-sync"
    ref       = "refs/heads/main"
    repo_type = "GITHUB"
  }

  git_file_source {
    path      = "cloudbuild/${var.environment}-deploy.yaml"
    uri       = "https://github.com/nvbf/tournament-sync"
    revision  = "refs/heads/main"
    repo_type = "GITHUB"
  }

  substitutions = merge(local.beta_build_config.substitutions, {
    _BUILD_SERVICE_ACCOUNT   = local.beta_build_service_account
    _RUNTIME_SERVICE_ACCOUNT = local.beta_runtime_service_account
    _IMAGE_TAG               = "$(body.message.data.tag)"
    _ACTION                  = "$(body.message.data.action)"
  })

  filter = "_ACTION == \"INSERT\" && _IMAGE_TAG.matches(\"^europe-west1-docker\\\\.pkg\\\\.dev/osvb-scoreboard/tournament-sync/tournament-sync:${var.environment == "dev" ? "build-[0-9a-f]+" : "r[0-9]+"}$\")"
}
