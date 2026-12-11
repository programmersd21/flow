<h1 align="center">flow</h1>

<p align="center">
  <strong>see ur network breathe</strong><br>
  A live network monitor for your terminal, written in Go with Bubble Tea.
</p>

<p align="center">
  <img src="assets/demo.gif" alt="flow terminal demo: hero view with live traffic, compact mode, theme preview, settings menu, open ports, and a JSON snapshot" width="920">
</p>

<p align="center">
  <a href="https://github.com/programmersd21/flow/releases/latest"><img src="https://img.shields.io/github/v/release/programmersd21/flow?style=for-the-badge&logo=github&logoColor=white&labelColor=334a45&color=5ebfd1" alt="latest release"></a>
  <a href="https://github.com/programmersd21/flow/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/programmersd21/flow/ci.yml?branch=main&style=for-the-badge&logo=githubactions&logoColor=white&label=ci&color=69c49b&labelColor=334a45" alt="CI status"></a>
  <img src="https://img.shields.io/badge/go-1.26.3+-a6d189?style=for-the-badge&logo=go&logoColor=white&labelColor=334a45" alt="requires Go 1.26.3 or later">
  <a href="LICENSE"><img src="https://img.shields.io/github/license/programmersd21/flow?style=for-the-badge&logo=opensourceinitiative&logoColor=white&labelColor=334a45&color=a6d189" alt="MIT license"></a>
</p>

<p align="center">
  <a href="#introduction">introduction</a> ·
  <a href="#showcase">showcase</a> ·
  <a href="#features">features</a> ·
  <a href="#quick-start">quick start</a> ·
  <a href="#installation">install</a> ·
  <a href="#keyboard-shortcuts">keys</a> ·
  <a href="#cli-reference">cli</a> ·
  <a href="#documentation">docs</a>
</p>

---

## Contents

