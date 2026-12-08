resource "silo_iam_group" "developer" {
  name = "developer"
}

resource "silo_iam_policy" "test_policy" {
  name   = "state-terraform-s3"
  policy = <<EOF
{
  "Version":"2012-10-17",
  "Statement": [
    {
      "Sid":"ListAllBucket",
      "Effect": "Allow",
      "Action": ["s3:PutObject"],
      "Principal":"*",
      "Resource": "arn:aws:s3:::state-terraform-s3/*"
    }
  ]
}
EOF
}

resource "silo_iam_group_policy_attachment" "developer" {
  group_name  = silo_iam_group.developer.name
  policy_name = silo_iam_policy.test_policy.id
}

output "minio_name" {
  value = silo_iam_group_policy_attachment.developer.id
}

output "minio_group" {
  value = silo_iam_group_policy_attachment.developer.group_name
}

output "minio_policy" {
  value = silo_iam_group_policy_attachment.developer.policy_name
}
