output "minio_id" {
  value = silo_s3_bucket.state_terraform_s3.id
}

output "minio_url" {
  value = silo_s3_bucket.state_terraform_s3.bucket_domain_name
}