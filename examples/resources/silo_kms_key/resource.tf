# Create a KMS encryption key
resource "silo_kms_key" "example" {
  key_id = "my-encryption-key"
}
