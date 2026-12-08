data "silo_batch_jobs" "all" {}

data "silo_batch_jobs" "expire" {
  job_type = "expire"
}
