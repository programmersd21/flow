# troubleshooting

Symptoms are quoted the way flow actually reports them. Diagnostic commands
use only flow itself plus your shell.

## `interface "x" not found`

The name passed with `--interface` or set as `interface` in config does not
exist. The error lists what does exist:

```console
$ flow --interface doesnotexist --once
flow: no readable network sample after 3s: collector: interface "doesnotexist" not found

available interfaces:
  enp2s0
  lo
  wlan0
```

Fix: use one of the listed names, or remove `--interface` to use `auto`.
Inside the TUI, `i` cycles interfaces and the list refreshes on switch and
on `I`, so a link that appears after you plug it in shows up without a
restart.

## Rates stuck at 0 B/s, or traffic looks wrong

- **Wrong interface.** `auto` follows the busiest eligible interface by
  current rate. Known virtual interfaces are excluded. If your test traffic
  runs over a second adapter, pin it: `flow --interface wlan0`.
- **Paused.** Pressing `p` freezes the display, but sampling and daily
  totals continue in the background.
- **Startup.** The sampler reads an initial counter snapshot before its
  first tick. The first emitted sample already contains a rate delta; give
  the display another tick if the initial value looks unsettled.
- **Tiny background traffic on an idle link.** That is real: background
  chatter on the selected interface, not a value flow invents. The compact
  sparkline renderer suppresses samples below 64 B/s; the main waveform
  uses its own graph scaling.

## Keys seem to do nothing

An overlay is probably open. Help, settings, themes, processes, interface
details, and ports keep keyboard focus: dashboard shortcuts are swallowed
until you close the overlay with `esc` or `q`. Two keys work from
everywhere: `ctrl+c` quits, and `h` toggles chrome. In the ports overlay,
note that `s` sorts instead of exporting, and typed characters go to the
filter while filter mode (`/`) is active.

## Latency shows `measuring`, `timeout`, or `failed`

Probes are off by default. Enable them with one of these options:

```sh
flow --ping 1.1.1.1
```

```toml
# config.toml
[latency]
enabled = true

# Optional: explicit targets also enable probes.
targets = ["1.1.1.1", "example.com"]
```

or set a custom `ping_target`. A probe is a TCP connect to port 443 with a
2 second timeout, repeated every 5 seconds. `timeout` means the target did
not answer in time (firewall, captive portal, no route); `failed` means a
non-timeout connection error; `measuring` means no probe has completed yet.
A failed probe is never displayed as `0ms`.
See [configuration](configuration.md#latency) for target resolution order.

## Processes show `?`; ports lack names or say permissions are limited

Reading other processes' sockets is restricted by the OS. flow reports
what it can and marks the rest: `?` in the processes overlay, `-` or
`pid N` in the ports overlay, plus a note when information was hidden.
Retrying with elevated privileges helps on some systems. Press `r` inside
either overlay to reload; processes keep their previous rows when a reload
fails.

## No colors, or colors look wrong

Check, in order:

1. `NO_COLOR` in your environment (any value counts) or `--no-color`:
   both disable color entirely, by design.
2. `TERM=dumb`: disables escapes. The waveform still renders as glyphs.
3. Capability detection: `COLORTERM=truecolor`/`24bit` selects truecolor,
   a `TERM` containing `256color` selects 256 colors, anything else gets
   quantized to the 16-color palette. If your terminal supports more than
   it advertises, set `COLORTERM=truecolor` and restart flow.
4. Try the `ansi` theme (`--theme ansi`): it uses your terminal's own
   palette, which sidesteps most quantization surprises.

## Glyphs render as boxes or missing characters

Your font lacks braille. Switch the waveform glyph set:

```toml
[ui]
glyphs = "blocks"   # or "ascii"
```

or per run: `FLOW_GLYPHS=ascii flow`. Layouts still work; only the graph
character set changes.

## `flow: config: ...` warnings on stderr

Load-time validation speaking up. Each warning names the offending value,
for example an unknown key, `graph.smoothing` outside 0 to 1, or an
unrecognized `graph.window`. Invalid values are clamped to defaults; unknown keys are ignored. Flow
keeps running. Fix or remove the named key in `config.toml` to silence it.
Note `latency.method = "icmp"` warns by design: measurement is over TCP.

## Custom theme does not appear

Custom themes are re-read whenever you open the theme picker. Add or edit a
file in the `themes/` directory of your config dir, then press `t` to reload
the list without restarting flow (see
[configuration](configuration.md#locations) for paths). A theme file needs:

- a TOML shape with the `.toml` extension and a non-empty `name` matching
  how you select it,
- `#rrggbb` colors for any gradient stops it defines (an invalid stop
  rejects the whole file silently, so check the syntax first),
- any stops it defines; unspecified stops repeat the last one given, and
  an entirely missing gradient inherits the default theme's.

Compare against the worked example in [themes](themes.md).

## Snapshot export fails

Pressing `s` writes `<dir>/flow-<timestamp>.ansi` and `.txt`; failures show
an `export failed` toast instead of a path. Check that the export directory
is writable. Resolution order: `[export] dir`, then `XDG_PICTURES_DIR`,
then `~/Pictures` if it exists, else the current directory.

## `flow: template error: ...` and exit code 2

`--format` templates are compiled before sampling, so a syntax error or an
unknown function fails immediately with exit code 2 and nothing sampled.
Available functions: `rate`, `bytes`, `bits`, `pad`, `color`, `spark`.
See [integrations](integrations.md#format-templates) for fields and
examples. Runtime sample failures (unreadable interface even after
retries) exit 1 instead, with diagnostics on stderr and stdout left empty.

## Daily totals look wrong, or will not reset

Totals persist in `stats.json` and save when flow quits, so a hard kill
(`kill -9`, terminal close without quit) can lose the totals accrued since
the last save. Check:

- `[storage] enabled = false` stops both loading and saving; totals then
  always start from zero.
- `FLOW_DATA` pointing somewhere unexpected splits your history across
  directories. Unset it to check.
- Clear them deliberately with `flow --reset-history`, or press `r` twice
  in the TUI (resets session peaks and totals; the cleared totals are saved
when flow quits).

## Terminal too small, or layout looks broken

flow steps down layouts as space shrinks and ends at the tiny one-line view
instead of overflowing. If the hero view looks cramped, widen the terminal
(below about 60 columns it stacks; below 40 it goes tiny). If rendering ever
looks garbled after a resize storm, `q` and relaunch clears the frame;
`--no-anim` or `FLOW_REDUCE_MOTION=1` removes animation as a variable.

## `flow` command not found after installing

- **Go install:** `GOBIN` if set, otherwise `$(go env GOPATH)/bin`, must
  be on your `PATH`.
- **make install:** uses `~/.local/bin` when it is already on `PATH`,
  otherwise Go's bin directory. Pass `PREFIX=/usr/local` for a system path,
  or run `make uninstall` to remove a source install.
- **Prebuilt binary:** the unpacked `flow` file must be on `PATH` and
  executable (`chmod +x flow` if your download stripped it).
