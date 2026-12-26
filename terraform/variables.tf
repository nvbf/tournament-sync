variable "project_id" {
  description = "GCP project in which to manage application resources."
  type        = string
  default     = "osvb-scoreboard"
}

variable "region" {
  description = "Default GCP region for application resources."
  type        = string
  default     = "europe-west1"
}

variable "environment" {
  description = "Environment for the application (dev, beta, prod)."
  type        = string
}