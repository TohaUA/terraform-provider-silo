data "silo_bucket_metadata_export" "source" {
  bucket = "source-bucket"
}

resource "silo_bucket_metadata_import" "example" {
  bucket   = "target-bucket"
  metadata = data.silo_bucket_metadata_export.source.metadata
}
