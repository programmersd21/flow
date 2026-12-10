package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"regexp"
	"runtime/debug"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	xterm "github.com/charmbracelet/x/term"

	"github.com/charmbracelet/colorprofile"

	"github.com/programmersd21/flow/internal/collector"
	"github.com/programmersd21/flow/internal/config"
	"github.com/programmersd21/flow/internal/format"
	"github.com/programmersd21/flow/internal/history"
	"github.com/programmersd21/flow/internal/sampler"
	"github.com/programmersd21/flow/internal/theme"
	"github.com/programmersd21/flow/internal/ui"
)

var version = "dev"

var cleanSemver = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

func buildVersion() string {
	if v := strings.TrimSpace(version); v != "" && v != "dev" {
		return v
	}
	if info, ok := debug.ReadBuildInfo(); ok {

		if v := strings.TrimPrefix(info.Main.Version, "v"); cleanSemver.MatchString(v) {
			return v
		}
	}
	return "dev"
}

func main() {
	flagTiny := flag.Bool("tiny", false, "single-line mode for tmux/status bars")
	flagMini := flag.Bool("mini", false, "graphs-only mini mode")
	flagCompact := flag.Bool("compact", false, "numbers-only compact mode")
	flagJSON := flag.Bool("json", false, "one-shot JSON snapshot, then exit")
	flagJSONStream := flag.Bool("json-stream", false, "continuous JSON lines output")
	flagOnce := flag.Bool("once", false, "one-shot plain-text snapshot, then exit")
	flagIface := flag.String("interface", "", "force a specific network interface")
	flagRefresh := flag.Duration("refresh", 0, "sampling interval (e.g. 250ms)")
	flagNoColor := flag.Bool("no-color", false, "disable ANSI color output")
	flagBits := flag.Bool("bits", false, "display throughput in bits/sec instead of bytes/sec")
	flagFormat := flag.String("format", "", "template string for custom formatting")
	flagTheme := flag.String("theme", "", "override active theme")
	flagNoAnim := flag.Bool("no-anim", false, "disable animations (reduced motion)")
	flagView := flag.String("view", "", "start view: hero|compact|mini|tiny")
	flagWindow := flag.String("window", "", "initial time window: 1m|5m|15m|1h|24h")
	flagPing := flag.String("ping", "", "enable latency probes for the specified host")
	flagWidth := flag.Int("width", 0, "fixed output width for --tiny/--format (status bars)")
	flagResetHistory := flag.Bool("reset-history", false, "clear persisted history, then exit")
	flagVersion := flag.Bool("version", false, "print version and exit")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "flow - See your network breathe.\n\n")
		fmt.Fprintf(os.Stderr, "Usage:\n  flow [flags]\n\nFlags:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if *flagVersion {
		fmt.Println("flow", buildVersion())
		return
	}

	if *flagResetHistory {
		if err := history.Reset(); err != nil {
			fmt.Fprintf(os.Stderr, "flow: reset history: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("flow: history cleared")
		return
	}

	switch *flagView {
	case "", "hero", "compact", "mini", "tiny":
	default:
		fmt.Fprintf(os.Stderr, "flow: --view %q unknown; using configured view\n", *flagView)
		*flagView = ""
	}
	switch *flagWindow {
	case "", "1m", "5m", "15m", "1h", "24h":
	default:
		fmt.Fprintf(os.Stderr, "flow: --window %q unknown; using configured window\n", *flagWindow)
		*flagWindow = ""
	}
	if *flagWidth < 0 {
		fmt.Fprintf(os.Stderr, "flow: --width %d invalid; ignoring\n", *flagWidth)
		*flagWidth = 0
	} else if *flagWidth > 10000 {
		fmt.Fprintf(os.Stderr, "flow: --width %d too large; using 10000\n", *flagWidth)
		*flagWidth = 10000
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "flow: config error: %v\n", err)

	}

	for _, w := range cfg.Warnings() {
		fmt.Fprintf(os.Stderr, "flow: config: %s\n", w)
	}

	persistCfg := cfg

	if *flagIface != "" {
		cfg.Interface = *flagIface
	}
	if *flagRefresh != 0 {

		switch {
		case *flagRefresh < 10*time.Millisecond:
			fmt.Fprintf(os.Stderr, "flow: --refresh %s too small; using 10ms\n", *flagRefresh)
			*flagRefresh = 10 * time.Millisecond
		case *flagRefresh > time.Minute:
			fmt.Fprintf(os.Stderr, "flow: --refresh %s too large; using 1m\n", *flagRefresh)
			*flagRefresh = time.Minute
		}
		cfg.Refresh = config.NewDuration(*flagRefresh)
	}
	if *flagNoColor {
		cfg.NoColor = true
	}
	if cfg.NoColor {
		_ = os.Setenv("NO_COLOR", "1")
	}
	if *flagBits {
		cfg.Bits = true
	}
	if *flagPing != "" {
		cfg.PingTarget = *flagPing
		cfg.Latency.Targets = nil
		cfg.Latency.Enabled = true
	}
	if *flagNoAnim {
		cfg.NoAnim = true
	}

	col := collector.New(cfg.Interface)

	refresh := cfg.RefreshDuration()
	smp := sampler.New(col, refresh)

	if *flagTheme != "" {
		if !theme.IsKnownTheme(*flagTheme) {
			fmt.Fprintf(os.Stderr, "flow: --theme %q unknown; using %s\n", *flagTheme, cfg.Theme)
		} else {
			cfg.Theme = *flagTheme
			theme.SetTheme(*flagTheme)
		}
	}

	if *flagFormat != "" {
		runFormat(smp, *flagFormat, *flagJSONStream, *flagWidth, cfg.Bits, refresh, cfg.HistoryEnabled())
		return
	}

	if *flagJSONStream {
		runJSONStream(smp, cfg.Bits, refresh)
		return
	}

	if *flagJSON || *flagOnce {
		runOnce(smp, *flagJSON, cfg.Bits, refresh)
		return
	}

	if *flagTiny {
		runTiny(smp, cfg.Bits, *flagWidth, refresh)
		return
	}

	if !isTTY(os.Stdout) {
		runTiny(smp, cfg.Bits, *flagWidth, refresh)
		return
	}

	ifaces, err := collector.Interfaces()
	if err != nil {
		ifaces = []string{cfg.Interface}
	}

	var forced ui.ViewMode

	view := *flagView
	if view == "" {
		switch {
		case *flagMini:
			view = "mini"
		case *flagCompact:
			view = "compact"
		default:
			view = cfg.UI.View
		}
	}
	switch view {
	case "hero":
		forced = ui.ViewHero
	case "compact":
		forced = ui.ViewCompact
	case "mini":
		forced = ui.ViewMini
	case "tiny":
		runTiny(smp, cfg.Bits, *flagWidth, refresh)
		return
	default:
		forced = ui.ViewHero
	}

	ctx, cancel := context.WithCancel(context.Background())
	go smp.Run(ctx)

	initialIface := cfg.Interface
	if initialIface == "" {
		initialIface = "auto"
	}

	ui.SetVersion(buildVersion())

	model := ui.New(cfg, smp, ifaces, initialIface, cancel, forced)
	model = model.WithPersistConfig(persistCfg)
	if *flagWindow != "" {
		switch *flagWindow {
		case "1m", "5m", "15m", "1h", "24h":
			model = model.WithWindow(*flagWindow)
		default:
			fmt.Fprintf(os.Stderr, "flow: --window %q unknown; using %s\n", *flagWindow, cfg.Graph.Window)
		}
	}

	model = model.WithAltScreen(forced == ui.ViewHero)
	var opts []tea.ProgramOption
	if cfg.NoColor {
		opts = append(opts, tea.WithColorProfile(colorprofile.ASCII))
	}
	p := tea.NewProgram(model, opts...)
	m, err := p.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "flow: %v\n", err)
		os.Exit(1)
	}
	if finalModel, ok := m.(ui.Model); ok && finalModel.Err() != nil {
		fmt.Fprintf(os.Stderr, "flow: %v\n", finalModel.Err())
		os.Exit(1)
	}
}

