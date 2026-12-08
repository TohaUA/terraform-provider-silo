data "silo_s3_buckets" "all" {}

output "bucket_names" {
  value = data.silo_s3_buckets.all.buckets[*].name
}
