<div align="center">

# flow

**your network, in motion.**

<img src="./assets/demo.png" alt="flow demo" width="100%">

[![crates.io](https://img.shields.io/crates/v/flow?style=for-the-badge&label=crates.io&labelColor=282828&color=fabd2f&logo=rust&logoColor=fbf1c7)](https://crates.io/crates/flow)
[![build](https://img.shields.io/github/actions/workflow/status/programmersd21/flow/release.yml?style=for-the-badge&label=build&labelColor=282828&color=b8bb26&logo=githubactions&logoColor=fbf1c7&logoSize=auto)](https://github.com/programmersd21/flow/actions)
[![release](https://img.shields.io/github/v/release/programmersd21/flow?style=for-the-badge&label=release&labelColor=282828&color=fabd2f&logo=git&logoColor=fbf1c7&logoSize=auto)](https://github.com/programmersd21/flow/releases)
[![license](https://img.shields.io/github/license/programmersd21/flow?style=for-the-badge&label=license&labelColor=282828&color=83a598&logo=opensourceinitiative&logoColor=fbf1c7&logoSize=auto)](LICENSE)

</div>

## install

**cargo (crates.io)**

```sh
cargo install flow
```

**arch linux**

```sh
yay -S flow-network-monitor-bin
```

**homebrew**

```sh
brew install programmersd21/flow/flow
```

or build from source:

```sh
git clone https://github.com/programmersd21/flow
cd flow
cargo build --release
```

## usage

```sh
flow                              # hero overview (default)
flow --tiny                       # single line, for status bars
flow --mini                       # graphs only
flow --compact                    # condensed numbers
flow --json                       # one JSON snapshot, then exit
flow --json-stream                # newline-delimited JSON, continuous
flow --theme nord                 # override theme
flow --no-anim                    # disable animations (reduced motion)
flow --format '↓ {{.Down}} ↑ {{.Up}}'   # templated text output
```

when stdout is not a tty (a pipe, a script, a status bar) `flow` prints a single plain line instead of starting the tui, so it is safe to pipe.

### tmux

```sh
set -g status-right "#(flow --tiny --no-color)"
```

### waybar / polybar / sketchybar / i3blocks

all of them can consume `flow --json-stream` or a fixed-width `--format` line. see [docs/integrations.md](docs/integrations.md) for copy-paste snippets.

## features

* **mirrored braille waveform**: download above the axis, upload below, rendered on a high-density 2x4-dot braille canvas with smooth crests
* **big block digits**: 5x5 bitmap hero numbers (timr-tui technique), chunky enough to read at a glance, tabular so they never jitter
* **5 full views**:
  1. `Overview`: big digits, mirrored waveform, session & daily traffic, latency
  2. `Processes`: active socket inspector with live filtering (`/`), protocol, local/remote endpoints, and state
  3. `Diagnostics`: multi-target probe engine measuring min, max, avg, jitter, and packet loss
  4. `History`: daily usage and session records with JSON export
  5. `Settings`: interactive configuration panel with immediate persistence
* **11 built-in themes**: `default`, `nord`, `dracula`, `gruvbox`, `forest`, `monochrome`, `catppuccin`, `tokyo-night`, `rose-pine`, `kanagawa`, `ansi`
* **custom toml themes**: load custom color schemes from your config directory (see [docs/themes.md](docs/themes.md))
* **stream friendly**: `--json`, `--json-stream`, and `--format` (see [docs/json.md](docs/json.md))
* **no telemetry**: the only network call flow makes is a latency probe to your configured targets
* **cross-platform & lightweight**: rewritten 100% in Rust with Ratatui & Crossterm

## keys

| key | action |
| :-: | ------ |
| `1`–`5` | switch views (Overview, Processes, Diagnostics, History, Settings) |
| `Tab` | cycle views |
| `/` | search / command palette |
| `?` | contextual help |
| `space` | pause / resume sampling |
| `i` | cycle network interface |
| `b` | toggle bits/sec vs bytes/sec |
| `w` | cycle time window (1m / 5m / 15m / 1h) |
| `s` | cycle graph scale (auto / linear / sqrt) or sort in processes |
| `g` | toggle midpoint gridlines |
| `t` | theme selector |
| `r` | reset peak counters |
| `S` | save settings to config.toml |
| `q` | quit |

## configuration

created automatically on first run:

```text
Linux    ~/.config/flow/config.toml
macOS    ~/Library/Application Support/flow/config.toml
Windows  %APPDATA%\flow\config.toml
```

```toml
refresh     = "100ms"
theme       = "default"
unit        = "auto"
interface   = "auto"
bits        = false
ping_target = "1.1.1.1"
no_anim     = false
```

## development

```sh
make check
make test
make build
```
