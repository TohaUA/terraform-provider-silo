data "silo_kms_metrics" "current" {}

output "kms_requests_ok" {
  value = data.silo_kms_metrics.current.request_ok
}

output "kms_uptime_seconds" {
  value = data.silo_kms_metrics.current.uptime_seconds
}
