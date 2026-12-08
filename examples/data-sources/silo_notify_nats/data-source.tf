data "silo_notify_nats" "example" {
  name = "my-nats"
}

output "nats_subject" {
  value = data.silo_notify_nats.example.subject
}
