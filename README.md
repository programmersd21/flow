<h1 align="center">flow</h1>

<p align="center">
  <strong>see ur network breathe</strong>
  <br>
  live bandwidth · mirrored braille graphs · latency · 18 themes
</p>

<p align="center">
  <img src="assets/demo.png" alt="flow showing live download and upload traffic in a terminal" width="900">
</p>

<p align="center">
  <img src="https://img.shields.io/badge/go-1.26.0-a6d189?style=for-the-badge&logo=go&logoColor=white&labelColor=334a45" alt="go 1.26.0">
  <a href="https://github.com/programmersd21/flow/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/programmersd21/flow/ci.yml?branch=main&style=for-the-badge&logo=githubactions&logoColor=white&label=ci&color=69c49b&labelColor=334a45" alt="ci status"></a>
  <a href="https://github.com/programmersd21/flow/actions/workflows/release.yml"><img src="https://img.shields.io/github/actions/workflow/status/programmersd21/flow/release.yml?branch=main&style=for-the-badge&logo=githubactions&logoColor=white&label=release&color=5ebfd1&labelColor=334a45" alt="release workflow status"></a>
  <a href="https://github.com/programmersd21/flow/releases/latest"><img src="https://img.shields.io/github/v/release/programmersd21/flow?style=for-the-badge&logo=github&logoColor=white&labelColor=334a45&color=5ebfd1" alt="latest release"></a>
  <a href="https://github.com/programmersd21/flow/releases"><img src="https://img.shields.io/github/downloads/programmersd21/flow/total?style=for-the-badge&logo=github&logoColor=white&label=downloads&labelColor=334a45&color=69c49b" alt="github release downloads"></a>
  <a href="https://github.com/programmersd21/homebrew-flow"><img src="https://img.shields.io/badge/homebrew-flow-a6d189?style=for-the-badge&logo=homebrew&logoColor=white&labelColor=334a45" alt="homebrew formula"></a>
  <a href="https://aur.archlinux.org/packages/flow-network-monitor-bin"><img src="https://img.shields.io/aur/version/flow-network-monitor-bin?style=for-the-badge&logo=archlinux&logoColor=white&labelColor=334a45&color=a6d189" alt="aur package version"></a>
  <img src="https://img.shields.io/badge/telemetry-none-5ebfd1?style=for-the-badge&logo=proton&logoColor=white&labelColor=334a45" alt="no telemetry">
  <a href="LICENSE"><img src="https://img.shields.io/github/license/programmersd21/flow?style=for-the-badge&logo=opensourceinitiative&logoColor=white&labelColor=334a45&color=a6d189" alt="mit license"></a>
  <a href="https://github.com/sponsors/programmersd21"><img src="https://img.shields.io/badge/sponsor_on_github-support_flow-5ebfd1?style=for-the-badge&logo=githubsponsors&logoColor=white&labelColor=334a45" alt="sponsor flow on github"></a>
</p>

<p align="center">
  <a href="#install">install</a> ·
  <a href="#quick-start">quick start</a> ·
  <a href="#features">features</a> ·
  <a href="#keybindings">keybindings</a> ·
  <a href="#themes">themes</a> ·
  <a href="#documentation">documentation</a>
</p>

<p align="center">
  <a href="https://github.com/programmersd21/flow/releases/latest">releases</a> ·
  <a href="https://github.com/programmersd21/flow/discussions">discussions</a> ·
  <a href="https://github.com/programmersd21/flow/issues">issues</a>
</p>

---

flow is a lightweight, cross-platform network monitor for the terminal. watch
live download and upload traffic, recent history, latency, and interface
activity in one focused view.

## showcase

| theme | preview |
|:--:|:--|
| catppuccin | ![flow with the catppuccin theme](assets/catppuccin.jpg) |
| everforest | ![flow with the everforest theme](assets/everforest.jpg) |
| nord | ![flow with the nord theme](assets/nord.jpg) |

## install

**homebrew (macos and linux)**

```sh
brew tap programmersd21/flow
brew install flow
```

or install in one command:

```sh
brew install programmersd21/flow/flow
```

**arch linux**

```sh
yay -S flow-network-monitor-bin
```

the AUR package is community-maintained and may lag the latest release.

**nix**

try it without installing:

```sh
nix run github:programmersd21/flow
```

or install it into your profile:

```sh
nix profile install github:programmersd21/flow
```

**go**

```sh
go install github.com/programmersd21/flow/cmd/flow@latest
```

**prebuilt binaries**

