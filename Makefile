BINARY    := flow
CMD       := ./cmd/flow
VERSION   := $(shell tr -d '[:space:]' < VERSION 2>/dev/null || echo "0.0.0-dev")
LDFLAGS   := -ldflags "-s -w -X main.version=$(VERSION)"
GOFLAGS   :=

# Cross-platform detection
ifeq ($(OS),Windows_NT)
BINARY    := flow.exe
MKDIR     := mkdir
RMDIR     := -rmdir /s /q
SEP       := \\
CP        := copy /Y
RMFILE    := del /f /q
else
MKDIR     := mkdir -p
RMDIR     := -rm -rf
SEP       := /
CP        := cp -f
RMFILE    := rm -f
endif

BUILDDIR  := bin

# Install destination. With PREFIX set, flow goes to PREFIX/bin (prefixed by
# DESTDIR for packaging). Without PREFIX, Unix prefers ~/.local/bin when it is
# already on PATH so `flow` works with no root and no PATH edits; otherwise it
# falls back to Go's bin directory. Windows uses Go's bin directory.
GO_BIN_DIR := $(shell go env GOBIN 2>/dev/null)
ifeq ($(GO_BIN_DIR),)
ifeq ($(OS),Windows_NT)
GO_BIN_DIR := $(shell go env GOPATH 2>/dev/null)$(SEP)bin
else
GO_BIN_DIR := $(firstword $(subst :, ,$(shell go env GOPATH 2>/dev/null)))/bin
endif
endif
USER_PATH := $(shell printf '%s' "$$PATH")
LOCAL_BIN := $(HOME)/.local/bin
PATH_HAS_LOCAL_BIN := $(if $(findstring :$(LOCAL_BIN):,:$(USER_PATH):),yes,$(if $(findstring :$(LOCAL_BIN)/:,:$(USER_PATH):),yes,))
ifeq ($(OS),Windows_NT)
DEFAULT_BIN_DIR := $(GO_BIN_DIR)
else ifeq ($(PATH_HAS_LOCAL_BIN),yes)
DEFAULT_BIN_DIR := $(LOCAL_BIN)
else
DEFAULT_BIN_DIR := $(GO_BIN_DIR)
endif
PREFIX ?=
DEST_BIN_DIR := $(if $(PREFIX),$(PREFIX)$(SEP)bin,$(DEFAULT_BIN_DIR))
DEST_BIN_DIR := $(DESTDIR)$(DEST_BIN_DIR)
INSTALL_SRC := $(BUILDDIR)$(SEP)$(BINARY)
INSTALL_DST := $(DEST_BIN_DIR)$(SEP)$(BINARY)

# The linter must be on PATH for the strict quality gate. The version is
# pinned so a new golangci-lint release cannot turn a green tree red
# unexpectedly; override with `make lint GOLANGCI_LINT=...` if needed.
LINT_VERSION := v2.15.0
GOLANGCI_LINT ?= $(shell command -v golangci-lint 2>/dev/null || echo $(shell go env GOPATH)/bin/golangci-lint)

.PHONY: all build install uninstall run test vet lint lint-optional tidy clean demo check dev-check bench cross fuzz smoke docs-check help

all: build

$(BUILDDIR):
	$(MKDIR) $(BUILDDIR)

## build: compile the binary into ./bin/flow
build: $(BUILDDIR)
	go build $(GOFLAGS) $(LDFLAGS) -o $(BUILDDIR)$(SEP)$(BINARY) $(CMD)

## install: build from source and install flow (override PREFIX=/usr/local)
install: build
ifeq ($(OS),Windows_NT)
	@if not exist "$(DEST_BIN_DIR)" mkdir "$(DEST_BIN_DIR)"
else
	@mkdir -p "$(DEST_BIN_DIR)"
endif
	$(CP) "$(INSTALL_SRC)" "$(INSTALL_DST)"
	@"$(INSTALL_DST)" --version
	@echo "installed: $(INSTALL_DST)"

## uninstall: remove the binary installed by make install
uninstall:
ifeq ($(OS),Windows_NT)
	@if exist "$(INSTALL_DST)" ($(RMFILE) "$(INSTALL_DST)" & echo removed: $(INSTALL_DST)) else echo not installed: $(INSTALL_DST)
else
	@if [ -f "$(INSTALL_DST)" ]; then $(RMFILE) "$(INSTALL_DST)"; echo "removed: $(INSTALL_DST)"; else echo "not installed: $(INSTALL_DST)"; fi
endif

## run: build and run
run: build
	$(BUILDDIR)$(SEP)$(BINARY)

## tidy: tidy dependencies
tidy:
	go mod tidy

## clean: remove build artifacts
clean:
	$(RMDIR) $(BUILDDIR)

## demo: generate assets/demo.gif with VHS (needs vhs and ttyd on PATH)
demo: build
	vhs demo.tape
	@if command -v gifsicle >/dev/null 2>&1; then \
		echo "optimizing with gifsicle..."; \
		gifsicle -O3 --colors 256 --lossy=80 -o assets/demo.gif assets/demo.gif; \
		ls -lh assets/demo.gif; \
	else \
		echo "install gifsicle for a smaller gif: brew install gifsicle"; \
	fi

