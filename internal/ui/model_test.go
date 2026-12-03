package ui

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/programmersd21/flow/internal/config"
	"github.com/programmersd21/flow/internal/processes"
	"github.com/programmersd21/flow/internal/sampler"
)

func TestFormatBpsExt(t *testing.T) {
	tests := []struct {
		bps      float64
		unit     UnitMode
		bits     bool
		expected string
	}{
		{0, UnitAuto, false, "0 B/s"},
		{0, UnitAuto, true, "0 b/s"},
		{1024, UnitAuto, false, "1 KB/s"},
		{1024, UnitAuto, true, "8 Kb/s"},
		{1048576, UnitAuto, false, "1.0 MB/s"},
		{1048576, UnitAuto, true, "8.0 Mb/s"},
		{1073741824, UnitAuto, false, "1.00 GB/s"},
		{1073741824, UnitAuto, true, "8.00 Gb/s"},
		{1024, UnitKB, false, "1.0 KB/s"},
		{1024, UnitKB, true, "8.0 Kb/s"},
		{500, UnitAuto, false, "500 B/s"},
		{500, UnitAuto, true, "4 Kb/s"},
		{0.5, UnitAuto, false, "0 B/s"},
		{1.5, UnitAuto, false, "2 B/s"},
		{-100, UnitAuto, false, "0 B/s"},
		{100 * 1024 * 1024, UnitMB, false, "100.0 MB/s"},
		{100 * 1024 * 1024 * 1024, UnitGB, false, "100.000 GB/s"},
		{1024, UnitKB, false, "1.0 KB/s"},
	}

	for _, tt := range tests {
		actual := FormatBpsExt(tt.bps, tt.unit, tt.bits)
		if actual != tt.expected {
			t.Errorf("FormatBpsExt(%f, %v, %v) = %q; expected %q", tt.bps, tt.unit, tt.bits, actual, tt.expected)
		}
	}
}

func TestFormatBpsExt_EdgeCases(t *testing.T) {
	if got := FormatBpsExt(math.NaN(), UnitAuto, false); got != "0 B/s" {
		t.Errorf("FormatBpsExt(NaN) = %q; want '0 B/s'", got)
	}
	if got := FormatBpsExt(math.Inf(1), UnitAuto, false); got != "0 B/s" {
		t.Errorf("FormatBpsExt(+Inf) = %q; want '0 B/s'", got)
	}
	if got := FormatBpsExt(math.Inf(-1), UnitAuto, false); got != "0 B/s" {
		t.Errorf("FormatBpsExt(-Inf) = %q; want '0 B/s'", got)
	}
}

func TestFormatBpsFixedWidth(t *testing.T) {
	tests := []struct {
		bps  float64
		unit UnitMode
		bits bool
	}{
		{0, UnitAuto, false},
		{50, UnitAuto, true},
		{1024, UnitAuto, false},
		{12345, UnitAuto, true},
		{1000000, UnitAuto, false},
		{100000000, UnitAuto, true},
	}

	for _, tt := range tests {
		actual := FormatBpsFixedWidth(tt.bps, tt.unit, tt.bits)
		if len(actual) != 10 {
			t.Errorf("FormatBpsFixedWidth(%f, %v, %v) length = %d (%q); expected 10", tt.bps, tt.unit, tt.bits, len(actual), actual)
		}
		if tt.bits {
			if !strings.HasSuffix(actual, "b/s") && !strings.HasSuffix(actual, "Kb/s") && !strings.HasSuffix(actual, "Mb/s") && !strings.HasSuffix(actual, "Gb/s") {
				t.Errorf("FormatBpsFixedWidth(%f, %v, true) = %q does not end with bits unit", tt.bps, tt.unit, actual)
			}
		} else {
			if !strings.HasSuffix(actual, "B/s") && !strings.HasSuffix(actual, "KB/s") && !strings.HasSuffix(actual, "MB/s") && !strings.HasSuffix(actual, "GB/s") {
				t.Errorf("FormatBpsFixedWidth(%f, %v, false) = %q does not end with bytes unit", tt.bps, tt.unit, actual)
			}
		}
	}
}

