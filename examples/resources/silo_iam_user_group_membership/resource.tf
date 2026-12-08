resource "silo_iam_user" "user" {
  name = "example-user"
}

resource "silo_iam_group" "developers" {
  name = "developers"
}

resource "silo_iam_group" "admins" {
  name = "admins"
}

resource "silo_iam_user_group_membership" "example" {
  user = silo_iam_user.user.name

  groups = [
    silo_iam_group.developers.name,
    silo_iam_group.admins.name,
  ]
}
