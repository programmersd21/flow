package ui

import (
	"math"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/programmersd21/flow/internal/config"
	"github.com/programmersd21/flow/internal/ports"
	"github.com/programmersd21/flow/internal/processes"
	"github.com/programmersd21/flow/internal/sampler"
	"github.com/programmersd21/flow/internal/theme"
)

func pingSettingIndex(t *testing.T) int {
	t.Helper()
	for i, it := range settingsItems() {
		if it.name == "ping" {
			return i
		}
	}
	t.Fatal("ping setting not found")
	return -1
}

func sendKeyMsg(t *testing.T, m Model, msg tea.KeyMsg) Model {
	t.Helper()
	next, _ := m.Update(msg)
	return next.(Model)
}

func TestPingStaleChainDroppedAfterToggle(t *testing.T) {
	t.Setenv("FLOW_CONFIG", filepath.Join(t.TempDir(), "config.toml"))
	m := newTestModel(t, 80, 24)
	m.cfg.Latency.Enabled = true
	m.cfg.PingTarget = "example.com"

	next, _ := m.Update(pingMsg{latency: 46 * time.Millisecond, ok: true})
	m = next.(Model)
	if m.rates.pingLatency != 46*time.Millisecond {
		t.Fatalf("latency = %v, want 46ms", m.rates.pingLatency)
	}

	if cmd := m.toggleSetting(pingSettingIndex(t)); cmd != nil {

		t.Errorf("toggle off returned a command (re-armed chain?)")
	}
	if m.pingTarget() != "" {
		t.Fatal("pingTarget still reports a target after toggle off")
	}
	if m.rates.pingLatency != 0 {
		t.Errorf("stale latency %v still displayed after toggle off", m.rates.pingLatency)
	}

	next, cmd := m.Update(pingMsg{latency: 99 * time.Millisecond, ok: true})
	m = next.(Model)
	if cmd != nil {
		t.Error("stale pingMsg re-armed a probe tick")
	}
	if m.rates.pingLatency != 0 {
		t.Errorf("stale pingMsg set latency to %v", m.rates.pingLatency)
	}
}

func TestReducedMotionSnapsAndSuppressesPulses(t *testing.T) {
	m := newTestModel(t, 80, 24)
	m.rates.dispDown = 100
	m.rates.animDown = 0
	next, _ := m.Update(tickMsg{})
	m = next.(Model)
	if m.rates.animDown != 100 {
		t.Errorf("animDown after tick under reduced motion = %v, want snapped 100", m.rates.animDown)
	}
	m.tracker.PeakDown = 0
	next, _ = m.Update(sampleMsg{Sample: sampler.Sample{DownBps: 5_000_000, Interface: "eth0"}})
	m = next.(Model)
	if m.rates.downPulse != 0 || m.rates.samplePulse != 0 {
		t.Errorf("pulses fired under reduced motion: down=%v sample=%v", m.rates.downPulse, m.rates.samplePulse)
	}
}

func TestNaNSampleDoesNotPoisonCeiling(t *testing.T) {
	m := newTestModel(t, 80, 24)
	m.noAnim = false
	next, _ := m.Update(sampleMsg{Sample: sampler.Sample{DownBps: math.NaN(), UpBps: math.Inf(1), Interface: "eth0"}})
	m = next.(Model)
	next, _ = m.Update(sampleMsg{Sample: sampler.Sample{DownBps: 1_000_000, UpBps: 500_000, Interface: "eth0"}})
	m = next.(Model)
	if math.IsNaN(m.rates.ceilDown) || math.IsInf(m.rates.ceilDown, 0) || m.rates.ceilDown <= 0 {
		t.Errorf("ceilDown after NaN then good sample = %v, want finite > 0", m.rates.ceilDown)
	}
	if math.IsNaN(m.graphCeiling(true, m.windowedHist(true), m.rates.animDown)) {
		t.Error("graphCeiling is NaN after recovery sample")
	}
}

