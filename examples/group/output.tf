output "minio_user_group" {
  value = silo_iam_group_membership.developer.users
}
