data "silo_notify_kafka" "example" {
  name = "my-kafka"
}

output "kafka_brokers" {
  value = data.silo_notify_kafka.example.brokers
}
