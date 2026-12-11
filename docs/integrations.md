# status bar integrations

flow is designed to live in a status bar. Three output modes cover every
bar:

1. `--tiny`: one plain status line, with minimal output.
2. `--format`: your own layout, optionally fixed width with `--width`.
3. `--json-stream`: full data for tools that do their own rendering.

Adding `--no-color` keeps formatted output free of ANSI color (the `↓`/`↑`
arrows remain), which is what panels that re-render the string expect. When
stdout is not a terminal, plain `flow` with no flags also falls back to the
tiny line, so a bare invocation in a script never emits escape codes.

## tmux

```sh
set -g status-right "#(flow --tiny --no-color)"
```

Fixed width, so the status bar never reflows:

```sh
set -g status-right '#(flow --format "{{.Down}} / {{.Up}}" --width 28 --no-color)'
```

## polybar

```ini
[bar/main]
modules-right = flow

[module/flow]
type = custom/script
exec = flow --format '{{.Down}} ↓  {{.Up}} ↑' --no-color
interval = 1
```

One shot per poll. (`--json-stream` never exits, so it is for pipes, not
poll-based modules.)

## waybar

```json
{
  "modules-right": ["custom/flow"],
  "custom/flow": {
    "exec": "flow --format '{{.Down}} ↓ {{.Up}} ↑' --no-color",
    "interval": 1
  }
}
```

## sketchybar

```sh
mkdir -p ~/.config/sketchybar
cat > ~/.config/sketchybar/flow.sh <<'EOF'
#!/bin/sh
flow --format '↓ {{.Down}}  ↑ {{.Up}}' --no-color
EOF
chmod +x ~/.config/sketchybar/flow.sh

sketchybar --add item flow right \
  --set flow script="$HOME/.config/sketchybar/flow.sh" update_freq=2
```

## i3blocks

```ini
[flow]
command=flow --format 'net ↓{{.Down}} ↑{{.Up}}' --no-color
interval=2
```

## Format templates

`--format` takes a Go `text/template` string. It is compiled before the
first sample: a syntax error or unknown function exits with code 2
immediately, before anything is sampled. Without `--json-stream`, one
line is printed and flow exits; add `--json-stream` alongside `--format`
to keep printing one rendered line per sample (transient read errors go
to stderr and the loop continues).

Fields available in the template:

| field | type | meaning |
|:--|:--|:--|
| `.Iface` | string | interface the rates were read from |
| `.DownBps` / `.UpBps` | float | current rates in bytes per second |
| `.Down` / `.Up` | string | current rates preformatted, honoring `--bits` |
| `.PeakDownBps` / `.PeakUpBps` | float | session peaks in bytes per second |
| `.TodayDown` / `.TodayUp` | string | persisted daily totals, human-readable |
| `.DownSamples` | []float | recent download rates (last 60), for `spark` |
| `.Time` | string | sample timestamp, RFC 3339Nano UTC |
| `.PingMs` / `.LossPct` / `.JitterMs` | float | reserved; always zero in `--format` modes (latency probes run in the TUI) |

Functions:

| function | meaning |
|:--|:--|
| `rate <bps>` | bytes per second as a human string (`2.4 MB/s` style, 1024-based units matching the UI) |
| `bits <bps>` | same, in bits per second |
| `bytes <n>` | byte count as a human string (`16.9 MB` style) |
| `pad <n> <s>` | pad or truncate `s` to `n` terminal cells; non-positive `n` yields empty |
| `color <name> <s>` | wrap `s` in an ANSI color (`red`, `green`, `yellow`, `blue`, `magenta`, `cyan`, `white`, `dim`, `bold`); suppressed under `NO_COLOR` or `TERM=dumb` (and by `--no-color`) |
| `spark <samples>` | block sparkline (lowest to full block); negative and NaN samples clamp to the lowest block |

`--width` pads or truncates each rendered line to exactly that many
terminal cells. Widths count cells, not runes: wide runes take two
cells, combining marks none, ANSI escapes none.

Worked example, status-bar style with a sparkline:

```sh
flow --format '↓{{.Down}} {{spark .DownSamples}} ↑{{.Up}}' --width 32 --no-color
```

## Notes

- `--refresh` controls how often values update; the default is `100ms`.
  One-shot modes wait for two emitted samples, so they take roughly two
  sampling intervals plus startup.
- `--interface <name>` pins a specific interface, which avoids surprises
  on machines with many virtual adapters (docker, vboxnet, tailscale).
- `--bits` switches the preformatted `.Down`/`.Up` strings (and the
  `rate`/`bits` functions stay available either way); numeric
  `.DownBps`/`.UpBps` fields always stay in bytes per second.
