# Terraform provider for Silo

Manage buckets, objects, replication and IAM on [PGSTY Silo](https://github.com/pgsty/silo). This repository is a modified fork (2026) of [aminueza/terraform-provider-minio](https://github.com/aminueza/terraform-provider-minio), published under the Terraform address `tohaua/silo`.

```hcl
terraform {
  required_providers {
    silo = {
      source = "tohaua/silo"
    }
  }
}

provider "silo" {
  minio_server = "localhost:9000"
}

resource "silo_s3_bucket" "logs" {
  bucket = "application-logs"
}
```

Set `SILO_USER` and `SILO_PASSWORD` for authentication. The provider also accepts `SILO_ENDPOINT` and `SILO_ENABLE_HTTPS`. Silo server containers use their own configuration variables, including `MINIO_ROOT_USER` and `MINIO_ROOT_PASSWORD`. See the [provider reference](docs/index.md) and [examples](examples/).

## Migrate an existing workspace

1. Back up the state securely. It can contain service-account secrets. Run `terraform plan` against the old provider and resolve any unexpected changes.
2. In every affected module, keep the local provider name `minio` and change its source to `tohaua/silo`. Select an available Silo provider version. Keep existing provider aliases, `minio_*` arguments and resource types in place.

   ```hcl
   terraform {
     required_providers {
       minio = {
         source = "tohaua/silo"
       }
     }
   }
   ```

3. Run `terraform init`, then `terraform state replace-provider aminueza/minio tohaua/silo` in each affected workspace. Review the proposed state update. Run `terraform init` again to reconcile the dependency lock file.
4. Run `terraform plan` and confirm it reports no changes before applying anything. The source-address migration preserves resource addresses and state, including stored credentials. Keep existing managed resources under their original type names. Changing a type such as `minio_s3_bucket` to `silo_s3_bucket` is a separate state migration.

## Development

Run `task build` to build the plugin or `task install` to install the development build in the local Terraform plugin directory. Run `go test ./...` for unit tests and `task generate-docs` to update the Registry documentation.

For acceptance tests with a disposable local stack:

```sh
docker compose up -d silo secondsilo thirdsilo fourthsilo
task test
docker compose down
```

The first Silo console listens on port 9001. The server image includes the `mcli` client.

## License

[AGPL-3.0](LICENSE) — modified fork of [aminueza/terraform-provider-minio](https://github.com/aminueza/terraform-provider-minio) (2026).
