# Contributing to flow

flow is implemented in Go. Keep changes focused and preserve the existing
sampling, CLI, configuration, and terminal compatibility contracts.

## Setup

Requires Go 1.26.3 or later and git.

```sh
git clone https://github.com/programmersd21/flow
cd flow
make build
./bin/flow --version
```

## Checks

Run `make check` before opening a PR. It runs formatting checks, `go vet`, the
pinned golangci-lint, tests, race tests, and a build. Run `make smoke` for CLI
changes, `make cross` to check the six CGO-free release targets, and
`make docs-check` when changing documentation links, headings, or local images.

Other useful targets: `make dev-check` (fmt, vet, tests, build; skips the
linter), `make bench`, and `make fuzz` (short fuzz runs over the layout and
formatting targets). Changing hero layout or footer bytes will fail the
golden tests in `internal/ui`; regenerate with
`go test ./internal/ui -run Golden -update-golden` only when the change is
intentional, and call it out in the PR.

## Pull requests

- Keep the change focused: one behavior change per PR where practical.
- Run `make check` and `make smoke` before opening it.
- Update docs (`README.md`, `docs/`) and `CHANGELOG.md` when behavior,
  flags, keys, or config change.
- Preserve the CLI, JSON, and configuration contracts described in
  `docs/json.md` and `docs/configuration.md`, or update those docs in the
  same PR.

## Repository layout

- `cmd/flow` is the entry point: flags, one-shot modes, TUI wiring.
- `internal/collector` reads OS counters; `internal/sampler` turns them
  into rates; `internal/ui` owns all screen state and rendering;
  `internal/render` and `internal/theme` are the drawing and palette layers.
- `docs/architecture.md` describes the data flow and the invariants the
  test suite enforces.

## Code of conduct

This project follows the [Contributor Covenant](CODE_OF_CONDUCT.md).
By participating you agree to its terms; report violations privately to the
maintainer as described there. For security issues, follow
[SECURITY.md](SECURITY.md) instead of opening a public issue.

## Versioning and releases

`VERSION` is the release version source. Update
the changelog and version together for a new release. The GitHub Release
workflow validates the version, creates its tag, and publishes GoReleaser
artifacts.