- [Introduction](#introduction)
- [Showcase](#showcase)
- [Features](#features)
- [Quick start](#quick-start)
- [Installation](#installation)
- [Views](#views)
- [Keyboard shortcuts](#keyboard-shortcuts)
- [CLI reference](#cli-reference)
- [JSON output and integrations](#json-output-and-integrations)
- [Themes and configuration](#themes-and-configuration)
- [Architecture](#architecture)
- [Platform support](#platform-support)
- [Performance](#performance)
- [Privacy and security](#privacy-and-security)
- [Troubleshooting](#troubleshooting)
- [Development and contributing](#development-and-contributing)
- [Releases and project information](#releases-and-project-information)
- [Support](#support)
- [License](#license)

## Introduction

flow watches your network traffic and draws it as a mirrored waveform:
download above a center axis, upload below it. Big numbers show the current
rate, peaks, and the day's totals. Latency, processes by connection count, and your
open ports are one keypress away.

Most network monitors answer "how much traffic?"

flow is interested in the
shape of the traffic. A flat line, a sawtooth of retransmits, a burst that
arrives every minute: you can see those at a glance, which makes flow handy
when something on your network feels off and you want to watch it happen
without opening a packet capture.

flow is built for three situations:

- **Watching a link behave.** Throughput tests, VPN weirdness, a device that
  saturates the connection at odd hours.
- **Status bars and scripts.** One plain line for tmux, waybar, or polybar,
  JSON for anything that wants numbers instead of pictures.
- **Tinkering with your terminal.** 21 themes, custom TOML palettes, and a
  settings menu that persists while you poke at it.

It is a single static binary with no daemon, no database, and no server.
Counters come from your operating system, history lives in one small JSON
file, and the whole interface is keyboard driven.

## Showcase

The default palette is `atelier`. Press `t` inside flow to preview all 21
built-in themes live, or drop a custom TOML theme into your config directory
(see [Themes and configuration](#themes-and-configuration)).

| theme | preview |
|:--:|:--|
| catppuccin | ![flow with the catppuccin theme](assets/catppuccin.png) |
| everforest | ![flow with the everforest theme](assets/everforest.png) |
| nord | ![flow with the nord theme](assets/nord.png) |

### Inside the TUI

**settings menu (`o`):** every toggle saved to your config as you go:

<p align="center">
  <img src="assets/settings.png" alt="flow settings menu with big-digit shading, waveform shading, gridlines, reduced motion, bits/bytes, and ping toggles" width="640">
</p>

**theme picker (`t`):** live preview as you move, `enter` applies:

<p align="center">
  <img src="assets/themes.png" alt="flow theme picker listing all 21 built-in themes with download and upload color swatches" width="640">
</p>

**open ports (`l`):** listening TCP and bound/connected UDP, here filtered to port 5353:

<p align="center">
  <img src="assets/ports.png" alt="flow open ports overlay filtered to port 5353 showing protocol, address, state, scope, and owning process" width="640">
</p>

## Features

### Live monitoring

- Download and upload rates from OS interface counters, smoothed over a short
  sliding window so one dropped read cannot spike the graph.
- Automatic interface selection based on current rate (with hysteresis, so
  the display does not flicker between two busy links). Virtual interfaces
  such as docker bridges and VPN tunnels are skipped in auto mode.
- Transient read failures are reported as a toast and retried; a hiccup in
  the OS counters does not kill the monitor.
- Hot-plug aware: the interface list refreshes at startup, on `i` / `I`, and
  after switching, so a newly connected link shows up without a restart.

### Visualization

- Four layouts: **hero** (big block digits plus the mirrored waveform),
  **compact** (one-line metrics), **mini** (waveform only), and **tiny**
  (single status line).
- Braille waveform rendering at 2x4 dots per cell, with block and ASCII
  fallbacks for terminals or fonts without braille.
- Graph scale modes (`S`): auto compression by default, or linear and sqrt.
  A lone outlier spike is isolated so the rest of the window stays readable.
- Time windows (`w`): 1m, 5m, 15m, 1h, 24h. Optional midpoint gridline (`G`).

### Interfaces, processes, and ports

- `i` cycles interfaces. `I` shows details: addresses, hardware address,
  link state, and MTU.
- `n` lists processes by open TCP connection count, most connections first.
  Counts are connections, not bandwidth: flow cannot attribute bytes to a
  process on its platforms, so this ranks socket activity, not traffic.
  Listening sockets belong to the ports view (`l`) and don't count here.
  `r` reloads; failures are reported instead of failing silently.
- `l` lists open ports: listening TCP sockets and bound or connected UDP
  sockets on IPv4 and IPv6, with binding scope, process name, and PID when
  the OS permits.
  Supports `/` text filtering (whitespace-separated terms are ANDed),
  `s` to cycle sort order (port, process, protocol), and auto-refresh
  every 5 seconds.

### Latency

- Optional latency probes, off by default. Enable with `--ping <host>` or
  `[latency] enabled = true` in config. Probes are short TCP connects to
  port 443 of the target (default `1.1.1.1` when enabled).
- Failed probes read `timeout`, pending ones read `measuring`. A failed
  probe is never shown as `0ms`.

### History

- Session peaks and daily totals, persisted to `stats.json` and restored on
  the next launch. Totals accumulate from non-overlapping counter deltas
  observed while flow is running, attributed per interface and summed for
  display, so dropped display samples, interface switches, and pauses do
  not lose or double-count traffic. Traffic that flows while flow is not
  running is not counted: OS lifetime counters reset on reboot and their
  interface identities are not stable enough to reconstruct downtime
  honestly.
- `r` twice resets peaks and totals. `flow --reset-history` clears the
  persisted file from the command line.

### Customization

- 21 built-in themes plus custom TOML themes, previewed live with `t`.
- Settings menu (`o`): big-digit shading, waveform shading, gridlines,
  reduced motion, bits/bytes, and ping. Changes save to your config immediately.
- Bits or bytes display (`b`), unit scale cycling (`c`), display filter
  (`d`: both, download only, upload only), pause (`p`), and clean-screenshot
  mode (`h`, hides headers and footers).
- Snapshot export (`s`) writes the current frame as `.ansi` and `.txt`.

### Output and automation

- `--once` plain snapshot, `--once --json` machine-readable snapshot,
  `--json-stream` continuous JSON Lines.
- `--format` template engine with fixed-width output (`--width`) for status
  bars: fields, `rate`/`bytes`/`bits`/`pad`/`color`/`spark` functions.
- When stdout is not a terminal, flow prints one plain status line instead
  of starting the TUI, so pipes never receive escape codes.

## Quick start

```sh
flow
```

![demo](assets/hero.png)

That is the whole setup. flow creates a config file on first run (see
[Themes and configuration](#themes-and-configuration)) and starts in the
hero view.

A few first keypresses:

| keys | what happens |
|:--|:--|
| `m` or `1` `2` `3` | switch between hero, compact, and mini layouts |
| `t` then `j`/`k`, `enter` | preview themes, apply the one you like |
| `?` | full help overlay |
| `o` | settings menu |
| `i` | switch network interface |
| `q` or `ctrl+c` | quit |

For scripts and status bars:

```sh
flow --once --json                 # one JSON sample, then exit
flow --json-stream | jq .          # continuous JSON Lines
flow --tiny --no-color             # one plain line for tmux and friends
flow --format '{{.Down}} / {{.Up}}' --width 28 --no-color
```

`--theme atelier --window 5m` overrides the theme and time window for one
run. Run `flow --help` for every flag.

## Installation

flow needs Go 1.26.3 or later to build from source. Prebuilt binaries need
nothing but a terminal.

### Homebrew (macOS and Linux)

```sh
brew tap programmersd21/flow
brew install flow
```

or in one command:

```sh
brew install programmersd21/flow/flow
```

Update with `brew upgrade flow`; remove with `brew uninstall flow`.

### Arch Linux (AUR)

```sh
yay -S flow-network-monitor-bin
```

The AUR package is maintained outside this repository and may lag the latest
release. Remove it with `yay -R flow-network-monitor-bin`.

### Nix

Try it without installing:

```sh
nix run github:programmersd21/flow
```

or install it into your profile:

```sh
nix profile install github:programmersd21/flow
```

Update with `nix profile upgrade flow`. The flake also provides
`nix build .#flow` for a reproducible build.

### Go

```sh
go install github.com/programmersd21/flow/cmd/flow@latest
```

This puts `flow` in your Go bin directory (`$(go env GOPATH)/bin`). Make
sure that directory is on your `PATH`. Update by re-running the command.
`--version` reports the module version for these builds.

### Prebuilt binaries

Download the latest release for Linux, macOS, or Windows (amd64 and arm64
archives plus a `checksums.txt` file):

<https://github.com/programmersd21/flow/releases/latest>

Verify the checksum before installing, for example:

```sh
sha256sum -c checksums.txt --ignore-missing
```

then unpack the archive and put the `flow` binary on your `PATH`.

### From source

```sh
git clone https://github.com/programmersd21/flow.git
cd flow
make build
./bin/flow --version
```

Install the current build with `make install`. It uses `~/.local/bin` when
that directory is already on your `PATH` (otherwise Go's bin directory);
pass `PREFIX=/usr/local` for a system install. Remove it with
`make uninstall`.

## Views

| view | purpose | how to reach it |
|:--|:--|:--|
| hero | big rates, mirrored waveform, peaks, daily totals, top talker | default, `1`, `m` cycle |
| compact | dense numeric rates with trends and peaks | `2`, `m` cycle, `--compact` |
| mini | waveform and one-line rates only | `3`, `m` cycle, `--mini` |
| tiny | single line for status bars | `--tiny`, `--view tiny`; also automatic on very small terminals |

Overlays (each keeps keyboard focus until closed with `esc` or `q`):

| key | overlay | notes |
|:--|:--|:--|
| `?` | help | `j`/`k`, `pgup`/`pgdn`, `home`/`end` to scroll |
| `o` | settings | `j`/`k` move, `enter` toggles, saved immediately |
| `t` | theme picker | `j`/`k` previews live, `enter` applies and saves, `esc` reverts |
| `I` | interface details | `r` reloads while open |
| `n` | processes by connections | `r` reloads, keeps previous rows on failure |
| `l` | open ports | `/` filter, `s` sort, `r` refresh, auto-refresh every 5s |

On narrow or short terminals flow steps down to smaller layouts (and
finally to tiny) instead of overflowing.

<p align="center">
  <img src="assets/compact.png" alt="flow compact view with dense numeric rates, trends, and peaks" width="460">
  <img src="assets/mini.png" alt="flow mini view with waveform and one-line rates" width="460">
</p>

## Keyboard shortcuts

The essentials. The [complete key reference](docs/keys.md) is authoritative
for context-dependent behavior.

| key | action |
|:--|:--|
| `1` `2` `3` / `m` | hero / compact / mini, or cycle layouts |
| `q` / `ctrl+c` | quit (from the dashboard; `ctrl+c` works everywhere) |
| `?` | help overlay |
| `h` | hide or restore headers and footers |
| `o` | settings menu |
| `t` | theme picker |
| `i` / `I` | cycle interface / interface details |
| `n` / `l` | processes by connections / open ports |
| `p` | pause or resume sampling |
| `r` | reset peaks and totals (press twice, dashboard only); reload (inside processes, interface, and ports overlays) |
| `w` | cycle graph time window (1m to 24h) |
| `d` | filter download / upload display |
| `S` / `G` | graph scale / midpoint gridline |
| `s` | export `.ansi` + `.txt` snapshot (`s` sorts inside the ports overlay) |
| `b` / `c` | bits-per-second / unit scale |
| `+` / `-` | faster / slower sampling refresh |
| `j` / `k` | scroll overlays, move in pickers |
| `g` `u` `x` `$`/`v` | open repo, issues, discussions, sponsor page in your browser |

<p align="center">
  <img src="assets/help.png" alt="flow help overlay listing keyboard shortcuts" width="640">
</p>

## CLI reference

`flow` takes flags only (single or double dash both work, per Go's flag
package). `flow --help` prints this list.

| flag | meaning |
|:--|:--|
| `--tiny` | single-line status-bar output, then exit |
| `--compact` / `--mini` | start in compact / mini layout (no alternate screen) |
| `--view <hero\|compact\|mini\|tiny>` | start view; overrides `--compact`/`--mini` when set |
| `--window <value>` | initial time window: `1m`, `5m`, `15m`, `1h`, `24h` |
| `--interface <name>` | force a network interface instead of `auto` |
| `--refresh <duration>` | sampling interval, e.g. `250ms` |
| `--theme <name>` | override the configured theme for this run |
| `--bits` | display bits/sec instead of bytes/sec |
| `--no-color` | disable ANSI color |
| `--no-anim` | reduced motion: no launch animation or pulses |
| `--ping <host>` | enable latency probes for this host |
| `--once` | print one plain-text sample, then exit |
| `--json` | print one JSON sample, then exit |
| `--json-stream` | print one JSON object per line until interrupted |
| `--format <template>` | render a custom template per sample |
| `--width <int>` | fixed output width in terminal cells (with `--format`/`--tiny`) |
| `--reset-history` | delete persisted daily totals, then exit |
| `--version` | print version and exit |

Mode precedence when several are combined: `--format` first, then
`--json-stream`, then `--json`/`--once`, then `--tiny`. In TUI mode the
precedence is: `--view`, then `--mini`/`--compact`, then the configured
`ui.view`.

Exit codes in one-shot modes: `0` on success, `1` when no readable sample
could be taken (the error names the interface and lists the available ones)
or on write failures, `2` for template and flag errors. stdout stays clean
on failure: diagnostics go to stderr.

A bad interface name is the common case:

```console
$ flow --interface doesnotexist --once
flow: no readable network sample after 3s: collector: interface "doesnotexist" not found

available interfaces:
  enp2s0
  lo
  wlan0
```

## JSON output and integrations

`--once --json` prints one object; `--json-stream` prints the same object
(one per line) for every sample. Both schemas are identical and stable.

```json
{
  "status": "ok",
  "timestamp": "2026-10-04T12:00:00Z",
  "interface": "wlan0",
  "download_bps": 2410000,
  "upload_bps": 195000,
  "download_bytes_per_second": 2410000,
  "upload_bytes_per_second": 195000,
  "download_human": "2.3 MB/s",
  "upload_human": "190 KB/s",
  "peak_down_bps": 2410000,
  "peak_up_bps": 1250000,
  "unit_display": "MB/s"
}
```

Fields: `status` (always `"ok"` on success), `timestamp` (RFC 3339Nano,
UTC), `interface`, `download_bps` / `upload_bps` (always bytes per second,
even with `--bits`; only the `*_human` strings switch units),
`download_bytes_per_second` / `upload_bytes_per_second` (identical values,
preferred names), `download_human`
/ `upload_human`, `peak_down_bps` / `peak_up_bps` (highest rates since this
process started), `unit_display`. Full contract: [docs/json.md](docs/json.md).

For custom layouts, `--format` exposes the same numbers as template fields
(`{{.Down}}`, `{{.PeakDownBps}}`, `{{.TodayDown}}`, `{{spark .DownSamples}}`,
and friends). tmux, waybar, polybar, sketchybar, and i3blocks examples live
in [docs/integrations.md](docs/integrations.md).

## Themes and configuration

`atelier` is the default palette. The picker (`t`) includes `atelier`, `linear`,
`nord`, `dracula`, `gruvbox`, `forest`, `monochrome`, `catppuccin`,
`tokyo-night`, `rose-pine`, `kanagawa`, `one-dark`, `everforest`,
`solarized`, `monokai`, `ayu`, `github`, `vesper`, `oxocarbon`,
`rose-pine-moon`, and `flexoki` (21 picker themes). The `ansi` palette
remains available as a CLI/config fallback but is not in the picker. Moving in the picker
previews live; `enter` applies and saves, `esc` reverts. Older configs with
`theme = "default"` still work and select `atelier`.

Custom themes are TOML files in the `themes/` subdirectory of your config
directory. They are reloaded every time the picker opens, so a theme added
or edited while flow runs appears without a restart:

```toml
name = "midnight"
text_bright  = "#e6ecf8"
text_muted   = "#7c88a8"
text_dim     = "#3f4a63"
accent       = "#ffcc66"
download = ["#1e3a8a", "#1d4ed8", "#2b6fd6", "#4aa8f0", "#7fd4ff"]
upload   = ["#7c2d12", "#b45309", "#d6892b", "#f0b45a", "#ffd98a"]
```

Gradient stops run axis first, crest last. The complete token list and a
full example are in [docs/themes.md](docs/themes.md).

flow writes a commented `config.toml` on first run and updates it when you
change settings in the UI. Locations follow your platform's config
convention (`~/.config/flow/config.toml` on Linux,
`~/Library/Application Support/flow/config.toml` on macOS,
`%APPDATA%\flow\config.toml` on Windows). Every key is optional; invalid
values are clamped with a warning on stderr, never a crash. The generated
file documents each key inline, and [docs/configuration.md](docs/configuration.md)
is the full reference, including environment overrides (`FLOW_CONFIG`,
`FLOW_DATA`, `FLOW_REDUCE_MOTION`, `FLOW_GLYPHS`).

## Architecture

flow is a single Bubble Tea program fed by one sampling goroutine.

```mermaid
flowchart LR
    OS["OS interface counters<br/>(gopsutil)"] --> C["collector<br/>auto-selects an interface"]
    C --> S["sampler<br/>deltas to smoothed rates"]
    S -->|"samples"| M["ui.Model<br/>(Update / View)"]
    M --> V["hero, compact, mini views"]
    M --> T["tracker<br/>peaks and daily totals"]
    P["ping (optional)<br/>TCP connect to target"] --> M
    CFG["config.toml"] --> M
```

- `internal/collector` reads per-interface byte counters and picks the
  busiest non-virtual interface in `auto` mode.
- `internal/sampler` turns counter deltas into rates over a four-slot
  sliding window. It owns cadence and never blocks on a slow consumer: a
  sample that cannot be delivered in time is dropped, because for a live
  display a stale sample is worse than a missing one.
- `internal/ui` owns all screen state on the Bubble Tea loop and renders
  through `internal/render` (braille canvas, area fill, gradients) and
  `internal/theme` (semantic color tokens for every built-in palette).
- `internal/history` keeps the sample rings and persists daily totals.
  `internal/ports` and `internal/processes` enumerate sockets and processes
  on demand. `internal/ping` measures optional latency.

Transient counter read errors travel through the sample channel as status
events and sampling continues on the next tick. Details and invariants:
[docs/architecture.md](docs/architecture.md).

## Platform support

| OS | amd64 | arm64 | notes |
|:--|:--:|:--:|:--|
| Linux | yes | yes | primary platform; CI tests on Linux |
| macOS | yes | yes | CI runs the race test suite on macOS |
| Windows | yes | yes | CI runs the race test suite on Windows |

Release archives cover all six combinations (see Prebuilt binaries).
Compilation for every target is checked in CI (`make cross`), and the test
suite runs on all three operating systems.

Known platform limits:

- Process names in the `n` and `l` overlays depend on OS permissions.
  Entries you cannot read show as `-` or `pid N`, and the ports overlay
  says so when information is hidden. Elevated privileges help on some
  systems.
- Very small terminals fall back to the tiny one-line view by design.
- `TERM=dumb` and `NO_COLOR` disable color escapes entirely; the waveform
  still renders as plain glyphs.

## Performance

flow is designed to be cheap to leave running:

- Sampling is a handful of counter reads per refresh tick (100ms by
  default). Display smoothing and cumulative accounting do no
  per-sample allocation in the hot path beyond the ring snapshots the
  renderers consume.
- Port enumeration runs only while the ports overlay is open (auto-refresh
  every 5s). Process enumeration runs once at startup for the hero
  "top talker" stat, on opening the processes overlay, and on `r` there.
- Latency probes only run when enabled, one connect per 5 seconds.

Measured locally (hero view at 118x38, idle `wlan0`, default 100ms
sampling, on an Intel i5-12400 under Linux; CPU sampled from
`/proc/<pid>/stat` user+system time over 6 seconds): about 0.2% of one
core at idle, with a resident set of about 4.6 MB. Your numbers will vary
with terminal size, refresh interval, and overlay use. Benchmarks exist
(`make bench` runs the sampler and view benchmarks) if you want to measure
on your own hardware.

## Privacy and security

- **No telemetry.** The code contains no analytics, crash reporting, or
  update checks. The only outbound connections flow ever makes are: the
  optional latency probe (a TCP connect to port 443 of a target you
  configured, off by default) and your browser, when you press `g`, `u`,
  `x`, or `$` inside the TUI.
- **Local files only.** `config.toml`, `stats.json` (daily totals), and any
  custom themes in your config directory. Nothing else is written, except
  snapshots when you press `s`.
- **Permissions.** flow itself needs none. Process names and port owners
  are best-effort reads the OS may refuse without elevation; flow reports
  that instead of guessing.
- **Config safety.** Config and stats files are written atomically
  (temporary file plus rename), config values are validated and clamped
  with warnings, and history files are owner-readable only.

## Troubleshooting

Quick answers; [docs/troubleshooting.md](docs/troubleshooting.md) has the
longer versions with diagnostic commands.

| symptom | likely cause and fix |
|:--|:--|
| `interface "x" not found` | The name does not exist. The error lists available interfaces; retry with one of those, or drop `--interface` to use `auto`. |
| Rates stuck at `0 B/s` | Wrong interface in `auto` (pin one with `--interface`), paused with `p`, or the first sample has no baseline yet (wait one tick). |
| `ping timeout` / `measuring` forever | Probes are off by default (enable with `--ping host` or `[latency] enabled = true`), or the target's port 443 is unreachable from your network. |
| Processes show `?`, ports lack names | OS permission limits. Try elevated privileges; the ports overlay notes hidden information. |
| No colors | `NO_COLOR` is set, `--no-color` was passed, or `TERM=dumb`. flow also keys off `COLORTERM` and `TERM` containing `256color`. |
| Text renders as blocks or `?` glyphs | Your terminal font lacks braille. Set `glyphs = "blocks"` or `"ascii"` in `[ui]`, or `FLOW_GLYPHS=ascii`. |
| `flow: config: ...` warnings on stderr | Unknown or out-of-range keys were clamped to defaults. The message names the offending key; fix or remove it. |
| Custom theme missing from the picker | flow re-reads the themes directory each time the picker opens. Check the file has a `name` (no control characters) and valid `#rrggbb` stops. |
| `flow: template error: ...` (exit 2) | Bad `--format` template. It is compiled before sampling; fix the syntax or function name. |
| Daily totals look wrong after a crash | Totals save on quit; an abrupt termination can lose bytes since the last save. `flow --reset-history` clears them. |

## Development and contributing

Requires Go 1.26.3 or later.

```sh
git clone https://github.com/programmersd21/flow.git
cd flow
make build        # ./bin/flow
make check        # the full quality gate: fmt check, vet, lint, tests, race, build
make smoke        # build plus CLI behavior checks
make cross        # all six release targets, CGO-free
make bench        # sampler and view benchmarks
make fuzz         # short fuzz runs for the layout/formatting targets
make demo         # regenerate assets/demo.gif (needs vhs and ttyd)
make docs-check   # verify internal documentation links and anchors
```

`make check` is the same gate CI runs, including the pinned golangci-lint
(it fails loudly if the linter is missing or the wrong version; `make
dev-check` skips lint for a faster local loop). Golden-frame tests live in
`internal/ui`; regenerate with
`go test ./internal/ui -run Golden -update-golden` after intentional layout
changes.

See [CONTRIBUTING.md](CONTRIBUTING.md) for the pull request process and
release notes in [docs/releasing.md](docs/releasing.md).

## Releases and project information

- Latest release: <https://github.com/programmersd21/flow/releases/latest>
- Changelog: [CHANGELOG.md](CHANGELOG.md)
- Issues: <https://github.com/programmersd21/flow/issues>
- Discussions: <https://github.com/programmersd21/flow/discussions>

flow is built on a small set of dependencies: Bubble Tea, Bubbles, and
Lip Gloss (Charm), gopsutil (system and process metrics), and BurntSushi/toml.
Everything else is the Go standard library.

The big-digit font in the hero view is adapted from
[timr-tui](https://github.com/sectore/timr-tui) (MIT).

## Support

flow is free and open source. If it earns a place in your monitoring setup,
sponsoring development is appreciated but entirely optional:
<https://github.com/sponsors/programmersd21>

## Documentation

- [Keyboard reference](docs/keys.md)
- [Themes](docs/themes.md)
- [Configuration](docs/configuration.md)
- [JSON output](docs/json.md)
- [Status bar integrations](docs/integrations.md)
- [Architecture](docs/architecture.md)
- [Troubleshooting](docs/troubleshooting.md)
- [Release process](docs/releasing.md)
- [Changelog](CHANGELOG.md)
- [Code of conduct](CODE_OF_CONDUCT.md)
- [Security policy](SECURITY.md)
- [Support](.github/SUPPORT.md)

## License

MIT. See [LICENSE](LICENSE).
