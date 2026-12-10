package ui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/programmersd21/flow/internal/render"
	"github.com/programmersd21/flow/internal/theme"
)

func heroHalfRows(termH int) int {
	switch {
	case termH >= 52:
		return 9
	case termH >= 46:
		return 8
	case termH >= 40:
		return 7
	case termH >= 34:
		return 5
	case termH >= 28:
		return 4
	case termH >= 24:
		return 3
	default:
		return 2
	}
}

func renderHeroDigits(bps float64, bits bool, download bool, shade bool) []string {
	num, _ := splitHeroNumber(bps, bits)
	rows := renderBigDigits(num)
	if !shade {
		table := theme.Gradient(download, digitSize)
		col := table[digitSize/2]
		style := lipgloss.NewStyle().Foreground(lipgloss.Color(col))
		out := make([]string, digitSize)
		for row, r := range rows {
			out[row] = style.Render(r)
		}
		return out
	}
	table := theme.Gradient(download, digitSize*2)
	out := make([]string, digitSize)
	for row, r := range rows {
		topCol := table[digitSize*2-1-row*2]
		botCol := table[digitSize*2-2-row*2]
		blockStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color(topCol)).
			Background(lipgloss.Color(botCol))
		var b strings.Builder
		runes := []rune(r)
		for i := 0; i < len(runes); {
			if runes[i] == ' ' {
				j := i + 1
				for j < len(runes) && runes[j] == ' ' {
					j++
				}
				b.WriteString(strings.Repeat(" ", j-i))
				i = j
				continue
			}
			j := i + 1
			for j < len(runes) && runes[j] != ' ' {
				j++
			}
			b.WriteString(blockStyle.Render(strings.Repeat("▀", j-i)))
			i = j
		}
		out[row] = b.String()
	}
	return out
}

func renderHeroCaption(bps float64, bits bool, download bool, stat string) string {
	_, unit := splitHeroNumber(bps, bits)
	arrow := "↑"
	if download {
		arrow = "↓"
	}
	style := theme.DownStyle()
	if !download {
		style = theme.UpStyle()
	}
	head := style.Render(arrow) + " " + theme.Muted().Render(unit)
	if stat == "" {
		return head
	}
	return head + theme.TextDim().Render(" · ") + stat
}

func joinCentered(left, right []string, totalWidth int) []string {
	n := max(len(left), len(right))
	for len(left) < n {
		left = append(left, "")
	}
	for len(right) < n {
		right = append(right, "")
	}

	const gap = 8

	half := (totalWidth - gap) / 2
	if half < 1 {
		half = 1
	}

	out := make([]string, n)

	for i := range out {
		l := lipgloss.NewStyle().
			Width(half).
			Align(lipgloss.Center).
			Render(left[i])

		r := lipgloss.NewStyle().
			Width(half).
			Align(lipgloss.Center).
			Render(right[i])

		out[i] = l + strings.Repeat(" ", gap) + r
	}

	return out
}

const (
	expoAuto   = 0.65
	expoLinear = 1.0
	expoSqrt   = 0.45
)

func scaleExponent(mode int) float64 {
	switch mode {
	case 1:
		return expoLinear
	case 2:
		return expoSqrt
	default:
		return expoAuto
	}
}

func scaleModeName(mode int) string {
	switch mode {
	case 1:
		return "linear"
	case 2:
		return "sqrt"
	default:
		return "auto"
	}
}

func graphScale(samples []float64, live float64) float64 {
	const absFloor = 10 * 1000
	peak := live
	if math.IsNaN(peak) || math.IsInf(peak, 0) || peak < 0 {
		peak = 0
	}
	for _, v := range samples {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			continue
		}
		if v > peak {
			peak = v
		}
	}
	if peak <= 0 {
		return absFloor
	}

	bodyCut := peak / 4
	bodyPeak := 0.0
	bodyCount := 0
	for _, v := range samples {
		if v <= bodyCut {
			bodyCount++
			if v > bodyPeak {
				bodyPeak = v
			}
		}
	}
	if len(samples) >= 16 && bodyCount*100 >= len(samples)*97 && bodyPeak > 0 {
		ymax := bodyPeak * 1.35
		if ymax < absFloor {
			return absFloor
		}
		return ymax
	}

	ymax := peak * 1.05
	if ymax < absFloor {
		return absFloor
	}
	return ymax
}

