resource "silo_iam_group" "developer" {
  name = "developer"
}

resource "silo_iam_group_policy" "test_policy" {
  name = "state-terraform-s3"
  group = "${silo_iam_group.developer.id}"
  policy    = <<EOF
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

output "minio_name" {
  value = silo_iam_group_policy.test_policy.id
}

output "minio_policy" {
  value = silo_iam_group_policy.test_policy.name
}

output "minio_group" {
  value = silo_iam_group_policy.test_policy.group
}