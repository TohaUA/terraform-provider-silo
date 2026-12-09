terraform {
  required_providers {
    silo = {
      source  = "tohaua/silo"
      version = ">= 0.1.0"
    }
    vault = {
      source  = "hashicorp/vault"
      version = "~> 5"
    }
  }
}

provider "silo" {
  minio_server   = "https://minio1.example.com"
  minio_user     = "minioadmin"
  minio_password = "minio123"
}
