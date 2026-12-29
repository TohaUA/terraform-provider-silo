# Terraform provider for Silo

Manage buckets, objects, replication and IAM on [PGSTY Silo](https://github.com/pgsty/silo). This repository is a modified fork (2026) of [aminueza/terraform-provider-minio](https://github.com/aminueza/terraform-provider-minio), published on the Terraform Registry as [`tohaua/silo`](https://registry.terraform.io/providers/tohaua/silo).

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
docker compose up -d minio secondminio thirdminio fourthminio
task test
docker compose down
```

The first Silo console listens on port 9001. The server image includes the `mc` client.

## Installing from GitHub Releases

If you prefer not to pull from the Terraform Registry (or are working in an air-gapped environment), you can install binaries from [GitHub Releases](https://github.com/TohaUA/terraform-provider-silo/releases) or a local build using Terraform's `dev_overrides` or `filesystem_mirror` configuration.

For local development, build from a working copy and configure `dev_overrides` (Terraform uses the override for provider execution without running `terraform init`):

```hcl
# ~/.terraformrc
provider_installation {
  dev_overrides {
    "tohaua/silo" = "/path/to/your/clone/of/terraform-provider-silo"
  }
  direct {}
}
```

```sh
go build -o terraform-provider-silo .
```

For routine use and CI with `terraform init` and `.terraform.lock.hcl`, place the release ZIP archives from [GitHub Releases](https://github.com/TohaUA/terraform-provider-silo/releases) in a `filesystem_mirror` directory using the packed layout:

```text
<mirror>/registry.terraform.io/tohaua/silo/terraform-provider-silo_<version>_<os>_<arch>.zip
```

```hcl
# ~/.terraformrc
provider_installation {
  filesystem_mirror {
    path    = "/path/to/mirror"
    include = ["registry.terraform.io/tohaua/silo"]
  }
  direct {
    exclude = ["registry.terraform.io/tohaua/silo"]
  }
}
```

Run `terraform init -upgrade` to initialize against the mirror, and record checksums for additional platforms in `.terraform.lock.hcl` when needed:

```sh
terraform providers lock -fs-mirror=/path/to/mirror -platform=linux_amd64 -platform=darwin_arm64
```

### Verifying a release

Each [GitHub release](https://github.com/TohaUA/terraform-provider-silo/releases) includes platform ZIP files, `terraform-provider-silo_<version>_manifest.json`, a SHA-256 checksum list, and a detached GPG signature for that list. Save the release signing public key as `release-signing-key.asc`, set `version` to the downloaded release version, and verify from the asset directory:

```sh
version=1.0.0
checksums="terraform-provider-silo_${version}_SHA256SUMS"
gpg --import release-signing-key.asc &&
gpg --verify "${checksums}.sig" "${checksums}" &&
sha256sum -c --ignore-missing "${checksums}"
```

## License

[AGPL-3.0](LICENSE) — modified fork of [aminueza/terraform-provider-minio](https://github.com/aminueza/terraform-provider-minio) (2026).
