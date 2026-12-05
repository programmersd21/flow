package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/programmersd21/flow/internal/ports"
	"github.com/programmersd21/flow/internal/theme"
)

var brailleSpinner = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

func portsSpinnerFrame(noAnim bool) string {
	if noAnim {
		return "⠿"
	}
	idx := (time.Now().UnixMilli() / 300) % int64(len(brailleSpinner))
	return brailleSpinner[idx]
}

// filterPorts returns entries matching query (case-insensitive) against
// protocol, IP version, local IP, port, state, scope, process name, or PID.
func filterPorts(entries []ports.Entry, query string) []ports.Entry {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return entries
	}
	var out []ports.Entry
	for _, e := range entries {
		portStr := fmt.Sprintf("%d", e.LocalPort)
		pidStr := ""
		if e.PID > 0 {
			pidStr = fmt.Sprintf("%d", e.PID)
		}
		if strings.Contains(strings.ToLower(string(e.Protocol)), q) ||
			strings.Contains(strings.ToLower(string(e.IPVersion)), q) ||
			strings.Contains(strings.ToLower(e.LocalIP), q) ||
			strings.Contains(portStr, q) ||
			strings.Contains(strings.ToLower(e.State), q) ||
			strings.Contains(strings.ToLower(string(e.Scope)), q) ||
			strings.Contains(strings.ToLower(e.ProcessName), q) ||
			(pidStr != "" && strings.Contains(pidStr, q)) {
			out = append(out, e)
		}
	}
	return out
}

func renderPorts(m Model) string {
	w, h := m.width, m.height
	if w <= 0 {
		w = 80
	}
	if h <= 0 {
		h = 24
	}

	var rows []string
	if !m.hideChrome {
		status := ""
		if m.over.portsInFlight || (!m.over.portsAnimUntil.IsZero() && time.Now().Before(m.over.portsAnimUntil)) {
			spin := portsSpinnerFrame(m.noAnim)
			status = theme.DownStyle().Render(spin) + " " + theme.Dim().Render("refreshing...")
		} else if !m.over.portsUpdatedAt.IsZero() {
			status = theme.Dim().Render("updated " + m.over.portsUpdatedAt.Format("15:04:05"))
		}
		header := "  " + theme.Title().Bold(true).Render("open ports")
		if status != "" {
			header += "  " + status
		}
		rows = append(rows, "", header)
		if m.over.portsFiltering || m.over.portsFilter != "" {
			cursor := ""
			if m.over.portsFiltering {
				cursor = "_"
			}
			rows = append(rows, "  "+theme.Dim().Render("/ ")+theme.Soft().Render(m.over.portsFilter+cursor))
		} else {
			rows = append(rows, "  "+theme.Dim().Render("listening tcp & bound udp sockets"))
		}
		rows = append(rows, "")
	}

	var body []string
	switch {
	case m.over.portsLoading && len(m.over.portsResult.Entries) == 0:
		spin := portsSpinnerFrame(m.noAnim)
		body = append(body, "  "+theme.DownStyle().Render(spin)+" "+theme.Dim().Render("loading open ports..."))
	case m.over.portsErr != nil && len(m.over.portsResult.Entries) == 0:
		body = append(body, "  "+theme.BadStyle().Render("failed to read open ports: "+m.over.portsErr.Error()))
	default:
		filtered := filterPorts(m.over.portsResult.Entries, m.over.portsFilter)
		if len(filtered) == 0 {
			msg := "no open ports found"
			if strings.TrimSpace(m.over.portsFilter) != "" {
				msg = "no matching ports"
			}
			body = append(body, "  "+theme.Dim().Render(msg))
		} else {
			if !m.hideChrome && w >= 64 {
				hdrStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(theme.GetAccentColor())).Bold(true)
				hdr := fmt.Sprintf("%-6s %-24s %-6s %-8s %s", "proto", "address", "state", "scope", "process")
				body = append(body, "  "+hdrStyle.Render(hdr))
				body = append(body, "  "+theme.Dim().Render(strings.Repeat("─", min(64, max(20, w-12)))))
			}
			for _, e := range filtered {
				body = append(body, formatPortRow(e, w))
			}
		}
	}

	chrome := 0
	if !m.hideChrome {
		chrome = 6
		if m.over.portsResult.PermissionLimited {
			chrome++
		}
	}
	visible := h - chrome
	if visible < 3 {
		visible = 3
	}
	start := m.over.portsScroll
	if start < 0 {
		start = 0
	}
	maxStart := len(body) - visible
	if maxStart < 0 {
		maxStart = 0
	}
	if start > maxStart {
		start = maxStart
	}
	window := body
	if len(body) > visible {
		window = body[start : start+visible]
	}
	rows = append(rows, window...)

	if !m.hideChrome {
		if m.over.portsResult.PermissionLimited {
			rows = append(rows, "", "  "+theme.Dim().Render("note: some process info hidden (insufficient permissions)"))
		}
		more := ""
		if start > 0 || start+visible < len(body) {
			more = " · j/k scroll"
		}
		rows = append(rows, "", "  "+theme.Dim().Render("r refresh · / filter · esc close"+more), "")
	}

	return centerFrame(overlayBox(rows, lipgloss.Color(theme.GetBorderColor()), w, h), w, h)
}

func formatPortRow(e ports.Entry, termW int) string {
	protoStr := strings.ToLower(string(e.Protocol))
	proto := theme.DownStyle().Render(fmt.Sprintf("%-3s", protoStr))
	if e.Protocol == ports.ProtoUDP {
		proto = theme.UpStyle().Render(fmt.Sprintf("%-3s", protoStr))
	}
	ver := "v4"
	if e.IPVersion == ports.IPv6 {
		ver = "v6"
	}
	addr := strings.ToLower(fmt.Sprintf("%s:%d", e.LocalIP, e.LocalPort))
	if e.IPVersion == ports.IPv6 {
		addr = strings.ToLower(fmt.Sprintf("[%s]:%d", e.LocalIP, e.LocalPort))
	}

	stateStyle := theme.DownStyle()
	if e.Protocol == ports.ProtoUDP {
		stateStyle = theme.UpStyle()
	}

	scopeStyle := theme.Soft()
	switch e.Scope {
	case ports.ScopeWildcard:
		scopeStyle = theme.UpStyle()
	case ports.ScopeLoopback:
		scopeStyle = theme.Dim()
	}

	proc := theme.Dim().Render("-")
	if e.ProcessName != "" && e.PID > 0 {
		proc = theme.Title().Render(strings.ToLower(e.ProcessName)) + " " + theme.Soft().Render(fmt.Sprintf("(%d)", e.PID))
	} else if e.PID > 0 {
		proc = theme.Soft().Render(fmt.Sprintf("pid %d", e.PID))
	}

	if termW < 64 {
		return fmt.Sprintf("  %s %s %-21s %s",
			proto,
			theme.Soft().Render(ver),
			theme.Title().Render(truncate(addr, 21)),
			proc,
		)
	}

	return fmt.Sprintf("  %s %s %s %s %s %s",
		proto,
		theme.Soft().Render(ver),
		theme.Title().Render(fmt.Sprintf("%-24s", truncate(addr, 24))),
		stateStyle.Render(fmt.Sprintf("%-6s", strings.ToLower(e.State))),
		scopeStyle.Render(fmt.Sprintf("%-8s", strings.ToLower(string(e.Scope)))),
		proc,
	)
}
