data "silo_license_info" "current" {}

output "license_plan" {
  value = data.silo_license_info.current.plan
}
