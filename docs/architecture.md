# architecture

How flow is put together: one sampling goroutine, one Bubble Tea program,
and small single-purpose packages between them.

## package layout

```text
cmd/flow/            flag parsing, one-shot modes, process wiring
internal/
  animate/           spring dynamics for value animation
  collector/         per-OS interface counters and auto-selection
  sampler/           counter deltas -> smoothed rates
  history/           sample rings, daily totals, persistence
  ping/              optional TCP latency probes
  processes/         per-process socket enumeration
  ports/             listening TCP and bound/connected UDP socket enumeration
  config/            TOML loading, validation, atomic save
  theme/             semantic tokens, 21 built-ins, custom TOML themes
  render/            braille canvas, area fill, gradients, glyph fallbacks
  sparkline/         braille waveform graphs and velocity glyphs
  format/            --format templates and width handling
  ui/                Bubble Tea model, views, overlays (incl. big digits)
```

`ui` composes `render` and `theme`. `render` imports nothing from Bubble
Tea or Lip Gloss, which is what makes it unit-testable and benchmarkable in
isolation. `cmd/flow` is the only entry point; everything else is internal.

## data flow

```text
collector ──► sampler ──► Sample{DownBps, UpBps, DownTotal, UpTotal} ──► ui.Model
                                                                          │
                            ┌──────────────────────────────┬──────────────┤
                            ▼                              ▼              ▼
                     history.Ring (raw)               rollingMax      tracker
                            │                        (graph scale) (peaks/today)
                            ▼                              │              │
                     render.Smooth ──────────────────────► ▼              ▼
                     (display only)                  hero waveform    stats row
```

Rates come from counter deltas over a four-slot sliding window (about one
second at the default 100ms refresh), so a single dropped read does not
spike the graph. The sampler reports a failed read on the same channel as
samples and retries on the next tick; the UI keeps the last good frame,
surfaces a toast that expires after about 1.5 seconds, and clears its
error state on the next successful sample. Display smoothing (EMA) is
applied at render time only. Peaks, daily totals, and JSON output always
use raw values and cumulative counter deltas, never the smoothed display
rates, so accounting cannot double-count overlapping windows or lose
traffic to a dropped display sample.

## sampling

`internal/sampler` owns cadence. `Run` reads a baseline, then ticks:
each tick computes per-direction deltas, folds them into the sliding
window, advances monotonic cumulative totals, and emits a `Sample`.

Three decisions are worth knowing before changing this code:

- **Interface switches reset the window.** Counters are per-interface
  lifetime totals; subtracting across a switch fabricates a
  multi-terabyte spike. The sampler drops the window and reports a
  zero-baseline tick instead.
- **Sends never block.** `Sample` delivery on the buffered output channel
  is non-blocking. A stalled consumer loses samples rather than stalling
  collection, because for a live display a stale sample is worse than a
  missing one. This lossiness is deliberate and locked in by the test
  `TestSamplerDoesNotBlockOnSlowConsumer`.
- **Counter decreases are not negative traffic.** A reset counter
  (restart, driver reload) contributes a zero delta for that interval.

`sampler.New` takes a `collector.Reader` interface, so idle links,
resets, and `uint64` wraparound are tested against scripted readings
rather than a live interface.

## rendering

The hero view is drawn onto a **braille canvas**: each terminal cell holds
2x4 dots (`U+2800` plus a dot mask, shared between the writer `Set` and
the reader `HasDot` so they cannot disagree). That gives 2x the horizontal
and 4x the vertical resolution of the character grid, which is why the
waveform has a smooth interpolated crest instead of a staircase.

`DrawAreaFill` walks each of the 2*W dot columns, interpolates the sample
at that position with a clamped Catmull-Rom spline, and fills from the
baseline outward. `ColorGradient` selects a color for each non-empty cell
from that cell's furthest lit dot, so adjacent cells in one row can differ.

The mirrored view renders two half-canvases sharing a centre axis:
download fills upward from the axis, upload fills downward. Mini shares the
hero's mirrored-wave renderer with one-line numbers; compact renders its
graphs through the separate sparkline braille renderer, scaled by the
rolling maximum instead of the hero ceiling.

### no chrome over the data

The peak-hold rule was removed after it rendered as visual noise on a
filled waveform; the peak value is reported numerically in the hero
caption instead. Gridlines stay as a single faint midpoint rule, visible
only where the wave has no fill. Braille color is per-cell (2x4 dots), so
a rule can only be drawn through *empty* cells, meaning a reference line
behind the data is either invisible or a row of stray dots. The rule
therefore stays subtle by construction: one faint midpoint dotted line,
never over data.

### hero digits

Hero numbers are a 5x5 bitmap font (one full block per "on" pixel,
technique adapted from timr-tui). Two-pixel-thick strokes plus solid
fills is what makes them legible at a glance; the earlier 3-row zigzag
font blurred into itself at large sizes. Glyphs are tabular (5 columns +
1 column of spacing) so a changing value never shifts the layout, and the
decimal point is a narrow 2-wide block on the baseline.

