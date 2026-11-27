BINARY    := flow
TARGET_DIR:= target/release
VERSION   := $(shell cat VERSION 2>/dev/null || echo "0.4.0")

.PHONY: all build install run test check clippy fmt clean release

all: build

## build: compile release binary
build:
	cargo build --release

## install: install to cargo bin (~/.cargo/bin)
install:
	cargo install --path .

## run: build and run interactive TUI
run: build
	./$(TARGET_DIR)/$(BINARY)

## test: run unit and integration test suite
test:
	cargo test --workspace --all-features

## check: strict quality gate (formatting, clippy, tests, build)
check: fmt-check clippy test build

## clippy: run linter with -D warnings
clippy:
	cargo clippy --workspace --all-targets --all-features -- -D warnings

## fmt: format code
fmt:
	cargo fmt --all

## fmt-check: verify formatting
fmt-check:
	cargo fmt --all -- --check

## clean: clean build artifacts
clean:
	cargo clean
