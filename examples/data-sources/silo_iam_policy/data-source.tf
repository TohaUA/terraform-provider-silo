data "silo_iam_policy" "readonly" {
  name = "readonly"
}

output "policy_json" {
  value = data.silo_iam_policy.readonly.policy
}
