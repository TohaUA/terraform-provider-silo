output "user_minio_user" {
  value = silo_iam_user.minio_user.id
}

output "minio_user_status" {
  value = silo_iam_user.minio_user.status
}

output "minio_user_secret" {
  value     = silo_iam_user.minio_user.secret
  sensitive = true
}
