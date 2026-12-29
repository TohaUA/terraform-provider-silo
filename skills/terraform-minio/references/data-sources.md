# Silo/MinIO provider — data sources reference

Data sources read existing MinIO/Silo state into your config (or build policy JSON).
Argument names verified against `tohaua/silo` (fork of `aminueza/minio`) generated
docs. For a source not detailed here, run `terraform providers schema -json` or see
`https://registry.terraform.io/providers/tohaua/silo/latest/docs/data-sources/<name>`
(URL omits the `silo_` prefix).

## Full inventory

### IAM
- `silo_iam_policy_document` — build AWS-IAM-style policy JSON (`.json` output).
- `silo_iam_policy` — read a managed policy.
- `silo_iam_user` / `silo_iam_users` — read one user / list users.
- `silo_iam_group` / `silo_iam_groups` — read one group / list groups.
- `silo_iam_user_policies` — policies attached to a user.
- `silo_iam_service_accounts` — list service accounts.
- `silo_iam_export` — export IAM entities.

### S3 bucket & object
- `silo_s3_bucket` / `silo_s3_buckets` — read one bucket / list buckets.
- `silo_s3_object` / `silo_s3_objects` — read one object / list objects.
- `silo_s3_bucket_policy` — bucket policy JSON.
- `silo_s3_bucket_tags` — bucket tags.
- `silo_s3_bucket_versioning` — versioning state.
- `silo_s3_bucket_encryption` — SSE config.
- `silo_s3_bucket_notification_config` — notification config.
- `silo_s3_bucket_cors_config` — CORS config.
- `silo_s3_bucket_retention` — default retention.
- `silo_s3_bucket_quota` — quota.
- `silo_s3_bucket_object_lock_configuration` — object-lock config.
- `silo_s3_bucket_replication` — replication rules.
- `silo_s3_bucket_replication_status` / `silo_s3_bucket_replication_metrics` — replication health/metrics.
- `silo_s3_bucket_anonymous_access` — current anonymous access.

### ILM / KMS
- `silo_ilm_policy` — lifecycle config.
- `silo_ilm_tiers` / `silo_ilm_tier_stats` — remote tiers and their stats.
- `silo_kms_status` / `silo_kms_metrics` — KMS health/metrics.

### Server / cluster info (no required args — great for inspection)
- `silo_server_info` — version, edition, deployment id, per-server drives.
- `silo_account_info` — account/usage info.
- `silo_storage_info` — total/used/available space, disk counts/states.
- `silo_data_usage` — data usage stats.
- `silo_health_status` — healthy/live/ready/quorum booleans.
- `silo_config_history` — config change history.
- `silo_license_info` — license info.
- `silo_prometheus_scrape_config` — Prometheus scrape config.
- `silo_pool_status` / `silo_pool_rebalance_status` — pool state / rebalance progress.
- `silo_bucket_metadata_export` — export bucket metadata.

### Batch
- `silo_batch_jobs` — list batch jobs.
- `silo_batch_job_template` — generate a batch job template.

### Notification targets
- `silo_notify_webhook`, `silo_notify_amqp`, `silo_notify_kafka`,
  `silo_notify_mqtt`, `silo_notify_nats`, `silo_notify_nsq`,
  `silo_notify_mysql`, `silo_notify_postgres`,
  `silo_notify_elasticsearch`, `silo_notify_redis`.

---

## Exact schemas (common)

### `silo_iam_policy_document` — the policy JSON builder
Use this instead of hand-writing policy JSON, then feed `.json` into a
`silo_iam_policy` / `silo_iam_group_policy` / service-account `policy`.
```hcl
data "silo_iam_policy_document" "this" {
  version       = "2012-10-17"   # optional
  policy_id     = "..."          # optional
  source_json   = "..."          # optional base doc to extend  (NOTE: singular, not source_policy)
  override_json = "..."          # optional overrides           (NOTE: singular)

  statement {                    # repeatable
    sid           = "ReadBucket"
    effect        = "Allow"      # Allow | Deny
    actions       = ["s3:GetObject", "s3:ListBucket"]
    resources     = ["arn:aws:s3:::my-bucket", "arn:aws:s3:::my-bucket/*"]
    not_resources = []           # optional
    principal     = "*"          # optional (singular String)
    not_principal = ""           # optional
    condition {                  # optional, repeatable (a Set)
      test     = "StringLike"    # REQUIRED
      variable = "s3:prefix"     # REQUIRED
      values   = ["home/"]       # REQUIRED
    }
  }
}
# Exported: json
```
Gotchas: it's `resources`/`not_resources` (plural lists) and `principal`/`not_principal`
(singular strings); merge args are `source_json` / `override_json` (singular), **not**
`source_policy`/`override_policy_documents`.

### `silo_s3_bucket` / `silo_s3_buckets`
```hcl
data "silo_s3_bucket" "one" {
  bucket = "my-bucket"           # REQUIRED
}
# exports: object_lock_enabled (bool), policy (string), region (string), versioning_enabled (bool)

data "silo_s3_buckets" "all" {
  name_prefix = "app-"           # optional
}
# exports: buckets = [{ name, creation_date }]
```

### `silo_iam_user` / `silo_iam_users`
```hcl
data "silo_iam_user" "one" {
  name = "alice"                 # REQUIRED
}
# exports: status, member_of_groups ([]string), policy_names ([]string), tags (map)

data "silo_iam_users" "list" {
  name_prefix = "svc-"           # optional
  status      = "enabled"        # optional: enabled | disabled | all
}
# exports: users = [{ name, status, member_of_groups, policy_names }]
```

### Inspection sources (no args)
```hcl
data "silo_server_info"   "srv" {}  # version, commit, deployment_id, region, edition, servers[].drives[...]
data "silo_health_status" "h"   {}  # healthy, live, ready, read_quorum, write_quorum, safe_for_maintenance
data "silo_storage_info"  "s"   {}  # total_space, used_space, available_space, disk_count, online/offline_disks, disks[...]
```
Use these to confirm the cluster is healthy and to read region/edition before
authoring config that depends on them.
