# Silo/MinIO provider — authentication & configuration

Full provider configuration for `tohaua/silo` (fork of `aminueza/minio`). The
provider **source is `tohaua/silo`**. `minio_server` is a bare `host:port` (no
scheme); TLS is controlled by `minio_ssl`, not by an `https://` prefix.

Deprecated `minio_*` aliases are registered for resources, data sources, and
`silo_sts_credentials` (`minio_sts_credentials`) to support migrating existing
workspaces from `aminueza/minio`. Keep provider configuration attribute names
(`minio_server`, `minio_user`, etc.) unchanged — they are the same on `silo`.

## All provider arguments

| Argument | Req? | Default | Env var (`SILO_*` / `MINIO_*`) | Notes |
|---|---|---|---|---|
| `minio_server` | **yes** | — | `SILO_ENDPOINT` / `MINIO_ENDPOINT` | `host:port`. |
| `minio_user` | no | — | `SILO_USER` / `MINIO_USER` | access key. Conflicts with `minio_access_key`. |
| `minio_password` | no | — | `SILO_PASSWORD` / `MINIO_PASSWORD` | secret key (sensitive). Conflicts with `minio_secret_key`. |
| `minio_access_key` | no | — | `SILO_ACCESS_KEY` / `MINIO_ACCESS_KEY` | **deprecated** → use `minio_user`. |
| `minio_secret_key` | no | — | `SILO_SECRET_KEY` / `MINIO_SECRET_KEY` | **deprecated** → use `minio_password`. |
| `minio_session_token` | no | `""` | `SILO_SESSION_TOKEN` / `MINIO_SESSION_TOKEN` | temporary STS credentials. |
| `minio_region` | no | `us-east-1` | `SILO_REGION` / `MINIO_REGION` | signing region; **must match** S3-compat backends. |
| `minio_api_version` | no | `v4` | — | only `v2` or `v4`. |
| `minio_ssl` | no | `false` | `SILO_ENABLE_HTTPS` / `MINIO_ENABLE_HTTPS` | enable TLS. |
| `minio_insecure` | no | `false` | `SILO_INSECURE` / `MINIO_INSECURE` | skip TLS cert verification. |
| `minio_cacert_file` | no | — | `SILO_CACERT_FILE` / `MINIO_CACERT_FILE` | CA cert path. |
| `minio_cert_file` | no | — | `SILO_CERT_FILE` / `MINIO_CERT_FILE` | client cert (mTLS). |
| `minio_key_file` | no | — | `SILO_KEY_FILE` / `MINIO_KEY_FILE` | client key (mTLS, sensitive). |
| `minio_debug` | no | `false` | `SILO_DEBUG` / `MINIO_DEBUG` | logs S3 and admin request and response headers at DEBUG (`TF_LOG=DEBUG`); secrets redacted. |
| `skip_bucket_tagging` | no | `false` | `SILO_SKIP_BUCKET_TAGGING` / `MINIO_SKIP_BUCKET_TAGGING` | legacy-compat flag. |
| `s3_compat_mode` | no | `false` | `SILO_S3_COMPAT_MODE` / `MINIO_S3_COMPAT_MODE` | for non-MinIO S3 backends (see below). |
| `minio_edition` | no | auto-detect | `SILO_EDITION` / `MINIO_EDITION` | force e.g. `AIStor`. |
| `request_timeout_seconds` | no | `30` | `SILO_REQUEST_TIMEOUT_SECONDS` / `MINIO_REQUEST_TIMEOUT_SECONDS` | per-request timeout. |
| `max_retries` | no | `6` | `SILO_MAX_RETRIES` / `MINIO_MAX_RETRIES` | retry attempts. |
| `retry_delay_ms` | no | `1000` | `SILO_RETRY_DELAY_MS` / `MINIO_RETRY_DELAY_MS` | backoff base. |
| `assume_role` | no | — | (sub-args) | STS AssumeRole block (max 1). |
| `assume_role_with_web_identity` | no | — | (sub-args) | OIDC web-identity block (max 1). |