func runTiny(smp *sampler.Sampler, bits bool, width int, refresh time.Duration) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go smp.Run(ctx)

	timeout := sampleTimeout(refresh)
	if _, err := awaitSample(smp, timeout); err != nil {
		fatalSample(err)
	}
	s, err := awaitSample(smp, timeout)
	if err != nil {
		fatalSample(err)
	}
	cancel()

	down := ui.FormatBpsExt(s.DownBps, ui.UnitAuto, bits)
	up := ui.FormatBpsExt(s.UpBps, ui.UnitAuto, bits)

	line := fmt.Sprintf("↓ %s · ↑ %s", down, up)
	if width > 0 {
		line = format.PadToWidth(line, width)
	}
	if _, err := fmt.Fprintln(os.Stdout, line); err != nil {
		fatalSample(fmt.Errorf("write output: %w", err))
	}
}

func runOnce(smp *sampler.Sampler, asJSON bool, bits bool, refresh time.Duration) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go smp.Run(ctx)

	timeout := sampleTimeout(refresh)
	s1, err := awaitSample(smp, timeout)
	if err != nil {
		fatalSample(err)
	}
	s, err := awaitSample(smp, timeout)
	if err != nil {
		fatalSample(err)
	}
	cancel()

	tr := history.NewTracker()
	tr.RecordBytesFor(s1.Interface, s1.DownBps, s1.UpBps, s1.DownTotal, s1.UpTotal)
	tr.RecordBytesFor(s.Interface, s.DownBps, s.UpBps,
		cumulativeDelta(s.DownTotal, s1.DownTotal),
		cumulativeDelta(s.UpTotal, s1.UpTotal))

	if asJSON {
		down := ui.FormatBpsExt(s.DownBps, ui.UnitAuto, bits)
		up := ui.FormatBpsExt(s.UpBps, ui.UnitAuto, bits)
		out := map[string]interface{}{
			"status":    "ok",
			"timestamp": s.At.UTC().Format(time.RFC3339Nano),
			"interface": s.Interface,

			"download_bps":              s.DownBps,
			"upload_bps":                s.UpBps,
			"download_bytes_per_second": s.DownBps,
			"upload_bytes_per_second":   s.UpBps,
			"download_human":            down,
			"upload_human":              up,
			"peak_down_bps":             tr.PeakDown,
			"peak_up_bps":               tr.PeakUp,
			"unit_display":              autoUnitExt(math.Max(s.DownBps, s.UpBps), bits),
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(out); err != nil {
			fatalSample(fmt.Errorf("write JSON: %w", err))
		}
		return
	}

	if _, err := fmt.Fprintf(os.Stdout, "%s %s\n",
		ui.FormatBpsExt(s.DownBps, ui.UnitAuto, bits),
		ui.FormatBpsExt(s.UpBps, ui.UnitAuto, bits),
	); err != nil {
		fatalSample(fmt.Errorf("write output: %w", err))
	}
}

