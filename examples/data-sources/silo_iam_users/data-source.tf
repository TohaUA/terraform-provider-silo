data "silo_iam_users" "all_enabled" {
  status = "enabled"
}

output "enabled_user_count" {
  value = length(data.silo_iam_users.all_enabled.users)
}

output "enabled_user_names" {
  value = [for user in data.silo_iam_users.all_enabled.users : user.name]
}

data "silo_iam_users" "team" {
  name_prefix = "team-"
  status      = "enabled"
}

output "team_users" {
  value = data.silo_iam_users.team.users
}

data "silo_iam_users" "all" {
  status = "all"
}

output "total_users" {
  value = length(data.silo_iam_users.all.users)
}

resource "silo_iam_user_policy_attachment" "readonly_for_all" {
  for_each = {
    for user in data.silo_iam_users.all_enabled.users :
    user.name => user
  }

  user_name   = each.key
  policy_name = "readonly-policy"
}
