package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"regexp"
	"runtime/debug"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/charmbracelet/colorprofile"

	"github.com/programmersd21/flow/internal/collector"
	"github.com/programmersd21/flow/internal/config"
	"github.com/programmersd21/flow/internal/format"
	"github.com/programmersd21/flow/internal/history"
	"github.com/programmersd21/flow/internal/sampler"
	"github.com/programmersd21/flow/internal/theme"
	"github.com/programmersd21/flow/internal/ui"
)

// version is injected at build time with
//
//	-ldflags "-X main.version=$(cat VERSION)"
//
// which is what Makefile and GoReleaser do. Other builds (notably
// "go install ...@latest", which applies no ldflags) fall back to the module
// version recorded in the binary, so --version cannot silently report a stale
// number that was hardcoded here.
var version = "dev"

// cleanSemver matches plain release versions, not pseudo-versions.
var cleanSemver = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

// buildVersion returns the version to display: the injected value when present,
// otherwise the module version from build info, otherwise "dev".
func buildVersion() string {
	if v := strings.TrimSpace(version); v != "" && v != "dev" {
		return v
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		// Only a real release tag is meaningful. Pseudo-versions from a local
		// build (v0.3.3-0.2026...+dirty) would be noise in a status bar.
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

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "flow: config error: %v\n", err)
		// Non-fatal: continue with defaults already populated.
	}
	// Surface load-time warnings (unknown keys, clamped values) so config
	// mistakes are visible instead of silently ignored.
	for _, w := range cfg.Warnings() {
		fmt.Fprintf(os.Stderr, "flow: config: %s\n", w)
	}
	// Snapshot the on-disk config before CLI overrides so a later in-app
	// save cannot persist one-off flags (--interface, --refresh, ...).
	persistCfg := cfg

	if *flagIface != "" {
		cfg.Interface = *flagIface
	}
	if *flagRefresh != 0 {
		// Apply the same bounds as the config file so a typo cannot flood
		// the sampler (or stall one-shot modes) with an absurd cadence.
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
		_ = os.Setenv("NO_COLOR", "1") // honoured by Lip Gloss automatically
	}
	if *flagBits {
		cfg.Bits = true
	}
	if *flagPing != "" {
		cfg.PingTarget = *flagPing
		cfg.Latency.Targets = nil // the flag wins over a configured target list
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
		runFormat(smp, *flagFormat, *flagJSONStream, *flagWidth, cfg.Bits)
		return
	}

	if *flagJSONStream {
		runJSONStream(smp, cfg.Bits)
		return
	}

	if *flagJSON || *flagOnce {
		runOnce(smp, *flagJSON, cfg.Bits)
		return
	}

	if *flagTiny {
		runTiny(smp, cfg.Bits, *flagWidth)
		return
	}

	// Non-TTY stdout (pipes, scripts): default to a single tiny line.
	if !isTTY(os.Stdout) {
		runTiny(smp, cfg.Bits, *flagWidth)
		return
	}

	ifaces, err := collector.Interfaces()
	if err != nil {
		ifaces = []string{cfg.Interface}
	}

	ctx, cancel := context.WithCancel(context.Background())
	go smp.Run(ctx)

	var forced ui.ViewMode
	// Precedence: --view, then --mini/--compact, then the configured view.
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
		runTiny(smp, cfg.Bits, *flagWidth)
		return
	default:
		fmt.Fprintf(os.Stderr, "flow: --view %q unknown; using hero\n", view)
		forced = ui.ViewHero
	}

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

	model = model.WithAltScreen(!*flagCompact && !*flagMini)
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

func runTiny(smp *sampler.Sampler, bits bool, width int) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go smp.Run(ctx)

	// The first sample establishes the counter baseline; the second carries a
	// real delta. Both must tolerate transient read errors.
	if _, err := awaitSample(smp, startupTimeout); err != nil {
		fatalSample(err)
	}
	s, err := awaitSample(smp, startupTimeout)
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
	fmt.Println(line)
}

