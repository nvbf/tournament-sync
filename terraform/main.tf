locals {
  name_prefix = "tournament-sync-${var.environment}"
}

output "environment" {
  description = "Environment selected by the Terraform workspace."
  value       = var.environment

  precondition {
    condition     = contains(["dev", "beta", "prod"], var.environment)
    error_message = "Select or create a dev, beta, or prod workspace before validating, planning, or applying."
  }
}
