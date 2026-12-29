list "silo_s3_bucket" "team" {
  provider         = silo
  include_resource = true

  config {
    prefix = "team-"
  }
}
