# Silo/MinIO provider — resources reference

Exact schemas and the full inventory for `tohaua/silo` (fork of
`aminueza/minio`). Argument names are verified against the provider's generated
docs and source schemas. When in doubt about a resource not detailed here, run
`terraform providers schema -json` or check
`https://registry.terraform.io/providers/tohaua/silo/latest/docs/resources/<name>`
(or `.../actions/<name>`; URL omits the `silo_` prefix).

## Contents

- [Full inventory](#full-inventory) — every resource and action, grouped, one line each
- [Exact schemas: S3 bucket & object](#exact-schemas-s3-bucket--object)
- [Exact schemas: IAM](#exact-schemas-iam)
- [Clarifications](#clarifications) — which of several similar resources to use
- [Import syntax](#import-syntax)

---

## Full inventory

### S3 bucket & object
- `silo_s3_bucket` — create/manage a bucket (name, acl, force_destroy, object lock).
- `silo_s3_bucket_policy` — full bucket policy from raw JSON.
- `silo_s3_bucket_anonymous_access` — canned/anonymous public access for a bucket.
- `silo_s3_bucket_versioning` — versioning configuration.
- `silo_s3_bucket_replication` — bucket-to-bucket replication rules.
- `silo_s3_bucket_retention` — default object-lock retention mode/period.
- `silo_s3_bucket_object_lock_configuration` — object-lock configuration.
- `silo_s3_bucket_notification` — event notifications (queue/topic/lambda targets).
- `silo_s3_bucket_server_side_encryption` — bucket default SSE (AES256 / aws:kms).
- `silo_s3_bucket_cors` — CORS rules.
- `silo_s3_bucket_quota` — bucket size quota.
- `silo_s3_bucket_lifecycle` — lifecycle (ILM) rules, AWS-parity block schema. **Preferred.**
- `silo_s3_bucket_tags` — bucket tags.
- `silo_s3_object` — upload/manage an object.
- `silo_s3_object_tags` — object tags.
- `silo_s3_object_legal_hold` — object legal hold.
- `silo_s3_object_retention` — per-object retention.
- `silo_s3_incomplete_upload_cleanup` — abort/clean incomplete multipart uploads.

### IAM
- `silo_iam_user` — IAM user.
- `silo_iam_group` — IAM group.
- `silo_iam_group_membership` — group-centric authoritative membership set.
- `silo_iam_user_group_membership` — user-centric authoritative group set.
- `silo_iam_group_user_attachment` — single user↔group edge (non-authoritative).
- `silo_iam_service_account` — service account; emits access/secret key pair.
- `silo_iam_policy` — managed (named) policy.
- `silo_iam_group_policy` — inline policy embedded on a group.
- `silo_iam_user_policy_attachment` — attach a managed policy to a user.
- `silo_iam_group_policy_attachment` — attach a managed policy to a group.
- `silo_iam_import` — bulk import of IAM entities.

### LDAP / external IdP
- `silo_iam_ldap_user_policy_attachment` — attach policy to an LDAP user DN.
- `silo_iam_ldap_group_policy_attachment` — attach policy to an LDAP group DN.
- `silo_iam_idp_openid` — OpenID Connect IdP configuration.
- `silo_iam_idp_ldap` — LDAP IdP configuration.
- `silo_iam_idp_tls` — `identity_tls` config for X.509 client-cert STS (`AssumeRoleWithCertificate`; `skip_verify`, `comment`). Server enables the API via `MINIO_IDENTITY_TLS_ENABLE`; restart required.
- `silo_iam_idp_plugin` — `identity_plugin` external HTTP auth service for `AssumeRoleWithCustomToken` (`url`, `role_policy`, optional `auth_token`, `role_id`, `comment`). MinIO probes `url` on write; restart required.

### ILM / KMS / access keys
- `silo_ilm_policy` — **legacy** lifecycle (string durations); see clarification vs `silo_s3_bucket_lifecycle`.
- `silo_ilm_tier` — remote transition tier (e.g. to another S3/cloud).
- `silo_kms_key` — KMS key.
- `silo_accesskey` — access key for a user (write-only secret; not exported).

### Server configuration
- `silo_config` — generic server config key/value.
- `silo_config_restore` — restore server config from a backup.
- `silo_server_config_api` — typed server config: API subsystem.
- `silo_server_config_region` — typed server config: region/bucket lookup.
- `silo_server_config_scanner` — typed server config: object scanner.
- `silo_server_config_heal` — typed server config: auto-heal.
- `silo_server_config_storage_class` — typed server config: storage classes.
- `silo_server_config_etcd` — typed server config: etcd.
- `silo_server_config_ilm` — typed server config: ILM subsystem (`transition_workers`, `expiration_workers`, default `100`, min `1`). Dynamic (no restart); `MINIO_ILM_TRANSITION_WORKERS` / `MINIO_ILM_EXPIRATION_WORKERS` take precedence (overlaps `silo_server_config_api`'s `transition_workers`).
- `silo_server_config_batch` — typed server config: batch subsystem (`replication_workers_wait`, `keyrotation_workers_wait`, `expiration_workers_wait`, default `"0ms"`). Dynamic (no restart); `MINIO_BATCH_*_WORKERS_WAIT` take precedence.
- `silo_server_config_drive` — typed server config: drive subsystem (`max_timeout`, Go duration `> 1s`, default `"30s"`). Dynamic (no restart); `MINIO_DRIVE_MAX_TIMEOUT` takes precedence.
- `silo_lambda_webhook` — S3 Object Lambda webhook target (`name`, `endpoint`, optional `enable`, `auth_token`, `client_cert`/`client_key`, `comment`). Checks enabled target endpoints on write; restart required.
- `silo_audit_webhook` / `silo_audit_kafka` — audit log targets.
- `silo_logger_webhook` — logger webhook target.
- `silo_site_replication` — multi-site (active-active) replication setup.
- `silo_prometheus_bearer_token` — Prometheus scrape bearer token.

### Notification targets (server-side event destinations)
- `silo_notify_webhook`, `silo_notify_amqp`, `silo_notify_kafka`,
  `silo_notify_mqtt`, `silo_notify_nats`, `silo_notify_nsq`,
  `silo_notify_mysql`, `silo_notify_postgres`,
  `silo_notify_elasticsearch`, `silo_notify_redis`.

### Pool / batch / service
- `silo_pool_rebalance` — trigger a pool rebalance.
- `silo_pool_decommission` — decommission a pool.
- `silo_batch_job` — server-side batch job (replicate/expire/keyrotate).
- `silo_bucket_metadata_import` — import bucket metadata.
- `silo_service_action` — restart/stop service action.

### Actions (Terraform ≥ 1.14)
Invoke via `terraform apply -invoke=action.<type>.<name>` or a resource `lifecycle { action_trigger { ... } }` block.
- `silo_service_restart` — restart the MinIO server (`wait_for_ready` default `true`, `timeout` default `"5m"`).
- `silo_s3_abort_incomplete_uploads` — abort incomplete multipart uploads (`bucket` required, optional `prefix`; plain S3 API, works on any S3-compatible backend).
- `silo_pool_rebalance_start` — start a multi-pool rebalance (`wait_for_completion` default `false`, `timeout` default `"24h"`; requires ≥ 2 pools).
- `silo_pool_decommission_start` — start decommissioning a server pool (`pool` required, `wait_for_completion` default `false`, `timeout` default `"24h"`; irreversible through Terraform).

### List resources (Terraform ≥ 1.14)
Declare in a `.tfquery.hcl` file and run `terraform query` (or `terraform query -generate-config-out=generated.tf` with `include_resource = true`).
- `silo_s3_bucket` — list buckets via S3 `ListBuckets` (optional `prefix`; works on S3-compatible backends).
- `silo_iam_user` — list IAM users (admin API).
- `silo_iam_group` — list IAM groups (admin API).
- `silo_iam_policy` — list IAM policies, excluding MinIO's five built-ins unless `include_builtin = true` (admin API).
- `silo_iam_service_account` — list service accounts for a required `user` (admin API).

### Ephemeral resources
- `silo_sts_credentials` — obtain short-lived STS AssumeRole credentials without writing them to Terraform state (deprecated alias: `minio_sts_credentials`).

---

## Exact schemas: S3 bucket & object

### `silo_s3_bucket`
All args optional. Use **either** `bucket` or `bucket_prefix` (prefix is create-only).
```hcl
resource "silo_s3_bucket" "this" {
  bucket         = "my-bucket"      # OR bucket_prefix; exact name
  acl            = "private"        # default "private"
  force_destroy  = false            # true deletes all objects (incl. locked) on destroy
  object_locking = false            # enable object lock at creation (immutable later)
  quota          = 1073741824       # bytes (optional)
  tags           = { Env = "prod" }
}
```
- `acl` canned values: `private` (default), `public`, `public-read`, `public-read-write`, `public-write`.
- Exported: `arn`, `bucket_domain_name`, `id`.

### `silo_s3_bucket_policy`
```hcl
resource "silo_s3_bucket_policy" "this" {
  bucket = "my-bucket"            # REQUIRED
  policy = jsonencode({ ... })    # REQUIRED — full policy JSON
}
```

### `silo_s3_bucket_anonymous_access`
```hcl
resource "silo_s3_bucket_anonymous_access" "this" {
  bucket      = "my-bucket"       # REQUIRED
  access_type = "public-read"     # public | public-read | public-read-write | public-write
  # policy    = jsonencode({...}) # optional custom JSON; wins over access_type if both set
}
```
Do **not** also put a `silo_s3_bucket_policy` on the same bucket — they write the same underlying policy.

### `silo_s3_bucket_versioning`
```hcl
resource "silo_s3_bucket_versioning" "this" {
  bucket = "my-bucket"            # REQUIRED
  versioning_configuration {      # REQUIRED (max 1)
    status            = "Enabled" # Enabled | Suspended
    exclude_folders   = false
    excluded_prefixes = ["tmp/"]
  }
}
```

### `silo_s3_bucket_lifecycle` (preferred lifecycle resource)
Integer `days`; block-form `filter`/`expiration`/`transition`.
```hcl
resource "silo_s3_bucket_lifecycle" "this" {
  bucket = "my-bucket"            # REQUIRED
  rule {                          # REQUIRED (≥1)
    id     = "expire-logs"        # REQUIRED (≤255 chars)
    status = "Enabled"            # Enabled | Disabled (default Enabled)

    filter {                                   # optional (max 1)
      prefix                   = "logs/"       # cannot combine with top-level `tag`
      object_size_greater_than = 10485760
      object_size_less_than    = 104857600
      tag { key = "k" value = "v" }            # single tag (max 1)
      and {                                    # composite AND (max 1)
        prefix                   = "reports/"
        tags                     = { retain = "long" }
        object_size_greater_than = 1024
      }
    }
    expiration {                               # optional (max 1)
      days                         = 30        # int; mutually exclusive with `date`
      # date                       = "2025-12-31"
      expired_object_delete_marker = false
    }
    transition {                               # optional (max 1)
      storage_class = "GLACIER"                # REQUIRED in block
      days          = 60                       # int; OR `date`
    }
    noncurrent_version_expiration {            # needs versioning
      noncurrent_days           = 180          # REQUIRED int
      newer_noncurrent_versions = 3
    }
    noncurrent_version_transition {            # needs versioning
      noncurrent_days = 90                      # REQUIRED int
      storage_class   = "GLACIER"               # REQUIRED
    }
    abort_incomplete_multipart_upload {
      days_after_initiation = 7                 # REQUIRED int; can't combine with tag filters
    }
  }
}
```

### `silo_ilm_policy` (legacy)
String durations (`"90d"`); scalar `filter`/`expiration`. Same underlying config as
`silo_s3_bucket_lifecycle` — never use both on one bucket.
```hcl
resource "silo_ilm_policy" "this" {
  bucket = "my-bucket"            # REQUIRED
  rule {                          # REQUIRED (≥1)
    id         = "rule1"          # REQUIRED
    status     = "Enabled"
    expiration = "90d"            # STRING: "5d" | "1970-01-01" | "DeleteMarker"
    filter     = "documents/"     # STRING prefix
    tags       = { env = "test" }
    transition {
      storage_class = "GLACIER"   # REQUIRED
      days          = "30d"       # STRING "Nd"; OR date "YYYY-MM-DD"
    }
    noncurrent_expiration {
      days           = "365d"     # REQUIRED STRING
      newer_versions = 5
    }
  }
}
```

### `silo_s3_bucket_replication`
Source bucket must be versioned. `target.secret_key` is sensitive.
```hcl
resource "silo_s3_bucket_replication" "this" {
  bucket         = "source-bucket"  # REQUIRED (versioned)
  resync_version = 0                # bump to resync existing objects
  rule {
    enabled                     = true
    delete_replication          = true
    delete_marker_replication   = true
    existing_object_replication = true
    metadata_sync               = true   # must be true for two-way
    prefix                      = "data/"
    priority                    = 1
    target {                            # REQUIRED (max 1)
      bucket          = "target-bucket" # REQUIRED
      host            = "minio-b:9000"  # REQUIRED reachable host
      access_key      = "..."           # REQUIRED
      secret_key      = "..."           # sensitive (optional so it can be imported)
      secure          = true
      bandwidth_limit = "100M"          # min 100MB
      region          = "us-east-1"
      path_style      = "auto"
      synchronous     = false           # NOTE: misspelled `syncronous` alias is deprecated
    }
  }
}
```
Avoid deprecated aliases `bandwidth_limt`, `syncronous`. Exported: `last_resync_id`, per-rule `rule.arn`/`rule.id`.

### `silo_s3_bucket_server_side_encryption`
```hcl
resource "silo_s3_bucket_server_side_encryption" "this" {
  bucket          = "my-bucket"   # REQUIRED
  encryption_type = "aws:kms"     # REQUIRED: "AES256" (SSE-S3) | "aws:kms" (SSE-KMS)
  kms_key_id      = "my-kms-key"  # REQUIRED when encryption_type = "aws:kms"
}
```

### `silo_s3_object`
Note the names: `bucket_name` / `object_name` (not `bucket`/`key`).
```hcl
resource "silo_s3_object" "this" {
  bucket_name  = "my-bucket"      # REQUIRED
  object_name  = "path/text.txt"  # REQUIRED
  content      = "hello"          # use ONE of content / content_base64 / source
  # content_base64 = "..."
  # source         = "./file.txt"
  content_type = "text/plain"
  acl          = "private"        # private | public-read | public-read-write | authenticated-read
  # also: cache_control, content_encoding, content_disposition, expires, storage_class, metadata
}
```

---

## Exact schemas: IAM

### `silo_iam_user`
```hcl
resource "silo_iam_user" "this" {
  name          = "test-user"     # REQUIRED
  secret        = var.user_secret # sensitive; stored in state
  update_secret = false           # set true to rotate `secret`
  disable_user  = false
  force_destroy = false           # delete even if it has non-TF-managed access keys
  tags          = { team = "data" }
  # secret_wo         = var.user_secret  # write-only (NOT stored in state); Terraform ≥ 1.11
  # secret_wo_version = 1                # bump to rotate when using secret_wo
}
```
Exported: `status`, `id`.

### `silo_iam_group`
```hcl
resource "silo_iam_group" "this" {
  name          = "developers"    # REQUIRED
  disable_group = false
  force_destroy = false
}
```
Exported: `group_name`.

### `silo_iam_group_membership` (group-centric, authoritative)
```hcl
resource "silo_iam_group_membership" "this" {
  name  = "dev-membership"        # REQUIRED — name of THIS resource
  group = "developers"            # REQUIRED — target group
  users = ["alice", "bob"]        # REQUIRED — Set of String
}
```

### `silo_iam_user_group_membership` (user-centric, authoritative)
```hcl
resource "silo_iam_user_group_membership" "this" {
  user   = "alice"                     # REQUIRED
  groups = ["developers", "admins"]    # REQUIRED — user ends up in EXACTLY these
}
```

### `silo_iam_group_user_attachment` (single edge, non-authoritative)
```hcl
resource "silo_iam_group_user_attachment" "this" {
  group_name = "developers"       # REQUIRED
  user_name  = "alice"            # REQUIRED
}
```

### `silo_iam_policy` (managed)
```hcl
resource "silo_iam_policy" "this" {
  policy      = data.silo_iam_policy_document.this.json  # REQUIRED (JSON string)
  name        = "my-policy"        # conflicts with name_prefix
  # name_prefix = "my-policy-"
}
```

### `silo_iam_group_policy` (inline on a group)
```hcl
resource "silo_iam_group_policy" "this" {
  group  = "developers"            # REQUIRED
  policy = jsonencode({ ... })     # REQUIRED
  name   = "inline-rule"           # random if omitted; conflicts with name_prefix
}
```

### `silo_iam_user_policy_attachment`
Names: `user_name` / `policy_name`.
```hcl
resource "silo_iam_user_policy_attachment" "this" {
  user_name   = silo_iam_user.this.id
  policy_name = silo_iam_policy.this.id
}
```

### `silo_iam_group_policy_attachment`
Names: `group_name` / `policy_name`.
```hcl
resource "silo_iam_group_policy_attachment" "this" {
  group_name  = silo_iam_group.this.id
  policy_name = silo_iam_policy.this.id
}
```

### `silo_iam_service_account`
Mints credentials; **exports** the secret (sensitive) so other resources can use it.
```hcl
resource "silo_iam_service_account" "this" {
  target_user  = silo_iam_user.this.name   # REQUIRED — owning user
  name         = "svc"                       # optional, ≤32 bytes, can't be cleared once set
  description  = "CI uploader"               # optional, ≤256 bytes
  policy       = data.silo_iam_policy_document.scoped.json  # optional — restricts the SA
  disable_user = false                       # disable the SA (there is NO `status` input)
  expiration   = "2026-12-31T00:00:00Z"      # optional RFC3339 (now+15min .. now+365d)
  update_secret = false                      # rotate the secret key
  # secret_key_wo         = "..."            # write-only; Terraform ≥ 1.11
  # secret_key_wo_version = 1
}
# Exported (SENSITIVE): access_key, secret_key; plus status.
```

### `silo_accesskey`
Like a service account but the secret is **write-only and never exported**.
```hcl
resource "silo_accesskey" "this" {
  user               = silo_iam_user.this.name  # REQUIRED
  access_key         = "MYAPPKEY12345"            # optional, 8-20 chars; auto-generated if omitted
  secret_key         = var.app_secret             # optional, ≥8 chars; WRITE-ONLY, not in state
  secret_key_version = "v1"                        # required for change detection when secret_key set
  status             = "enabled"                   # enabled | disabled
  policy             = jsonencode({ ... })         # optional — policy NAME or JSON
}
# secret_key is NOT exported. Supply/track it yourself (e.g. from a secret store).
```

---

## Clarifications

**Group membership trio**
- `silo_iam_group_membership` (`name` + `group` + `users`) — group-centric,
  authoritative over that named set. *Use when* you own a group's full member list.
- `silo_iam_user_group_membership` (`user` + `groups`) — user-centric,
  authoritative; the user ends up in exactly those groups. *Use when* you own one
  user's complete group set.
- `silo_iam_group_user_attachment` (`group_name` + `user_name`) — one edge,
  non-authoritative. *Use when* adding one user to one group (composes with `for_each`).

**`silo_s3_bucket_lifecycle` vs `silo_ilm_policy`** — same underlying config,
never both on one bucket. Lifecycle uses AWS-parity blocks with integer `days`;
ilm_policy uses scalar strings and durations like `"90d"`. Prefer
`silo_s3_bucket_lifecycle` for new work; `silo_ilm_policy` only for legacy.

**`silo_s3_bucket_anonymous_access` vs `silo_s3_bucket_policy`** — both write
the bucket's single policy; never both. Anonymous-access gives canned
`access_type`; bucket_policy takes full custom JSON. Use anonymous-access for
simple public exposure, bucket_policy for cross-principal/custom rules.

**`silo_iam_service_account` vs `silo_accesskey`** — both mint creds for a user.
Service account exports `access_key` + `secret_key` (use them downstream, e.g. a
replication target); accesskey's `secret_key` is write-only and never exported
(supply it from a secret store, never lands in state). Choose by whether
Terraform needs the secret value downstream.

**`secret` / `update_secret` vs `secret_wo`** — `secret` stores the key in state;
`update_secret=true` rotates it. `secret_wo` + `secret_wo_version` is write-only
(never persisted); bump the version to rotate. Write-only args need Terraform ≥ 1.11.

**Inline vs managed policy** — inline (`silo_iam_group_policy`) embeds JSON that
lives and dies with the group. Managed (`silo_iam_policy`) is reusable and is
attached via `silo_iam_{user,group}_policy_attachment`. Use inline for one-off
group rules, managed+attachment for policies shared across principals.

---

## Import syntax

Import IDs for common resources are listed below. These seven resource types do not
expose an importer: `silo_batch_job`, `silo_bucket_metadata_import`,
`silo_iam_import`, `silo_pool_rebalance`, `silo_prometheus_bearer_token`,
`silo_s3_incomplete_upload_cleanup`, and `silo_service_action`. (All six
resources added in `v0.2.0` support import.)

| Resource | Import ID | Example |
|---|---|---|
| `silo_s3_bucket` | bucket name | `terraform import silo_s3_bucket.b my-bucket` |
| `silo_s3_bucket_policy` | bucket name | `... silo_s3_bucket_policy.p my-bucket` |
| `silo_s3_bucket_versioning` | bucket name | `... .v my-bucket` |
| `silo_s3_bucket_lifecycle` | bucket name | `... .l my-bucket` (re-apply once to reconcile) |
| `silo_s3_bucket_replication` | bucket name | `... .r my-bucket` |
| `silo_s3_object` | `bucket/object` | `... .o my-bucket/path/file.txt` |
| `silo_iam_user` | user name | `... silo_iam_user.u alice` |
| `silo_iam_group` | group name | `... silo_iam_group.g developers` |
| `silo_iam_group_membership` | group name | `... .m developers` |
| `silo_iam_user_group_membership` | user name | `... .m alice` |
| `silo_iam_group_user_attachment` | `group/user` | `... .a developers/alice` |
| `silo_iam_policy` | policy name | `... silo_iam_policy.p my-policy` |
| `silo_iam_user_policy_attachment` | `user/policy` | `... .a alice/my-policy` |
| `silo_iam_group_policy_attachment` | `group/policy` | `... .a developers/my-policy` |
| `silo_iam_service_account` | access key id | `... .sa AKIA...` |
| `silo_accesskey` | access key id | `... .k MYAPPKEY12345` |
| `silo_iam_idp_tls` | `identity_tls` | `... silo_iam_idp_tls.t identity_tls` |
| `silo_iam_idp_plugin` | `identity_plugin` | `... silo_iam_idp_plugin.p identity_plugin` |
| `silo_lambda_webhook` | target name | `... silo_lambda_webhook.w my-target` |
| `silo_server_config_ilm` | `ilm` | `... silo_server_config_ilm.c ilm` |
| `silo_server_config_batch` | `batch` | `... silo_server_config_batch.c batch` |
| `silo_server_config_drive` | `drive` | `... silo_server_config_drive.c drive` |

Prefer the `import {}` config block (Terraform ≥ 1.5) so the import is reviewed
in a plan — see `recipes.md` → *Import existing resources*.
