data "silo_notify_elasticsearch" "example" {
  name = "my-elasticsearch"
}

output "elasticsearch_index" {
  value = data.silo_notify_elasticsearch.example.index
}