func TestFormatBps_UnitModes(t *testing.T) {
	bps := float64(5 * 1024 * 1024) // 5 MB/s
	if got := FormatBps(bps, UnitKB); got != "5120.0 KB/s" {
		t.Errorf("FormatBps(5MB, KB) = %q; expected 5120.0 KB/s", got)
	}
	if got := FormatBps(bps, UnitMB); got != "5.0 MB/s" {
		t.Errorf("FormatBps(5MB, MB) = %q; expected 5.0 MB/s", got)
	}
	if got := FormatBps(bps, UnitGB); got != "0.005 GB/s" {
		t.Errorf("FormatBps(5MB, GB) = %q; expected 0.005 GB/s", got)
	}
}

func TestFormatBps_Precision(t *testing.T) {
	bps := 1.5 * 1024 * 1024 * 1024
	got := FormatBps(bps, UnitGB)
	if !strings.Contains(got, "1.500") {
		t.Errorf("FormatBps(1.5GB, GB) = %q; expected 1.500 GB/s", got)
	}
}

func TestHelpOverlayKeyFlow(t *testing.T) {
	m := newTestModel(t, 80, 24)
	m.keys = DefaultKeyMap()

	press := func(key string) Model {
		var msg tea.KeyMsg
		switch key {
		case "?":
			msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}}
		case "q":
			msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}}
		case "m":
			msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}}
		case "esc":
			msg = tea.KeyMsg{Type: tea.KeyEsc}
		default:
			t.Fatalf("unknown key %q", key)
		}
		nm, _ := m.Update(msg)
		return nm.(Model)
	}

	m = press("?")
	if !m.over.help {
		t.Fatal("? should open the help overlay")
	}
	m = press("m")
	if m.viewMode != ViewHero {
		t.Errorf("help overlay must swallow 'm'; viewMode = %v", m.viewMode)
	}
	if !m.over.help {
		t.Error("'m' should not close the help overlay")
	}
	m = press("q")
	if m.over.help {
		t.Error("'q' should close the help overlay, not quit")
	}
	m = press("?")
	m = press("esc")
	if m.over.help {
		t.Error("esc should close the help overlay")
	}
	m = press("?")
	if !m.over.help {
		t.Fatal("? should reopen the help overlay")
	}
	m = press("?")
	if m.over.help {
		t.Error("? should toggle the help overlay closed")
	}
}

func TestChromeToggleWorksOnDashboardAndOverlays(t *testing.T) {
	m := newTestModel(t, 100, 30)
	m.keys = DefaultKeyMap()
	pressH := func() {
		t.Helper()
		next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})
		m = next.(Model)
	}
	pressH()
	if !m.hideChrome {
		t.Fatal("h should hide screen chrome")
	}
	if strings.Contains(stripANSI(m.View()), "q quit") {
		t.Fatal("hidden chrome should remove the dashboard key footer")
	}
	m.over.help = true
	if strings.Contains(stripANSI(m.View()), "keyboard shortcuts") {
		t.Fatal("hidden chrome should remove overlay title")
	}
	pressH()
	if m.hideChrome {
		t.Fatal("h should restore chrome while an overlay is open")
	}
	if !strings.Contains(stripANSI(m.View()), "keyboard shortcuts") {
		t.Fatal("restored chrome should show overlay title")
	}
}

