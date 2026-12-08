
output "minio_id" {
  value = silo_iam_policy.test_policy.id
}

output "minio_policy" {
  value = silo_iam_policy.test_policy.policy
}