func runOnce(smp *sampler.Sampler, asJSON bool, bits bool) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go smp.Run(ctx)

	s1, err := awaitSample(smp, startupTimeout)
	if err != nil {
		fatalSample(err)
	}
	s, err := awaitSample(smp, startupTimeout)
	if err != nil {
		fatalSample(err)
	}
	cancel()

	// Peaks are tracked over the samples this process actually observed.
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
			// download_bps/upload_bps are byte rates kept for v1.0.0
			// compatibility; the *_bytes_per_second fields state the unit
			// plainly. Both carry identical values.
			"download_bps":              s.DownBps,
			"upload_bps":                s.UpBps,
			"download_bytes_per_second": s.DownBps,
			"upload_bytes_per_second":   s.UpBps,
			"download_human":            down,
			"upload_human":              up,
			"peak_down_bps":             tr.PeakDown,
			"peak_up_bps":               tr.PeakUp,
			"unit_display":              autoUnitExt(s.DownBps, bits),
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(out); err != nil {
			fatalSample(fmt.Errorf("write JSON: %w", err))
		}
		return
	}

	fmt.Printf("%s %s\n",
		ui.FormatBpsExt(s.DownBps, ui.UnitAuto, bits),
		ui.FormatBpsExt(s.UpBps, ui.UnitAuto, bits),
	)
}

func runJSONStream(smp *sampler.Sampler, bits bool) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go smp.Run(ctx)

	enc := json.NewEncoder(os.Stdout)
	s1, err := awaitSample(smp, startupTimeout)
	if err != nil {
		fatalSample(err)
	}
	// Peaks are the highest rates observed since the stream started.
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
			"unit_display":              autoUnitExt(s.DownBps, bits),
		}); err != nil {
			fmt.Fprintf(os.Stderr, "flow: stopping JSON stream: %v\n", err)
			return
		}
	}
}

// isTTY reports whether the file is a character device (terminal).
func isTTY(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

// startupTimeout bounds how long one-shot modes wait for a readable sample.
// The sampler retries transient read errors; a permanent fault must produce a
// useful diagnostic instead of hanging or exiting on the first error sample.
const startupTimeout = 3 * time.Second

// awaitSample waits for the first non-error sample within timeout.
func awaitSample(smp *sampler.Sampler, timeout time.Duration) (sampler.Sample, error) {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	var lastErr error
	for {
		select {
		case s := <-smp.Out:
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

// cumulativeDelta handles a sampler restart: its counters begin again at zero.
func cumulativeDelta(current, previous uint64) uint64 {
	if current < previous {
		return current
	}
	return current - previous
}

// todayTotals loads persisted today totals. Missing file means zeros, never an error.
func todayTotals() (float64, float64) {
	tr := history.NewTracker()
	_ = tr.Load() // fresh day or missing file: zeros are correct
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

func runFormat(smp *sampler.Sampler, tmplStr string, stream bool, width int, bits bool) {
	// Compile before sampling: a bad template is a usage error and should fail
	// immediately, not after the first sample.
	tmpl, err := format.Compile(tmplStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "flow: template error: %v\n", err)
		os.Exit(2)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go smp.Run(ctx)

	s1, err := awaitSample(smp, startupTimeout)
	if err != nil {
		fatalSample(err)
	}
	tr := history.NewTracker()
	tr.RecordBytesFor(s1.Interface, s1.DownBps, s1.UpBps, s1.DownTotal, s1.UpTotal)
	prevDown, prevUp := s1.DownTotal, s1.UpTotal

	// Today totals are read once: they only change when this process writes
	// them, which format mode never does.
	todayDown, todayUp := todayTotals()

	// recentDown feeds {{spark .DownSamples}}; it mirrors the sample stream
	// rather than the full history so streaming stays allocation-light.
	recentDown := make([]float64, 0, 60)

	for s := range smp.Out {
		if s.Err != nil {
			fmt.Fprintf(os.Stderr, "flow: transient read error: %v\n", s.Err)
			continue
		}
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
		fmt.Println(out)
		if !stream {
			return
		}
	}
}
