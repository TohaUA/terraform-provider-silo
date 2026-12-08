terraform {
  required_providers {
    silo = {
      source = "tohaua/silo"
    }
  }
}

provider "silo" {
  minio_server   = "localhost:9000"
  minio_user     = "minioadmin"
  minio_password = "minioadmin"
  minio_ssl      = false
}

# Create a user first
resource "silo_iam_user" "test_user" {
  name = "test-user"
}

# Then create an accesskey for that user
resource "silo_accesskey" "test_key" {
  user   = silo_iam_user.test_user.name
  status = "enabled"
  # Optionally specify access_key and secret_key
  # access_key = "custom_access_key"
  # secret_key = "custom_secret_key"
}

resource "silo_accesskey" "test_key_with_policy" {
  user   = silo_iam_user.test_user.name
  status = "enabled"
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = [
          "s3:ListBucket",
          "s3:GetObject",
        ]
        Effect   = "Allow"
        Resource = ["arn:aws:s3:::*"]
      }
    ]
  }) # Attach policy (use file() or jsonencode())
}

# If you want to attach a policy to the user
resource "silo_iam_policy" "test_policy" {
  name = "test-policy"
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = [
          "s3:ListBucket",
          "s3:GetObject",
        ]
        Effect   = "Allow"
        Resource = ["arn:aws:s3:::*"]
      }
    ]
  })
}

resource "silo_iam_user_policy_attachment" "test_attachment" {
  user_name   = silo_iam_user.test_user.name
  policy_name = silo_iam_policy.test_policy.id
}

# Output the generated access and secret keys
output "access_key" {
  value = silo_accesskey.test_key.access_key
}

output "secret_key" {
  value     = silo_accesskey.test_key.secret_key
  sensitive = true
}

output "access_key_with_policy" {
  value = silo_accesskey.test_key_with_policy.access_key
}

output "secret_key_with_policy" {
  value     = silo_accesskey.test_key_with_policy.secret_key
  sensitive = true
}
