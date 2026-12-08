package ui

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/programmersd21/flow/internal/ports"
	"github.com/programmersd21/flow/internal/theme"
)

type mockPortsCollector struct {
	result ports.Result
	err    error
	calls  int
}

func (m *mockPortsCollector) Collect(ctx context.Context) (ports.Result, error) {
	m.calls++
	if err := ctx.Err(); err != nil {
		return ports.Result{}, err
	}
	return m.result, m.err
}

func sendKey(m Model, k string) Model {
	var msg tea.KeyMsg
	switch k {
	case "esc":
		msg = tea.KeyPressMsg{Code: tea.KeyEscape}
	case "enter":
		msg = tea.KeyPressMsg{Code: tea.KeyEnter}
	case "backspace":
		msg = tea.KeyPressMsg{Code: tea.KeyBackspace}
	default:
		msg = tea.KeyPressMsg{Text: string(k), Code: rune(k[0])}
	}
	next, _ := m.Update(msg)
	return next.(Model)
}

func TestOpenPortsOverlayKeyFlow(t *testing.T) {
	m := newTestModel(t, 100, 30)
	m.keys = DefaultKeyMap()
	col := &mockPortsCollector{
		result: ports.Result{
			Entries: []ports.Entry{
				{Protocol: ports.ProtoTCP, IPVersion: ports.IPv4, LocalIP: "0.0.0.0", LocalPort: 8080, State: "LISTEN", Scope: ports.ScopeWildcard, PID: 1234, ProcessName: "nginx"},
				{Protocol: ports.ProtoUDP, IPVersion: ports.IPv6, LocalIP: "::1", LocalPort: 5353, State: "BOUND", Scope: ports.ScopeLoopback, PID: 0, ProcessName: ""},
			},
			PermissionLimited: true,
		},
	}
	m.portsCollector = col

	// Open with 'l'
	m = sendKey(m, "l")
	if !m.over.ports {
		t.Fatal("'l' should open the open ports overlay")
	}
	if !m.over.portsLoading {
		t.Error("expected portsLoading to be true on initial open")
	}

	// Simulate async result arriving
	res, err := col.Collect(context.Background())
	m2, _ := m.Update(portsLoadedMsg{gen: m.over.portsGen, result: res, err: err})
	m = m2.(Model)

	view := m.View().Content
	if !strings.Contains(view, "8080") || !strings.Contains(view, "nginx") {
		t.Errorf("expected port 8080 and nginx in view, got:\n%s", view)
	}
	if !strings.Contains(view, "bound") {
		t.Errorf("expected UDP socket to be labeled bound, got:\n%s", view)
	}
	if strings.Contains(view, "5353") && strings.Contains(view, "5353   listen") {
		t.Error("UDP socket must never be labeled listen")
	}
	if !strings.Contains(view, "insufficient permissions") {
		t.Error("expected permission limitation note when PermissionLimited is true")
	}

	// Filter with '/'
	m = sendKey(m, "/")
	if !m.over.portsFiltering {
		t.Fatal("'/' should enter filter mode")
	}
	for _, r := range "nginx" {
		m = sendKey(m, string(r))
	}
	if m.over.portsFilter != "nginx" {
		t.Errorf("portsFilter = %q, want nginx", m.over.portsFilter)
	}
	view = m.View().Content
	if !strings.Contains(view, "8080") || strings.Contains(view, "5353") {
		t.Errorf("filter 'nginx' should show 8080 and hide 5353, got:\n%s", view)
	}

	// Exit filter mode with esc, overlay stays open
	m = sendKey(m, "esc")
	if m.over.portsFiltering {
		t.Fatal("esc should exit filter mode")
	}
	if !m.over.ports {
		t.Fatal("esc from filter mode should keep overlay open")
	}

	// Close overlay with esc
	m = sendKey(m, "esc")
	if m.over.ports {
		t.Fatal("esc should close open ports overlay")
	}
}

func TestOpenPortsStaleResultRejected(t *testing.T) {
	m := newTestModel(t, 100, 30)
	m.keys = DefaultKeyMap()
	m = sendKey(m, "l")
	staleGen := m.over.portsGen - 1

	m2, _ := m.Update(portsLoadedMsg{
		gen: staleGen,
		result: ports.Result{
			Entries: []ports.Entry{{Protocol: ports.ProtoTCP, LocalIP: "127.0.0.1", LocalPort: 9999, State: "LISTEN"}},
		},
	})
	m = m2.(Model)
	if len(m.over.portsResult.Entries) != 0 {
		t.Fatal("stale portsLoadedMsg should be rejected")
	}
}

func TestOpenPortsErrorAndEmptyStates(t *testing.T) {
	m := newTestModel(t, 100, 30)
	m.keys = DefaultKeyMap()
	m = sendKey(m, "l")

	m2, _ := m.Update(portsLoadedMsg{gen: m.over.portsGen, err: errors.New("permission denied")})
	m = m2.(Model)
	view := m.View().Content
	if !strings.Contains(view, "failed to read open ports") {
		t.Errorf("expected error state in view, got:\n%s", view)
	}
	if !strings.Contains(view, "insufficient permissions") {
		t.Errorf("expected actionable permission error in view, got:\n%s", view)
	}

	m2, _ = m.Update(portsLoadedMsg{gen: m.over.portsGen, result: ports.Result{}})
	m = m2.(Model)
	if !strings.Contains(m.View().Content, "no open ports found") {
		t.Errorf("expected empty state in view, got:\n%s", m.View().Content)
	}
}

