terraform {
  required_providers {
    silo = {
      source  = "tohaua/silo"
      version = ">= 0.1.0"
    }
  }
}

provider "silo" {
  minio_server   = var.minio_server
  minio_region   = var.minio_region
  minio_user     = var.minio_user
  minio_password = var.minio_password
}