func stabilizeCeiling(prev, target float64) float64 {
	if math.IsNaN(target) || math.IsInf(target, 0) || target < 0 {
		target = 0
	}
	if math.IsNaN(prev) || math.IsInf(prev, 0) {
		prev = 0
	}
	if prev <= 0 || target >= prev {
		return target
	}
	return prev + (target-prev)*0.01
}

func (m Model) graphCeiling(down bool, samples []float64, live float64) float64 {
	c := m.rates.ceilUp
	if down {
		c = m.rates.ceilDown
	}
	if c > 0 {
		return c
	}
	return graphScale(samples, live)
}

func normVal(v, ceil, exponent float64) float64 {
	if ceil <= 0 {
		return 0
	}
	x := v / ceil
	if x < 0 || math.IsNaN(x) {
		x = 0
	}
	if x > 1 {
		x = 1
	}
	if exponent == 1 {
		return x
	}
	return math.Pow(x, exponent)
}

func normalizeSamples(samples []float64, maxVal, exponent float64) []float64 {
	if len(samples) == 0 || maxVal <= 0 {
		return nil
	}
	out := make([]float64, len(samples))
	for i, s := range samples {
		out[i] = normVal(s, maxVal, exponent)
	}
	return out
}

func scaleSamples(s []float64, f float64) []float64 {
	if f >= 1.0 {
		return s
	}
	out := make([]float64, len(s))
	for i, v := range s {
		out[i] = v * f
	}
	return out
}

func easeOutCubic(t float64) float64 {
	u := 1 - t
	return 1 - u*u*u
}

func isIdle(norm []float64) bool {
	if len(norm) == 0 {
		return true
	}
	for _, v := range norm {
		if v > 0.02 {
			return false
		}
	}
	return true
}

func waveTable(download bool, h int, gradient bool) []string {
	if !gradient {
		return []string{theme.GradientHex(download, 0.85)}
	}
	return theme.Gradient(download, 4*h)
}

func colorizeRows(rows []string, table []string, inverted bool) []string {
	if len(table) == 0 {
		return rows
	}
	out := make([]string, len(rows))
	for i, r := range rows {
		idx := len(rows) - 1 - i
		if inverted {
			idx = i
		}
		if len(table) > 1 {
			if len(rows) > 1 {
				idx = idx * (len(table) - 1) / (len(rows) - 1)
			} else {
				idx = 0
			}
		} else {
			idx = 0
		}
		out[i] = lipgloss.NewStyle().Foreground(lipgloss.Color(table[idx])).Render(r)
	}
	return out
}

type renderOpts struct {
	filter   DisplayFilter
	grid     bool
	glyphs   render.GlyphSet
	colorCap render.ColorCap
	gradient bool
}

func renderMirroredWave(normDown, normUp []float64, width, halfH int, o renderOpts) []string {
	if width < 8 {
		width = 8
	}
	if halfH < 1 {
		halfH = 1
	}
	lines := make([]string, 0, 2*halfH+1)
	idle := isIdle(normDown) && isIdle(normUp)
	showDown := o.filter != DisplayUpOnly
	showUp := o.filter != DisplayDownOnly
	mirrored := o.filter == DisplayBoth
	downH, upH := halfH, halfH
	if !mirrored {
		if showDown {
			downH = halfH*2 + 1
		} else {
			upH = halfH*2 + 1
		}
	}
	wave := func(norm []float64, h int, inverted bool) []string {
		if o.glyphs != render.GlyphBraille {
			return colorizeRows(render.RenderWaveform(norm, width, h, o.glyphs, inverted), waveTable(!inverted, h, o.gradient), inverted)
		}
		c := render.NewCanvas(width, h)
		if idle {
			drawIdleLine(c, inverted)
		} else {
			render.DrawAreaFill(c, norm, inverted)
			render.ColorGradient(c, waveTable(!inverted, h, o.gradient), inverted)
			if o.grid {
				drawGridlines(c, inverted)
			}
		}
		return c.RenderLinesCap(o.colorCap)
	}
	if showDown {
		lines = append(lines, wave(normDown, downH, false)...)
	}
	if mirrored {
		lines = append(lines, renderAxisRow(width))
	}
	if showUp {
		lines = append(lines, wave(normUp, upH, true)...)
	}
	return lines
}

func drawIdleLine(c *render.Canvas, inverted bool) {
	baseY := 4*c.H - 1
	if inverted {
		baseY = 0
	}
	col := theme.SubtleHex()
	for x := 0; x < 2*c.W; x += 2 {
		c.Set(x, baseY)
		c.SetColor(x/2, baseY/4, col)
	}
}

