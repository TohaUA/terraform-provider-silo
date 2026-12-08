data "silo_notify_postgres" "example" {
  name = "my-postgres"
}

output "postgres_table" {
  value = data.silo_notify_postgres.example.table
}
