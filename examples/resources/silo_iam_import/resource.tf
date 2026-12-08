data "silo_iam_export" "source_cluster" {
  provider = silo.source
}

resource "silo_iam_import" "target_cluster" {
  provider = silo.target

  iam_data = data.silo_iam_export.source_cluster.iam_data
}

output "imported_users" {
  value = silo_iam_import.target_cluster.added_users
}

output "imported_policies" {
  value = silo_iam_import.target_cluster.added_policies
}