func drawGridlines(c *render.Canvas, inverted bool) {
	const frac = 0.5

	dim := theme.DimColor(theme.SubtleHex(), 0.5)
	totalRows := 4 * c.H
	var y int
	if !inverted {
		y = int(float64(totalRows-1) * (1 - frac))
	} else {
		y = int(float64(totalRows) * frac)
	}
	if y < 0 || y >= totalRows {
		return
	}
	cy := y / 4
	for cx := 0; cx < c.W; cx++ {
		if c.Cell(cx, cy) != ' ' {
			continue
		}
		c.Set(cx*2, y)
		c.SetColor(cx, cy, dim)
	}
}

func renderAxisRow(width int) string {
	if width < 1 {
		width = 1
	}
	return theme.TextDim().Render(strings.Repeat("┈", width))
}

func renderTimeLabels(width int, windowSecs int) string {
	left := theme.TextDim().Render("−" + humanWindow(windowSecs))
	right := theme.TextDim().Render("now") + theme.DownloadColor(0.55).Render(" ▎")
	lw := lipgloss.Width(left)
	rw := lipgloss.Width(right)
	gap := width - lw - rw
	if gap < 1 {
		gap = 1
	}
	return left + strings.Repeat(" ", gap) + right
}

func humanWindow(secs int) string {
	if secs >= 3600 && secs%3600 == 0 {
		return fmt.Sprintf("%dh", secs/3600)
	}
	return fmt.Sprintf("%ds", secs)
}

const (
	latencyWarnMs = 60.0
	latencyBadMs  = 150.0
)

func latencyStyle(ms float64) lipgloss.Style {
	switch {
	case ms >= latencyBadMs:
		return theme.BadStyle()
	case ms >= latencyWarnMs:
		return theme.WarnStyle()
	default:
		return lipgloss.NewStyle().Foreground(lipgloss.Color(theme.GetAccentColor())).Bold(true)
	}
}

func renderHeroStats(m Model, width int) string {
	leftParts := []string{theme.TextDim().Render("today")}
	var totals []string
	if m.displayFilter != DisplayUpOnly {
		totals = append(totals,
			theme.DownloadColor(0.6).Render("↓")+" "+
				theme.Soft().Bold(true).Render(formatBytes(m.tracker.TodayDown)))
	}
	if m.displayFilter != DisplayDownOnly {
		totals = append(totals,
			theme.UploadColor(0.6).Render("↑")+" "+
				theme.Soft().Bold(true).Render(formatBytes(m.tracker.TodayUp)))
	}
	left := strings.Join(leftParts, "  ")
	if len(totals) > 0 {
		left += "  " + strings.Join(totals, "   ")
	}

	right := ""
	if len(m.procs) > 0 && width >= 72 {
		top := m.procs[0]
		name := top.Name
		if p := strings.LastIndexByte(name, '/'); p >= 0 && p+1 < len(name) {
			name = name[p+1:]
		}
		budget := width - lipgloss.Width(left) - 18
		if budget >= 6 {
			right = theme.TextDim().Render("top") + " " +
				theme.Muted().Render(truncate(name, budget)) + " " +
				theme.Soft().Render(fmt.Sprintf("%d", top.Connections)) +
				theme.TextDim().Render(" conns")
		}
	}

	if right == "" {
		if lipgloss.Width(left) > width {
			return clipCols(left, width)
		}
		return left
	}
	line := spread(left, right, width)
	if lipgloss.Width(line) > width {
		return clipCols(line, width)
	}
	return line
}

