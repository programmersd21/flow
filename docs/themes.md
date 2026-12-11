# themes

`flow` ships with 21 built-in picker themes and loads custom TOML palettes
from your config directory. `ansi` remains available as a fallback, but
is not listed in the picker. Press `t` in the TUI to preview every theme live:
moving recolors the whole UI, `enter` applies and saves the choice, `esc`
reverts to what you had before opening the picker.

## built-in themes

The picker groups themes as Flow, Cool, Earth, Warm, Classic, and Custom:

- **Flow:** `atelier` (the default), `linear`
- **Cool:** `nord`, `dracula`, `catppuccin`, `tokyo-night`, `rose-pine`, `one-dark`, `vesper`, `oxocarbon`, `rose-pine-moon`
- **Earth:** `gruvbox`, `forest`, `kanagawa`, `everforest`
- **Warm:** `flexoki`
- **Classic:** `monochrome`, `solarized`, `monokai`, `ayu`, `github`

`atelier` is the default flow palette: sea-glass greens for download and
vivid cyan for upload, with brighter supporting text and a shaded five-stop
graph gradient. `linear` pairs indigo and mint for a sharper, cooler look.
Existing config files that set `theme = "default"` continue to work and
select `atelier`; `default` is not a separate picker entry.

`ansi` is special: instead of RGB values it steps through your terminal's
own 16-color palette indexes, so flow blends into whatever colorscheme your
terminal defines. Waveform cells are emitted as classic 16-color SGR codes
(`30-37`/`90-97`), which every terminal resolves through its own palette.
Download runs blue to bright cyan (14) and upload runs green to bright
yellow (11), so both crests stay saturated instead of washing out to white.
It is the safest choice on terminals without truecolor.

The remaining palettes are faithful takes on their namesakes: `nord`
(polar frost), `dracula` (gothic lavender and pink), `catppuccin` (soft
pastels), `tokyo-night`, `rose-pine`, `one-dark`, `gruvbox` (warm sand and
moss), `forest`, `kanagawa` (ink and watercolor tones), `everforest`,
`monochrome` (neutral grays), `solarized`, `monokai`, `ayu`, `github`,
`vesper`, `oxocarbon`, `rose-pine-moon`, and `flexoki`.

Selecting an unknown theme name (typo in `--theme` or config) falls back to
`atelier` rather than erroring.

## semantic tokens

Every color in the views comes from semantic tokens on the active theme.
That single indirection is what makes theme switching and contrast tuning
tractable: views never pick raw colors.

```text
Fg      bright tier   live values, hero numbers
Muted   mid tier      labels, units, captions
Subtle  dim tier      chrome, axes, gridlines, footer

Down    download accent          Up    upload accent
DownHi  download gradient crest  UpHi  upload gradient crest
DownLo  download gradient base   UpLo  upload gradient base

Good / Warn / Bad    link state, latency readouts, errors
```

Rules that keep a theme coherent:

- **Three text tiers only.** Live value = `Fg`, label = `Muted`, chrome = `Subtle`.
- **A hue never means two things.** Download has one hue, upload has one hue.
- Gradients interpolate between `*Lo` and `*Hi`; the waveform samples the
  active theme gradient at dot-row resolution.
- Latency color follows the same status tokens everywhere (good below
  60ms, warn from 60ms to below 150ms, bad at 150ms and above), so the
  header and status line never disagree.
- Contrast targets: `Fg` >= 4.5:1, `Muted` >= 3:1 against the expected
  background. `Subtle` is intentionally lower but must stay legible.

## custom themes

Drop a TOML file into the `themes/` subdirectory of your config dir (flow
creates the directory on startup if it is missing):

```text
Linux    ~/.config/flow/themes/
macOS    ~/Library/Application Support/flow/themes/
Windows  %APPDATA%\flow\themes\
```

Custom themes are re-read every time the picker opens, so a file added or
edited while flow runs appears in the picker (Custom group) without a
restart. A file is skipped when its `name` is missing/invalid, any text
color or gradient stop is not `#rrggbb`, or its name shadows a built-in. Each file
defines the text tiers plus two 5-stop gradients (axis first, crest last):

```toml
name = "midnight"

text_dim     = "#3f4a63"   # Subtle: chrome, axes, footer
text_muted   = "#7c88a8"   # Muted: labels, units
text_soft    = "#aab4cc"
text_base    = "#c8d0e4"
text_bright  = "#e6ecf8"   # Fg: live values
text_pure    = "#ffffff"
border       = "#232a3d"
accent       = "#ffcc66"

# 5 gradient stops each, axis first, crest last. Fewer stops are fine:
# remaining stops repeat the last one given. No stops at all inherits the
# default theme's gradient for that direction.
download = ["#1e3a8a", "#1d4ed8", "#2b6fd6", "#4aa8f0", "#7fd4ff"]
upload   = ["#7c2d12", "#b45309", "#d6892b", "#f0b45a", "#ffd98a"]
```

Loading rules:

- `name` is required; a file without one is skipped.
- Gradient stops must be `#rrggbb` hex. An invalid stop rejects the whole
  file. Stops beyond the fifth are ignored.
- The `Down`/`Up` accent tokens and their `Lo`/`Hi` gradient endpoints are
  derived from the stops automatically (accent from the second stop, crest
  from the last), so a custom file keeps working as tokens are added.
- Status colors (`Good`/`Warn`/`Bad`) fall back to built-in defaults when a
  custom theme does not define them.

## degradation

Colors degrade by terminal capability, detected in this order:
`--no-color` flag, then `NO_COLOR`, then `TERM=dumb`, then `COLORTERM`,
then a `TERM` containing `256color`, then 16 colors.

| capability | behaviour |
| ---------- | --------- |
| truecolor | full theme gradient |
| 256 color | gradients quantized to the nearest xterm-256 color |
| 16 color | gradients quantized to the nearest terminal palette color, emitted as classic SGR codes |
| `NO_COLOR` / `--no-color` / `TERM=dumb` | monochrome, glyph density carries the shape |

When color is enabled, the `ansi` theme bypasses RGB quantization and
uses classic 16-color SGR codes. `NO_COLOR`, `--no-color`, and
`TERM=dumb` still disable color.

## switching

Press `t` to open the theme picker (preview recolors live, `esc` reverts,
`enter` applies and writes the choice to your config). `--theme <name>`
overrides the config for one run without saving. The [configuration
reference](configuration.md) lists the `theme` key and every related knob.
