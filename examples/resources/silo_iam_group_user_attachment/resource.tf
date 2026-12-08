resource "silo_iam_group" "developer" {
  name = "developer"
}
resource "silo_iam_user" "user_one" {
  name = "test-user"
}

resource "silo_iam_group_user_attachment" "developer" {
  group_name = silo_iam_group.developer.name
  user_name  = silo_iam_user.user_one.name
}

output "minio_name" {
  value = silo_iam_group_user_attachment.developer.id
}

output "minio_group" {
  value = silo_iam_group_user_attachment.developer.group_name
}

output "minio_user" {
  value = silo_iam_group_user_attachment.developer.user_name
}