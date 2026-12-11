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
			desc: "disable launch animation and rate/peak pulses",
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
			get:  func(m Model) bool { return m.pingTarget() != "" },
			set: func(m *Model, on bool) {
				m.cfg.Latency.Enabled = on
				m.pingDisabled = !on

				m.pingGen++
				if !on {
					m.rates.pingLatency = 0
					m.rates.pingFailed = false
					m.rates.pingTimeout = false
				}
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

	if items[idx].name == "ping" && !wasOn {
		return m.quickPing()
	}
	return nil
}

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

	visibleItems := h - 8
	if m.hideChrome {
		visibleItems = h - 2
	}
	if visibleItems < 1 {
		visibleItems = 1
	}
	startItem := 0
	if len(items) > visibleItems {
		startItem = index - visibleItems/2
		if startItem > len(items)-visibleItems {
			startItem = len(items) - visibleItems
		}
		if startItem < 0 {
			startItem = 0
		}
	}
	endItem := min(len(items), startItem+visibleItems)

	boxW := w
	if w > 40 {
		boxW -= 4
	}
	if boxW > 100 {
		boxW = 100
	}
	descBudget := boxW - 6 - 2 - 18 - 2 - 3 - 2
	if descBudget < 8 {
		descBudget = 8
	}

	title := theme.Title().Bold(true).Render("flow") + "  " + theme.Dim().Render("settings")
	var rows []string
	if !m.hideChrome {
		rows = append(rows, "", "  "+title, "  "+theme.Dim().Render("j/k move · enter toggle · esc close"), "")
	}

	for i, item := range items[startItem:endItem] {
		i += startItem
		label := item.name
		if len(label) < 18 {
			label += strings.Repeat(" ", 18-len(label))
		}

		stateText := "off"
		if item.get(m) {
			stateText = "on "
		}
		state := theme.Dim().Render(stateText)
		if item.get(m) {
			state = theme.GoodStyle().Render(stateText)
		}
		line := "  " + label + "  " + state + "  " + theme.Muted().Render(truncate(item.desc, descBudget))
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
