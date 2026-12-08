data "silo_s3_bucket_tags" "my_bucket" {
  bucket = "my-bucket"
}

output "environment" {
  value = data.silo_s3_bucket_tags.my_bucket.tags["Environment"]
}
