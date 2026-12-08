data "silo_notify_redis" "example" {
  name = "my-redis"
}

output "redis_key" {
  value = data.silo_notify_redis.example.key
}
