package ui

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/programmersd21/flow/internal/collector"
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

func TestFormatBpsExt_UnitModes(t *testing.T) {
	bps := float64(5 * 1024 * 1024) // 5 MB/s
	if got := FormatBpsExt(bps, UnitKB, false); got != "5120.0 KB/s" {
		t.Errorf("FormatBpsExt(5MB, KB) = %q; expected 5120.0 KB/s", got)
	}
	if got := FormatBpsExt(bps, UnitMB, false); got != "5.0 MB/s" {
		t.Errorf("FormatBpsExt(5MB, MB) = %q; expected 5.0 MB/s", got)
	}
	if got := FormatBpsExt(bps, UnitGB, false); got != "0.005 GB/s" {
		t.Errorf("FormatBpsExt(5MB, GB) = %q; expected 0.005 GB/s", got)
	}
}

func TestFormatBpsExt_Precision(t *testing.T) {
	bps := 1.5 * 1024 * 1024 * 1024
	got := FormatBpsExt(bps, UnitGB, false)
	if !strings.Contains(got, "1.500") {
		t.Errorf("FormatBpsExt(1.5GB, GB) = %q; expected 1.500 GB/s", got)
	}
}

func TestHelpOverlayKeyFlow(t *testing.T) {
	m := newTestModel(t, 80, 24)
	m.keys = DefaultKeyMap()

	press := func(key string) Model {
		var msg tea.KeyMsg
		switch key {
		case "?":
			msg = tea.KeyPressMsg{Text: "?", Code: '?'}
		case "q":
			msg = tea.KeyPressMsg{Text: "q", Code: 'q'}
		case "m":
			msg = tea.KeyPressMsg{Text: "m", Code: 'm'}
		case "esc":
			msg = tea.KeyPressMsg{Code: tea.KeyEsc}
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
		next, _ := m.Update(tea.KeyPressMsg{Text: "h", Code: 'h'})
		m = next.(Model)
	}
	pressH()
	if !m.hideChrome {
		t.Fatal("h should hide screen chrome")
	}
	if strings.Contains(stripANSI(m.View().Content), "q quit") {
		t.Fatal("hidden chrome should remove the dashboard key footer")
	}
	m.over.help = true
	if strings.Contains(stripANSI(m.View().Content), "keyboard shortcuts") {
		t.Fatal("hidden chrome should remove overlay title")
	}
	pressH()
	if m.hideChrome {
		t.Fatal("h should restore chrome while an overlay is open")
	}
	if !strings.Contains(stripANSI(m.View().Content), "keyboard shortcuts") {
		t.Fatal("restored chrome should show overlay title")
	}
}

func TestDisplayModeShortcutsExposeAllDashboardModes(t *testing.T) {
	m := newTestModel(t, 100, 30)
	m.keys = DefaultKeyMap()
	press := func(key string) {
		t.Helper()
		msg := tea.KeyPressMsg{Text: string(key), Code: rune(key[0])}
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
			next, _ := m.Update(tea.KeyPressMsg{Text: "2", Code: '2'})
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
			next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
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
	next, cmd := m.Update(tea.KeyPressMsg{Text: "q", Code: 'q'})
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
			_, cmd := m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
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
	sm := sampleMsg{Sample: sampler.Sample{DownBps: 5_000_000, UpBps: 1_000_000, Interface: "eth0"}}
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

	next, _ := m.Update(tea.KeyPressMsg{Text: "i", Code: 'i'})
	m = next.(Model)
	if m.iface.name != "eth0" {
		t.Fatalf("first i press selected %q, want eth0", m.iface.name)
	}

	next, _ = m.Update(tea.KeyPressMsg{Text: "i", Code: 'i'})
	m = next.(Model)
	if m.iface.name != "wlan0" {
		t.Fatalf("second i press selected %q, want wlan0", m.iface.name)
	}

	next, _ = m.Update(tea.KeyPressMsg{Text: "i", Code: 'i'})
	m = next.(Model)
	if m.iface.name != "lo" {
		t.Fatalf("third i press selected %q, want lo (wrap)", m.iface.name)
	}
}

func TestInterfaceCycleDoesNotSkipFirstWhenNameUnlisted(t *testing.T) {
	m := newTestModel(t, 80, 24)
	m.keys = DefaultKeyMap()
	// "auto" is not a real interface name; cycling must start at all[0].
	m.iface = newIfaceState([]string{"eth0", "wlan0"}, "auto")
	m.samplerCtx = func() {}

	next, _ := m.Update(tea.KeyPressMsg{Text: "i", Code: 'i'})
	m = next.(Model)
	if m.iface.name != "eth0" {
		t.Fatalf("first i press with unlisted current selected %q, want eth0", m.iface.name)
	}
}

func TestInterfaceListRefreshHandlesHotplug(t *testing.T) {
	m := newTestModel(t, 80, 24)
	m.keys = DefaultKeyMap()
	m.iface = newIfaceState([]string{"lo", "eth0"}, "lo")
	m.samplerCtx = func() {}

	next, _ := m.Update(ifaceListMsg{all: []string{"lo", "eth0", "usb0"}})
	m = next.(Model)
	next, _ = m.Update(tea.KeyPressMsg{Text: "i", Code: 'i'})
	m = next.(Model)
	if m.iface.name != "eth0" {
		t.Fatalf("cycle after hotplug selected %q, want eth0", m.iface.name)
	}

	// The selected interface disappears: the next cycle starts at the first
	// remaining interface instead of skipping it.
	m.iface.name = "usb0"
	next, _ = m.Update(ifaceListMsg{all: []string{"lo", "eth0"}})
	m = next.(Model)
	if m.iface.idx != -1 {
		t.Fatalf("missing selected interface idx = %d, want -1", m.iface.idx)
	}
	next, _ = m.Update(tea.KeyPressMsg{Text: "i", Code: 'i'})
	m = next.(Model)
	if m.iface.name != "lo" {
		t.Fatalf("cycle after unplug selected %q, want lo", m.iface.name)
	}
}

func TestInterfaceListRefreshErrorKeepsKnownList(t *testing.T) {
	m := newTestModel(t, 80, 24)
	all := []string{"lo", "eth0"}
	m.iface = newIfaceState(all, "lo")

	next, _ := m.Update(ifaceListMsg{err: errors.New("temporary failure")})
	m = next.(Model)
	if len(m.iface.all) != 2 || m.iface.all[1] != "eth0" {
		t.Fatalf("failed refresh replaced interface list: %+v", m.iface.all)
	}
}

func TestInterfaceDetailErrorClosesCleanlyWithToast(t *testing.T) {
	m := newTestModel(t, 100, 30)
	m.keys = DefaultKeyMap()
	m.over.iface = true
	m.over.ifaceDetail = nil

	next, _ := m.Update(ifaceDetailMsg{name: m.iface.name, err: errors.New("interface \"eth0\" not found")})
	m = next.(Model)
	if m.over.iface {
		t.Fatal("interface detail error should close the overlay")
	}
	if m.over.ifaceDetail != nil {
		t.Fatal("failed load should not leave stale detail data")
	}
	if !strings.Contains(m.over.toast, "not found") || !strings.Contains(m.over.toast, "press i") {
		t.Fatalf("toast = %q, want actionable interface error", m.over.toast)
	}

	next, _ = m.Update(ifaceDetailMsg{name: m.iface.name, detail: &collector.InterfaceDetail{
		Name: m.iface.name, HardwareAddr: "aa:bb:cc:dd:ee:ff", Addrs: []string{"10.0.0.2/24"}, IsUp: true, Mtu: 1500,
	}})
	m = next.(Model)
	if m.over.ifaceDetail == nil {
		t.Fatal("successful reload should populate detail data")
	}
	m.over.iface = true
	view := m.View().Content
	if !strings.Contains(view, "aa:bb:cc:dd:ee:ff") || !strings.Contains(view, "1500") {
		t.Fatalf("detail view missing fields:\n%s", view)
	}
}

func TestInterfaceDetailStaleNameRetriesCurrentInterface(t *testing.T) {
	m := newTestModel(t, 100, 30)
	m.iface = newIfaceState([]string{"lo", "eth0"}, "eth0")
	m.over.iface = true

	next, cmd := m.Update(ifaceDetailMsg{name: "lo", detail: &collector.InterfaceDetail{Name: "lo", Mtu: 65536}})
	m = next.(Model)
	if m.over.ifaceDetail != nil {
		t.Fatal("stale interface detail must not be applied")
	}
	if cmd == nil {
		t.Fatal("stale response should schedule a retry for the current interface")
	}
}

func TestIfaceDetailToastIsActionable(t *testing.T) {
	cases := []struct {
		err  error
		want string
	}{
		{errors.New("interface \"eth0\" not found"), "press i to switch"},
		{errors.New("permission denied"), "insufficient permissions"},
		{errors.New("not supported"), "not supported on this platform"},
		{errors.New("boom"), "details unavailable"},
	}
	for _, tc := range cases {
		if got := ifaceDetailToast("eth0", tc.err); !strings.Contains(got, tc.want) {
			t.Errorf("ifaceDetailToast(%v) = %q, want substring %q", tc.err, got, tc.want)
		}
	}
}

func TestInterfaceDetailLoadingState(t *testing.T) {
	m := newTestModel(t, 100, 30)
	m.over.iface = true
	m.over.ifaceDetail = nil

	view := m.View().Content
	if !strings.Contains(view, "loading interface details") {
		t.Fatalf("expected loading state, got:\n%s", view)
	}
	if strings.Contains(view, "keyboard shortcuts") {
		t.Fatalf("loading state fell back to help overlay:\n%s", view)
	}
}

func TestSampleErrorToastNamesMissingInterface(t *testing.T) {
	m := newTestModel(t, 80, 24)
	next, _ := m.Update(sampleMsg{Sample: sampler.Sample{Err: errors.New("collector: interface \"wlan0\" not found")}})
	m = next.(Model)
	if !strings.Contains(m.over.toast, "wlan0") || !strings.Contains(m.over.toast, "press i") {
		t.Fatalf("toast = %q, want interface name and action", m.over.toast)
	}
}

func TestFailedPingIsReportedAsTimeout(t *testing.T) {
	m := newTestModel(t, 80, 24)
	m.cfg.Latency.Enabled = true
	m.cfg.Latency.Targets = []string{"1.1.1.1"}
	m.rates.pingLatency = 0

	next, _ := m.Update(pingMsg{ok: false, timeout: true})
	m = next.(Model)
	if !m.rates.pingFailed {
		t.Fatal("failed probe must set the failure state")
	}
	label := renderStatsLine(m)
	if !strings.Contains(label, "timeout") || strings.Contains(label, "0ms") {
		t.Fatalf("failed probe rendered as %q, want timeout (not 0ms)", label)
	}
}

// A non-timeout failure (DNS, refused, no route) must not be mislabeled as
// a timeout: the user needs to know the target itself is unreachable in a
// different way.
func TestFailedPingNonTimeoutIsNotLabeledTimeout(t *testing.T) {
	m := newTestModel(t, 80, 24)
	m.cfg.Latency.Enabled = true
	m.cfg.Latency.Targets = []string{"1.1.1.1"}
	m.rates.pingLatency = 0

	next, _ := m.Update(pingMsg{ok: false})
	m = next.(Model)
	label := stripANSI(renderStatsLine(m))
	if strings.Contains(label, "timeout") || strings.Contains(label, "0ms") {
		t.Fatalf("non-timeout failure rendered as %q, want failed (not timeout/0ms)", label)
	}
	if !strings.Contains(label, "failed") {
		t.Fatalf("non-timeout failure rendered as %q, want failed", label)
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
	next, keyCmd := m.Update(tea.KeyPressMsg{Text: "-", Code: '-'})
	if keyCmd != nil {
		t.Fatal("refresh change must not start a second concurrent sample wait")
	}
	_ = next
}

// Toggling a setting changes only its on/off text. The modal must not
// change width (and jump sideways) when that happens, nor when a long
// toast appears in the footer.
func TestSettingsModalWidthStableAcrossToggles(t *testing.T) {
	m := newTestModel(t, 100, 30)
	m.over.settings = true
	m.over.settingsIdx = 0

	maxW := func(view string) int {
		w := 0
		for _, line := range strings.Split(view, "\n") {
			if lw := lipgloss.Width(line); lw > w {
				w = lw
			}
		}
		return w
	}
	before := maxW(m.View().Content)
	m.toggleSetting(0)
	after := maxW(m.View().Content)
	if before != after {
		t.Errorf("modal width changed on toggle: %d -> %d", before, after)
	}
	// A long toast must not widen the modal either.
	m.over.toast = strings.Repeat("very long save error message ", 4)
	if got := maxW(m.View().Content); got != before {
		t.Errorf("modal width changed with toast: %d -> %d", before, got)
	}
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

	next, _ := m.Update(tea.KeyPressMsg{Text: "o", Code: 'o'})
	m = next.(Model)
	if !m.over.settings {
		t.Fatal("o did not open settings")
	}

	// First item is big-digit shading, default off.
	if m.cfg.DigitShadingEnabled() {
		t.Fatal("big-digit shading must default off")
	}
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = next.(Model)
	if !m.cfg.DigitShadingEnabled() {
		t.Fatal("enter did not enable big-digit shading")
	}
	if _, err := os.Stat(m.cfg.Path()); err != nil {
		t.Fatalf("settings were not persisted: %v", err)
	}

	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	m = next.(Model)
	if m.over.settings {
		t.Fatal("esc did not close settings")
	}
}

// Regression test for the Bubble Tea v2 migration: the spacebar stringifies
// as "space", not " ", so String() matching silently stopped toggling
// settings (and scrolling help). Space must behave like enter here.
func TestSettingsMenuTogglesWithSpacebar(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FLOW_CONFIG", filepath.Join(dir, "config.toml"))
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	m := newTestModel(t, 100, 30)
	m.keys = DefaultKeyMap()
	m.cfg = cfg

	next, _ := m.Update(tea.KeyPressMsg{Text: "o", Code: 'o'})
	m = next.(Model)
	if !m.cfg.DigitShadingEnabled() {
		next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
		m = next.(Model)
	}
	if !m.cfg.DigitShadingEnabled() {
		t.Fatal("spacebar did not toggle big-digit shading on")
	}
	// And space in help scrolls down a page.
	m.over.settings = false
	next, _ = m.Update(tea.KeyPressMsg{Text: "?", Code: '?'})
	m = next.(Model)
	if !m.over.help {
		t.Fatal("? did not open help")
	}
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	m = next.(Model)
	if m.over.helpScroll != 5 {
		t.Fatalf("helpScroll after spacebar = %d, want 5", m.over.helpScroll)
	}
}

func TestProcessOverlayScrollsWithJK(t *testing.T) {
	m := newTestModel(t, 100, 30)
	m.keys = DefaultKeyMap()
	m.over.processes = true
	for i := 0; i < 40; i++ {
		m.procs = append(m.procs, processes.Info{PID: i, Name: "p", Connections: 1})
	}
	next, _ := m.Update(tea.KeyPressMsg{Text: "j", Code: 'j'})
	m = next.(Model)
	if m.over.procScroll != 1 {
		t.Fatalf("j did not scroll processes: %d", m.over.procScroll)
	}
	if !m.over.processes {
		t.Fatal("j closed the processes overlay")
	}
	next, _ = m.Update(tea.KeyPressMsg{Text: "k", Code: 'k'})
	m = next.(Model)
	if m.over.procScroll != 0 {
		t.Fatalf("k did not scroll back: %d", m.over.procScroll)
	}
}

func TestProcessesErrorKeepsStaleRowsAndOffersRetry(t *testing.T) {
	m := newTestModel(t, 100, 30)
	m.keys = DefaultKeyMap()
	m.over.processes = true
	m.procs = []processes.Info{{PID: 42, Name: "curl", Connections: 3}}

	next, _ := m.Update(processesMsg{err: errors.New("permission denied")})
	m = next.(Model)
	if m.over.procErr == nil {
		t.Fatal("expected process error to be stored")
	}
	view := m.View().Content
	if !strings.Contains(view, "refresh failed") || !strings.Contains(view, "curl") {
		t.Fatalf("stale rows or warning missing:\n%s", view)
	}

	next, cmd := m.Update(tea.KeyPressMsg{Text: "r", Code: 'r'})
	m = next.(Model)
	if m.over.procErr != nil {
		t.Fatal("r should clear the visible error before retrying")
	}
	if cmd == nil {
		t.Fatal("r should schedule a process refresh")
	}
}

func TestProcessesErrorWithoutRowsIsActionable(t *testing.T) {
	m := newTestModel(t, 100, 30)
	m.over.processes = true
	m.procs = nil

	next, _ := m.Update(processesMsg{err: errors.New("permission denied")})
	m = next.(Model)
	view := m.View().Content
	if !strings.Contains(view, "failed to read network processes") {
		t.Fatalf("missing process failure state:\n%s", view)
	}
	if !strings.Contains(view, "insufficient permissions") {
		t.Fatalf("process error is not actionable:\n%s", view)
	}
}

func TestRefreshKeysRearmSamplerWait(t *testing.T) {
	m := baseModel(t, 80, 24)
	if m.refreshInterval != 100*time.Millisecond {
		t.Fatalf("refreshInterval = %v, want 100ms", m.refreshInterval)
	}
	oldGen := m.samplerGen
	nm, cmd := m.Update(tea.KeyPressMsg{Text: "+", Code: '+'})
	if cmd != nil {
		t.Fatal("'+' must not arm a second wait; the restart message re-arms")
	}
	model := nm.(Model)
	if model.samplerCtx != nil {
		defer model.samplerCtx()
	}
	if model.refreshInterval != 50*time.Millisecond {
		t.Fatalf("refreshInterval = %v, want 50ms", model.refreshInterval)
	}
	if model.samplerGen == oldGen {
		t.Fatal("'+' did not restart the sampler")
	}
	// The pending wait unblocks with the stale generation after a restart.
	// Handling it must re-arm on the current generation, not drop the wait.
	nm, cmd = model.Update(sampleRestartMsg{gen: oldGen})
	if cmd == nil {
		t.Fatal("stale restart message did not re-arm the sampler wait")
	}
	model = nm.(Model)
	delivered := make(chan tea.Msg, 1)
	go func() { delivered <- cmd() }()
	select {
	case msg := <-delivered:
		sm, ok := msg.(sampleMsg)
		if !ok {
			t.Fatalf("re-armed wait delivered %T, want sampleMsg", msg)
		}
		if sm.gen != model.samplerGen {
			t.Fatalf("sample gen = %d, want %d", sm.gen, model.samplerGen)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("re-armed sampler wait did not deliver within 2s")
	}
	// At the fastest step there is no restart and no generation change.
	model.refreshInterval = 25 * time.Millisecond
	genBefore := model.samplerGen
	nm, cmd = model.Update(tea.KeyPressMsg{Text: "+", Code: '+'})
	if cmd != nil {
		t.Fatal("'+' at the fastest interval armed a sampler wait")
	}
	if got := nm.(Model).samplerGen; got != genBefore {
		t.Fatalf("sampler restarted at the boundary: gen %d -> %d", genBefore, got)
	}
}
