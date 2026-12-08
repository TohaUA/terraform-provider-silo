resource "silo_s3_bucket" "data" {
  bucket         = "my-data-bucket"
  object_locking = true
}

resource "silo_s3_object" "document" {
  bucket_name = silo_s3_bucket.data.id
  object_name = "important/document.pdf"
  content     = "important content"
}

resource "silo_s3_object_legal_hold" "hold" {
  bucket = silo_s3_bucket.data.id
  key    = silo_s3_object.document.object_name
  status = "ON"
}