func renderHeroHeader(m Model, width int) string {
	left := theme.Title().Render("flow") + " " + theme.Dim().Render(versionLabel())

	sep := theme.TextDim().Render(" · ")
	parts := make([]string, 0, 4)

	dotStyle := theme.TextDim()
	if m.rates.animDown > 1000 || m.rates.animUp > 1000 {
		dotStyle = theme.DownloadColor(0.5 + 0.5*m.rates.samplePulse)
	}
	parts = append(parts, dotStyle.Render("●")+" "+theme.Muted().Render(m.iface.name))

	switch {
	case m.rates.pingFailed && m.pingTarget() != "":
		if m.rates.pingTimeout {
			parts = append(parts, theme.Dim().Render("timeout"))
		} else {
			parts = append(parts, theme.Dim().Render("failed"))
		}
	case m.rates.pingLatency > 0 && m.pingTarget() != "":
		ms := m.rates.pingLatency.Seconds() * 1000
		parts = append(parts, latencyStyle(ms).Render(fmt.Sprintf("%.0fms", ms)))
	case m.pingTarget() != "":
		parts = append(parts, theme.Dim().Render("measuring"))
	}

	switch m.displayFilter {
	case DisplayDownOnly:
		parts = append(parts, theme.DownloadColor(0.7).Render("↓ only"))
	case DisplayUpOnly:
		parts = append(parts, theme.UploadColor(0.7).Render("↑ only"))
	}

	if m.paused {
		parts = append(parts, theme.UploadColor(0.7).Render("paused"))
	}

	right := strings.Join(parts, sep)
	for len(parts) > 0 && lipgloss.Width(left)+2+lipgloss.Width(right) > width {
		parts = parts[:len(parts)-1]
		right = strings.Join(parts, sep)
	}

	line := left
	if len(parts) > 0 {
		line = spread(left, right, width)
	}
	if lipgloss.Width(line) > width {
		return clipCols(line, width)
	}
	return line
}

func miniContentLines(m Model, contentW, termH int) []string {

	halfH := 3
	for termH-5-2*halfH < 0 && halfH > 1 {
		halfH--
	}

	lines := make([]string, 0, termH)
	if !m.hideChrome {
		lines = append(lines, renderHeroHeader(m, contentW))
		lines = append(lines, GapRow)
	}

	downNum := theme.DownStyle().Render("↓ " + m.FormatBps(m.rates.animDown))
	upNum := theme.UpStyle().Render("↑ " + m.FormatBps(m.rates.animUp))
	showDown := m.displayFilter != DisplayUpOnly
	showUp := m.displayFilter != DisplayDownOnly
	var numLine string
	switch {
	case showDown && showUp:
		numLine = spread(downNum, upNum, contentW)
	case showDown:
		numLine = downNum
	default:
		numLine = upNum
	}
	lines = append(lines, numLine)
	lines = append(lines, GapRow)

	downSamples := render.Smooth(m.windowedHist(true), m.cfg.Graph.Smoothing)
	upSamples := render.Smooth(m.windowedHist(false), m.cfg.Graph.Smoothing)
	downCeil := m.graphCeiling(true, downSamples, m.rates.animDown)
	upCeil := m.graphCeiling(false, upSamples, m.rates.animUp)
	expo := scaleExponent(m.scaleMode)
	lines = append(lines, renderMirroredWave(
		normalizeSamples(downSamples, downCeil, expo),
		normalizeSamples(upSamples, upCeil, expo),
		contentW, halfH,
		renderOpts{
			filter: m.displayFilter,
			grid:   m.showGrid && m.cfg.GridlinesEnabled(),
			glyphs: m.glyphSet, colorCap: m.colorCap, gradient: m.cfg.GradientEnabled(),
		},
	)...)
	windowSecs := m.windowSecs
	if windowSecs <= 0 {
		windowSecs = 60
	}
	lines = append(lines, renderTimeLabels(contentW, windowSecs))
	return lines
}

