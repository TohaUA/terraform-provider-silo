# Release Process

Releases are started by hand and then run by [`.github/workflows/release.yml`](../../.github/workflows/release.yml), modeled on `TohaUA/terraform-provider-routeros`. Versioning, release notes, and git tags are managed by `semantic-release` (configured in `.releaserc`) from Conventional Commits; binaries, checksums, protocol manifests, GPG signatures, and GitHub Releases are built and published by GoReleaser (configured in `.github/goreleaser.yml`).

## One-time setup

Add the GPG signing secrets to `TohaUA/terraform-provider-silo` under **Settings → Secrets and variables → Actions**:

- `TERRAFORM_GPG_SIGNING_KEY` — ASCII-armored private GPG key used to sign `SHA256SUMS`.
- `TERRAFORM_GPG_SIGN_KEY_PW` — passphrase for that key (if passphrase-protected).

The release workflow itself needs no GitHub App or personal access token: both jobs use the workflow's built-in `GITHUB_TOKEN`.

### Required checks on `main`

`main` can require the `CI passed` check, because a release pushes no commit: it only tags one that has already passed. Do not add a release step that commits to `main` (such as `@semantic-release/git`): that commit has no check result, so GitHub would reject the push and stop the release.

### Terraform Registry

The provider is published at [`registry.terraform.io/providers/tohaua/silo`](https://registry.terraform.io/providers/tohaua/silo) under the category **Infrastructure (IaaS)**. The `tohaua` public namespace is managed in HCP Terraform under **Registry → Public namespaces → tohaua**. Publishing needed two things:

- **Signing key:** the public half of the key in `TERRAFORM_GPG_SIGNING_KEY` (key ID `FE66A27C5104F3B9`) is listed under the namespace's **Settings → GPG Keys**. If the signing key is rotated, add the new public key there before the next release.
- **GitHub App access:** the **Terraform Cloud** GitHub App installed on the `TohaUA` account must include `TohaUA/terraform-provider-silo` in its repository access. Without it, the namespace's **Publish → Provider** form reports "No repositories found that match the naming convention". Keep this access in place: it is assumed, not verified, that the Registry also relies on it to ingest later releases.

## How releases work

1. **Trigger:** Running **Release** (`release.yml`) by hand on `main`: `gh workflow run release.yml --ref main`. Merging does not publish anything.
   - The commit must have a successful run of **Terraform Provider CI** (`go.yml`) from its push to `main`. Otherwise the release stops before anything is tagged. Wait for CI or run it again, then start the release again.
2. **`semantic-release` job (no GPG key loaded):**
   - Runs in an isolated job with `permissions: contents: write` and no GPG secrets in scope, so npm-installed plugins never run with a signing key in `gpg-agent`.
   - Analyzes Conventional Commits since the last tag (`feat:` bumps minor, `fix:` bumps patch, `feat!:` / `BREAKING CHANGE:` bumps major; commits with scope `(no-release)` are skipped). Tag `v0.0.0` at fork base `184cd1f` anchors `semantic-release` so upstream `aminueza/terraform-provider-minio` history is not re-emitted (first `feat:` releases `v0.1.0`; `feat!:` / `BREAKING CHANGE:` releases `v1.0.0`).
   - Pushes the `v<version>` tag using `GITHUB_TOKEN`. It commits nothing: `docs/` is kept up to date by **Docs CI** on every pull request.
   - Exposes `new_release_published`, `new_release_git_tag`, and `new_release_notes` as job outputs.
3. **`goreleaser` job (runs only when a tag was published):**
   - Checks out the created tag (`refs/tags/<tag>`), imports `TERRAFORM_GPG_SIGNING_KEY`, writes the release notes from `semantic-release`, and runs GoReleaser.
   - GoReleaser compiles the cross-platform archives, includes `terraform-registry-manifest.json` (Protocol `6.0`) as `terraform-provider-silo_<version>_manifest.json`, generates `SHA256SUMS`, signs it as `SHA256SUMS.sig`, and creates + publishes the GitHub release atomically (compatible with GitHub Immutable Releases; no `@semantic-release/github` or post-publish asset upload steps are used).

**Intentional workflow omissions:** Post-publish SBOM upload (`anchore/sbom-action` + `softprops/action-gh-release`) is intentionally omitted so releases remain atomic for GitHub Immutable Releases. Upstream's `test-latest-minio.yml` and `hosted-backends*.yml` workflows are also intentionally omitted on this fork.

## After a release

Verify the published GitHub release:

```bash
gh release view v1.0.0 --json tagName,isDraft,isPrerelease,publishedAt
```

The release should not be a draft, `publishedAt` should be set, and assets should include the platform `.zip` archives, `_manifest.json`, `_SHA256SUMS`, and `_SHA256SUMS.sig`. The Terraform Registry picks up new tags automatically; check that the version appears at `https://registry.terraform.io/v1/providers/tohaua/silo/versions`.

## Commit conventions for releases

- Use [Conventional Commits](https://www.conventionalcommits.org/) (`feat:`, `fix:`, `docs:`, `chore:`, `refactor:`, `ci:`, `test:`).
- Use `(no-release)` as the commit scope (for example `feat(no-release): ...`) when a commit that would otherwise trigger a release should wait for a later batch.
- Release notes are in the GitHub releases. `CHANGELOG.md` stops at 0.4.1; do not add entries to it.
