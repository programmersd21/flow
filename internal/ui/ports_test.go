package ui

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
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
		msg = tea.KeyMsg{Type: tea.KeyEscape}
	case "enter":
		msg = tea.KeyMsg{Type: tea.KeyEnter}
	case "backspace":
		msg = tea.KeyMsg{Type: tea.KeyBackspace}
	default:
		msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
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

	view := m.View()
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
	view = m.View()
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
	if !strings.Contains(m.View(), "failed to read open ports") {
		t.Errorf("expected error state in view, got:\n%s", m.View())
	}

	m2, _ = m.Update(portsLoadedMsg{gen: m.over.portsGen, result: ports.Result{}})
	m = m2.(Model)
	if !strings.Contains(m.View(), "no open ports found") {
		t.Errorf("expected empty state in view, got:\n%s", m.View())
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
		out := m.View()
		if out == "" {
			t.Errorf("empty view at %dx%d", sz[0], sz[1])
		}
	}

	for _, th := range theme.ListThemes() {
		theme.SetTheme(th.Name)
		if out := m.View(); out == "" {
			t.Errorf("empty view for theme %s", th.Name)
		}
	}
}
