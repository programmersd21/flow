package ui

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/programmersd21/flow/internal/config"
	"github.com/programmersd21/flow/internal/theme"
)

type settingItem struct {
	name string
	desc string
	get  func(m Model) bool
	set  func(m *Model, on bool)
}

func boolPointer(v bool) *bool { return &v }

// settingsItems is the single source of truth for the in-app settings menu:
// the renderer, the cursor and persistence all read the same list.
func settingsItems() []settingItem {
	return []settingItem{
		{
			name: "big-digit shading",
			desc: "graded hero numbers; off for a flat, clean look",
			get:  func(m Model) bool { return m.cfg.DigitShadingEnabled() },
			set:  func(m *Model, on bool) { m.cfg.UI.DigitShading = boolPointer(on) },
		},
		{
			name: "waveform shading",
			desc: "vertical gradient in the graph",
			get:  func(m Model) bool { return m.cfg.GradientEnabled() },
			set:  func(m *Model, on bool) { m.cfg.UI.Gradient = boolPointer(on) },
		},
		{
			name: "live edge",
			desc: "soft shading where new samples enter",
			get:  func(m Model) bool { return m.cfg.GlowEnabled() },
			set:  func(m *Model, on bool) { m.cfg.UI.Glow = boolPointer(on) },
		},
		{
			name: "burst ripple",
			desc: "traveling highlight on traffic spikes",
			get:  func(m Model) bool { return m.cfg.RippleEnabled() },
			set:  func(m *Model, on bool) { m.cfg.UI.Ripple = boolPointer(on) },
		},
		{
			name: "gridlines",
			desc: "faint scale rule in empty graph space",
			get:  func(m Model) bool { return m.showGrid && m.cfg.GridlinesEnabled() },
			set: func(m *Model, on bool) {
				m.showGrid = on
				m.cfg.Graph.Gridlines = boolPointer(on)
			},
		},
		{
			name: "reduced motion",
			desc: "disable launch, pulse and ripple",
			get:  func(m Model) bool { return m.noAnim },
			set: func(m *Model, on bool) {
				m.noAnim = on
				if on {
					m.cfg.NoAnim = true
					m.cfg.UI.Animations = boolPointer(false)
					m.launchDone = true
				} else {
					m.cfg.NoAnim = false
					m.cfg.UI.Animations = boolPointer(true)
				}
			},
		},
		{
			name: "bits / bytes",
			desc: "unit mode for all readouts",
			get:  func(m Model) bool { return m.bitsMode },
			set: func(m *Model, on bool) {
				m.bitsMode = on
				m.cfg.Bits = on
			},
		},
		{
			name: "ping",
			desc: "latency probes on",
			get:  func(m Model) bool { return m.cfg.Latency.Enabled },
			set: func(m *Model, on bool) {
				m.cfg.Latency.Enabled = on
			},
		},
	}
}

func (m *Model) toggleSetting(idx int) tea.Cmd {
	items := settingsItems()
	if idx < 0 || idx >= len(items) {
		return nil
	}
	wasOn := items[idx].get(*m)
	items[idx].set(m, !wasOn)
	if err := config.Save(m.saveConfig()); err != nil {
		m.over.toast = "settings not saved: " + err.Error()
		m.over.toastAt = time.Now()
	}
	// Turning latency probes on must start the probe chain now: nothing
	// else re-arms it, and the readout would sit on "measuring" forever.
	if items[idx].name == "ping" && !wasOn {
		return m.quickPing()
	}
	return nil
}

// renderSettings draws a compact, keyboard-driven menu. It reuses overlayBox
// so it inherits the same terminal-size guarantees as help and themes.
func renderSettings(m Model) string {
	w, h := m.width, m.height
	if w <= 0 {
		w = 80
	}
	if h <= 0 {
		h = 24
	}

	items := settingsItems()
	index := m.over.settingsIdx
	if index < 0 {
		index = 0
	}
	if index >= len(items) {
		index = len(items) - 1
	}

	title := theme.Title().Bold(true).Render("flow") + "  " + theme.Dim().Render("settings")
	var rows []string
	if !m.hideChrome {
		rows = append(rows, "", "  "+title, "  "+theme.Dim().Render("j/k move · enter toggle · esc close"), "")
	}

	for i, item := range items {
		label := item.name
		if len(label) < 18 {
			label += strings.Repeat(" ", 18-len(label))
		}
		// Fixed-width state field ("on " vs "off"): without it, toggling the
		// widest row changes the modal's width and the whole box jumps
		// sideways.
		stateText := "off"
		if item.get(m) {
			stateText = "on "
		}
		state := theme.Dim().Render(stateText)
		if item.get(m) {
			state = theme.GoodStyle().Render(stateText)
		}
		line := "  " + label + "  " + state + "  " + theme.Muted().Render(item.desc)
		if i == index {
			line = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(theme.GetAccentColor())).Render("›" + line[1:])
		} else {
			line = theme.Dim().Render(" ") + line[1:]
		}
		rows = append(rows, line)
	}

	if !m.hideChrome {
		rows = append(rows, "")
		if m.over.toast != "" {
			// Bound the toast to the widest item row so a long save error
			// cannot widen (and shift) the modal either.
			maxRowW := 0
			for _, r := range rows {
				if w := lipgloss.Width(r); w > maxRowW {
					maxRowW = w
				}
			}
			rows = append(rows, "  "+theme.BadStyle().Render(truncate(m.over.toast, maxRowW-2)))
		} else {
			rows = append(rows, "  "+theme.Dim().Render("changes are saved to your config"))
		}
	}
	return centerFrame(overlayBox(rows, lipgloss.Color(theme.GetBorderColor()), w, h), w, h)
}