func TestDisplayModeShortcutsExposeAllDashboardModes(t *testing.T) {
	m := newTestModel(t, 100, 30)
	m.keys = DefaultKeyMap()
	press := func(key string) {
		t.Helper()
		msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
		next, _ := m.Update(msg)
		m = next.(Model)
	}

	press("m")
	if m.viewMode != ViewCompact {
		t.Fatalf("first m selected mode %v, want compact", m.viewMode)
	}
	press("m")
	if m.viewMode != ViewMini {
		t.Fatalf("second m selected mode %v, want mini", m.viewMode)
	}
	press("m")
	if m.viewMode != ViewHero {
		t.Fatalf("third m selected mode %v, want hero", m.viewMode)
	}
	for _, tc := range []struct {
		key  string
		mode ViewMode
	}{{"1", ViewHero}, {"2", ViewCompact}, {"3", ViewMini}} {
		press(tc.key)
		if m.viewMode != tc.mode {
			t.Errorf("key %s selected mode %v, want %v", tc.key, m.viewMode, tc.mode)
		}
	}
	if got := nextDisplayMode(ViewTiny); got != ViewHero {
		t.Errorf("cycling from tiny mode = %v, want hero", got)
	}
}

func TestModalViewsKeepKeyboardFocus(t *testing.T) {
	for _, overlay := range []string{"processes", "interface"} {
		t.Run(overlay, func(t *testing.T) {
			m := newTestModel(t, 100, 30)
			m.keys = DefaultKeyMap()
			if overlay == "processes" {
				m.over.processes = true
			} else {
				m.over.iface = true
			}
			next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
			m = next.(Model)
			if m.viewMode != ViewHero {
				t.Errorf("mode changed behind overlay: %v", m.viewMode)
			}
			if overlay == "processes" && !m.over.processes {
				t.Error("process overlay closed on a non-close key")
			}
			if overlay == "interface" && !m.over.iface {
				t.Error("interface overlay closed on a non-close key")
			}
			next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
			m = next.(Model)
			if m.over.processes || m.over.iface {
				t.Error("esc did not close modal overlay")
			}
		})
	}
}

func TestThemePickerQCancelsInsteadOfQuitting(t *testing.T) {
	m := newTestModel(t, 80, 24)
	m.keys = DefaultKeyMap()
	m.over.themes = true
	m.over.themeBefore = "default"
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	m = next.(Model)
	if m.over.themes {
		t.Fatal("q should close the theme picker")
	}
	if cmd != nil {
		t.Fatal("q in the theme picker should cancel, not issue a quit command")
	}
}

func TestCtrlCQuitsFromModalOverlays(t *testing.T) {
	for _, overlay := range []string{"help", "themes", "processes", "interface"} {
		t.Run(overlay, func(t *testing.T) {
			m := newTestModel(t, 80, 24)
			m.keys = DefaultKeyMap()
			m.tracker = nil
			switch overlay {
			case "help":
				m.over.help = true
			case "themes":
				m.over.themes = true
			case "processes":
				m.over.processes = true
			case "interface":
				m.over.iface = true
			}
			_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
			if cmd == nil {
				t.Fatal("Ctrl+C should quit from an overlay")
			}
			if _, ok := cmd().(tea.QuitMsg); !ok {
				t.Fatal("Ctrl+C command did not produce QuitMsg")
			}
		})
	}
}

func TestSamplingErrorKeepsDashboardAliveAndClearsOnRecovery(t *testing.T) {
	m := newTestModel(t, 100, 30)
	boom := errors.New("temporary read failure")
	next, cmd := m.Update(sampleMsg{Sample: sampler.Sample{Err: boom}})
	m = next.(Model)
	if m.err == nil || cmd == nil {
		t.Fatalf("transient error should be retained and sampling re-armed; err=%v cmd=%v", m.err, cmd)
	}
	if m.over.toast == "" {
		t.Fatal("transient error should be visible to the user")
	}

	next, _ = m.Update(sampleMsg{Sample: sampler.Sample{
		Interface: "wlan0",
		DownBps:   10,
		UpBps:     5,
		Interval:  0.1,
	}})
	m = next.(Model)
	if m.err != nil {
		t.Errorf("error after a successful sample = %v, want nil", m.err)
	}
}

