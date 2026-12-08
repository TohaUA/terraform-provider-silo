data "silo_batch_job_template" "replicate" {
  job_type = "replicate"
}

resource "silo_batch_job" "migrate" {
  job_type = "replicate"
  job_yaml = data.silo_batch_job_template.replicate.yaml
}
