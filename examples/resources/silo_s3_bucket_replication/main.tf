terraform {
  required_providers {
    silo = {
      source  = "tohaua/silo"
      version = ">= 3.0.0"
    }
  }
}

provider "silo" {
  minio_server   = var.minio_server_a
  minio_region   = var.minio_region_a
  minio_user     = var.minio_user_a
  minio_password = var.minio_password_a
}

provider "silo" {
  alias = "deployment_b"
  minio_server   = var.minio_server_b
  minio_region   = var.minio_region_b
  minio_user     = var.minio_user_b
  minio_password = var.minio_password_b
}

