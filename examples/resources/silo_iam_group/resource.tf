resource "silo_iam_group" "developer" {
  name = "developer"
}

output "minio_user_group" {
  value = silo_iam_group.developer.group_name
}