[download the latest release](https://github.com/programmersd21/flow/releases/latest)
for linux, macos, or windows. releases include amd64 and arm64 archives plus
a `checksums.txt` file. verify the checksum before installing a downloaded
archive.

## quick start

```sh
flow
```

| command | use |
|:--|:--|
| `flow --compact` | compact live rates |
| `flow --mini` | graph-focused view |
| `flow --tiny --no-color` | status bar output |
| `flow --theme atelier --window 5m` | choose a palette and time window |
| `flow --once --json` | one machine-readable sample |
| `flow --json-stream` | continuous json lines |

when stdout is piped, flow prints a plain status line instead of starting the
tui. use `--json`, `--json-stream`, or `--format` for scripts.

## features

| capability | details |
|:--|:--|
| live traffic | mirrored download and upload waveform with braille, block, and ascii rendering; shaded graph gradient |
| rate display | hero digits with peak rates, daily totals, and a top-talker summary rail |
| layouts | hero, compact, mini, and tiny status-bar views |
| network details | hot-plug aware interface switching, interface information, latency, active network processes, and sortable open ports (listening TCP & bound UDP) |
| themes | 18 built-in palettes, custom TOML themes, and live preview |
| resilient sampling | retries transient interface read failures without stopping the monitor |
| output | json snapshots, json streams, custom format strings, and `.ansi` / `.txt` snapshots |
| terminal support | reduced motion, no-color output, and adaptive layouts |

## keybindings

| key | action |
|:--:|:--|
| `1` / `2` / `3` | hero / compact / mini |
| `m` | cycle layouts |
| `h` | hide or restore screen chrome for clean screenshots |
| `o` | settings menu (digit shading, glow, ripple, motion) |
| `?` | help |
| `q` | quit or close the current menu |
| `t` | theme picker; use `j` / `k` to preview and `enter` to apply |
| `i` / `I` | cycle interface / show interface details |
| `n` | network processes |
| `l` | open ports (listening tcp & bound udp, auto-refreshes every 5s; `/` filter, `s` sort, process names may require elevated permissions) |
| `p` | pause or resume sampling |
| `w` | change graph time window |
| `d` | filter download and upload |
| `S` / `G` | graph scale / midpoint gridline |
| `s` | export a snapshot |
| `j` / `k` | scroll help, processes and interface details |

[complete key reference](docs/keys.md)

## themes

`atelier` is the default palette. the picker includes `linear`, `nord`,
`dracula`, `gruvbox`, `forest`, `monochrome`, `catppuccin`, `tokyo-night`,
`rose-pine`, `kanagawa`, `ansi`, `one-dark`, `everforest`, `solarized`,
`monokai`, `ayu`, and `github`, plus custom themes.

older config files with `theme = "default"` continue to work and select `atelier`.

## integrations

use `--tiny`, `--format`, or `--json-stream` with tmux, waybar, polybar, sketchybar, and other status bars.

[see integration examples](docs/integrations.md)

## configuration

flow creates its config file on first run. settings include the interface,
refresh interval, theme, graph window, color, and motion preferences. see
[theme and configuration docs](docs/themes.md).

## privacy

flow includes no telemetry. network activity stays on your machine. latency
probes are disabled by default and only run for configured targets. set
`[latency].enabled = true` to explicitly probe the default `1.1.1.1` target, or
configure a custom `ping_target` / `[latency].targets`, or pass `--ping host`.

## build from source

requires go 1.26.0 or later.

```sh
git clone https://github.com/programmersd21/flow.git
cd flow
make build
```

install the current build with `make install` (uses `~/.local/bin` when
it's on your PATH, otherwise Go's bin directory; add `PREFIX=/usr/local`
for a system install), and remove it with `make uninstall`. run the project checks with `make check`. see
[contributing](CONTRIBUTING.md) before opening a pull request.

## documentation

- [keyboard reference](docs/keys.md)
- [themes and configuration](docs/themes.md)
- [status bar integrations](docs/integrations.md)
- [json output](docs/json.md)
- [architecture](docs/architecture.md)
- [release process](docs/releasing.md)
- [changelog](CHANGELOG.md)

## support

<p align="center">
  <a href="https://github.com/sponsors/programmersd21">
    <img src="https://img.shields.io/badge/sponsor_on_github-support_flow-5ebfd1?style=for-the-badge&logo=githubsponsors&logoColor=white&labelColor=334a45" alt="sponsor flow on github">
  </a>
</p>

support is optional. using flow, sharing it, reporting issues, and contributing are all appreciated.

## license

[mit](LICENSE)