func runJSONStream(smp *sampler.Sampler, bits bool, refresh time.Duration) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go smp.Run(ctx)

	enc := json.NewEncoder(os.Stdout)
	s1, err := awaitSample(smp, sampleTimeout(refresh))
	if err != nil {
		fatalSample(err)
	}

	tr := history.NewTracker()
	tr.RecordBytesFor(s1.Interface, s1.DownBps, s1.UpBps, s1.DownTotal, s1.UpTotal)
	prevDown, prevUp := s1.DownTotal, s1.UpTotal
	for s := range smp.Out {
		if s.Err != nil {
			fmt.Fprintf(os.Stderr, "flow: transient read error: %v\n", s.Err)
			continue
		}
		tr.RecordBytesFor(s.Interface, s.DownBps, s.UpBps,
			cumulativeDelta(s.DownTotal, prevDown),
			cumulativeDelta(s.UpTotal, prevUp))
		prevDown, prevUp = s.DownTotal, s.UpTotal
		if err := enc.Encode(map[string]interface{}{
			"status":                    "ok",
			"timestamp":                 s.At.UTC().Format(time.RFC3339Nano),
			"interface":                 s.Interface,
			"download_bps":              s.DownBps,
			"upload_bps":                s.UpBps,
			"download_bytes_per_second": s.DownBps,
			"upload_bytes_per_second":   s.UpBps,
			"download_human":            ui.FormatBpsExt(s.DownBps, ui.UnitAuto, bits),
			"upload_human":              ui.FormatBpsExt(s.UpBps, ui.UnitAuto, bits),
			"peak_down_bps":             tr.PeakDown,
			"peak_up_bps":               tr.PeakUp,
			"unit_display":              autoUnitExt(math.Max(s.DownBps, s.UpBps), bits),
		}); err != nil {
			fatalSample(fmt.Errorf("write JSON stream: %w", err))
		}
	}
}

func isTTY(f *os.File) bool {
	return xterm.IsTerminal(f.Fd())
}

const startupTimeout = 3 * time.Second

func sampleTimeout(refresh time.Duration) time.Duration {
	if d := 4*refresh + time.Second; d > startupTimeout {
		return d
	}
	return startupTimeout
}

