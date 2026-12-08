resource "silo_iam_group" "developer" {
  name = "developer"
}

resource "silo_iam_user" "user_one" {
  name = "test-user"
}

resource "silo_iam_user" "user_two" {
  name = "test-user-two"
}

resource "silo_iam_group_membership" "developer" {
    name = "tf-testing-group-membership"

  users = [
    "${silo_iam_user.user_one.name}",
    "${silo_iam_user.user_two.name}",
  ]

  group = silo_iam_group.developer.name
}

output "minio_name" {
  value = "${silo_iam_group_membership.developer.id}"
}

output "minio_users" {
  value = "${silo_iam_group_membership.developer.users}"
}

output "minio_group" {
  value = "${silo_iam_group_membership.developer.group}"
}