# Buckets whose objects are tagged in resource.tf.

resource "silo_s3_bucket" "data" {
  bucket = "data"
}

resource "silo_s3_bucket" "logs" {
  bucket = "logs"
}
