# Contributing to flow

flow 0.4.4 is implemented in Go. Keep changes focused and preserve the existing
sampling, CLI, configuration, and terminal compatibility contracts.

## Setup

Requires Go 1.26+ and git.

```sh
git clone https://github.com/programmersd21/flow
cd flow
make build
./bin/flow --version
```

## Checks

Run `make check` before opening a PR. It runs formatting checks, `go vet`, the
pinned golangci-lint, tests, race tests, and a build. `make smoke` exercises the
CLI. `make cross` checks the six CGO-free release targets.

## Versioning and releases

`VERSION` is the release version source and currently contains `0.4.4`. Update
the changelog and version together for a new release. The GitHub Release
workflow validates the version, creates its tag, and publishes GoReleaser
artifacts.
