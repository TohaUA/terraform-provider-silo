data "silo_iam_groups" "all" {}

output "group_names" {
  value = data.silo_iam_groups.all.groups[*].name
}
