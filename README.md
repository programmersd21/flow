<div align="center">

# flow

*see ur network breathe*

a minimal, real-time network monitor for your terminal.

<br>

<img src="./assets/demo.png" alt="flow network monitor running in a terminal" width="900">

<br>

[![build](https://img.shields.io/github/actions/workflow/status/programmersd21/flow/release.yml?style=flat-square&label=build)](https://github.com/programmersd21/flow/actions)
[![release](https://img.shields.io/github/v/release/programmersd21/flow?style=flat-square&label=release)](https://github.com/programmersd21/flow/releases)
[![license](https://img.shields.io/github/license/programmersd21/flow?style=flat-square)](LICENSE)

<br>

[installation](#installation) · [quick start](#quick-start) · [features](#features) · [keyboard shortcuts](#keyboard-shortcuts) · [documentation](#documentation)

</div>

---

## installation

<div align="center">

**go**

</div>

```sh
go install github.com/programmersd21/flow/cmd/flow@latest
```

<div align="center">

**homebrew**

</div>

```sh
brew install programmersd21/flow/flow
```

<div align="center">

**arch linux**

</div>

```sh
yay -S flow-network-monitor-bin
```

<div align="center">

[download prebuilt binaries](https://github.com/programmersd21/flow/releases)

</div>

## quick start

```sh
flow
```

| command | description |
| --- | --- |
| `flow --tiny` | status bar |
| `flow --compact` | compact traffic rates |
| `flow --mini` | traffic graph |
| `flow --theme nord` | choose a palette |
| `flow --no-anim` | reduced motion |

when stdout is piped, `flow` prints a plain status line instead of starting the tui.

use `--json`, `--json-stream`, or `--format` for scripts and integrations.

## features

| feature | description |
| --- | --- |
| live traffic | mirrored download and upload graphs |
| rate visualization | stable, shaded traffic digits |
| multiple layouts | hero, compact, mini, and status bar |
| network insights | latency, peaks, daily totals, and interface details |
| process activity | inspect network processes |
| built-in themes | 12 palettes, with atelier as the default |
| custom themes | configurable color palettes |
| graph rendering | braille, block, and ascii |
| reliable sampling | resilient sampling and snapshot export |
| accessibility | reduced motion and no-color support |

## keyboard shortcuts

| key | action |
| :---: | --- |
| `1` / `2` / `3` | hero / compact / mini |
| `m` | cycle layouts |
| `?` | help |
| `h` | toggle screen chrome |
| `q` | quit or close menu |
| `t` | choose theme |
| `n` | network processes |

[view all keyboard shortcuts](docs/keys.md)

## documentation

| resource | description |
| --- | --- |
| [configuration and themes](docs/themes.md) | customize themes and appearance |
| [integrations](docs/integrations.md) | external integrations |
| [json output](docs/json.md) | structured output and streaming |
| [architecture](docs/architecture.md) | internal design |
| [changelog](CHANGELOG.md) | release history |
| [contributing](CONTRIBUTING.md) | contribution guidelines |

## building from source

```sh
git clone https://github.com/programmersd21/flow.git
cd flow
make build
```

## license

[mit license](LICENSE)

---

<div align="center">

**flow** · see ur network breathe

[github](https://github.com/programmersd21/flow) · [releases](https://github.com/programmersd21/flow/releases) · [issues](https://github.com/programmersd21/flow/issues)

</div>