func TestOpenPortsFilterTermsAreANDed(t *testing.T) {
	entries := []ports.Entry{
		{Protocol: ports.ProtoTCP, IPVersion: ports.IPv4, LocalIP: "0.0.0.0", LocalPort: 8080, State: "LISTEN", ProcessName: "nginx", PID: 10},
		{Protocol: ports.ProtoUDP, IPVersion: ports.IPv4, LocalIP: "0.0.0.0", LocalPort: 5353, State: "BOUND", ProcessName: "nginx", PID: 11},
		{Protocol: ports.ProtoTCP, IPVersion: ports.IPv4, LocalIP: "127.0.0.1", LocalPort: 3000, State: "LISTEN", ProcessName: "node", PID: 12},
	}
	if got := filterPorts(entries, "tcp nginx"); len(got) != 1 || got[0].LocalPort != 8080 {
		t.Fatalf("filter 'tcp nginx' = %+v", got)
	}
	if got := filterPorts(entries, "udp nginx"); len(got) != 1 || got[0].LocalPort != 5353 {
		t.Fatalf("filter 'udp nginx' = %+v", got)
	}
	if got := filterPorts(entries, "8080 nginx"); len(got) != 1 {
		t.Fatalf("filter '8080 nginx' = %+v", got)
	}
	if got := filterPorts(entries, "udp node"); len(got) != 0 {
		t.Fatalf("filter 'udp node' = %+v, want none", got)
	}
}

func TestOpenPortsSortKeyCycles(t *testing.T) {
	m := newTestModel(t, 100, 30)
	m.keys = DefaultKeyMap()
	m.over.ports = true
	m.over.portsResult = ports.Result{Entries: []ports.Entry{
		{Protocol: ports.ProtoUDP, LocalIP: "0.0.0.0", LocalPort: 5353, ProcessName: "mdns", PID: 300},
		{Protocol: ports.ProtoTCP, LocalIP: "0.0.0.0", LocalPort: 80, ProcessName: "nginx", PID: 100},
	}}

	if m.over.portsSort != ports.SortPort {
		t.Fatalf("default sort = %s, want port", m.over.portsSort)
	}
	m = sendKey(m, "s")
	if m.over.portsSort != ports.SortProcess {
		t.Fatalf("after s sort = %s, want process", m.over.portsSort)
	}
	sorted := sortedPorts(m)
	if sorted[0].ProcessName != "mdns" {
		t.Fatalf("process sort first = %+v", sorted[0])
	}
	m = sendKey(m, "s")
	if m.over.portsSort != ports.SortProtocol {
		t.Fatalf("after second s sort = %s, want protocol", m.over.portsSort)
	}
	m = sendKey(m, "s")
	if m.over.portsSort != ports.SortPort {
		t.Fatalf("after third s sort = %s, want port", m.over.portsSort)
	}
}

func TestOpenPortsRefreshErrorKeepsStaleRows(t *testing.T) {
	m := newTestModel(t, 100, 30)
	m.keys = DefaultKeyMap()
	m.over.ports = true
	m.over.portsResult = ports.Result{Entries: []ports.Entry{
		{Protocol: ports.ProtoTCP, IPVersion: ports.IPv4, LocalIP: "0.0.0.0", LocalPort: 8080, State: "LISTEN", ProcessName: "nginx", PID: 10},
	}}
	m.over.portsErr = errors.New("permission denied")
	m.over.portsLoading = false

	view := m.View().Content
	if !strings.Contains(view, "refresh failed") {
		t.Errorf("expected stale-refresh warning, got:\n%s", view)
	}
	if !strings.Contains(view, "8080") {
		t.Errorf("stale rows should remain visible, got:\n%s", view)
	}
}

func TestOpenPortsResponsiveAndThemes(t *testing.T) {
	m := newTestModel(t, 100, 30)
	m.keys = DefaultKeyMap()
	m.over.ports = true
	m.over.portsResult = ports.Result{
		Entries: []ports.Entry{
			{Protocol: ports.ProtoTCP, IPVersion: ports.IPv4, LocalIP: "0.0.0.0", LocalPort: 443, State: "LISTEN", Scope: ports.ScopeWildcard, PID: 10, ProcessName: "caddy"},
		},
	}

	for _, sz := range [][2]int{{30, 10}, {60, 18}, {120, 40}} {
		m2, _ := m.Update(tea.WindowSizeMsg{Width: sz[0], Height: sz[1]})
		m = m2.(Model)
		out := m.View().Content
		if out == "" {
			t.Errorf("empty view at %dx%d", sz[0], sz[1])
		}
	}

	for _, th := range theme.ListThemes() {
		theme.SetTheme(th.Name)
		if out := m.View().Content; out == "" {
			t.Errorf("empty view for theme %s", th.Name)
		}
	}
}
