data "silo_iam_user_policies" "audit" {
  name = "app-user"
}

output "all_effective_policies" {
  value = data.silo_iam_user_policies.audit.all_policies
}

output "inherited_from_groups" {
  value = data.silo_iam_user_policies.audit.group_policies
}
