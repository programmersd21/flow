package ui

import (
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/programmersd21/flow/internal/history"
)

func TestCompactViewRendersMinimalRows(t *testing.T) {
	tracker := history.NewTracker()
	tracker.PeakDown = 7 * 1024
	tracker.PeakUp = 9 * 1024
	m := baseModel(t, 80, 24)
	m.viewMode = ViewCompact
	m.displayFilter = DisplayBoth
	m.rates.animDown, m.rates.animUp = 3*1024, 5*1024
	m.rates.rollingMaxDown, m.rates.rollingMaxUp = 3*1024, 5*1024
	m.refreshInterval = time.Second
	m.tracker = tracker

	content := strings.Join(dashboardContentLines(m, ViewCompact), "\n")
	for _, text := range []string{"download", "upload", "3 KB/s", "5 KB/s", "7 KB/s", "9 KB/s"} {
		if count := strings.Count(content, text); count != 1 {
			t.Errorf("Compact view contains %q %d times; expected once", text, count)
		}
	}
	if strings.ContainsAny(content, "╭╮╰╯│") {
		t.Errorf("Compact view contains box-drawing chrome: %q", content)
	}
	if got := lipgloss.Width(content); got > 80 {
		t.Errorf("Compact view width = %d; expected at most 80", got)
	}
}

func TestViewNeverExceedsTerminalHeight(t *testing.T) {
	widths := []int{30, 40, 50, 60, 70, 80, 100, 120}
	heights := []int{4, 6, 10, 14, 16, 18, 20, 22, 24, 26, 28, 30, 32, 36, 40, 50}

	for _, w := range widths {
		for _, h := range heights {
			m := baseModel(t, w, h)
			m.refreshInterval = time.Second

			mode, lines := pickViewModeAndContent(m)
			if mode == ViewTiny {
				continue
			}

			rawLines := len(lines)
			if rawLines > h {
				t.Errorf("w=%d h=%d mode=%v: %d lines exceeds terminal height %d", w, h, mode, rawLines, h)
			}
		}
	}
}

func TestHelpOverlayFitsTerminal(t *testing.T) {
	sizes := [][2]int{
		{80, 24}, {100, 30}, {140, 40},
		{60, 20}, {60, 15}, {40, 12}, {50, 10},
		{120, 30}, {100, 18}, {70, 16},
	}
	for _, sz := range sizes {
		w, h := sz[0], sz[1]
		m := baseModel(t, w, h)
		m.over.help = true
		out := renderHelp(m)
		lines := strings.Split(out, "\n")
		if len(lines) > h {
			t.Errorf("%dx%d: help frame has %d lines, exceeds height %d", w, h, len(lines), h)
		}
		for i, ln := range lines {
			if got := lipgloss.Width(ln); got > w {
				t.Errorf("%dx%d: line %d width %d exceeds %d: %q", w, h, i, got, w, ln)
			}
		}
		if !strings.Contains(out, "keyboard shortcuts") {
			t.Errorf("%dx%d: missing title", w, h)
		}
		if !strings.Contains(out, "esc") {
			t.Errorf("%dx%d: missing close hint", w, h)
		}
	}
}

func TestEffectiveViewModeFitsBeforeClamping(t *testing.T) {
	widths := []int{60, 70, 80, 100, 120}
	heights := []int{16, 18, 20, 22, 24, 26, 28, 30, 32, 36, 40, 50}

	for _, w := range widths {
		for _, h := range heights {
			m := baseModel(t, w, h)
			m.refreshInterval = time.Second

			mode, lines := pickViewModeAndContent(m)
			if mode == ViewTiny {
				continue
			}

			content := strings.Join(lines, "\n")
			got := strings.Count(content, "\n") + 1
			if got > h {
				t.Errorf("w=%d h=%d: mode=%v needs %d lines, exceeds height %d", w, h, mode, got, h)
			}
		}
	}
}

