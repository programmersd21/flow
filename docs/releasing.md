# releasing flow

## release workflow

The release workflow is `.github/workflows/release.yml`. It runs when:

- `VERSION` changes on `main`.
- The workflow is started manually from GitHub Actions.

The workflow validates the semantic version, checks module files, runs
`make check`, runs the CLI smoke test, cross-compiles all release targets,
creates or verifies the matching `vVERSION` tag, and runs GoReleaser.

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
