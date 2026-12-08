data "silo_notify_mysql" "example" {
  name = "my-mysql"
}

output "mysql_table" {
  value = data.silo_notify_mysql.example.table
}
