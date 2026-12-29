list "silo_iam_service_account" "ci" {
  provider         = silo
  include_resource = true

  config {
    user = "ci"
  }
}
