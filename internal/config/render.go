package config

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func tomlQuote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\b':
			b.WriteString(`\b`)
		case '\t':
			b.WriteString(`\t`)
		case '\n':
			b.WriteString(`\n`)
		case '\f':
			b.WriteString(`\f`)
		case '\r':
			b.WriteString(`\r`)
		default:
			if r < 0x20 || r == 0x7f {
				fmt.Fprintf(&b, `\u%04X`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

func smoothingStr(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		v = 0.35
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func render(c Config) string {
	var b strings.Builder
	p := func(format string, args ...any) {
		fmt.Fprintf(&b, format+"\n", args...)
	}

	b.WriteString(`# flow configuration
# https://github.com/programmersd21/flow
#
# Every key below is optional. Values you delete fall back to the default shown.
# Unknown keys produce a warning on stderr, never a crash.

`)
	p(`# ─── core ───────────────────────────────────────────────────────────────`)
	p(`refresh     = %s      # sampling interval (e.g. "100ms", "250ms", "1s")`, tomlQuote(c.Refresh.String()))
	p(`history     = %d      # samples kept per ring (x4); the ring always retains at least 1h`, c.History)
	p(`theme       = %s      # atelier | linear | nord | dracula | gruvbox | forest |`, tomlQuote(c.Theme))
	p(`                       # monochrome | catppuccin | tokyo-night | rose-pine | kanagawa |`)
	p(`                       # ansi | one-dark | everforest | solarized | monokai | ayu | github`)
	p(`unit        = %s      # auto | kb | mb | gb`, tomlQuote(c.Unit))
	p(`interface   = %s      # auto or an interface name (e.g. "eth0", "wlan0")`, tomlQuote(c.Interface))
	p(`no_color    = %s     # disable all ANSI color`, boolStr(c.NoColor))
	p(`bits        = %s     # show bits/sec instead of bytes/sec`, boolStr(c.Bits))
	p(`no_anim     = %s     # reduced motion: no launch sequence or pulse`, boolStr(c.NoAnim))
	p(`ping_target = %s     # legacy target; custom hosts enable probes`, tomlQuote(c.PingTarget))

	b.WriteString(`
# ─── ui ────────────────────────────────────────────────────────────────────
`)
	p(`[ui]`)
	p(`view      = %s      # hero | compact | mini | tiny`, tomlQuote(c.UI.View))
	p(`fps       = %d       # reserved; the animation clock is fixed`, c.UI.FPS)
	p(`animations = %s     # false disables every transition`, boolPtrStr(c.UI.Animations, true))
	p(`launch_animation = %s`, boolPtrStr(c.UI.LaunchAnim, true))
	p(`glyphs    = %s      # auto | braille | blocks | ascii`, tomlQuote(c.UI.Glyphs))
	p(`gradient  = %s     # false renders flat bands`, boolPtrStr(c.UI.Gradient, true))
	p(`glow      = %s     # reserved; shading is constant per height`, boolPtrStr(c.UI.Glow, true))
	p(`ripple    = %s     # reserved; shading is constant per height`, boolPtrStr(c.UI.Ripple, true))
	p(`digit_shading = %s # off by default: flat big digits for a clean look`, boolPtrStr(c.UI.DigitShading, false))
	p(`mirrored  = %s     # reserved; the waveform is always mirrored`, boolPtrStr(c.UI.Mirrored, true))
	p(`iec       = %s     # reserved; unit conversion is fixed`, boolStr(c.UI.IEC))
	p(`max_width = %d      # reserved; layout follows the terminal width`, c.UI.MaxWidth)

	b.WriteString(`
# ─── graph ─────────────────────────────────────────────────────────────────
`)
	p(`[graph]`)
	p(`window        = %s     # 60s | 5m | 15m | 1h | 24h   (also the w key)`, tomlQuote(c.Graph.Window))
	p(`scale         = %s     # auto | linear | sqrt   (also the S key)`, tomlQuote(c.Graph.Scale))
	p(`fixed_max     = %s     # reserved; the ceiling is automatic`, tomlQuote(c.Graph.FixedMax))
	p(`shared_scale  = %s    # reserved; each half scales independently`, boolStr(c.Graph.SharedScale))
	p(`smoothing     = %s    # display EMA 0..1; raw data still feeds peaks/JSON`, smoothingStr(c.Graph.Smoothing))
	p(`peak_hold     = %s    # accepted for compatibility; the peak value is shown in the hero caption`, boolPtrStr(c.Graph.PeakHold, true))
	p(`gridlines     = %s    # faint midpoint rule, visible where the wave has no fill (G key)`, boolPtrStr(c.Graph.Gridlines, true))
	p(`floor         = %s   # reserved; the floor is fixed`, tomlQuote(c.Graph.Floor))

	b.WriteString(`
# ─── latency ───────────────────────────────────────────────────────────────
`)
	p(`[latency]`)
	p(`enabled = %s     # true opts in to the default 1.1.1.1 target`, boolStr(c.Latency.Enabled))
	p(`targets = [%s]   # one line per target`, quoteList(c.Latency.Targets))
	p(`method  = %s      # auto | icmp | tcp  (auto falls back to TCP :443)`, tomlQuote(c.Latency.Method))

	b.WriteString(`
# ─── storage ───────────────────────────────────────────────────────────────
# Named "storage" rather than "history" because the flat key
#   history = <int>
# already exists and must keep working (it sets how many samples per ring
# the UI keeps).
`)
	p(`[storage]`)
	p(`enabled        = %s    # false stops all writes`, boolPtrStr(c.Storage.Enabled, true))
	p(`retention_days = %d     # reserved; retained totals do not expire`, c.Storage.RetentionDays)

	b.WriteString(`
# ─── processes ─────────────────────────────────────────────────────────────
`)
	p(`[processes]`)
	p(`resolve_dns = %s    # reserved; reverse DNS is not implemented`, boolStr(c.Processes.ResolveDNS))

	b.WriteString(`
# ─── geoip (optional, local only) ──────────────────────────────────────────
`)
	p(`[geoip]`)
	p(`db_path = %s    # reserved; local GeoIP lookup is not implemented`, tomlQuote(c.GeoIP.DBPath))

	b.WriteString(`
# ─── export ────────────────────────────────────────────────────────────────
`)
	p(`[export]`)
	p(`dir = %s      # snapshot directory; empty uses XDG pictures or CWD`, tomlQuote(c.Export.Dir))
	return b.String()
}

func quoteList(items []string) string {
	if len(items) == 0 {
		return ""
	}
	q := make([]string, len(items))
	for i, s := range items {
		q[i] = tomlQuote(s)
	}
	return strings.Join(q, ", ")
}
