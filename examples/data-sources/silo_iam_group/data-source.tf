data "silo_iam_group" "admins" {
  name = "admins"
}

output "admin_members" {
  value = data.silo_iam_group.admins.members
}
