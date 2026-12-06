# releasing flow

## release workflow

The release workflow is `.github/workflows/release.yml`. It runs when:

- `VERSION` changes on `main`.
- The workflow is started manually from GitHub Actions.

The workflow validates the semantic version, checks module files, verifies the
Homebrew tap token is configured, runs `make check`, runs the CLI smoke test,
cross-compiles all release targets, creates or verifies the matching
`vVERSION` tag, and runs GoReleaser.

GoReleaser publishes the GitHub release and updates the Homebrew formula in
`programmersd21/homebrew-flow`.

## required secret

The release workflow needs a repository Actions secret named
`HOMEBREW_TAP_TOKEN`.

Create a fine-grained personal access token with access to the
`programmersd21/homebrew-flow` repository and **Contents: read and write**
permission. Add it to:

`flow → Settings → Secrets and variables → Actions → New repository secret`

Use the name `HOMEBREW_TAP_TOKEN`. Do not put the token in the repository,
workflow YAML, or a commit.

The workflow uses the default `GITHUB_TOKEN` to publish the release in
`programmersd21/flow`, and `HOMEBREW_TAP_TOKEN` only to update the separate
Homebrew tap. The default token cannot write to another repository.

The workflow fails before tagging if the secret is empty, so a release is not
half-published with a stale tap. Creating the token cannot be automated from
this repository.

## current verification status

- v0.4.3 GitHub release: verified (six platform archives plus
  `checksums.txt`).
- v0.4.3 Homebrew formula: verified in `programmersd21/homebrew-flow`
  (`Formula/flow.rb`), but it was committed manually. Automatic `brews`
  publishing has not been exercised end-to-end yet; 0.4.4 is its first real
  test.
- v0.4.3 AUR package: `flow-network-monitor-bin` is at 0.4.3 and its Linux
  checksums match the GitHub release assets. It is maintained outside this
  repository (see below).

## GoReleaser configuration notes

`archives.format` and `format_overrides.format` were deprecated in favor of
`formats`; this repository uses `formats`.

`brews` is soft-deprecated upstream in favor of `homebrew_casks`; as a result,
`goreleaser check` exits nonzero on this configuration even though it is valid.
That is the only known deprecation warning. We keep the formula intentionally:
the documented install path is `brew install programmersd21/flow/flow`, and the
formula serves both macOS and Linuxbrew. A Cask migration requires moving the tap
to `Casks/`, adding `tap_migrations.json`, and verifying the new install/upgrade
path; it is not a safe key rename during a release. Migrate only with a separate,
tested tap change.

## AUR package

`flow-network-monitor-bin` is maintained by **Rafael Dominiquini**, not by this
repository. There is no AUR token in GitHub Actions and this project does not
push to the AUR automatically. Its `PKGBUILD` downloads the released Linux
archives and verifies their checksums.

When a new release is published, the AUR maintainer updates:

1. `pkgver` to the new `VERSION` value and resets `pkgrel=1`.
2. `sha256sums_x86_64` and `sha256sums_aarch64` from the release
   `checksums.txt`.
3. `.SRCINFO` via `makepkg --printsrcinfo > .SRCINFO`.

To collect the checksums after a release:

```sh
version="$(tr -d '[:space:]' < VERSION)"
gh release download "v${version}" --pattern checksums.txt -O /tmp/flow-checksums.txt
grep "flow_${version}_linux_" /tmp/flow-checksums.txt
```

AUR packaging is only verified when the published package reports the new
version and its checksums match the release assets. Until then, do not claim
the AUR package is updated.

## retrying a release

If the GitHub release succeeded but the Homebrew update failed, add or fix
`HOMEBREW_TAP_TOKEN`, then run the Release workflow manually from the same
`main` commit. The workflow verifies that an existing release tag points to
the current commit before reusing it.

Do not move or recreate an existing release tag to retry publication.

## continuous integration

The CI workflow is `.github/workflows/ci.yml`. It runs on pushes and pull
requests targeting `main`, and can also be started manually. It runs:

- module-file consistency checks;
- formatting, vetting, linting, and tests through `make check`;
- CLI smoke tests;
- macOS and Windows race-enabled test suites;
- Linux cross-compilation for release targets.
