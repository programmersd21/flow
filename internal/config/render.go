package config

import (
	"fmt"
	"strings"
)

// render produces the annotated config file written on first run and on save.
// Every option is documented inline; unknown-key warnings in user files are
// ignored by the TOML decoder, so older files keep loading unchanged.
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
	p(`refresh     = %q      # sampling interval (e.g. "100ms", "250ms", "1s")`, c.Refresh.String())
	p(`history     = %d      # samples kept per ring (x4); the ring always retains at least 1h`, c.History)
	p(`theme       = %q      # atelier | linear | nord | dracula | gruvbox | forest |`, c.Theme)
	p(`                       # monochrome | catppuccin | tokyo-night | rose-pine | kanagawa |`)
	p(`                       # ansi | one-dark | everforest | solarized | monokai | ayu | github`)
	p(`unit        = %q      # auto | kb | mb | gb`, c.Unit)
	p(`interface   = %q      # auto or an interface name (e.g. "eth0", "wlan0")`, c.Interface)
	p(`no_color    = %s     # disable all ANSI color`, boolStr(c.NoColor))
	p(`bits        = %s     # show bits/sec instead of bytes/sec`, boolStr(c.Bits))
	p(`no_anim     = %s     # reduced motion: no launch sequence, pulse, or ripple`, boolStr(c.NoAnim))
	p(`ping_target = %q     # legacy target; custom hosts enable probes`, c.PingTarget)

	b.WriteString(`
# ─── ui ────────────────────────────────────────────────────────────────────
`)
	p(`[ui]`)
	p(`view      = %q      # hero | compact | mini | tiny`, c.UI.View)
	p(`fps       = %d       # reserved; the animation clock is fixed`, c.UI.FPS)
	p(`animations = %s     # false disables every transition`, boolPtrStr(c.UI.Animations, true))
	p(`launch_animation = %s`, boolPtrStr(c.UI.LaunchAnim, true))
	p(`glyphs    = %q      # auto | braille | blocks | ascii`, c.UI.Glyphs)
	p(`gradient  = %s     # false renders flat bands`, boolPtrStr(c.UI.Gradient, true))
	p(`glow      = %s     # soft live-edge shading at the right of the graph`, boolPtrStr(c.UI.Glow, true))
	p(`ripple    = %s     # subtle traveling burst highlight`, boolPtrStr(c.UI.Ripple, true))
	p(`digit_shading = %s # off by default: flat big digits for a clean look`, boolPtrStr(c.UI.DigitShading, false))
	p(`mirrored  = %s     # download above the axis, upload below`, boolPtrStr(c.UI.Mirrored, true))
	p(`iec       = %s     # reserved; unit conversion is fixed`, boolStr(c.UI.IEC))
	p(`max_width = %d      # reserved; layout follows the terminal width`, c.UI.MaxWidth)

	b.WriteString(`
# ─── graph ─────────────────────────────────────────────────────────────────
`)
	p(`[graph]`)
	p(`window        = %q     # 60s | 5m | 15m | 1h | 24h   (also the w key)`, c.Graph.Window)
	p(`scale         = %q     # auto | linear | sqrt   (also the S key)`, c.Graph.Scale)
	p(`fixed_max     = %q     # reserved; the ceiling is automatic`, c.Graph.FixedMax)
	p(`shared_scale  = %s    # reserved; each half scales independently`, boolStr(c.Graph.SharedScale))
	p(`smoothing     = %.2f    # display EMA 0..1; raw data still feeds peaks/JSON`, c.Graph.Smoothing)
	p(`peak_hold     = %s    # accepted for compatibility; the peak value is shown in the hero caption`, boolPtrStr(c.Graph.PeakHold, true))
	p(`gridlines     = %s    # faint midpoint rule, visible where the wave has no fill (G key)`, boolPtrStr(c.Graph.Gridlines, true))
	p(`floor         = %q   # reserved; the floor is fixed`, c.Graph.Floor)

	b.WriteString(`
# ─── latency ───────────────────────────────────────────────────────────────
`)
	p(`[latency]`)
	p(`enabled = %s     # true opts in to the default 1.1.1.1 target`, boolStr(c.Latency.Enabled))
	p(`targets = [%s]   # one line per target`, quoteList(c.Latency.Targets))
	p(`method  = %q      # auto | icmp | tcp  (auto falls back to TCP :443)`, c.Latency.Method)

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
	p(`db_path = %q    # reserved; local GeoIP lookup is not implemented`, c.GeoIP.DBPath)

	b.WriteString(`
# ─── export ────────────────────────────────────────────────────────────────
`)
	p(`[export]`)
	p(`dir = %q      # snapshot directory; empty uses XDG pictures or CWD`, c.Export.Dir)
	return b.String()
}

func quoteList(items []string) string {
	if len(items) == 0 {
		return ""
	}
	q := make([]string, len(items))
	for i, s := range items {
		q[i] = fmt.Sprintf("%q", s)
	}
	return strings.Join(q, ", ")
}
