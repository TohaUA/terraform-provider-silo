# Create a bucket with object locking enabled
resource "silo_s3_bucket" "compliance_bucket" {
  bucket         = "compliance-data"
  object_locking = true
}

# Configure default retention policy with days
resource "silo_s3_bucket_object_lock_configuration" "compliance" {
  bucket              = silo_s3_bucket.compliance_bucket.bucket
  object_lock_enabled = "Enabled"

  rule {
    default_retention {
      mode = "COMPLIANCE"
      days = 2555 # 7 years in days
    }
  }
}

# Example with years for financial records
resource "silo_s3_bucket" "financial_records" {
  bucket         = "financial-records"
  object_locking = true
}

resource "silo_s3_bucket_object_lock_configuration" "financial" {
  bucket = silo_s3_bucket.financial_records.bucket

  rule {
    default_retention {
      mode  = "COMPLIANCE"
      years = 7
    }
  }
}

# Example with GOVERNANCE mode for backups
resource "silo_s3_bucket" "backup_bucket" {
  bucket         = "daily-backups"
  object_locking = true
}

resource "silo_s3_bucket_object_lock_configuration" "backups" {
  bucket = silo_s3_bucket.backup_bucket.bucket

  rule {
    default_retention {
      mode = "GOVERNANCE"
      days = 90
    }
  }
}