func TestThemeMenuNeverOverflows(t *testing.T) {
	sizes := [][2]int{
		{80, 24}, {60, 20}, {100, 40}, {50, 14},
		{120, 30}, {70, 18}, {40, 12}, {200, 60}, {30, 10},
	}
	for _, sz := range sizes {
		w, h := sz[0], sz[1]
		for _, sel := range []int{0, 3, 7, 10} {
			m := baseModel(t, w, h)
			m.over.themes = true
			m.over.themeIndex = sel
			out := renderThemes(m)
			lines := strings.Split(out, "\n")
			if len(lines) > h {
				t.Errorf("%dx%d sel=%d: menu is %d lines, exceeds height %d",
					w, h, sel, len(lines), h)
			}
			if got := lipgloss.Width(out); got > w {
				t.Errorf("%dx%d sel=%d: menu width %d exceeds %d", w, h, sel, got, w)
			}

			if !strings.Contains(stripANSI(out), "esc") {
				t.Errorf("%dx%d sel=%d: footer hint missing (menu clipped)", w, h, sel)
			}
		}
	}
}

func TestThemePickerSwatchesUseStableASCIIIcons(t *testing.T) {
	m := baseModel(t, 100, 30)
	m.over.themes = true
	got := stripANSI(renderThemes(m))
	if !strings.Contains(got, "d u") {
		t.Fatalf("theme picker should show ascii download/upload swatches, got:\n%s", got)
	}
	if strings.Contains(got, "●") {
		t.Fatal("theme picker still uses the font-dependent dot glyph")
	}
}

func TestThemePickerSelectionUsesPointer(t *testing.T) {
	m := baseModel(t, 100, 30)
	m.over.themes = true
	plain := stripANSI(renderThemes(m))
	for _, line := range strings.Split(plain, "\n") {
		if strings.Contains(line, "atelier") {
			if !strings.Contains(line, "> d u  atelier") {
				t.Fatalf("selected theme should use a > pointer: %q", line)
			}
			if strings.Contains(line, "[") || strings.Contains(line, "]") {
				t.Fatalf("selected theme should not use bracket decorations: %q", line)
			}
			return
		}
	}
	t.Fatal("selected Atelier row not found")
}

func TestResizePreservesGraphHistory(t *testing.T) {
	m := baseModel(t, 80, 24)
	m.refreshInterval = time.Second
	for i := 0; i < 300; i++ {
		m.downHist.Push(float64(i) * 1000)
		m.upHist.Push(float64(i) * 100)
	}
	wantDown := m.downHist.Slice()
	wantUp := m.upHist.Slice()

	sizes := [][2]int{{20, 5}, {40, 10}, {200, 60}, {60, 18}, {1, 1}, {80, 24}}
	for _, sz := range sizes {
		next, _ := m.Update(tea.WindowSizeMsg{Width: sz[0], Height: sz[1]})
		m = next.(Model)
		if !slices.Equal(m.downHist.Slice(), wantDown) {
			t.Fatalf("resize to %dx%d changed download history", sz[0], sz[1])
		}
		if !slices.Equal(m.upHist.Slice(), wantUp) {
			t.Fatalf("resize to %dx%d changed upload history", sz[0], sz[1])
		}
	}
}

func TestViewFitsAnyTerminal(t *testing.T) {
	heights := []int{1, 2, 3, 5, 8, 12, 18, 24, 40}
	for w := 1; w <= 82; w++ {
		for _, h := range heights {
			m := baseModel(t, w, h)
			m.refreshInterval = time.Second
			out := m.View().Content
			lines := strings.Split(out, "\n")
			if len(lines) > h {
				t.Fatalf("%dx%d: View has %d lines", w, h, len(lines))
			}
			for i, line := range lines {
				if got := lipgloss.Width(line); got > w {
					t.Fatalf("%dx%d: line %d width %d: %q", w, h, i, got, truncate(line, 40))
				}
			}
		}
	}
}