## check: the strict quality gate. fails on the first problem, and fails
## loudly rather than skipping when a required tool is missing.
## runs fmt-check, vet, lint, test, race, build.
## CI runs exactly this command.
check: fmt-check vet lint test race build

## dev-check: convenience for a fast local loop without the linter.
## Not the quality gate: use `make check` before pushing.
dev-check: fmt-check vet test build

## fmt: rewrite sources with gofmt
fmt:
	go fmt ./...

## fmt-check: fail if anything is unformatted (no writes)
fmt-check:
	@out="$$(gofmt -l . 2>/dev/null)"; \
	if [ -n "$$out" ]; then \
		echo "not gofmt'd:"; echo "$$out"; \
		gofmt -d $$out; exit 1; \
	fi

## docs-check: verify internal markdown links, anchors, and images
docs-check:
	python3 scripts/check-docs-links.py

## vet: run go vet
vet:
	go vet ./...

## lint: run the pinned linter; missing tool is a failure, not a skip
lint:
	@if ! command -v $(GOLANGCI_LINT) >/dev/null 2>&1; then \
		echo "golangci-lint $(LINT_VERSION) not found on PATH."; \
		echo "install it with: go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(LINT_VERSION)"; \
		echo "(or run the convenience target 'make dev-check', which skips linting)"; \
		exit 1; \
	fi
	@ver="$$($(GOLANGCI_LINT) version 2>/dev/null | grep -oE 'v?[0-9]+\.[0-9]+\.[0-9]+' | head -1)"; \
	if [ "$$ver" != "$(LINT_VERSION)" ] && [ "v$$ver" != "$(LINT_VERSION)" ]; then \
		echo "golangci-lint version mismatch: found $$ver, want $(LINT_VERSION)."; \
		echo "install the pinned version with:"; \
		echo "  go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(LINT_VERSION)"; \
		exit 1; \
	fi
	$(GOLANGCI_LINT) run ./... --timeout=5m

## lint-optional: run the linter when installed, otherwise say so
lint-optional:
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint not installed; skipping"; \
	fi

## vuln: check dependencies for known vulnerabilities, when the tool is present
vuln:
	@if command -v govulncheck >/dev/null 2>&1; then \
		govulncheck ./...; \
	else \
		echo "govulncheck not installed; skipping"; \
	fi

## test: run the test suite
test:
	go test ./...

## race: run the test suite under the race detector
race:
	go test -race ./...

## fuzz: short fuzz run over the fuzz targets
fuzz:
	go test ./internal/ui -run '^$$' -fuzz FuzzHeroLayout -fuzztime 15s
	go test ./internal/ui -run '^$$' -fuzz FuzzSplitHeroNumber -fuzztime 15s
	go test ./internal/ui -run '^$$' -fuzz FuzzFormatBytes -fuzztime 15s
	go test ./internal/ui -run '^$$' -fuzz FuzzTruncate -fuzztime 15s
	go test ./internal/render -run '^$$' -fuzz FuzzCanvasOps -fuzztime 15s
	go test ./internal/render -run '^$$' -fuzz FuzzWaveformGlyphs -fuzztime 15s
	go test ./internal/theme -run '^$$' -fuzz FuzzHexToRGBStrict -fuzztime 15s
	go test ./internal/theme -run '^$$' -fuzz FuzzValidThemeName -fuzztime 15s

## bench: run the benchmarks (compare with -count=6 and benchstat)
bench:
	go test -run '^$$' -bench . -benchmem ./...

## cross: cross-compile the release targets CGO-free (version injected like release builds)
cross: $(BUILDDIR)
	CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build $(GOFLAGS) $(LDFLAGS) -o bin/flow-linux-amd64   ./cmd/flow
	CGO_ENABLED=0 GOOS=linux   GOARCH=arm64 go build $(GOFLAGS) $(LDFLAGS) -o bin/flow-linux-arm64   ./cmd/flow
	CGO_ENABLED=0 GOOS=darwin  GOARCH=amd64 go build $(GOFLAGS) $(LDFLAGS) -o bin/flow-darwin-amd64  ./cmd/flow
	CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build $(GOFLAGS) $(LDFLAGS) -o bin/flow-darwin-arm64  ./cmd/flow
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build $(GOFLAGS) $(LDFLAGS) -o bin/flow-windows-amd64.exe ./cmd/flow
	CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build $(GOFLAGS) $(LDFLAGS) -o bin/flow-windows-arm64.exe ./cmd/flow

## smoke: exercise the real binary the way scripts use it
smoke: build
	$(BUILDDIR)$(SEP)$(BINARY) --version
	$(BUILDDIR)$(SEP)$(BINARY) --once
	$(BUILDDIR)$(SEP)$(BINARY) --once --json
	go test ./cmd/flow -run 'TestCLI' -count=1

## help: print this message
help:
	@sed -n 's/^## //p' $(MAKEFILE_LIST) 2>/dev/null || findstr /B "##" Makefile
