## [Unreleased]

### fixed
- daily totals now reset the persisted merge baseline at midnight, so a
  process that stays open across a day change keeps the new day's traffic.
- unreadable stats files are no longer overwritten on shutdown; Flow warns
  when persisted totals cannot be loaded and preserves the file.
- hero rate readouts now use the same 1024-based unit thresholds as the
  other rate formatters.
- invalid RGB hex strings are rejected instead of silently becoming black.
- canvas dimension checks avoid integer overflow before allocating buffers.
- `make cross` creates its output directory when run from a clean checkout.

### docs
- synchronized the README theme list, settings, and persistence behavior
  with v1.2.0; corrected key, architecture, configuration, and release notes.
- clarified automatic interface-selection hysteresis and the limits of
  concurrent stats saves.

## [1.2.0] - 2026-12-10

reliability release. a full re-audit of v1.1.0 (every package, plus the
v1.1.0 fixes re-verified independently) with fixes for the defects that
held up, and a rebuilt shading model for the waveform and big digits.
no breaking changes: CLI flags, JSON fields, config keys, and stats
files all stay compatible; `download_bps`/`upload_bps` still carry
bytes per second next to the `*_bytes_per_second` fields.

### shading (graphs and big digits)
- rewritten on the cava model: one precomputed gradient table per
  render, stops distributed evenly over the height (segment sizes with
  the remainder spread bresenham-style, last entry exactly the crest
  stop), linear interpolation between stops, and every cell coloured
  purely by its height above the axis: the same constant gradient
  across the whole width, at dot-row resolution (the braille analogue
  of cava's 1/8-block fragments). sampled the same way for the big
  digits with 2x-resolution half-block (`▀`) shading (10 vertical
  steps), so graph and digits share one smooth ramp. the previous okLab +
  cream-blend + smoothstep + floor stack, the live-edge glow, and the
  burst ripple are gone: the gradient no longer varies by column.
- calibrated all built-in RGB themes for smooth, monotonic luminance
  from base to crest, added `vesper`, `oxocarbon`, `rose-pine-moon`, and
  `flexoki`, and removed `ansi` from the theme picker (kept as a
  CLI/environment fallback).

### fixed
- bumped `go` directive in `go.mod` to `1.26.3` (addresses `GO-2026-4971` in `net`).
- `--view tiny` no longer starts the sampler twice (data race on shared
  sampler state); the sampler now starts exactly once, after view
  dispatch. `--mini`/`--compact` alternate-screen choice now follows the
  resolved view (`--view compact` included) instead of the raw flags.
- one-shot modes (`--once`, `--json`, `--tiny`, `--format` without
  streaming) work at any valid `--refresh`: the startup wait scales with
  the cadence instead of a flat 3s, and one-shot `--format` no longer
  spins forever when the interface dies after the baseline sample.
- write failures in tiny/once/format/json-stream output exit 1 instead
  of 0; `--format` honours `[storage] enabled = false` and `TERM=dumb`;
  `unit_display` now comes from the dominant direction.
- invalid `--view`/`--window` values and negative/huge `--width` warn on
  every path, not only in the TUI; non-TTY detection uses a real terminal
  test, so `flow > /dev/null` no longer starts a blind TUI session.
- ping: toggling probes off in settings now actually stops them (even
  with a custom target), rapid toggles cannot spawn duplicate probe
  chains, and a stale latency is never displayed while probes are off.
- reduced motion is now total: no spring chase, pulses, or idle breathing
  under `--no-anim`/`FLOW_REDUCE_MOTION`.
- `history` config values are clamped (a typo could previously force a
  multi-gigabyte ring allocation); mixed-case enum values (`"COMPACT"`)
  are normalised instead of passing validation then being ignored.
- sequential stats saves from multiple instances merge per-instance
  deltas. Saves are atomic but not cross-process locked, so simultaneous
  saves can still race. Stats loading rejects trailing garbage and saves
  fsync the directory after rename;
  config saves are now valid TOML in all cases (`%q` escapes and
  smoothing precision previously corrupted the file), and one-off CLI
  overrides (`--theme`, `--bits`, `--no-anim`, `--ping`) can no longer
  leak into the persisted config through an unrelated settings save.
- overlays: ports/interface/processes footers are no longer truncated
  away, the settings menu windows and truncates to small terminals
  instead of hiding the selected row, scroll offsets are clamped (End
  then one Up moves again), forced mini/compact fall back to tiny on
  tiny terminals, and process/interface refreshes are generation-guarded
  (no false "none detected" while loading).
- processes: a permission-limited (partial) ranking is now flagged in
  the UI instead of presenting only your own processes as machine-wide;
  name resolution honours its context deadline. ports: one protocol
  family's enumeration failure no longer discards the other's results.
- fallback (non-braille) glyphs follow the fill fraction within their
  band and anchor half-blocks to the correct axis side; truncation is
  column-aware, so wide process names fit their budgets. a NaN sample
  can no longer poison graph ceilings permanently. quitting unblocks
  the pending sample wait, and browser openers are reaped (no zombies)
  with failures surfaced as a toast.
- custom themes: names with control characters are rejected (terminal
  injection via a downloaded theme), invalid text colors and hex stops
  reject the file, empty gradients inherit the default theme instead of
  rendering black, and a theme named `default` can no longer shadow the
  legacy alias. `[ui] mirrored` is now documented and warned as reserved.

### removed (dead code, no behavior change)
- the unreachable panel/graph renderer chain (hero/mini/compact share
  the mirrored waveform; the old panel path could never execute), the
  no-op theme "fade" (lipgloss `Faint` is boolean; there was no ramp),
  the live-edge glow and burst ripple (settings items removed;
  `ui.glow`/`ui.ripple` keys are now reserved), and unused accessors
  (`PeakHoldEnabled`, `MirroredEnabled`, `GlowEnabled`,
  `RippleEnabled`, `Ring.Len`, `processes.List`, `ping.Measure`).
  comments were stripped codebase-wide; only `//nolint` directives remain.

### CI and release
- GitHub Actions are pinned by immutable commit SHA (with the version
  tag in a comment; Dependabot tracks updates), checkouts in CI/docs
  use `persist-credentials: false`, a `govulncheck` scan gates CI and
  releases, CI asserts `package.nix` matches `VERSION`, and GoReleaser's
  pre-release hook is now `go mod tidy -diff` instead of mutating the
  validated tree.

## [1.1.0] - 2026-12-08

accuracy release. prompted by a detailed external review of v1.0.0, every
claim in it was re-checked against the code; the fixes below are the ones
that held up. no breaking changes: configs, stats files, keys, and the JSON
schema all stay compatible.

### changed
- the processes view is now honestly labeled "processes by open connections"
  and counts TCP sockets in `ESTABLISHED` or outbound `SYN_SENT` state.
  Listening sockets no longer
  inflate the ranking (they belong to the ports view), and the UI and docs
  say plainly that these are connection counts, not bandwidth: flow cannot
  attribute bytes per process on its platforms.
- daily totals are now accounted per interface (and persisted that way),
  with the display showing the sum across interfaces flow monitored today.
  only traffic observed while flow runs is counted; downtime traffic is not
  reconstructed from OS counters, whose identities are not stable across
  reboots. v1.0.0 stats files migrate losslessly into a legacy bucket.
- `--json` and `--json-stream` gained `download_bytes_per_second` and
  `upload_bytes_per_second`. the v1.0.0 `download_bps`/`upload_bps` fields
  (which always carried bytes/sec) remain with identical values as
  documented deprecated aliases; their meanings did not change.
- configuring the reserved `[geoip]` or `processes.resolve_dns` options now
  warns at startup that they are kept for compatibility but not used,
  instead of implying working features. values are preserved, never cleared.

### fixed
- the 24h graph window now has a full day behind it: windows beyond 1h read
  a dedicated 1-second-cadence history ring (25h capacity) instead of
  silently showing the fine ring's last hour.
- graph ceilings stabilize: they rise instantly for genuine spikes but fall
  slowly, so the visible history no longer rescales every frame as the
  window slides. the displayed-rate spring also settles exactly instead of
  crawling through the last digits on steady traffic.
- the settings modal no longer jumps sideways when toggling an item: the
  on/off field is fixed-width and save-error toasts are bounded to the
  modal's width.
- `r` twice (reset peaks and totals) now also clears the per-interface
  totals instead of leaving them to resurrect on the next save.

## [1.0.0] - 2026-12-08

first stable release. dependency upgrades, correctness fixes for traffic
accounting and configuration safety, and honest failure states throughout.

### changed
- Bubble Tea, Bubbles, and Lip Gloss move to their v2 releases
  (`charm.land/bubbletea/v2`, `charm.land/bubbles/v2`,
  `charm.land/lipgloss/v2`), and gopsutil moves to v4. rendering behavior,
  keybindings, and the JSON schema are unchanged.
- `--mini` and `--compact` now actually select those views; `--view` takes
  precedence when combined. invalid `--view`, `--window`, and `--theme`
  values warn on stderr instead of being silently ignored.
- `--refresh` is clamped to the same 10ms–1m bounds as the config file.
- `--width` now applies to `--tiny` output as well as `--format`.
- the release workflow refuses to re-publish a version whose GitHub release
  already exists, instead of overwriting its assets and checksums.
- CI and release pins updated: `cachix/install-nix-action` v32.1.0 and
  GoReleaser v2.20.5.

### fixed
- a stats file from a previous day no longer presents yesterday's totals as
  today's.
- daily totals no longer lose bytes accumulated before an interface switch.
- automatic interface selection follows the busy link's rate after the
  current interface's counter resets, instead of falling back to lifetime
  totals. Windows loopback interfaces are excluded from auto-selection.
- a config file that fails to parse is never overwritten by a later
  settings or theme save; unknown theme names warn and fall back.
- one-off CLI overrides (`--interface`, `--refresh`, `--bits`, ...) are no
  longer written into the config file by an unrelated in-app save.
- turning latency probes on in settings starts probing immediately;
  multiple configured targets are probed in rotation, `--ping` overrides a
  configured target list, and non-timeout failures are labeled "failed"
  rather than "timeout".
- process inspection reports permission limits instead of an empty success,
  counts only live sockets, and times out after 4s instead of hanging.
- truncating colored `--format` output with `--width` now closes the color
  first; wide Unicode widths use go-runewidth; non-finite template values
  render as 0 instead of `NaN`/`+Inf`. `--format` rate/byte helpers now use
  the same binary (1024-based) units as the UI, so `{{rate .DownBps}}` and
  `{{.Down}}` agree.
- the reset confirmation and settings save errors are now visible in the UI.
- port listing keeps IPv6 zones distinct and labels connected UDP client
  sockets `CONNECTED` instead of `BOUND`.
- custom themes that shadow a built-in name are skipped, short gradients
  fill their remaining stops, and new theme files are picked up when the
  theme picker opens.

## [0.4.4] - 2026-12-06

reliability and polish release focused on connection inspection, interface
changes, graph scaling, main-screen polish, and honest failure states.

### added
- open ports overlay now cycles sort order with `s` (port, process, protocol)
  and shows the active sort above the list.
- open ports filtering ANDs whitespace-separated terms, so `tcp nginx` or
  `8080 nginx` narrow without retyping.
- interface details show a loading state; failures close the overlay and raise
  an actionable toast instead of failing silently. `r` reloads while open.
- network processes overlay reports collection failures and supports `r` to
  reload while keeping previously loaded rows visible.
- `make install` and `make uninstall` install/remove the current build
  cleanly: `~/.local/bin` when on PATH (otherwise Go's bin directory) by
  default, with `PREFIX` (and `DESTDIR`) overrides for system or
  packaging installs.
- nix packaging: `package.nix` (`buildGoModule`) and a `flake.nix` for
  reproducible builds (`nix build .#flow`, `nix run`), with a CI nix
  build check. the nix build runs the unit suite and skips only the
  network-dependent CLI tests.

### changed
- interface lists refresh at startup, on `i` / `I`, and after switching, so
  hot-plugged links appear without restarting flow. A missing selected
  interface cycles from the first available link instead of skipping it.
- transient sampling failures name the affected interface and suggest pressing
  `i`, replacing the generic "interface read failed" toast.
- graph scaling isolates a lone outlier spike so the rest of the visible
  window stays readable; sustained bursts still scale to the peak.
- the hero screen uses a quiet split header (wordmark left, interface and
  latency right, dot-separated) and a cleaner summary rail (today totals
  left, top talker right). ping stays in the header instead of being repeated below.
- waveform shading spans the full theme gradient with a gentle readability
  floor, so low traffic stays visible while crests reach the bright end of
  the palette.
- content width now stays inside narrow terminals instead of clamping to a
  width wider than the screen.
- dependencies in `go.mod` are on their latest available releases. The minimum
  Go version is now 1.26.0, and CI pins golangci-lint 2.15.0, GoReleaser
  2.20.4, and the current action releases.
- Dependabot uses the existing `type: dependencies` label and groups its
  weekly update PRs so label application and CI runs stay clean.
- the Makefile and CI now pin the same golangci-lint version (2.15.0), and
  `make lint` fails if the installed binary does not match.

### fixed
- a regression test now pins graph history across terminal resizes so future
  layout changes cannot silently reset the sample window.
- the release configuration uses the supported `archives.formats` keys, and the
  release workflow fails early with an actionable message when the Homebrew tap
  token is missing.
- `docs/releasing.md` records verified v0.4.3 release/Homebrew/AUR status and
  the manual AUR checksum workflow.

## [0.4.3] - 2026-12-05

open ports viewer, reliability improvements, and release readiness.

### added
- interactive open ports overlay (`l`) showing locally listening tcp sockets
  (`listen`) and locally bound or connected udp sockets (`bound`/`connected`)
  across ipv4 and ipv6,
  with binding scope (`wildcard`, `loopback`, `specific`), process name and pid
  when permitted, `/` text filtering, `r` manual refresh, automatic 5s
  refresh with a 3s braille spinner indicator, `j` / `k` scrolling, and a
  last-updated timestamp.
- new `internal/ports` package with a testable `collector` interface,
  per-refresh pid name caching, deterministic sorting, deduplication, and
  explicit permission-limitation reporting.

### changed
- help overlay (`?`), `readme.md`, and `docs/keys.md` document the `l` open
  ports shortcut, auto-refresh, and permission behavior.

### fixed
- `ansi` theme gradients (`ANSIDownload` / `ANSIUpload`) now end on vibrant
  bright cyan (`14`) and bright yellow (`11`) instead of bright white (`15`),
  keeping the waveform crest and hero accents saturated.

## [0.4.2] - 2026-12-03

visual and usability release with reliability fixes. no new backend or data-path changes.

### added
- dedicated settings menu (`o`) with keyboard navigation and immediate
  persistence: big-digit shading, waveform shading, live edge, burst ripple,
  gridlines, reduced motion, bits/bytes and ping latency probes.
- big-digit shading is now opt-in and off by default, so the hero numbers
  render as one clean flat color unless you turn the graded treatment on.
- `j` / `k` now scroll the processes and interface-detail overlays, matching
  the help and theme pickers.

### fixed
- the rightmost 3-4 graph columns no longer bloom into bright dots on both the
  top and bottom crests. the live-edge lift now tapers over several columns and
  the waveform crest is capped below the near-white end of the palette, which
  reads far cleaner on bright terminals and in screenshots.
- help menu lists the settings key and the `j` / `k` scroll affordance.
- **daily traffic totals were overcounted.** the sampler's four-slot rolling
  average was multiplied by the whole sliding window when accumulating bytes,
  counting the same traffic several times. samples now carry cumulative byte
  counters; daily totals use non-overlapping counter deltas and survive dropped
  display samples, interface changes, counter resets and pauses.
- the `fmt-check` target expanded shell variables too early and printed a fixed
  filename instead of the real diff. it now reports and diffs every unformatted
  file. all go sources are formatted.
- interface cycling started at index zero rather than the selected interface,
  so the first press skipped `lo` or jumped to an unrelated adapter. the cycle
  index now follows the interface the sampler actually measured.
- samples queued from a replaced sampler could update the new sampler's state.
  sample messages now carry a generation and stale ones are discarded.
- one-shot cli modes exited on the first transient read error. they now retry
  within a bounded startup window and report a clear error when the interface
  stays unreadable.
- `--format --bits` formatted the human-readable values as bytes. it now uses
  the requested unit mode.
- status-bar padding and truncation counted runes instead of terminal cells.
  they are now ansi-aware and account for wide and combining characters.
- config `graph.scale` accepts the values the runtime implements (`auto`,
  `linear`, `sqrt`) and applies the initial value. unsupported values are
  rejected with a warning; reserved options are documented as reserved rather
  than advertised as working.
- `ui.view` now selects the startup view when no `--view` flag is given.
- latency probes no longer start two recurring chains. failed probes are shown
  as `timeout` (and pending ones as `measuring`) instead of `0ms`.
- config and history saved through unique temporary files instead of a shared
  `.tmp` name, avoiding collisions between concurrent instances.
- `storage.enabled = false` now actually disables loading and saving history.

### changed
- the release workflow runs the full ci quality gate, smoke tests and
  cross-compilation before tagging, pins goreleaser, verifies an existing tag
  before reuse, and supports clean retries after a partial publication.
- the version injected into local builds matches release builds.

## [0.4.1] - 2026-12-02

### fixed
- latency probes no longer run against `1.1.1.1` by default, including for existing default configs. set `[latency].enabled = true` to opt in to the default target, or configure a custom target.

## [0.4.0] - 2026-11-28

reliability and interaction release for the go implementation.

### added
- press `h` to hide or restore dashboard and overlay chrome for clean screenshots.
- hero digits use shaded download and upload gradients; atelier supporting text
  is brighter and menu copy is lowercase.
- theme picker uses stable `d` / `u` ascii swatches and a `>` selection marker,
  with no selected-row background fill.
- `atelier` is the sole default flow palette, with bright sea-glass
  download/upload accents and a shaded graph gradient. existing `theme =
  "default"` config values now resolve to `atelier` for compatibility. added the
  distinct indigo/mint `linear` theme.
- direct `1`/`2`/`3` shortcuts for hero, compact, and mini, with `m` cycling
  those three dashboard layouts. tiny remains a dedicated status-bar mode.
- sampling retries transient interface counter read errors and reports
  temporary trouble in the ui without terminating the monitor.

### fixed
- process and interface detail overlays keep keyboard focus until closed;
  dashboard shortcuts no longer mutate state behind them.
- `ctrl+c` quits from every modal; `q` closes or cancels
  the active overlay without quitting the monitor.
- the theme picker treats `q` as cancel, consistent with other overlays;
  `ctrl+c` remains the explicit quit shortcut.
- help and readme key tables distinguish `s` snapshot, `s` graph scale,
  `g` repository, and `g` gridlines, and document the working interface detail
  shortcut (`i`).

## [0.3.5] - 2026-10-18

theme correctness and an audit pass over the sampling, config, and render
paths. no new features.

### fixed
- **the `ansi` theme rendered a black waveform.** palette indices carried in
  the gradient lut were converted to rgb before reaching the canvas, and
  non-hex strings parsed as `#000000`, so the graph was invisible on that
  theme. the lut now carries palette indices end to end, and the canvas emits
  classic 16-color sgr codes (`30-37`/`90-97`) for them, so the terminal's own
  palette is used rather than a 256-color approximation.
- **the `ansi` theme discoloured its accents.** download digits and swatches
  were sampled from the middle of the gradient and came out cyan, upload came
  out yellow. accents now follow the theme's semantic tokens: bright blue for
  download, bright green for upload, like every other theme. status colors
  moved to the bright variants for legibility on dark backgrounds, and both
  gradients now climb to a bright crest instead of dimming at the top.
- **16-color terminals received 256-color escapes.** `cap16` now quantizes to
  the 16 palette entries and emits classic sgr; `term=dumb` disables escapes
  entirely. the 256-color gray ramp mapped its brightest gray one step short
  of white.
- **a multi-terabyte rate spike when the sampled interface changed.** with
  `interface = "auto"`, switching nics subtracted unrelated lifetime counters.
  the sampler now resets its window on an interface change and reports a
  zero-baseline tick instead of fabricated traffic.
- **`history` was silently deleted from the config.** the rendered config
  omitted the key, so saving (for example from the theme picker) rewrote the
  file without it.
- **config warnings named the corrected value, not the offending one**, and
  were never printed. `flow` now surfaces load-time warnings on stderr; nan
  `graph.smoothing` is rejected; `graph.window` accepts `10m`/`2h` style
  values and warns on unrecognized ones; the flat `view` key is validated like
  its section form.
- **`reload` decoded over a zero config**, so keys deleted from the file
  reverted to zero values instead of defaults.
- **daily totals could be lost on crash.** `stats.json` is now written
  atomically (temp + rename) instead of truncating in place.
- **`newgradientlut` wrapped at descending gradients** (bright-to-dark ramps
  snapped back to bright at the midpoint) due to uint8 subtraction.
- **interface details reported down links as up** when any flag was set; only
  the `up` flag counts now.
- **`--format` template edge cases**: negative `{{pad}}` widths and
  negative/nan `{{spark}}` samples are clamped, `{{spark .downsamples}}` is
  populated, and the template is compiled once instead of per sample.
- **the ui title showed `dev` for `go install @latest` builds** while
  `--version` showed the module version.
- `sampler.new` clamps a non-positive interval (it reached
  `time.newticker`, which panics); `config.watch` guards its ticker the same
  way.

## [0.3.4] - 2026-10-09

reliability, hardening, and verification patch.

### fixed
- **daily totals drift when ticks are delayed.** the sampler now attaches
  the exact sliding-window duration (`interval`) to each sample. the ui
  and cli now accumulate totals using this real duration rather than the
  nominal refresh cadence, preventing total byte drift under load.
- **initial peak pulse ignored after reset.** when reset with `r`, the peak
  pulse check previously guarded against zero peaks (`> 0`), swallowing the
  first genuine peak pulse following the reset.
- **leaked startup timer on cancellation.** the sampler's initial 10ms priming
  timer is now explicitly stopped on context cancellation.

### changed
- **`make check` is a strict, deterministic quality gate.** missing
  `golangci-lint` now fails with an actionable error message rather than
  silently skipping. a separate `make dev-check` target is provided for
  fast local cycles without the linter.
- **ci pinned and synchronised.** ci workflows now synchronise on `go.mod`
  via `go-version-file`, enforce the pinned `golangci-lint` v2.1.6 release,
  run `make check`, and exercise a dedicated cli smoke test.

### added
- **performance benchmarks:** added benchmarks for sampler throughput and
  hero/compact ui views (`make bench`).
- **regression tests:** added tests for sampler interval reporting,
  sample delta accuracy, and peak pulse triggering following reset.

## [0.3.3] - 2026-10-04

quality and reliability release. no new user-facing features.

### fixed
- **peak rates were echoing the current sample.** `--once --json`,
  `--json-stream`, and the `--format` template fields reported
  `peak_down_bps`/`peak_up_bps` as the current rate, not a real peak. they
  now use the session tracker: the highest rate observed since the process
  started (for `--once`, the two startup samples the process took).
- **`--once --json` used machine-local time for `timestamp`.** all json
  timestamps are now explicitly utc, `rfc3339nano` (`z` suffix), in both
  `--once --json` and `--json-stream`.
- **`--json-stream` had a different, smaller schema than `--once --json`.**
  it now emits all ten documented fields (`status`, `timestamp`, `interface`,
  `download_bps`, `upload_bps`, `download_human`, `upload_human`,
  `peak_down_bps`, `peak_up_bps`, `unit_display`), one json object per line.
- **auto interface selection followed lifetime byte totals.** with the default
  `interface = "auto"`, flow ranked interfaces by cumulative bytes since boot. on
  a machine with a long-lived high-traffic nic that later sits idle, flow
  watched the wrong interface and reported its background traffic, so a
  throughput test on another interface appeared to read a few kb/s. selection is
  now based on current rate, with hysteresis (a challenger must be 3x busier and
  above an 8 kib/s floor) so the display does not flicker between interfaces.
- **`truncate` panicked on a non-positive width.** any caller that computed a
  narrow column budget could crash the ui with a slice-bounds error.
- **`renderhelp` could loop forever on a narrow terminal.** row shrinking
  delegated to `truncate`, which floors at one rune, so a terminal too narrow to
  hold the key column never terminated the loop.
- **overlays drew wider than the terminal.** the help, processes, interface and
  theme overlays forced a minimum box width, so opening one on a narrow terminal
  wrapped and corrupted the display. all overlays now share a width- and
  height-clamped box helper.
- **content wider than the terminal was not clipped.** `centerinline` returned
  overflowing lines untouched instead of clipping them.
- **absurdly large rates produced a ten-character number**, breaking the four
  character budget the hero layout is built around. units now extend to pb/s and
  the value saturates.
- **`--interface` with an unknown name** now reports the available interfaces
  instead of a bare "not found".
- **`flow_data`** relocates the persisted daily totals, matching `flow_config`,
  so tests and sandboxed setups no longer touch real user data.

### changed
- `ui.model` no longer carries 65 independent fields. sampling values, spring
  animation, scaling ceilings and pulses are grouped into `ratestate`; overlay
  visibility into `overlaystate`; interface tracking into `ifacestate`. `model`
  coordinates them rather than owning each concern directly.
- `sampler.sampler` depends on a `collector.reader` interface rather than a
  concrete collector, which is what makes counter behaviour testable.
- `make check` is now a single gate: gofmt check, go vet, golangci-lint, tests,
  the race detector, and a build. `make fuzz` runs the fuzz targets.
- golden frames tolerate a small number of braille-cell differences. go's `math`
  package does not guarantee bit-identical results across architectures, and the
  waveform ends in `math.pow`; a single-ulp difference can flip one dot. every
  non-braille rune is still compared exactly, so a real regression fails hard.

### added
- json contract tests: the stream schema must match `--once --json` exactly,
  timestamps must parse as rfc3339nano utc, peaks must cover the current
  sample, and every stream line must be one clean json object.
- tracker peak tests over increasing/decreasing sample sequences.
- help-overlay key-flow test (opens with `?`, closes with `esc`/`?`/`q`,
  swallows view keys while open).
- cli contract tests that build the binary and exercise every flag, the invalid
  input paths, and the exit codes, with stdout and stderr assertions.
- sampler tests covering rate arithmetic, idle links, counter resets, uint64
  wraparound, read errors, context cancellation, and that a stalled consumer
  cannot block the sampler.
- collector tests for the rate-based selection policy, hysteresis, vanished
  interfaces, and virtual-interface exclusion.
- fuzz targets for hero layout, number formatting, byte formatting, and
  truncation.
- terminal robustness tests across 13 widths by 10 heights for every mode, plus
  hostile state (nan, infinities, huge and tiny rates, long and unicode names).
- overlay tests asserting no overlay exceeds its terminal.
- history tests for the `flow_data` override.

### versioning
- `--version` no longer depends on a hardcoded string. it uses the injected
  build value, falling back to the module version recorded in the binary, so
  `go install` (which applies no ldflags) reports the real version instead of a
  stale one.

## [0.3.2] - 2026-10-04

### added
- **rewritten home screen**: 5x5 bitmap block digits for download/upload
  (technique adapted from [timr-tui](https://github.com/sectore/timr-tui),
  mit) with a mirrored braille waveform — download above the centre axis,
  upload below — plus per-half auto-scaling, a dotted centre axis, time
  labels, and a stats row (`today`, `ping`, top talker).
- `internal/render`: braille canvas (2x4 dots per cell), solid area-fill
  renderer with catmull-rom smooth edges, per-row gradient band colouring, ema
  display smoothing, and blocks/ascii fallback glyphs with
  truecolor/256/16/no_color degradation.
- `internal/format`: `--format` template engine (`rate`, `bytes`, `bits`,
  `pad`, `color`, `spark`) with fixed-width `--width` output for status bars.
- **new keys**: `w` cycle time window (1m/5m/15m/1h/24h), `s` export snapshot
  (`.ansi` + `.txt`), `s` cycle graph scale (auto/linear/sqrt), `g` toggle
  gridlines. toasts confirm each one without moving the footer.
- **new flags**: `--view`, `--window`, `--no-anim`, `--theme`, `--format`,
  `--width`, `--reset-history`.
- vu-meter peak-hold line, burst ripple, launch sequence, and idle breathing
  pulse — all disabled by `--no-anim`, `flow_reduce_motion=1`, or config.
- golden-frame tests at 60x20, 80x24, 100x30, and 140x40; footer contract test
  locks the frozen footer bytes.
- semantic theme tokens (`fg`, `muted`, `subtle`, `down/up` + `lo/hi`
  gradient endpoints, `good/warn/bad`) with automatic derivation for existing
  themes, so old custom themes keep working.
- config sections (`[ui]`, `[graph]`, `[latency]`, `[storage]`, `[processes]`,
  `[geoip]`, `[export]`) with validation that clamps bad values and warns
  instead of crashing. flat keys keep working. `flow_config` overrides the
  path; the `[storage]` name avoids colliding with the existing
  `history = <int>` key.
- docs: `docs/themes.md`, `docs/json.md`, `docs/integrations.md`,
  `docs/architecture.md`.

### changed
- hero numbers are centered as a **single group**: each block gets a fixed
  width, every row is centered inside its width, and a group offset centers
  the pair in the content width (dropping that offset pinned everything to
  the left edge — covered by the centering assertion in
  `testjoincenteredstableacrossvalues`). an earlier version mixed an absolute axis position with an
  already-padded row width, subtracting the left block twice and breaking the
  centering it claimed. covered by `testjoincenteredstableacrossvalues`.
- theme picker swatches use the accent tokens the hero digits actually render
  in, instead of a paler gradient stop. centering each block inside its own half made two blocks of very
  different widths sit at two different centers, which read as uneven. because
  the group is centered, a block's origin depends only on the terminal width —
  the numbers no longer drift left or right as the rate changes.

- theme picker lays names out in one padded column so descriptions form a
  single straight line.
- help overlay packs groups into two columns by rendered height rather than
  item count, which had left the right column visibly shorter.
- hero header is centered by the frame, not by itself. pre-padding the
  header and then centering the frame shifted it right of true center —
  the same double-centering bug the digit blocks had.
- hero layout reorganized for clarity:
  - the header is a single **centered** identity line joined by dots —
    `flow v0.3.2 · ● wlan0 · 46ms`. it was a left/right spread, which on a
    wide terminal put the title and the interface at opposite edges with an
    empty gulf between them.
  - the arrow and unit moved **off the baseline digit row onto the caption
    row** (`↓ kb/s · peak 4.5 mb/s`). sharing the baseline made the last digit
    row wider than the four above it, so the block stopped being tabular and a
    fragment of the number read as detached debris — most visible on the
    upload side, where the block is right-aligned. the digits are now five
    rows of identical width.
  - a hairline rule separates the live graph from the readouts, and every
    summary stat (`today`, `ping`, top talker) sits below it.
  - the status row now reports only deviations from defaults and disappears
    when there are none; it previously repeated the interface name that the
    header already shows.
- home screen no longer uses boxed panels; depth comes from gradients,
  dim/bright tiers, and whitespace.
- hero digits use the vivid accent token (`down`/`up`) instead of a high
  gradient intensity. gradient crests fade toward near-white pastels by
  design, which read as washed-out beige on 5-row glyphs.
- captions (`peak`, `session`) are tinted with their number's hue, the stats
  row uses dot separators with latency band coloring, the link dot pulses with
  live traffic, `paused` renders as a pill, and the axis uses the dim tier so
  everything reads against it.
- theme switches crossfade over ~180ms by dipping the frame to faint and back,
  which works on any terminal background including transparent ones.
- hero layout adapts: side-by-side numbers on wide terminals, stacked on
  narrow (<60 cols); waveform height scales with terminal height.
- non-tty stdout defaults to a single `--tiny`-style line, so pipes and
  scripts never receive ansi garbage.
- vertical axis uses a gentle compression curve by default so a 70 kb/s idle
  floor and an 8 mb/s burst are both legible; `s` cycles to linear or sqrt.
- waveform values are ema-smoothed for display only; raw samples still feed
  peaks, `today` totals, and json.
- help overlay groups every binding (navigation, display, data, export,
  links), fits small terminals, and swallows keys while open.

### removed
- cut the command palette, latency/heatmap/particle views, demo mode, and the
  unused `internal/data` and `internal/motion` packages. `flow` does one
  thing — show live throughput beautifully — and every remaining key serves
  that. the ping readout stays in the hero stats row where it belongs.
- **the peak-hold line.** it drew a rule across the full width at the height
  of the window's transient max, and it set only the left dot column of every
  other cell — producing a full-width row of isolated `⠁` glyphs that read as
  broken ascii sitting on top of the download waveform. the peak value is
  already reported numerically in the hero caption (`peak 4.5 mb/s`), so the
  line carried no information the screen did not already show.
  `graph.peak_hold` is still accepted so existing configs load unchanged.

### fixed
- **ansi theme rendered the whole graph black.** `ansi` carries terminal
  palette *indices* and leaves its rgb stops zeroed; `gradienthex` read the
  zeroed stops, so every waveform cell came out `#000000`. it now returns a
  palette index for ansi themes (the render engine already emits both forms),
  and `dimcolor` no longer mis-parses an index like `"8"` as hex into black
  chrome. covered by `testgradienthexrespectsansipalette` and
  `testallthemesproducevisiblewaveform`.
- **latency color now follows the theme status tokens.** the hero stats row
  used ad-hoc hues while the status line used `good`/`warn`/`bad`, so the two
  ping readouts could disagree. all call sites share one `latencystyle` helper
  (good < 60ms, warn < 150ms, bad above).
- **theme picker was clipped.** its row budget ignored the `↑/↓ more`
  indicators, description widths were measured against the terminal rather
  than the box (so they wrapped and ate rows), and the hint line itself was
  wider than narrow boxes. it now fits from 30x10 up, dropping to a borderless
  list on very short terminals. covered by `testthememenuneveroverflows`.
- **the `d` filter is now visible.** hiding a direction made half the graph
  vanish with no explanation near the data; the filter state now sits next to
  the interface in the header.
- **waveform saturation**: the y-axis ceiling was pinned to `peak * 0.6` to
  "avoid magnifying a lone spike". with steady traffic that ceiling sat below
  the typical value, so the whole graph clamped to solid blocks and lost all
  shape. the ceiling now tracks the visible window peak, which never clips.
  covered by `testgraphscaleneverclipssteadytraffic`.
- **gridlines defaulted on but were invisible.** braille color is per-cell
  (2x4 dots), so a rule cannot cross a filled cell without tinting that cell's
  other dots. the rule is therefore only visible in empty space — on a busy
  graph that made the feature look broken. it now defaults to off, and `g`
  turns it on where it is actually useful.
- removed a cryptic always-on `grid` chip from the status line; the `g` toast
  already confirms the toggle.
- hero digits: removed a duplicate badge line that printed the unit twice and
  inflated the block height.
- waveform colour striping: cells are coloured in horizontal bands by height
  instead of per column, which removed vertical artefacts.
- upload half idle line now renders on the correct baseline (was drawn at the
  canvas bottom).
- dense isolated "glow" dots beyond the fill edge are gone, so the waveform
  reads as solid areas.
- decimal point in the big-digit font renders as a visible dot on the baseline
  instead of a 3-column gap.
- hero status line keeps the interface name prefix (`iface · refresh · ping`).
- double normalization bug that flattened the waveform to the baseline when
  the render path normalized already-normalized samples.

### fixed (merged from ux polish pass)
- **duplicate ping** — the hero status line no longer repeats the latency value
  already shown in the centered header (`flow v0.3.2 · ● wlan0 · 46ms`).
- **latency coloring** — ping values now use semantic good / warn / bad hues
  (green < 60 ms, amber 60–150 ms, red ≥ 150 ms) everywhere: hero header,
  hero stats row, compact/mini status line. previously the upload gradient
  color (yellow/amber) was used unconditionally, which looked confusing on
  themes where upload is green.
- **interface details overlay** — link state "up" uses `goodstyle` (green),
  "down" uses `badstyle` (red), matching the semantic palette instead of the
  theme accent which could be any hue.
- **tiny mode** — respects the `d` display filter: shows only download, only
  upload, or both, instead of always showing both.
- **status line** — non-default refresh rate is prefixed with `⟳` so
  `250ms` reads as `⟳ 250ms` and isn't mistaken for a latency value.
- **paused indicator** — uses a `▮ paused` pill in the upload hue, making
  it stand out as a state rather than a label.

### added
- **theme picker color swatches** — each theme row now shows two `●` dots
  (download hue · upload hue) so you can see the palette before switching,
  without needing to commit. ansi theme falls back to terminal colors 4 and 2.
- `theme.goodstyle()`, `theme.warnstyle()`, `theme.badstyle()` — new semantic
  style helpers backed by the existing `good/warn/bad` tokens on every built-in
  theme; custom themes inherit sensible defaults automatically.
- `theme.themeswatches(name)` — returns the accent download/upload colors for
  any theme by name without switching the active theme, matching what the hero
  digits actually render in.

## [0.3.1] - 2026-09-24

### fixed
- removed duplicate download and upload rows in compact mode; each direction now renders one metric row.

### changed
- replaced compact mode's bordered panels with minimal color-rail metric rows and a single-line hint footer.
- version bumped to 0.3.1.

## [0.3.0] - 2026-09-20

### added
- direct browser teleportation shortcuts: open github repository (`g`), issues (`u`), discussions (`x`), and sponsor/donate (`$`/`v`) instantly in default web browser.
- two new built-in themes: `rose-pine` (serene palette with pine, foam, iris, and love) and `kanagawa` (earthy japanese watercolor tones inspired by hokusai).
- adaptive scroll window with dynamic indicator in theme picker modal (`t`), rendering cleanly on compact terminal windows.
- ultra-smooth 20 fps ui animation engine driven by fine-tuned spring dynamics (`dt = 0.05`).
- noise floor filtering (< 64 b/s) in braille sparkline renderer to eliminate background keepalive chatter.

### changed
- complete btop-inspired ui/ux redesign featuring embedded header top-border frames (`┌─ download ... peak ─┐`).
- restored full-width braille sparkline graphs for maximum visual impact.
- smoothed default color palette with pastel sapphire, ice cyan, mint, and amber gold gradient stops.
- single-pass horizontal viewport centering prevents metadata footer drift across terminal widths.
- refined theme selector cursor indicator to a sleek typographic arrow (`›`).
- readme and version updated for 0.3.0.

## [0.2.5] - 2026-08-28

### added
- new `ansi` theme — uses your terminal's own 16 standard colors, so `flow` matches whatever palette it's running in. pick it with `t`.
- readme updated with the new theme.

### changed
- the demo video now paces itself naturally: each theme lingers on screen long enough to appreciate it, and mode/filter/interface transitions pause a beat so viewers can register each change.
- version bumped to 0.2.5.

## [0.2.4] - 2026-08-27

### added
- in-app version display — the running version (e.g. `v0.2.4`) now appears as a small accent-colored pill, centered under the hero `flow` logo and next to the title in compact/mini modes (and via `flow --version`).
- the active-interface dot now glows: it flashes bright on each sample in compact and mini modes.

### changed
- much more vibrant, cheerful colors — the default theme's download/upload gradients, borders, and graph colors were brightened and saturated for a lively look.
- all text is now prominent against any background (black or transparent): the dim/muted text ramp was brightened across every built-in theme so secondary labels, flags, and hints always stay clearly readable.
- the hero mode now combines the rainbow ascii `flow` logo with a centered version pill and the `"calm your network. see it breathe."` tagline.
- status and latency indicators now use theme-consistent colors instead of hardcoded green/amber/red, so they always match the active theme. the accent color highlights elevated latency or a down link.
- removed the green interface-status dot from the footer for a cleaner, less cluttered look. the interface name and state (paused / down only / up only / refresh interval) remain.
- version bumped to 0.2.4.

## [0.2.3] - 2026-08-19

### fixed
- spring animation and views hardened against non-finite (nan/inf) values across `animate.spring`, `formatbpsext`, `maxf`, and `formatbytes` to prevent propagation of invalid numbers.
- ping measurements rescheduled in the bubble tea update loop to prevent blocking, isolating `testloadmissing` for reliability.

### changed
- version bumped to 0.2.3.

## [0.2.2] - 2026-08-18

### fixed
- current download/upload speed always displaying `0 b/s` — the spring animation in `animate.spring` was numerically unstable at the ui tick interval (130ms), since `1 - damping*dt` evaluated to a n[...]

### changed
- version bumped to 0.2.2.

## [0.2.1] - 2026-07-23

### added
- display filter — press `d` to cycle through download-only, upload-only, or both panels, allowing full focus on a single direction.
- footer indicator shows `[down only]` or `[up only]` when a filter is active.

### fixed
- panic when sampling interval was set to 300s — `clamp01` now guards against nan values, preventing `fivestopgradient` from computing an out-of-range index with `int(nan)`.
- added nan/inf guards in `speedratio` and `fivestopgradient` for defense-in-depth against floating-point edge cases.

### changed
- version bumped to 0.2.1.
- removed roadmap.md; future plans will be communicated through github issues and releases.

## [0.2.0] - 2026-07-15

### added
- spring-smoothed value animation — throughput values now glide smoothly toward their targets using spring physics instead of snapping, matching the architecture documented in readme.
- configurable ping target — customize the latency check host via `ping_target` in config or `--ping` cli flag (default: 1.1.1.1).
- streaming json output (`--json-stream`) — continuous json lines output to stdout for piping into other tools, one sample per line.
- daily totals persistence — today's traffic totals are saved to `~/.config/flow/stats.json` on quit and restored on next launch, so totals survive process restarts.
- custom theme files — place `.toml` files in `~/.config/flow/themes/` to define user themes with custom colors and gradients, automatically picked up at startup.
- roadway.md — published project roadmap covering v0.2.x through v0.5.x.
- expanded test coverage — new test suites for animate package (spring physics, easing) and history persistence (save/load round-trip).

### changed
- version bumped to 0.2.0.
- makefile — added `make check` target for format, vet, lint, and test in one command.

## [0.1.7] - 2026-07-10

### added
- sample heartbeat dot — the logo dot now flashes in the active theme's accent color upon receiving a network sample and decays smoothly, replacing the continuous decorative breathing animation with[...]

### improved
- typography hierarchy — established a strict 3-tier typographic hierarchy: tier 1 (throughput values, bold/brightest), tier 2 (labels, peaks, secondary stats, medium weight/muted), and tier 3 (foot[...]
- color restraint — overhauled all 8 color themes to use neutral slate/gray borders. accent colors are reserved strictly for interactive focus and peak/sampling pulses, and colors are reserved stric[...]
- onboarding & footer clarity — replaced the long list of shortcuts in the footer with a clean, low-clutter, three-item group (`q quit · m mode · ? help`) to simplify the interface on startup.
- spacing system — applied a consistent character-grid layout with a standard 1-row vertical gap between all layout sections. re-derived panel and graph width calculations to align waveforms precise[...]
- duplicate data removal — removed redundant download/upload stats from the footer status line, displaying only ping latency if active.

### changed
- strictly numbers-only compact mode — refined `viewcompact` (`--compact`) to display only throughput numbers, peaks, and trends (graphs are now omitted as defined).
- strictly graphs-only mini mode — refined `viewmini` (`--mini`) to show only the waveforms and titles, omitting throughput numbers and peaks to maintain graphs-only utility.
- version bumped to 0.1.7.

### fixed
- color config option handling — fixed a bug where configuring `no_color = true` in the toml file did not set the `no_color` environment variable or disable lip gloss color formatting on startup.
- redeclarations and duplicate code — cleaned up several duplicate functions and unused helpers in theme and animate packages.

## [0.1.6] - 2026-07-10

### added

- interface details overlay — press `i` (capital i) to view ip addresses, mac address, link status, and mtu for the current network interface. uses both gopsutil and the go standard library for cros[...]
- reset confirmation — pressing `r` now requires a second press within 2 seconds to confirm, preventing accidental data loss. press `esc` to cancel.
- interface info keybinding (`i`) — documented in the help overlay alongside all other bindings.
- expanded test coverage — new test suites for layout utilities (centerinline, formatbytes, formatinterval, truncate), overlay rendering (help, processes, themes), collector edge cases (loopback det[...]
- roadmap.md — published a public roadmap covering v0.2.x through v0.5.x.

### improved

- codebase modularity — views.go (729 lines) split into four focused files: views.go (dashboard layout), panels.go (download/upload panel rendering), overlays.go (help, processes, themes, interface [...]
- help overlay — now documents the new `i` interface info keybinding and the reset confirmation (press twice) behavior.
- collector testability — added `collector_test.go` with tests for `isloopback`, `pickbest`, constructor, and `interfacedetails`.
- centerinline now handles empty strings gracefully (returns the input unchanged instead of adding whitespace padding).

### changed

- major internal restructuring — views.go decomposed into panels.go, overlays.go, and layout.go with zero behavioural changes.
- version bumped to 0.1.6 (significant architecture improvements and new features).

### fixed

- `runtiny` in main.go had identical branches in the `nocolor` if/else block (dead code). removed the conditional — both branches did the same thing.

## [0.1.5] - 2026-07-08

### added

- enriched json snapshot output -- `--once --json` now includes `status`, `timestamp` (rfc3339), `download_human`, and `upload_human` fields for self-contained script consumption.
- refresh interval permanently displayed in footer when non-default (e.g. "every 5s").
- extended sampling range up to 5 minutes (30s, 60s, 300s) for long-term overnight monitoring.
- bits indicator -- footer shows `[bits]` label when bits mode is active for clear differentiation from bytes mode.

## [0.1.4] - 2026-07-07

### fixed

- dashboard overflow on short terminals - replaced fixed height thresholds for view mode selection with a measurement-based approach that renders each candidate mode and picks the largest one whose ac[...]

## [0.1.3] - 2026-07-06

### added

- theme selector - press `t` to open an interactive theme browser with j/k navigation, enter to confirm, and esc to cancel. includes 8 themes: default, nord, dracula, gruvbox, forest, monochrome, catp[...]
- bits/sec display mode - press `b` to toggle display between bytes per second and bits per second. persisted via `bits` config option.
- command line flag - `--bits` flag to start flow in bits/sec display mode directly.
- interactive refresh scaling - press `+` / `-` keys to speed up or slow down the sampling rate dynamically (50ms–2s range).
- config option - `bits = false` toml option to persist bits/sec preference.
- in-tui tiny mode - `m` key cycles to a centered single-line output inside the tui, matching the standalone `--tiny` behavior.
- live latency (ping) - a minimal ping indicator measures tcp latency to 1.1.1.1 every 5 seconds and displays it color-coded (green <30ms, amber <100ms, red >=100ms) with a ↔ unicode glyph. first pi[...]

### changed

- footer restructure - three clean centered rows using `lipgloss.align(center)` for mathematically precise centering: interface status (top), minimal stats line with ping + bandwidth (middle, no gap b[...]
- overlay dismiss - all overlays (help, processes, theme selector) now use only `esc` to dismiss. `?` opens help, `n` opens processes, `t` opens theme selector — but none of these toggle them closed[...]
- processes panel - redesigned with a rounded indigo border matching the help menu aesthetic, consistent padding, muted separators, and centered layout. displays "no active network processes detected"[...]
- today stats - deduplicated "today" label (was showing "today" twice), cleaner formatting.
- makefile - cross-platform support for linux, macos, and windows (automatic binary extension, platform-agnostic directory creation and cleanup).

## [0.1.2] - 2026-07-05

### added

- network processes panel - press `n` to view active network processes sorted by connection count
- per-process connection count tracking via gopsutil (cross-platform)
- graceful fallback on platforms without per-process bandwidth apis
- friendly message when no active network processes are detected

### improved

- in-tui tiny mode (`m` key) now renders centered in the terminal viewport instead of appearing at the top-left corner
- footer key hints updated to include the new `n` shortcut

## [0.1.1] - 2026-07-05

### added

- graphs-only "mini" mode (`--mini`) showing just download/upload panels and waveforms, omitting global title, today's summary, active interface, and key help hints.
- key binding `m` to interactively cycle through view modes (`hero` -> `compact` -> `mini` -> `tiny` -> `hero`).
- responsive vertical layout resizing, automatically scaling down to mini mode when the screen height is too small for compact/hero dashboards.
- premium dev-tool theme styling inspired by stripe, spotify, and apple aesthetics, featuring high-contrast vertical gradients.
- sleek, modern rounded borders for a clean and unified desktop-tui look.
- minimalist, high-end unicode today statistics using colored down/upload arrows (`↓` / `↑`) and clean accent-colored values.
- refined dot-separated (`·`) status and navigation footer containing real-time active/paused interface dot status (`●`) and highlighted key binds.
- live peak pulsing white-flash animations when a new session throughput record is reached.
- clean modal help overlay with modern rounded border styling and highlighted keys.
- `--tiny` mode is now fully independent of bubble tea, works reliably in tmux `#(...)`, cron, pipes, and redirected stdout
- platform-specific config paths: linux (`~/.config/flow/config.toml`), macos (`~/library/application support/flow/config.toml`), windows (`%appdata%/flow/config.toml`)

### fixed

- daily traffic totals failing to reset when the calendar month/year changes (now compares full date: year, month, and day).
- tui and one-shot modes hanging indefinitely on network counter read errors (now propagates errors through sampler and exits gracefully with a message).
- config file not being created on macos and windows due to non-standard path resolution
- `--tiny` no longer initializes bubble tea, lip gloss, termenv, or terminal queries - zero tty dependency
- `--tiny --no-color` emits clean plain text with no ansi sequences

## [0.1.0] - 2026-07-04

### added

- real-time download (↓) and upload (↑) throughput display
- block-element sparklines for live graphs
- velocity glyphs (↗ ↘ →) next to throughput values
- direction arrows (↓ ↑) on all labels
- light/dark terminal background detection with adaptive colors
- three view modes: hero, compact, tiny
- session peak and daily traffic tracking
- graceful resize: hero -> compact -> tiny automatically
- tiny mode (`--tiny`) for tmux status-right
- auto-scaling units (b/s, kb/s, mb/s, gb/s)
- speed-based color gradients
- zero-configuration toml config with auto-creation
- non-interactive modes: `--json` and `--once`
- cross-platform: linux, macos, windows
- github actions ci and release workflows
- issue templates and dependabot configuration
- multi-row high-resolution braille-grid waveforms for download and upload history
- sub-pixel horizontal scrolling at 30 fps for smooth wave movement
- speed-reactive, glowing rounded borders wrapping download and upload panels
- typographic peak highlights (bright white flashes) on new records
- clean breathing titlerow with dynamic color-shifting bullet dot next to logo title
- refreshed theme stops with highly vibrant blue/indigo/cyan and emerald/lime gradients

### changed

- simplified the hero branding to a plain flow title for a calmer, more iconic terminal identity.
- reworked the terminal ui into a calmer, premium dashboard with a larger title hierarchy and more whitespace.
- replaced abrupt value easing with spring-driven interpolation for smoother motion in the render loop.
- added brief pulse and shimmer feedback for peaks and live traffic.
- refreshed the theme system with a restrained blue, cyan, emerald, and near-white palette that degrades cleanly in low-color terminals.
- updated history and graph presentation to better emphasize flowing movement over static dashboard chrome.
- theme system supports light and dark palettes simultaneously
- sparkline engine rewritten for block-element output
- default sampling interval decreased from 250ms to 100ms
- layout tightened - dividers replace blank rows
- smoothed animations via ease-out interpolation
- transitioned layouts to stacked, clean dashboard panels with optimized vertical spacing
- replaced block-element sparklines with the new high-resolution braille grid
- standardized layout centering and restored clean minimalist unicode symbols (arrows, dots)

### fixed

- reset key fully clears peak tracking, daily totals, rolling maxima, display values, and history ring buffers
- interface cycling no longer stalls updates
- interface cycling resets all display state and ring buffers
- config unit field is case-insensitive
- various lint and typecheck violations resolved
- sampler uses a sliding-window average to eliminate zero reads from coarse os counter granularity
