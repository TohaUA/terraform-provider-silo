# Run it on demand:
#   terraform apply -invoke=action.silo_s3_abort_incomplete_uploads.uploads
action "silo_s3_abort_incomplete_uploads" "uploads" {
  config {
    bucket = "uploads"
    prefix = "tmp/"
  }
}