**Auth precedence:** explicit provider arguments override `SILO_*` environment
variables, which override `MINIO_*`. Canonical credential pair is `minio_user` /
`minio_password`; do not also set the deprecated `minio_access_key` /
`minio_secret_key` (they conflict).

## STS: `assume_role`

```hcl
provider "silo" {
  minio_server = "minio.example.com:9000"
  minio_ssl    = true
  assume_role {
    role_arn         = "arn:aws:iam::000000000000:role/my-role"  # env SILO_ASSUME_ROLE_ARN / MINIO_ASSUME_ROLE_ARN
    session_name     = "terraform"                                # default "terraform"
    duration_seconds = 3600                                       # default 3600
    policy           = jsonencode({ ... })                        # optional inline session policy
    external_id      = "..."                                      # optional
  }
}
```

## OIDC: `assume_role_with_web_identity`

For CI (GitHub Actions, GitLab CI) or Kubernetes service-account tokens:
```hcl
provider "silo" {
  minio_server = "minio.example.com:9000"
  minio_ssl    = true
  assume_role_with_web_identity {
    web_identity_token_file = "/var/run/secrets/token"  # env SILO_WEB_IDENTITY_TOKEN_FILE / MINIO_WEB_IDENTITY_TOKEN_FILE
    # web_identity_token    = var.oidc_token            # env SILO_WEB_IDENTITY_TOKEN / MINIO_WEB_IDENTITY_TOKEN
    duration_seconds        = 3600
  }
}
```

## mTLS

```hcl
provider "silo" {
  minio_server      = "minio.example.com:9000"
  minio_ssl         = true
  minio_cacert_file = "/etc/minio/ca.crt"
  minio_cert_file   = "/etc/minio/client.crt"
  minio_key_file    = "/etc/minio/client.key"
}
```
Use `minio_insecure = true` only for self-signed certs in non-production.

## S3-compatible (non-MinIO) backends

Set `s3_compat_mode = true` for Cloudflare R2, Backblaze B2, DigitalOcean Spaces,
Hetzner Object Storage, Versity Gateway, etc.
```hcl
provider "silo" {
  minio_server   = "<account>.r2.cloudflarestorage.com"
  minio_region   = "auto"          # set to the backend's actual region — mismatches fail signing
  minio_user     = var.access_key
  minio_password = var.secret_key
  minio_ssl      = true
  s3_compat_mode = true
}
```
**Caveats:**
- In compat mode a **read** of a feature the backend doesn't implement keeps
  the resource in state with its last written attributes and logs a warning;
  a **create or update** of that feature still **fails**, naming the feature
  and `s3_compat_mode`. Remove such resources from the configuration rather
  than expect them to be skipped.
- MinIO-specific features (IAM users/groups/policies, service accounts, server
  config, site replication, notify targets, audit) require a **real MinIO
  server** and won't work against generic S3.
- Region is the most common failure: many gateways reject a mismatched signing
  region with an opaque `AccessDenied`/signature error.

## Secrets handling (summary)

- Source credentials from env vars (`SILO_*` or `MINIO_*`) or `TF_VAR_*`-fed
  variables; never commit them in HCL.
- Generated secrets (`silo_iam_service_account.secret_key`,
  `silo_iam_user.secret`) are sensitive and persist in **state** — protect state.
- Prefer write-only secret args (`secret_wo`, `secret_key_wo`) where available
  (Terraform ≥ 1.11) so values never enter state, `silo_accesskey` whose
  `secret_key` is write-only by design, or the `silo_sts_credentials` ephemeral
  resource for short-lived STS credentials that never touch state.
- Never print a secret value back to the user; point them to the output/resource.

## Licensing note

The provider is **AGPL-3.0** (inherited from `aminueza/minio` v2.0.0+). If that
matters for the user's distribution model, flag it — it only affects the
provider binary's license, not the data or buckets it manages.
