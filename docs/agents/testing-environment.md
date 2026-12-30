# Testing & Development Environment

How to run the provider test suites and what the local Silo instances are.
The short version of the mandatory rules is in the repository root `AGENTS.md`.

## Test Framework

- **Framework:** Terraform Plugin SDK acceptance tests
- **Environment:** Tests run against PGSTY Silo containers defined in `docker-compose.yml`
- **Naming:** `TestAcc<ResourceName>_<scenario>` (e.g., `TestAccMinioS3Bucket_basic`)
- **Requirements:** Each resource must have acceptance tests covering create, read, update and delete, plus import where the resource supports import
- **Test structure:** Use `resource.Test` with `TestCase` containing steps
- **PreCheck:** Implement `testAccPreCheck(t)` for provider configuration validation
- **Expectations:** An expectation built by the code under test is not an assertion. A check that computes its expected value with the same function that produced the actual value only proves the code agrees with itself, so no change to that function can fail it. Assert against an explicit literal, an explicit list of the actions or fields that matter, or a classification from an independent library (e.g. `policy.GetPolicy` from minio-go, which is what `mc` uses). A golden comparison is fine for change detection, but pair it with an independent assertion instead of leaving it as the only check.

## Test Environment Instances

**Available Silo instances:**

- Primary: `localhost:9000` (silo/silo0123)
- Second: `localhost:9002` (silo/silo0321)
- Third: `localhost:9004` (silo/silo0456)
- Fourth: `localhost:9006` (silo/silo0654)

**Environment variables:**

`testAccPreCheck` requires the 16 variables below for the four core instances (primary, SECOND_, THIRD_, FOURTH_). The `test` service in `docker-compose.yml` also defines `KMS_SILO_*` and `LDAP_SILO_*` variables — these are optional and only needed when running the KMS key or LDAP identity provider test suites. For local runs against the published ports:

```bash
export TF_ACC=1
export SILO_ENDPOINT=localhost:9000
export SILO_USER=silo
export SILO_PASSWORD=silo0123
export SILO_ENABLE_HTTPS=false
export SECOND_SILO_ENDPOINT=localhost:9002
export SECOND_SILO_USER=silo
export SECOND_SILO_PASSWORD=silo0321
export SECOND_SILO_ENABLE_HTTPS=false
export THIRD_SILO_ENDPOINT=localhost:9004
export THIRD_SILO_USER=silo
export THIRD_SILO_PASSWORD=silo0456
export THIRD_SILO_ENABLE_HTTPS=false
export FOURTH_SILO_ENDPOINT=localhost:9006
export FOURTH_SILO_USER=silo
export FOURTH_SILO_PASSWORD=silo0654
export FOURTH_SILO_ENABLE_HTTPS=false
```

With these set, single-instance tests (e.g. `TestAccMinioS3Bucket_basic`) only need the primary instance running: `docker compose up -d silo`. Multi-instance tests (replication, site replication) additionally need their instances up and reachable from the Silo servers themselves, so they are best run via `docker compose run --rm test`.

## Running Tests

```bash
# Run all tests
docker compose run --rm test

# Run specific test
TEST_PATTERN=TestAccMinioIAMUser docker compose run --rm test

# Run with verbose output
TF_ACC=1 go test -v ./silo -run TestAccMinioS3Bucket_basic

# Run every server from another Silo release
SILO_VERSION=RELEASE.2026-12-16T00-00-00Z docker compose run --rm test

# Run package tests
go test ./silo/...
```

