data "silo_notify_mqtt" "example" {
  name = "my-mqtt"
}

output "mqtt_broker" {
  value = data.silo_notify_mqtt.example.broker
}
