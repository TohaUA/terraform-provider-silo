terraform {
  required_providers {
    silo = {
      source = "tohaua/silo"
    }
  }
}

provider "silo" {
  minio_server   = "localhost:9000"
  minio_user     = "minioadmin"
  minio_password = "minioadmin"
  minio_ssl      = false
}

data "silo_health_status" "cluster" {}

output "cluster_health" {
  value = {
    healthy              = data.silo_health_status.cluster.healthy
    live                 = data.silo_health_status.cluster.live
    ready                = data.silo_health_status.cluster.ready
    write_quorum         = data.silo_health_status.cluster.write_quorum
    read_quorum          = data.silo_health_status.cluster.read_quorum
    safe_for_maintenance = data.silo_health_status.cluster.safe_for_maintenance
  }
}

# Example: Conditional resource creation based on health
resource "silo_s3_bucket" "example" {
  count  = data.silo_health_status.cluster.healthy ? 1 : 0
  bucket = "my-bucket"
}
