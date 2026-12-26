terraform {
  backend "gcs" {
    bucket = "osvb-states"
    prefix = "/tournament-sync"
  }
}