func heroContentLines(m Model, contentW, termH int) []string {
	halfH := heroHalfRows(termH)

	fixed := 1 + 1 + 6 + 1 + 1 + 1 + 1 + 1 + 1 + 1 + 2
	for termH-fixed-2*halfH < 0 && halfH > 1 {
		halfH--
	}

	narrow := contentW < 60

	launchT := 1.0
	if !m.launchDone && !m.noAnim {
		elapsed := time.Since(m.launchStart).Seconds()
		launchT = easeOutCubic(math.Min(elapsed/0.6, 1.0))
	}

	lines := make([]string, 0, termH)

	if !m.hideChrome {
		lines = append(lines, renderHeroHeader(m, contentW))
		lines = append(lines, GapRow)
	}

	downCap := theme.DownloadColor(0.45).Render("peak ") +
		theme.DownloadColor(0.7).Bold(true).Render(m.FormatBps(maxf(m.tracker.PeakDown, m.rates.animDown)))
	upCap := theme.UploadColor(0.45).Render("session ") +
		theme.UploadColor(0.7).Bold(true).Render(formatBytes(m.tracker.TodayUp))

	downBlock := renderHeroDigits(m.rates.animDown*launchT, m.bitsMode, true, m.cfg.DigitShadingEnabled())
	upBlock := renderHeroDigits(m.rates.animUp*launchT, m.bitsMode, false, m.cfg.DigitShadingEnabled())

	downBlock = append(downBlock, renderHeroCaption(m.rates.animDown*launchT, m.bitsMode, true, downCap))
	upBlock = append(upBlock, renderHeroCaption(m.rates.animUp*launchT, m.bitsMode, false, upCap))

	showDown := m.displayFilter != DisplayUpOnly
	showUp := m.displayFilter != DisplayDownOnly

	switch {
	case showDown && showUp && !narrow:
		lines = append(lines, joinCentered(downBlock, upBlock, contentW)...)
	case showDown && showUp && narrow:
		lines = append(lines, downBlock...)
		lines = append(lines, GapRow)
		lines = append(lines, upBlock...)
	case showDown:
		lines = append(lines, downBlock...)
	default:
		lines = append(lines, upBlock...)
	}
	lines = append(lines, GapRow)

	downSamples := m.windowedHist(true)
	upSamples := m.windowedHist(false)

	downSamples = render.Smooth(downSamples, m.cfg.Graph.Smoothing)
	upSamples = render.Smooth(upSamples, m.cfg.Graph.Smoothing)
	downCeil := m.graphCeiling(true, downSamples, m.rates.animDown)
	upCeil := m.graphCeiling(false, upSamples, m.rates.animUp)
	expo := scaleExponent(m.scaleMode)
	if launchT < 1.0 {
		downSamples = scaleSamples(downSamples, launchT)
		upSamples = scaleSamples(upSamples, launchT)
	}

	normDown := normalizeSamples(downSamples, downCeil, expo)
	normUp := normalizeSamples(upSamples, upCeil, expo)
	waveLines := renderMirroredWave(
		normDown, normUp, contentW, halfH,
		renderOpts{
			filter: m.displayFilter,
			grid:   m.showGrid && m.cfg.GridlinesEnabled(),
			glyphs: m.glyphSet, colorCap: m.colorCap, gradient: m.cfg.GradientEnabled(),
		},
	)
	lines = append(lines, waveLines...)
	windowSecs := m.windowSecs
	if windowSecs <= 0 {
		windowSecs = 60
	}
	lines = append(lines, renderTimeLabels(contentW, windowSecs))
	lines = append(lines, GapRow)

	lines = append(lines, theme.TextDim().Render(strings.Repeat("─", contentW)))

	lines = append(lines, renderHeroStats(m, contentW))
	lines = append(lines, GapRow)

	var statusParts []string
	if m.paused {
		statusParts = append(statusParts, theme.UploadColor(0.7).Render("paused"))
	}
	if m.bitsMode {
		statusParts = append(statusParts, theme.TextDim().Render("bits"))
	}
	switch m.displayFilter {
	case DisplayDownOnly:
		statusParts = append(statusParts, theme.TextDim().Render("↓ only"))
	case DisplayUpOnly:
		statusParts = append(statusParts, theme.TextDim().Render("↑ only"))
	}
	if m.refreshInterval != 100*time.Millisecond {
		statusParts = append(statusParts, theme.TextDim().Render("⟳ "+formatInterval(m.refreshInterval)))
	}
	if m.scaleMode != 0 {
		statusParts = append(statusParts, theme.TextDim().Render(scaleModeName(m.scaleMode)))
	}
	if m.over.toast != "" {

		statusParts = []string{theme.Soft().Render(m.over.toast)}
	}
	if !m.hideChrome && len(statusParts) > 0 {
		footerStyle := lipgloss.NewStyle().Width(contentW).Align(lipgloss.Center)
		lines = append(lines, footerStyle.Render(strings.Join(statusParts, " · ")))
		lines = append(lines, GapRow)
	}

	if m.hideChrome {
		return lines
	}
	footerStyle := lipgloss.NewStyle().Width(contentW).Align(lipgloss.Center)
	renderKey := func(k, desc string) string {
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color(theme.GetTextSoftColor())).
			Bold(true).
			Render(k) + " " + theme.Dim().Render(desc)
	}
	appHints := []string{
		renderKey("q", "quit"),
		renderKey("m", "mode"),
		renderKey("d", "filter"),
		renderKey("t", "theme"),
		renderKey("?", "help"),
	}
	linkHints := []string{
		renderKey("g", "github"),
		renderKey("u", "issues"),
		renderKey("x", "discuss"),
		renderKey("$", "sponsor"),
	}
	lines = append(lines, footerStyle.Render(strings.Join(appHints, " · ")))
	lines = append(lines, footerStyle.Render(strings.Join(linkHints, " · ")))

	return lines
}