func TestSaveConfigDoesNotLeakCLIOverrides(t *testing.T) {
	m := newTestModel(t, 80, 24)
	m.baseCfg = config.Defaults()
	m.cfg.Bits = true
	m.cfg.Theme = "nord"
	m.initialCfg = m.cfg
	grid := true
	m.cfg.Graph.Gridlines = &grid
	m.initialCfg.Graph.Gridlines = &grid

	flipped := false
	m.cfg.Graph.Gridlines = &flipped
	out := m.saveConfig()
	if out.Bits {
		t.Error("saveConfig persisted CLI --bits override")
	}
	if out.Theme != "atelier" {
		t.Errorf("saveConfig persisted CLI --theme override as %q", out.Theme)
	}
	if out.Graph.Gridlines == nil || *out.Graph.Gridlines {
		t.Error("saveConfig did not persist the gridlines toggle")
	}
}

func TestHelpEndThenUpMoves(t *testing.T) {
	m := newTestModel(t, 80, 24)
	m.over.help = true
	m = sendKeyMsg(t, m, tea.KeyPressMsg{Code: tea.KeyEnd})
	if want := helpMaxStart(m); m.over.helpScroll != want {
		t.Fatalf("after End helpScroll = %d, want maxStart %d", m.over.helpScroll, want)
	}
	m = sendKeyMsg(t, m, tea.KeyPressMsg{Text: "k", Code: 'k'})
	if want := helpMaxStart(m) - 1; m.over.helpScroll != want {
		t.Fatalf("after k following End helpScroll = %d, want %d", m.over.helpScroll, want)
	}
}

func TestSettingsWindowShowsLastItemAtSmallHeight(t *testing.T) {
	m := newTestModel(t, 80, 12)
	m.over.settings = true
	m.over.settingsIdx = pingSettingIndex(t)
	out := stripANSI(renderSettings(m))
	if !strings.Contains(out, "ping") {
		t.Errorf("settings at 80x12 with cursor on last item does not show it:\n%s", out)
	}
	if !strings.Contains(out, "saved to your config") {
		t.Errorf("settings footer missing at 80x12:\n%s", out)
	}
}

func TestPortsOverlayFooterVisibleAt24(t *testing.T) {
	m := newTestModel(t, 80, 24)
	m.over.ports = true
	for i := 0; i < 40; i++ {
		m.over.portsResult.Entries = append(m.over.portsResult.Entries, ports.Entry{
			Protocol: ports.ProtoTCP, IPVersion: ports.IPv4,
			LocalIP: "127.0.0.1", LocalPort: uint32(8000 + i),
			State: "LISTEN", Scope: ports.ScopeLoopback, PID: 42, ProcessName: "svc",
		})
	}
	out := stripANSI(renderPorts(m))
	if !strings.Contains(out, "esc close") {
		t.Errorf("ports footer truncated away at 80x24:\n%s", out)
	}
}

func TestForcedMiniFallsBackToTiny(t *testing.T) {
	m := newTestModel(t, 30, 10)
	m.viewMode = ViewMini
	out := stripANSI(m.render())
	for _, line := range strings.Split(out, "\n") {
		if len([]rune(line)) > 30 {
			t.Errorf("line wider than terminal in tiny fallback: %q", line)
		}
	}
	if !strings.Contains(out, "↓") || !strings.Contains(out, "↑") {
		t.Errorf("tiny fallback lost a direction:\n%s", out)
	}
}

func TestDigitGradientTable(t *testing.T) {
	table := theme.Gradient(true, digitSize)
	if len(table) != digitSize {
		t.Fatalf("digit table len = %d, want %d", len(table), digitSize)
	}
	if table[0] == table[digitSize-1] {
		t.Error("digit gradient is constant across rows")
	}
	rows := renderHeroDigits(1_500_000, false, true, true)
	if len(rows) != digitSize {
		t.Errorf("renderHeroDigits rows = %d, want %d", len(rows), digitSize)
	}
	flat := renderHeroDigits(1_500_000, false, true, false)
	if len(flat) != digitSize {
		t.Errorf("flat renderHeroDigits rows = %d", len(flat))
	}
}

func TestProcessesPartialPermissionNote(t *testing.T) {
	m := newTestModel(t, 100, 30)
	m.over.processes = true
	m.procPartial = true
	m.procs = []processes.Info{{PID: 1, Name: "svc", Connections: 2}}
	out := stripANSI(renderProcesses(m))
	if !strings.Contains(out, "hidden") {
		t.Errorf("partial process ranking lacks the permission note:\n%s", out)
	}
}
