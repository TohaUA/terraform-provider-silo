data "silo_iam_user" "example" {
  name = "existing-user"
}

output "user_status" {
  value = data.silo_iam_user.example.status
}

output "user_details" {
  value = {
    name   = data.silo_iam_user.example.id
    status = data.silo_iam_user.example.status
  }
}

resource "silo_iam_user_policy_attachment" "conditional" {
  count = data.silo_iam_user.example.status == "enabled" ? 1 : 0

  user_name   = data.silo_iam_user.example.id
  policy_name = "readonly-policy"
}