The six object-storage services (`silo`, `kmssilo`, `ldapsilo`, `secondsilo`,
`thirdsilo`, `fourthsilo`) run the published
[`pgsty/silo`](https://hub.docker.com/r/pgsty/silo) image, the server this
provider targets. `SILO_VERSION` selects the image tag for all six. Silo keeps
MinIO's configuration names, so the servers themselves are still configured
with `MINIO_ROOT_USER`, `MINIO_IDENTITY_LDAP_*` and the like. The image ships
the client as `mcli` with an `mc` symlink, and each service sets
`MC_HOST_local` from its root credentials, so `mc ready local` and
`mc admin info local` work inside every container.

The test runner is configured with `SILO_*` variables (`SILO_ENDPOINT`,
`SECOND_SILO_USER`, `SILO_LDAP_ENABLED`). The test code is kept in step with
upstream and reads the `MINIO_*` spelling of each, so
`silo/internal/testenv` copies every `SILO_*` variable to its `MINIO_*` name
when a test binary starts, unless that name is already set. A failing
pre-check therefore names the `MINIO_*` variable; set either spelling.

Until 2026-12 the services ran upstream MinIO compiled from source by
`testdata/minio/Dockerfile`, because Docker Hub and Quay stopped serving
`minio/minio` to anonymous clients in 2026-09. That image and its
`docker-compose.ci.yml` build cache are gone.

## CI Jobs

`.github/workflows/go.yml` runs `lint`, then two test jobs side by side:

- `test` runs the full suite with Terraform through the Compose runner.
- `opentofu` runs the few tests named in its `TESTS` variable with OpenTofu,
  against the `silo` service only. Every named test must run and pass: a renamed
  or skipped one fails the job. Leave out tests that need Terraform-only features
  (actions, list resources), another server or a provider from a registry.

`CI passed` fails unless all of them succeeded, and is the check to require for
merging. Add every new job of this workflow to its `needs`. Before making it
required, read [Required checks on `main`](release-process.md#required-checks-on-main):
without a bypass, it blocks releases.

## External Providers and Upgrade Tests

A few tests install a provider from outside this repository:

- The `_upgradeFromFirstRelease` tests create resources with the published
  `tohaua/silo` 0.1.0, then switch to the build under test and expect an empty
  plan and an unchanged ID. They guard state written by an earlier Silo release.
- One access key test uses `hashicorp/random`.

The Compose test runner downloads these once before the suite starts, with up
to five attempts, into `/usr/local/terraform/provider-mirror`, and points
Terraform at that mirror through `TF_CLI_CONFIG_FILE`. The list and versions
live in `testdata/provider-mirror/main.tf`; a test that asks for a provider or
version not listed there fails at `terraform init`. Outside the Compose runner
there is no mirror and Terraform downloads the providers itself.

The tests never install `aminueza/minio`. Upstream writes its upgrade tests
against that provider; after an upstream sync, point any new ones at
`tohaua/silo` and assert the ID that release writes.

## Hosted S3 Backends

`.github/workflows/hosted-backends.yml` runs the same S3 subset as the Garage
job against Cloudflare R2, Backblaze B2, DigitalOcean Spaces and Hetzner Object
Storage. It runs on `workflow_dispatch`, for one backend or all four, and every
Monday at 07:00 UTC. It never runs on `pull_request`, because a fork cannot read
the secrets and every outside contributor would see it fail.

Each backend reads four repository secrets. Its job passes those four, by name, to the reusable `.github/workflows/hosted-backend-run.yml`, so no job receives another service's credentials or any other secret. A backend with any of them missing
is skipped with a notice, not failed, so the workflow stays green until a
maintainer sets them.

| Backend | Secret prefix | Endpoint secret, host only | Region secret |
| --- | --- | --- | --- |
| Cloudflare R2 | `R2_` | `<account id>.r2.cloudflarestorage.com` | `auto` |
| Backblaze B2 | `B2_` | `s3.<region>.backblazeb2.com` | the region in the endpoint, e.g. `us-west-004` |
| DigitalOcean Spaces | `SPACES_` | `<region>.digitaloceanspaces.com` | the region in the endpoint, e.g. `nyc3` |
| Hetzner Object Storage | `HETZNER_` | `<location>.your-objectstorage.com` | the location, e.g. `fsn1` |

The four secrets are `<prefix>S3_ENDPOINT`, `<prefix>S3_REGION`,
`<prefix>S3_ACCESS_KEY` and `<prefix>S3_SECRET_KEY`. The region reaches the
provider through `MINIO_REGION`, because B2 and Hetzner reject a request signed
for another region.

Use an account, or a project inside one, that holds nothing but these runs.
After the tests, `tools/hosted-cleanup` removes every bucket whose name starts
with `tfacc` or `tf-` and that was created after the run started, emptying
noncurrent versions and delete markers first. It never touches a bucket created
before the run, but a key that can reach production buckets with those prefixes
should not be used here.

The record in `testdata/multi-backend/support.json` starts provisional for the
four services: only the groups that need the MinIO admin API, which no hosted
service serves, are marked `unsupported`. Everything else runs. The first run is
expected to fail; its job summary groups every test by its `support.json` group
with pass, fail and skip counts and the first error line of each failure. Copy
that into the record, a group per failure with the quoted error as the reason,
and the next run is green with the real map of what each service supports.

## MinIO AIStor

`all_versions_expiration` on `minio_ilm_policy` maps a lifecycle action that
only MinIO AIStor accepts, so `TestAccILMPolicy_allVersionsExpiration` skips
unless `MINIO_AISTOR` is set. CI never sets it: the `quay.io/minio/aistor/minio`
image pulls without credentials, but without a license the server stays up and
denies every S3 request, and the repository has no license to give it. In CI
the feature is covered only by `TestCreateLifecycleRuleAllVersionsExpiration`,
which checks the parse and flatten round trip in memory.

Run the test by hand against AIStor before a release that changes the ILM
resource. An AIStor Free license covers a single-node deployment; the server
reads its `minio.license` file through `--license`. Port 9100 keeps it clear of
the Compose stack; the test only uses the primary endpoint, and
`testAccPreCheck` only checks that the other variables listed above exist:

```bash
docker run -d --name aistor -p 9100:9000 \
  -v "$PWD/minio.license:/minio.license:ro" \
  -e MINIO_ROOT_USER=silo -e MINIO_ROOT_PASSWORD=silo0123 \
  quay.io/minio/aistor/minio:RELEASE.2026-09-19T17-05-25Z minio server /data --license /minio.license
# Export the variables listed above, then:
MINIO_ENDPOINT=localhost:9100 MINIO_AISTOR=1 TF_ACC=1 \
  go test -v -count=1 ./silo -run '^TestAccILMPolicy_allVersionsExpiration$'
```

## Debugging a Failing Test

The steps are cumulative; each one adds to the ones above it.

1. Re-run with `-count=1`. `go test` caches a passing result, so a plain re-run
   of a test that just passed proves nothing.
2. Add `-v` for the per-step output of the test case.
3. Raise the log level with `TF_ACC_LOG=debug`. Do not use `TF_LOG` here: in an
   acceptance test the SDK reads `TF_LOG` as the Go standard library log level
   and sets Terraform's own `TF_LOG` from `TF_ACC_LOG`, so setting the former
   changes the framework's logging, not Terraform's. Use `TF_LOG_CORE` and
   `TF_LOG_PROVIDER` to separate Terraform core from provider logs.
4. Send the logs to a file with `TF_ACC_LOG_PATH=/tmp/tf-acc.log`, or
   `TF_LOG_PATH_MASK=/tmp/tf-acc-%s.log` for one file per test. `%s` is
   replaced with the test name. The test's Terraform working directory is
   always deleted on exit (`plugintest.WorkingDir.Close` calls `os.RemoveAll`)
   and SDKv2 has no switch to keep it, so the log file is the only record of
   the config and the plan. `TF_ACC_TEMP_DIR` only moves the directory, it does
   not preserve it.

A passing test can be a false negative. To prove a check asserts anything,
change the expected value in one of its `TestCheckFunc`s and run it again. A
test that still passes is not testing that field. Revert the edit once it fails
for the right reason.

## Common Issues

**Config KV resources (notify_\*, audit_\*, logger_\*, server_config_\*):** These use `SetConfigKV`/`GetConfigKV`/`DelConfigKV` instead of the payload struct pattern. Named targets (e.g., `notify_kafka:primary`) use the shared helpers in `resource_minio_notify_common.go`. Singleton subsystems (e.g., `api`, `scanner`, `heal`) use the subsystem name as resource ID. Some subsystems (notably `notify_*` and `region`) require a server restart before `GetConfigKV` returns new values — handle the "there is no target" error by keeping the state while `restart_required` is true and in the data sources (which have no prior state); otherwise the target was removed outside Terraform and the resource must leave the state.

**Server-restarting checks:** `testAccCheckServerStoredTarget` and `testAccCheckServerRemovedTarget` (in `notify_server_check_test.go`) restart the shared primary server, so they must only run in a `resource.Test`, never a `resource.ParallelTest`; the LDAP checks in `resource_minio_iam_idp_ldap_test.go` restart it the same way, through `testAccRestartPrimaryServer`.

**Server-wide IAM import:** `silo_iam_import` replays a whole-server `silo_iam_export` snapshot. It sets every exported policy, recreates every exported user and service account, replaces every exported user and group policy mapping, and re-adds the exported members of every exported group, creating the group if it is gone (members added later stay). A test that applies it can bring back what parallel tests deleted, detached or removed after the export, and drop the policies they attached since, so run it in a `resource.Test`. In `resource.ParallelTest` it made other IAM tests fail at random with "Root object was present, but now absent", "still exists" or "policy cannot be removed, as it is in use".

**Policy plugin (`minio_server_config_policy_plugin`):** while a policy plugin test runs, the plugin `url` points at a stub served by the test process. If the test process is killed after a restart has activated the plugin, the stub is gone and the primary MinIO denies every request until the `minio` container is recreated, which drops the persisted plugin config.

**Credentials and import:** MinIO returns `REDACTED` for sensitive fields (secret keys, passwords, tokens). Always add credential fields to `ImportStateVerifyIgnore` in tests.

**ILM tier names:** Must be UPPERCASE:

```go
tierName := strings.ToUpper("TFACC-TIER-" + acctest.RandString(8))
```

**Object lock:** Requires versioning enabled. Needs MinIO RELEASE.2025-05-20+ to add after bucket creation.

**LDAP/KMS tests:** Skip automatically if not configured. Set `MINIO_LDAP_ENABLED=1` or `MINIO_KMS_CONFIGURED=1` to run. The LDAP resource tests also need `MINIO_LDAP_SERVER_ADDR` set to an address the primary MinIO container can reach (`openldap:3890` in `docker-compose.yml`), and `docker-compose.yml` sets both.

**Skipping tests:** The `test` service in `docker-compose.yml` reads only `TEST_PATTERN` (passed to `-run`); it has no skip variable. `TEST_SKIP` (passed to `-skip`) is read by the multi-backend workflow (`.github/workflows/multi-backend.yml`) and by the `test-garage` service in `docker-compose.multi-backend.yml`. To skip tests against the main stack, run `go test` with `-skip` directly.

**Template engine limitations:** `trimprefix` and other Go text/template functions are NOT available in tfplugindocs. Hardcode values instead.
