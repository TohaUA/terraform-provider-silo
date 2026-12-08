data "silo_bucket_metadata_export" "example" {
  bucket = "my-bucket"
}

output "metadata" {
  value = data.silo_bucket_metadata_export.example.metadata
}