func TestPeakPulseFiresAfterReset(t *testing.T) {
	m := newTestModel(t, 80, 24)
	// Reset peaks to 0
	m.tracker.PeakDown = 0
	m.tracker.PeakUp = 0
	m.rates.downPulse = 0

	// Deliver a positive sample; because PeakDown was 0, it must trigger a pulse
	// (previously the `> 0` guard swallowed it).
	sm := sampleMsg{Sample: sampler.Sample{DownBps: 5_000_000, UpBps: 1_000_000, Interface: "eth0", Interval: 1.0}}
	nm, _ := m.Update(sm)
	newModel := nm.(Model)

	if newModel.rates.downPulse <= 0 {
		t.Errorf("downPulse = %v after peak from zero; want > 0 (pulse triggered)", newModel.rates.downPulse)
	}
}

func TestLatencyProbesAreDisabledByDefault(t *testing.T) {
	m := newTestModel(t, 80, 24)
	if target := m.pingTarget(); target != "" {
		t.Fatalf("default ping target = %q, want empty", target)
	}
	if m.quickPing() != nil {
		t.Fatal("quickPing should be disabled without an explicit target")
	}
	if m.pingTick() != nil {
		t.Fatal("pingTick should be disabled without an explicit target")
	}
	m.cfg.PingTarget = "example.com"
	if m.pingTarget() != "example.com" || m.quickPing() == nil || m.pingTick() == nil {
		t.Fatal("an explicitly configured target should enable latency probes")
	}
}

func TestModelAccountsBytesFromCumulativeCounters(t *testing.T) {
	m := newTestModel(t, 80, 24)
	m.tracker.TodayDown, m.tracker.TodayUp = 0, 0

	// The displayed rates and window length would imply 4 MB / 2 MB. Actual
	// counter deltas are 100 / 50 bytes: the totals must follow the counters.
	send := func(totalDown, totalUp uint64) {
		t.Helper()
		next, _ := m.Update(sampleMsg{Sample: sampler.Sample{
			Interface: "wlan0",
			DownBps:   1_000_000,
			UpBps:     500_000,
			Interval:  4,
			DownTotal: totalDown,
			UpTotal:   totalUp,
		}})
		m = next.(Model)
	}

	send(100, 50)
	if m.tracker.TodayDown != 100 || m.tracker.TodayUp != 50 {
		t.Fatalf("first totals = %v/%v, want 100/50", m.tracker.TodayDown, m.tracker.TodayUp)
	}
	send(300, 150)
	if m.tracker.TodayDown != 300 || m.tracker.TodayUp != 150 {
		t.Fatalf("second totals = %v/%v, want 300/150", m.tracker.TodayDown, m.tracker.TodayUp)
	}

	// A pause freezes the display, not the accounting.
	m.paused = true
	displayDown := m.rates.dispDown
	send(800, 400)
	if m.tracker.TodayDown != 800 || m.tracker.TodayUp != 400 {
		t.Fatalf("paused totals = %v/%v, want 800/400", m.tracker.TodayDown, m.tracker.TodayUp)
	}
	if m.rates.dispDown != displayDown {
		t.Fatal("paused sample changed the displayed rate")
	}

	// A sampler restart resets the cumulative counters: treat the new total
	// as bytes since the reset instead of subtracting a stale larger value.
	m.paused = false
	send(25, 10)
	if m.tracker.TodayDown != 825 || m.tracker.TodayUp != 410 {
		t.Fatalf("totals after counter reset = %v/%v, want 825/410", m.tracker.TodayDown, m.tracker.TodayUp)
	}
}

func TestSampleFromReplacedSamplerIsIgnored(t *testing.T) {
	m := newTestModel(t, 80, 24)
	m.samplerGen = 3
	m.tracker.TodayDown, m.tracker.TodayUp = 0, 0
	next, cmd := m.Update(sampleMsg{Sample: sampler.Sample{DownTotal: 999, UpTotal: 999}, gen: 2})
	m = next.(Model)
	if m.tracker.TodayDown != 0 || m.tracker.TodayUp != 0 {
		t.Fatalf("stale sample changed totals: %v/%v", m.tracker.TodayDown, m.tracker.TodayUp)
	}
	if cmd == nil {
		t.Fatal("stale sample must re-arm the current sampler")
	}
}