By default they render in one flat accent color per direction. The
optional `digit_shading` setting (in the `o` settings menu) shades the
five rows from the active download or upload gradient instead. Either way
the fixed bitmap geometry is retained, so color never shifts digits or
changes the measured values.

Rules that keep the block visually stable:

- **The five digit rows must be identical width.** The arrow and unit
  therefore live on the caption row below (`↓ KB/s · peak 4.5 MB/s`), not
  on the baseline. Putting them on the baseline made the last row wider,
  so the block stopped being tabular and part of the number read as
  detached debris.
- **Trailing zeros are stripped.** `4` B/s must render as `4`, not `4.00`;
  otherwise a one-digit value silently costs four glyphs.
- **The pair is two equal columns.** Each hero block gets half the content
  width minus the gap (derived from the layout, never measured from the
  content). Every row is centered inside its column and the pair is
  centered together. Rule of thumb for this UI: content changes, geometry
  doesn't.

### vertical scaling

A pure linear axis is wrong for real traffic: a 70 KB/s idle floor next to
an 8 MB/s burst is a 120x range, and linear crushes everything below the
peak into an invisible sliver. The default `auto` mode applies a gentle
compression curve (`v^0.65`); `S` cycles to linear and sqrt. Each half
scales independently so a small upload next to a large download stays
visible. The ceiling tracks the peak of the *visible window* (with a lone
outlier spike isolated so it cannot flatten everything else), never a
long-lived rolling maximum that would squash current traffic after an old
burst scrolls away.

## UI state

`ui.Model` coordinates application state rather than owning each concern
directly. Three small state groups keep the value pipeline and the overlay
model legible in one place:

| group | holds |
| ----- | ----- |
| `rateState` | sampled values, spring animation, decaying scale ceiling, emphasis pulses, ping |
| `overlayState` | which modal is visible, its scroll/theme cursor, ports state, and the toast |
| `ifaceState` | the interface list, the selected index, and its name |

`Model` keeps presentation knobs (window, scale mode, glyph set, colour
capability) directly, since only the view reads them. Overlays own
keyboard focus in `handleKey`: while one is open, its block handles or
swallows keys and dashboard shortcuts never fire behind it. `ctrl+c` and
`h` are checked before every overlay, so quit and chrome toggling work
from any screen. Theme selection previews update the active palette while
the picker is open; accepting saves the selection, while cancelling restores
the previous palette. If the active custom theme file was removed before
the picker opened, the reload selects the fallback palette, which remains
active when the picker is cancelled.

Sampler restarts (interface switch, refresh-rate change) bump a
generation counter. Samples and waits carry the generation they started
with; stale ones are dropped and the wait re-arms on the current
generation, so a replaced sampler cannot write into new state.

## configuration

`internal/config.Load` decodes over `Defaults()` (never a zero struct, so
keys deleted from the file return to defaults), reconciles flat legacy
keys with their sections, warns on unknown keys, and clamps invalid
values with named warnings. `Save` writes the fully commented template
atomically: unique temp file, fsync, rename. Daily totals follow the same
pattern in `internal/history`: unique temp file, owner-only permissions,
rename over `stats.json`.

## concurrency and ownership

```text
sampler goroutine            owns OS counter access and sampling cadence
    └── reads interface counters, emits Sample on a buffered channel
Bubble Tea loop (UI)         owns all UI state, renders, handles keys
    └── commands run on Bubble Tea's own goroutines and return messages
```

The sampler never blocks on a slow UI consumer. Counter read errors are
sent through the same sample channel as transient status events, then
sampling continues. Cancellation remains the only normal way to stop the
sampler.

There is no shared mutable state between the sampler and the UI besides
the sample channel and the collector's mutex (its counting `Read` path is
only driven by the sampler goroutine). Every UI mutation
happens on the Bubble Tea loop, so the `go test -race` suite runs without
suppressions. Overlay commands (processes, ports, interface details,
latency) run as Bubble Tea commands and report back as messages; ports
refresh races are settled with a generation counter the same way sampler
restarts are.

## testing

```sh
make check      # gofmt check, go vet, golangci-lint, go test, race, build
make test       # go test ./...
make smoke      # build, then exercise the real binary's CLI modes
make build      # build ./bin/flow
make bench      # sampler and view benchmarks
make fuzz       # short fuzz runs (hero layout, split numbers, truncate)

go test -race ./...
go test ./internal/ui -run Golden -update-golden
```

Invariants of the render path are asserted in
`internal/ui/render_audit_test.go` (fill is a faithful 1:1 dot mapping,
gridlines never overwrite data, mirrored halves are symmetric) because
each past regression in this pipeline was visual rather than a crash.

Contracts enforced by tests and should not be broken:

- **`TestFooterGoldenContract`** locks the exact footer bytes of the home screen.
- **`TestGoldenHeroFrames`** snapshots the hero view at 60x20, 80x24, 100x30,
  and 140x40 from deterministic synthetic data.
- **JSON contract tests** require `--once --json` and `--json-stream` to
  emit the identical twelve-field schema with UTC timestamps and real peaks.
- **CLI contract tests** build the binary and exercise every flag, the
  invalid-input paths, and the exit codes.