func awaitSample(smp *sampler.Sampler, timeout time.Duration) (sampler.Sample, error) {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	var lastErr error
	for {
		select {
		case s, ok := <-smp.Out:
			if !ok {
				return sampler.Sample{}, fmt.Errorf("sampler stopped before a sample was available")
			}
			if s.Err == nil {
				return s, nil
			}
			lastErr = s.Err
		case <-timer.C:
			if lastErr != nil {
				return sampler.Sample{}, fmt.Errorf("no readable network sample after %s: %w", timeout, lastErr)
			}
			return sampler.Sample{}, fmt.Errorf("no network sample after %s", timeout)
		}
	}
}

func fatalSample(err error) {
	fmt.Fprintf(os.Stderr, "flow: %v\n", err)
	os.Exit(1)
}

func cumulativeDelta(current, previous uint64) uint64 {
	if current < previous {
		return current
	}
	return current - previous
}

func todayTotals(enabled bool) (float64, float64) {
	if !enabled {
		return 0, 0
	}
	tr := history.NewTracker()
	_ = tr.Load()
	return tr.TodayDown, tr.TodayUp
}

func autoUnitExt(bps float64, bits bool) string {
	if bits {
		bps = bps * 8
		switch {
		case bps >= 1_073_741_824:
			return "Gb/s"
		case bps >= 1_048_576:
			return "Mb/s"
		case bps >= 1024:
			return "Kb/s"
		default:
			return "b/s"
		}
	}
	switch {
	case bps >= 1_073_741_824:
		return "GB/s"
	case bps >= 1_048_576:
		return "MB/s"
	case bps >= 1024:
		return "KB/s"
	default:
		return "B/s"
	}
}

func runFormat(smp *sampler.Sampler, tmplStr string, stream bool, width int, bits bool, refresh time.Duration, storageEnabled bool) {

	tmpl, err := format.Compile(tmplStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "flow: template error: %v\n", err)
		os.Exit(2)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go smp.Run(ctx)

	timeout := sampleTimeout(refresh)
	s1, err := awaitSample(smp, timeout)
	if err != nil {
		fatalSample(err)
	}
	tr := history.NewTracker()
	tr.RecordBytesFor(s1.Interface, s1.DownBps, s1.UpBps, s1.DownTotal, s1.UpTotal)
	prevDown, prevUp := s1.DownTotal, s1.UpTotal

	todayDown, todayUp := todayTotals(storageEnabled)

	recentDown := make([]float64, 0, 60)

	emit := func(s sampler.Sample) {
		tr.RecordBytesFor(s.Interface, s.DownBps, s.UpBps,
			cumulativeDelta(s.DownTotal, prevDown),
			cumulativeDelta(s.UpTotal, prevUp))
		prevDown, prevUp = s.DownTotal, s.UpTotal
		recentDown = append(recentDown, s.DownBps)
		if len(recentDown) > 60 {
			recentDown = recentDown[len(recentDown)-60:]
		}
		data := format.Data{
			Iface:       s.Interface,
			DownBps:     s.DownBps,
			UpBps:       s.UpBps,
			Down:        ui.FormatBpsExt(s.DownBps, ui.UnitAuto, bits),
			Up:          ui.FormatBpsExt(s.UpBps, ui.UnitAuto, bits),
			PeakDownBps: tr.PeakDown,
			PeakUpBps:   tr.PeakUp,
			TodayDown:   format.Bytes(todayDown),
			TodayUp:     format.Bytes(todayUp),
			DownSamples: recentDown,
			Time:        s.At.UTC().Format(time.RFC3339Nano),
		}
		out, err := format.Render(tmpl, data)
		if err != nil {
			fmt.Fprintf(os.Stderr, "flow: template error: %v\n", err)
			os.Exit(2)
		}
		if width > 0 {
			out = format.PadToWidth(out, width)
		}
		if _, err := fmt.Fprintln(os.Stdout, out); err != nil {
			fatalSample(fmt.Errorf("write output: %w", err))
		}
	}

	if !stream {

		s, err := awaitSample(smp, timeout)
		if err != nil {
			fatalSample(err)
		}
		emit(s)
		return
	}

	for s := range smp.Out {
		if s.Err != nil {
			fmt.Fprintf(os.Stderr, "flow: transient read error: %v\n", s.Err)
			continue
		}
		emit(s)
	}
}