func TestInterfaceCycleStartsAtCurrentInterface(t *testing.T) {
	m := newTestModel(t, 80, 24)
	m.keys = DefaultKeyMap()
	all := []string{"lo", "eth0", "wlan0"}
	m.iface = newIfaceState(all, "lo")
	m.samplerCtx = func() {}

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = next.(Model)
	if m.iface.name != "eth0" {
		t.Fatalf("first i press selected %q, want eth0", m.iface.name)
	}

	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = next.(Model)
	if m.iface.name != "wlan0" {
		t.Fatalf("second i press selected %q, want wlan0", m.iface.name)
	}

	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = next.(Model)
	if m.iface.name != "lo" {
		t.Fatalf("third i press selected %q, want lo (wrap)", m.iface.name)
	}
}

func TestFailedPingIsReportedAsTimeout(t *testing.T) {
	m := newTestModel(t, 80, 24)
	m.cfg.Latency.Enabled = true
	m.cfg.Latency.Targets = []string{"1.1.1.1"}
	m.rates.pingLatency = 0

	next, _ := m.Update(pingMsg{ok: false})
	m = next.(Model)
	if !m.rates.pingFailed {
		t.Fatal("failed probe must set the failure state")
	}
	label := pingInlineLabel(m)
	if !strings.Contains(label, "timeout") || strings.Contains(label, "0ms") {
		t.Fatalf("failed probe rendered as %q, want timeout (not 0ms)", label)
	}
}

func TestSamplerRestartRearmsWait(t *testing.T) {
	m := newTestModel(t, 80, 24)
	m.samplerCtx = func() {}
	done := make(chan struct{})
	cmd := waitForSample(m.smp.Out, done, m.samplerGen)
	close(done)
	msg, ok := cmd().(sampleRestartMsg)
	if !ok || msg.gen != m.samplerGen {
		t.Fatalf("restart wait produced %T, want sampleRestartMsg", cmd())
	}
	next, cmd := m.Update(msg)
	m = next.(Model)
	if cmd == nil {
		t.Fatal("restart must re-arm sample waiting")
	}

	m.keys = DefaultKeyMap()
	m.samplerCtx = func() {}
	next, keyCmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'-'}})
	if keyCmd != nil {
		t.Fatal("refresh change must not start a second concurrent sample wait")
	}
	_ = next
}

func TestSettingsMenuTogglesAndPersists(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FLOW_CONFIG", filepath.Join(dir, "config.toml"))

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	m := newTestModel(t, 100, 30)
	m.keys = DefaultKeyMap()
	m.cfg = cfg

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	m = next.(Model)
	if !m.over.settings {
		t.Fatal("o did not open settings")
	}

	// First item is big-digit shading, default off.
	if m.cfg.DigitShadingEnabled() {
		t.Fatal("big-digit shading must default off")
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)
	if !m.cfg.DigitShadingEnabled() {
		t.Fatal("enter did not enable big-digit shading")
	}
	if _, err := os.Stat(m.cfg.Path()); err != nil {
		t.Fatalf("settings were not persisted: %v", err)
	}

	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = next.(Model)
	if m.over.settings {
		t.Fatal("esc did not close settings")
	}
}

func TestProcessOverlayScrollsWithJK(t *testing.T) {
	m := newTestModel(t, 100, 30)
	m.keys = DefaultKeyMap()
	m.over.processes = true
	for i := 0; i < 40; i++ {
		m.procs = append(m.procs, processes.Info{PID: i, Name: "p", Connections: 1})
	}
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = next.(Model)
	if m.over.procScroll != 1 {
		t.Fatalf("j did not scroll processes: %d", m.over.procScroll)
	}
	if !m.over.processes {
		t.Fatal("j closed the processes overlay")
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
	m = next.(Model)
	if m.over.procScroll != 0 {
		t.Fatalf("k did not scroll back: %d", m.over.procScroll)
	}
}
