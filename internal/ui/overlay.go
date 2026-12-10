package ui

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
)

func overlayBox(rows []string, border color.Color, termW, termH int) string {
	if termW <= 0 {
		termW = 80
	}
	if termH <= 0 {
		termH = 24
	}

	inner := termH - 2
	if inner > 0 && len(rows) > inner {
		rows = rows[:inner]
	}
	if len(rows) == 0 {
		return ""
	}

	if termW < 8 || termH < 4 {

		out := make([]string, 0, len(rows))
		for _, r := range rows {
			out = append(out, clipCols(r, termW))
		}
		return strings.Join(out, "\n")
	}

	boxW := termW
	if termW > 40 {
		boxW -= 4
	}
	if boxW > 100 {
		boxW = 100
	}
	if boxW < 8 {
		boxW = 8
	}

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(border).
		Padding(0, 2).
		MaxWidth(boxW).
		MaxHeight(termH).
		Render(strings.Join(rows, "\n"))

	return clipBlock(box, termW, termH)
}

func clipBlock(s string, termW, termH int) string {
	lines := strings.Split(s, "\n")
	if len(lines) > termH {
		lines = lines[:termH]
	}
	for i, l := range lines {
		lines[i] = clipCols(l, termW)
	}
	return strings.Join(lines, "\n")
}

func clipCols(line string, termW int) string {
	if termW <= 0 || lipgloss.Width(line) <= termW {
		return line
	}
	var b strings.Builder
	w := 0
	inEscape := false
	for _, r := range line {
		if inEscape {
			b.WriteRune(r)
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEscape = false
			}
			continue
		}
		if r == 0x1b {
			inEscape = true
			b.WriteRune(r)
			continue
		}
		rw := lipgloss.Width(string(r))
		if w+rw > termW {
			break
		}
		b.WriteRune(r)
		w += rw
	}

	b.WriteString("\x1b[0m")
	return b.String()
}
