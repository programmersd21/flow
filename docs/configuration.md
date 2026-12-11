# configuration reference

flow reads `config.toml`, creates it with commented defaults on first run,
and rewrites it when you change settings in the UI (theme picker, settings
menu). Every key is optional: values you delete fall back to the defaults
below. Invalid values are clamped back to a default and reported as a
warning on stderr (`flow: config: ...`); they never crash the program.
Unknown keys produce the same warning and are otherwise ignored.

Precedence, highest first: CLI flags, then config file, then built-in
defaults. Environment variables do not set config keys; the handful flow
consults are listed under [Locations](#locations) and act as runtime
overrides (for example `FLOW_GLYPHS` beats `[ui] glyphs`).

## Locations

| platform | config | daily totals | custom themes |
|:--|:--|:--|:--|
| Linux | `~/.config/flow/config.toml` | `~/.config/flow/stats.json` | `~/.config/flow/themes/*.toml` |
| macOS | `~/Library/Application Support/flow/config.toml` | same directory | same directory |
| Windows | `%APPDATA%\flow\config.toml` | same directory | same directory |

On Linux the base follows `XDG_CONFIG_HOME` when set. Two environment
variables override locations outright:

| variable | effect |
|:--|:--|
| `FLOW_CONFIG` | path of the config file to read and write |
| `FLOW_DATA` | directory under which `flow/stats.json` is stored |

Other environment variables flow consults:

| variable | effect |
|:--|:--|
| `NO_COLOR` | any value disables color output (same as `--no-color`) |
| `FLOW_REDUCE_MOTION=1` | disables animation, like `--no-anim` |
| `FLOW_GLYPHS` | `braille`, `blocks`, or `ascii`; overrides `[ui] glyphs` |
| `XDG_PICTURES_DIR` | snapshot export directory when `[export] dir` is empty |
| `TERM=dumb` | disables color escapes entirely |
| `COLORTERM=truecolor`/`24bit`, `TERM` containing `256color` | selects truecolor / 256-color rendering |

## Core keys (flat)

| key | type | default | meaning |
|:--|:--|:--|:--|
| `refresh` | duration string | `"100ms"` | sampling interval. Clamped to 10ms minimum, 1m maximum. |
| `history` | int | `60` | samples kept per ring, multiplied by 4 in the UI. The ring is sized to retain at least about an hour at the default refresh. |
| `theme` | string | `"atelier"` | palette name; `"default"` is accepted and selects `atelier`. See [themes](themes.md). |
| `unit` | string | `"auto"` | hero number scale: `auto`, `kb`, `mb`, or `gb`. |
| `interface` | string | `"auto"` | `auto` selects a busy non-virtual interface from observed rates. At startup it uses lifetime counters until rate samples exist; afterward it switches only when another interface exceeds the current rate by more than 3x and at least 8 KiB/s, while the current interface still has a valid rate. If it disappears or its counter resets, the highest-rate remaining interface is selected without those thresholds. This hysteresis avoids flapping. Or name one (`"wlan0"`). |
| `no_color` | bool | `false` | disable all ANSI color. |
| `bits` | bool | `false` | show bits/sec instead of bytes/sec everywhere. |
| `ping_target` | string | `""` | legacy single latency target. A non-empty custom host enables probes (see [latency](#latency)). |
| `no_anim` | bool | `false` | disable animations and motion effects. |
| `view` | string | `""` (unset) | legacy flat form of `[ui] view`. When set, it wins over the section form (see Notes). |
| `window_secs` | int | `0` (unset) | legacy seconds form of `[graph] window`. When positive, it wins over the section form. |

## `[ui]`

| key | type | default | meaning |
|:--|:--|:--|:--|
| `view` | string | `"hero"` | startup view: `hero`, `compact`, `mini`, `tiny`. `--view` overrides. |
| `fps` | int | `60` | reserved; the animation clock is fixed. Validated to 15 to 120. |
| `animations` | bool | `true` | master switch for transitions. `no_anim = true` overrides it to off. |
| `launch_animation` | bool | `true` | the count-up intro on startup. Any keypress skips it. |
| `glyphs` | string | `"auto"` | waveform glyphs: `auto` (braille), `braille`, `blocks`, `ascii`. |
| `gradient` | bool | `true` | vertical gradient shading in the waveform; false renders flat bands. |
| `glow` | bool | `true` | reserved; the gradient is constant per height. |
| `ripple` | bool | `true` | reserved; the gradient is constant per height. |
| `digit_shading` | bool | `false` | graded top-to-bottom shading on hero digits; off renders one flat color. |
| `mirrored` | bool | `true` | reserved; the waveform is always mirrored (download above the axis, upload below). |
| `iec` | bool | `false` | reserved; unit conversion is fixed. |
| `max_width` | int | `100` | reserved; layout follows the terminal width. Validated to 40 to 200. |

## `[graph]`

| key | type | default | meaning |
|:--|:--|:--|:--|
| `window` | string | `"60s"` | visible time span: `60s`, `5m`, `15m`, `1h`, `24h` (any `<n>s`/`<n>m`/`<n>h` also parses). The `w` key cycles. |
| `scale` | string | `"auto"` | vertical compression: `auto`, `linear`, `sqrt`. The `S` key cycles. |
| `fixed_max` | string | `"100MB/s"` | reserved; the ceiling is automatic. |
| `shared_scale` | bool | `false` | reserved; each waveform half scales independently. |
| `smoothing` | float | `0.35` | display exponential smoothing, 0 to 1. Raw samples still feed peaks and JSON. NaN and out-of-range values are clamped with a warning. |
| `peak_hold` | bool | `true` | accepted for compatibility; the peak value is shown numerically in the hero caption instead of as a drawn line. |
| `gridlines` | bool | `true` | faint midpoint rule, visible only where the wave has no fill. The `G` key toggles at runtime. |
| `floor` | string | `"10KB/s"` | reserved; the graph floor is fixed. |

## `[latency]`

Probes are off by default. A configured custom target (`ping_target` or
`targets`) enables probes at startup; `enabled = true` alone opts in to
the default `1.1.1.1` target. Probes rotate through every configured
target in turn: a TCP connect to port 443, repeated every 5 seconds with
a 2 second timeout. Turning ping off in the settings menu stops probes
for the rest of the session, including for custom targets.

| key | type | default | meaning |
|:--|:--|:--|:--|
| `enabled` | bool | `false` | set true to opt in to the default `1.1.1.1` target (also set by `--ping`). |
| `targets` | list of strings | `[]` | explicit probe hosts; probes rotate through all of them. A custom target here enables probes even when `enabled` is false. |
| `method` | string | `"auto"` | `auto`, `tcp`, or `icmp`. `icmp` is accepted for compatibility and warns: measurement is always over TCP. |

Resolution order for the active target:

1. a custom `ping_target` (anything other than `1.1.1.1`) beats a
   `targets` list holding only `1.1.1.1`,
2. otherwise a custom `targets` list is used even when `enabled` is false;
   a one-entry list containing only `1.1.1.1` is ignored unless enabled,
3. otherwise a custom `ping_target` enables probes on its own,
4. otherwise `enabled = true` falls back to `1.1.1.1`.

With nothing configured, no probes run and the header shows no latency.

## `[storage]`

| key | type | default | meaning |
|:--|:--|:--|:--|
| `enabled` | bool | `true` | false stops loading and saving daily totals (`stats.json` is left untouched). |
| `retention_days` | int | `90` | reserved; retained totals do not expire. |

## `[processes]`, `[geoip]`, `[export]`

| key | type | default | meaning |
|:--|:--|:--|:--|
| `processes.resolve_dns` | bool | `false` | reserved; reverse DNS is not implemented. |
| `geoip.db_path` | string | `""` | reserved; local GeoIP lookup is not implemented. |
| `export.dir` | string | `""` | snapshot directory for the `s` key. Empty means: `XDG_PICTURES_DIR` if set, else `~/Pictures` if it exists, else the current directory. |

## Notes

- Flat legacy keys are reconciled with their section forms at load. When a
  flat key is set, it wins: `view` overwrites `[ui] view`, and a positive
  `window_secs` overwrites `[graph] window`. Both are then cleared so the
  section form is what saves back. `no_anim = true` forces
  `[ui] animations` off.
- The section is named `[storage]`, not `[history]`, because the flat key
  `history = <int>` already exists and a TOML table and a scalar cannot
  share a name.
- Statistics saves merge each instance's bytes recorded since it loaded,
  provided saves happen sequentially. Saves are atomic, but there is no
  cross-process lock: near-simultaneous saves can race and one instance's
  update can be lost. Config saves are last-writer-wins, so avoid changing
  settings in two instances at the same time.
- Saving happens when you apply a theme in the picker or toggle a setting
  in the `o` menu. The write is atomic (unique temp file, fsync, rename),
  so concurrent instances cannot corrupt the file.
- CLI flags override config for that run only and are not written back,
  except the theme picker and settings menu, which persist by design.
