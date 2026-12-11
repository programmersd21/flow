# releasing flow

How a release is cut, what the workflow does with it, and the manual steps
that still live outside this repository (Homebrew tap, AUR).

## cutting a release

1. Bump `VERSION` (the single source of truth, currently `1.2.0`) and
   update `package.nix` to match: its `version` field is hardcoded, and
   `vendorHash` must be refreshed for the new module graph. `nix build
   .#flow` fails with the correct hash in its error output when the stored
   one is stale; paste that value in. CI has a Nix build job, so a stale
   hash fails loudly before release.
2. Write the `CHANGELOG.md` entry for the new version.
3. Review `CONTRIBUTING.md` for setup or release instructions affected by the change.
4. Run local checks: `make check`, `make smoke`, `make cross`, and
   `make docs-check`.
5. Commit and push to `main`. Pushing a `VERSION` change triggers the
   release workflow; it can also be started manually from GitHub Actions.

## release workflow

The workflow is `.github/workflows/release.yml`. It runs when `VERSION`
changes on `main`, or on manual dispatch. In order, it:

1. validates that `VERSION` is clean semver,
2. verifies module files (`go mod tidy -diff`),
3. verifies the Homebrew tap token secret is present (fails before tagging
   when missing; token access and permissions are exercised only when the
   formula update runs),
4. installs the pinned golangci-lint and runs `make check`,
5. runs the CLI smoke test and cross-compiles all release targets,
6. runs `govulncheck ./...`,
7. creates the `vVERSION` tag, or verifies an existing one points at this
   commit (it refuses to retarget a tag),
8. refuses to overwrite an existing GitHub release for that tag,
9. runs GoReleaser, which publishes the GitHub release and updates the
   Homebrew formula in `programmersd21/homebrew-flow`.

GoReleaser builds CGO-free binaries for Linux, macOS, and Windows on amd64
and arm64, archives them with `README.md`, `LICENSE`, and `CHANGELOG.md`
included, and publishes a `checksums.txt`. Changelog generation inside
GoReleaser is disabled; `CHANGELOG.md` is maintained by hand.

## required secret

The workflow needs one repository Actions secret, `HOMEBREW_TAP_TOKEN`:

- a fine-grained personal access token with access to the
  `programmersd21/homebrew-flow` repository,
- **Contents: read and write** permission,
- added at `flow → Settings → Secrets and variables → Actions → New
  repository secret` under exactly that name.

Never put the token in the repository, workflow YAML, or a commit. The
workflow's default `GITHUB_TOKEN` publishes the release in this repository
but cannot write to the tap, hence the separate secret. Creating the token
cannot be automated from here.

## GoReleaser configuration notes

- `archives.format`/`format_overrides.format` were deprecated in favor of
  `formats`; this repository uses `formats`.
- `brews` is soft-deprecated upstream in favor of `homebrew_casks`; as a
  result `goreleaser check` exits nonzero on this configuration even
  though it is valid. That is the only known deprecation warning. We keep
  the formula intentionally: the documented install path is
  `brew install programmersd21/flow/flow`, and the formula serves both
  macOS and Linuxbrew. A Cask migration means restructuring the tap
  (`Casks/` plus `tap_migrations.json`) and verifying the new
  install/upgrade path. Treat it as its own tested change, never as a
  release-day rename.

## AUR package

`flow-network-monitor-bin` is maintained outside this repository. There
is no AUR token in GitHub Actions and this project does not push to the
AUR automatically. Its `PKGBUILD` downloads the released
Linux archives and verifies their checksums.

When a new release is published, the AUR maintainer updates:

1. `pkgver` to the new `VERSION` value, resetting `pkgrel=1`.
2. `sha256sums_x86_64` and `sha256sums_aarch64` from the release
   `checksums.txt`.
3. `.SRCINFO` via `makepkg --printsrcinfo > .SRCINFO`.

To collect the checksums after a release:

```sh
version="$(tr -d '[:space:]' < VERSION)"
gh release download "v${version}" --pattern checksums.txt -O /tmp/flow-checksums.txt
grep "flow_${version}_linux_" /tmp/flow-checksums.txt
```

AUR packaging counts as verified only when the published package reports
the new version and its checksums match the release assets. Until then, do
not claim the AUR package is updated.

## verification status (recorded)

Last recorded state, from the v1.2.0 release candidate (local
verification, Linux amd64): `make check`, `make smoke`, `make cross`
(all six targets), `go test -race ./...`, short fuzz runs on the UI,
render, and theme targets, `govulncheck ./...` (clean), and
`nix build .#flow` all pass. macOS/Windows test jobs run in CI only.
Release-side status for v1.2.0:

- **GitHub release:** published on 2026-12-10 with six platform archives
  (Linux, macOS, and Windows on amd64 and arm64) plus `checksums.txt`.
- **Homebrew:** verified for v1.2.0. `programmersd21/homebrew-flow`
  publishes version `1.2.0`, and the four macOS/Linux archive checksums in
  `Formula/flow.rb` match the corresponding GitHub release asset digests.
- **AUR:** not independently verified for v1.2.0. The package is maintained
  outside this repository; check the published `flow-network-monitor-bin`
  version and compare its architecture-specific checksums with the release
  assets before describing it as current.

The v0.4.4 package checks recorded in the previous release documentation
are historical and must not be presented as current v1.2.0 status.

## retrying a release

The workflow refuses to run GoReleaser when a GitHub release for the tag
already exists: re-running it would overwrite the published assets and
checksums in place. If the GitHub release succeeded but the Homebrew
update failed, fix `HOMEBREW_TAP_TOKEN` (or the tap commit) and repair
`Formula/flow.rb` in `programmersd21/homebrew-flow` directly instead of
re-publishing the release.

Do not move or recreate an existing release tag to retry publication.

## continuous integration

The CI workflow is `.github/workflows/ci.yml`. It runs on pushes and pull
requests targeting `main`, and can also be started manually. It runs:

- module-file consistency checks (`go mod tidy -diff`);
- formatting, vetting, linting, tests (including the race detector), and a
  build through `make check`;
- CLI smoke tests;
- macOS and Windows race-enabled test suites;
- a `govulncheck ./...` dependency vulnerability scan;
- a check that `package.nix` matches `VERSION`;
- cross-compilation for all release targets;
- a Nix build of `.#flow` (which runs the unit suite in the sandbox,
  skipping only the network-dependent CLI tests) and a `--version` run of
  the result.

The separate Docs workflow runs `scripts/check-docs-links.py` when the
maintained guides, `CODE_OF_CONDUCT.md`, or `.github/` files change. It
checks local links, heading anchors, and images; the historical
`CHANGELOG.md` is intentionally excluded.
