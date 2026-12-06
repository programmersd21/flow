package ui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/programmersd21/flow/internal/render"
	"github.com/programmersd21/flow/internal/theme"
)

// ─── hero view ───────────────────────────────────────────────────────────────
//
// Layout (top to bottom):
//   1. header:  flow v0.3.2  ............  ● iface · latency
//   2. hero numbers: big digits download (left) / upload (right)
//   3. mirrored braille waveform (down above axis, up below)
//   4. time labels:  -60s ... now ▏
//   5. stats row:  today totals, ping, top talker
//   6. iface · status line + FROZEN footer (byte-identical to v0.3.1)

// heroHalfRows is the number of terminal rows per waveform half (down or up).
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

// renderHeroDigits renders the big-digit block for one direction.
//
// It returns exactly digitSize rows of pure glyphs, all the same width. The
// arrow and unit deliberately do NOT go on the baseline row: that made the last
// row wider than the four above it, so the block stopped being tabular and a
// fragment of the number read as detached debris — clearest on the upload side,
// where the block is right-aligned.
func renderHeroDigits(bps float64, bits bool, download bool, shade bool) []string {
	num, _ := splitHeroNumber(bps, bits)
	rows := renderBigDigits(num)

	out := make([]string, 0, digitSize)
	for row, r := range rows {
		// A restrained top-to-bottom shade gives the bitmap depth while
		// retaining the same fixed-width cells and direction-specific hue.
		out = append(out, heroDigitStyle(row, download, shade).Render(r))
	}
	return out
}

func heroDigitStyle(row int, download bool, shade bool) lipgloss.Style {
	row = max(0, min(digitSize-1, row))
	intensity := 0.55
	if shade {
		intensity = 0.02 + 0.245*float64(digitSize-1-row)
	}
	if download {
		return theme.DownloadColor(intensity)
	}
	return theme.UploadColor(intensity)
}

// renderHeroCaption is the row directly beneath a digit block. The arrow and
// unit sit on the LEFT, followed by the stat, so nothing hangs off the digits
// and the whole line stays tabular:
//
//	↓ KB/s · peak 4.5 MB/s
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

// joinCentered renders the hero blocks into two equal-width columns.
// Each row is centered inside its column, and the resulting line is exactly
// totalWidth wide. The caller is responsible for centering the frame.
//
// Both columns share one width derived from the layout — never from the
// content. Sizing columns from content (widest row, per-block axes) let a
// changing caption move the numbers, which is what made the pair drift and
// read as broken. Content changes; geometry doesn't.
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

// ─── vertical scaling ───────────────────────────────────────────────────────

// Vertical-axis compression exponents per scale mode (`S` cycles them).
//
// Real traffic spans a huge dynamic range — a 70 KB/s idle floor next to an
// 8 MB/s burst is 120x — and a purely linear axis crushes everything below
// the peak into an invisible sliver. The default "auto" uses a gentle curve
// so the idle floor and a steady plateau are both legible while bursts still
// reach the top of the half.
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

// graphScale picks the y-axis ceiling for one waveform half.
//
// The ceiling tracks the peak of the *visible window*, not a long-lived
// rolling max. Two earlier versions were wrong in opposite directions:
//
//   - Ceiling from a rolling max: a burst that had already scrolled off
//     squashed everything still on screen into an invisible sliver.
//   - Ceiling pinned to peak*0.6 "to avoid magnifying a lone spike": when
//     traffic is steady, typical values sat ABOVE that ceiling, so the whole
//     waveform clipped to solid blocks and lost all shape. That looked like a
//     rendering bug and was one.
//
// Peak*1.05 never clips visible data. sqrt compression alone still lets a
// 100x one-sample spike flatten the rest of the window to a couple of
// percent, so a clear outlier (peak more than 4x the body) scales to the body
// instead; the spike clips at the top while normal traffic stays readable.
// live is the current animated rate, included so a just-arrived sample gets
// headroom even before it enters the smoothed history.
func graphScale(samples []float64, live float64) float64 {
	const absFloor = 10 * 1000 // 10 KB/s: noise must not fill the screen
	peak := live
	for _, v := range samples {
		if v > peak {
			peak = v
		}
	}
	if peak <= 0 {
		return absFloor
	}

	// Isolate a lone spike: count samples that sit in the body (below a
	// quarter of the peak). If essentially the whole window is body, the peak
	// is a transient and the y-axis should follow typical traffic.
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

// normVal maps one bps value into [0,1] with the ceiling and compression.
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

// normalizeSamples scales raw bps samples into [0,1] with the ceiling and
// the vertical compression curve.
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

// scaleSamples multiplies all samples by f (launch fill-from-axis effect).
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

// easeOutCubic: 1-(1-t)^3, the standard launch/transition easing.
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

// idlePulseBrightness returns a slow breathing factor in [0.92, 1.08].
func idlePulseBrightness(now time.Time) float64 {
	phase := float64(now.UnixMilli()%4000) / 4000.0 * 2 * math.Pi
	return 1.0 + 0.08*math.Sin(phase)
}

// graphShadeFloor keeps low-traffic rows readable. The rest of the ramp uses
// the theme's full gradient, so the crest stays bright while a quiet graph
// still has visible color at the axis.
const graphShadeFloor = 0.10

// graphGradientPos maps a row position (0 at the axis, 1 at the crest) into
// the theme gradient. The floor is intentionally gentle: strong shading must
// not turn low traffic into a black smear.
func graphGradientPos(t float64) float64 {
	t = math.Max(0, math.Min(1, t))
	return graphShadeFloor + (1-graphShadeFloor)*t
}

// graphRowStyle paints one waveform band with the graph gradient.
func graphRowStyle(download bool, t float64) lipgloss.Style {
	pos := graphGradientPos(t)
	if theme.UsesANSI() {
		if download {
			return theme.DownloadColor(pos)
		}
		return theme.UploadColor(pos)
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(theme.GradientHex(download, pos)))
}

// buildThemeLUT builds a 64-step gradient LUT from the active theme.
//
// ANSI themes yield a palette LUT: their colors are terminal palette indices,
// which have no RGB representation. Feeding them through hexToRGBRender (as an
// RGB LUT would) read every index as black, which painted the entire waveform
// black on the `ansi` theme.
func buildThemeLUT(download bool) *render.LUT {
	const steps = 64
	if theme.UsesANSI() {
		pal := make([]string, steps)
		for i := range pal {
			pal[i] = theme.GradientHex(download, graphGradientPos(float64(i)/float64(steps-1)))
		}
		return &render.LUT{Palette: pal}
	}
	table := make([]render.RGB, steps)
	for i := range table {
		table[i] = hexToRGBRender(theme.GradientHex(download, graphGradientPos(float64(i)/float64(steps-1))))
	}
	return &render.LUT{Steps: table}
}

func hexToRGBRender(hex string) render.RGB {
	var r, g, b uint8
	if len(hex) == 7 && hex[0] == '#' {
		_, _ = fmt.Sscanf(hex, "#%02x%02x%02x", &r, &g, &b)
	}
	return render.RGB{R: r, G: g, B: b}
}

// flatLUT builds a single-color LUT for the no-gradient path. Palette indices
// are kept as indices; only "#rrggbb" values go down the RGB path.
func flatLUT(style lipgloss.Style) *render.LUT {
	col := theme.SubtleHex() // fallback, not a design color
	if v, ok := style.GetForeground().(lipgloss.Color); ok {
		col = string(v)
	}
	if !strings.HasPrefix(col, "#") {
		return &render.LUT{Palette: []string{col}}
	}
	return &render.LUT{Steps: []render.RGB{hexToRGBRender(col)}}
}

// dimHexStr scales a theme color toward black for fixed chrome tones
// (gridline, peak line) so they track the active theme instead of being
// hardcoded literals. Delegates to theme.DimColor, which is a no-op for ANSI
// palette indices rather than mis-parsing them as hex into black.
func dimHexStr(col string, f float64) string {
	return theme.DimColor(col, f)
}

// tintRows colors uncolored fallback-glyph rows with a single mid tone.
func tintRows(rows []string, download bool) []string {
	style := theme.DownloadColor(0.6)
	if !download {
		style = theme.UploadColor(0.6)
	}
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = style.Render(r)
	}
	return out
}

// ─── waveform ───────────────────────────────────────────────────────────────

// renderOpts bundles waveform options so the signature stays small.
type renderOpts struct {
	now                  time.Time
	filter               DisplayFilter
	rippleDown, rippleUp time.Time
	noAnim               bool
	glow                 bool
	ripple               bool
	scaleMode            int
	grid                 bool
	glyphs               render.GlyphSet
	colorCap             render.ColorCap
	gradient             bool
}

// renderMirroredWave renders the mirrored braille waveform: download above
// the center axis, upload below it. Samples must already be normalized to
// [0,1] by the caller (single normalization point, shared with peak-hold).
func renderMirroredWave(normDown, normUp []float64, width, halfH int, o renderOpts) []string {
	if width < 8 {
		width = 8
	}
	if halfH < 1 {
		halfH = 1
	}

	downLUT := buildThemeLUT(true)
	upLUT := buildThemeLUT(false)

	lines := make([]string, 0, 2*halfH+1)

	idle := isIdle(normDown) && isIdle(normUp)
	pulse := idlePulseBrightness(o.now)

	showDown := o.filter != DisplayUpOnly
	showUp := o.filter != DisplayDownOnly
	mirrored := o.filter == DisplayBoth

	downH, upH := halfH, halfH
	if !mirrored {
		// A lone direction gets the full height.
		if showDown {
			downH = halfH*2 + 1
		} else {
			upH = halfH*2 + 1
		}
	}

	if showDown {
		if o.glyphs != render.GlyphBraille {
			lines = append(lines, tintRows(render.RenderWaveform(normDown, width, downH, o.glyphs, false), true)...)
		} else {
			c := render.NewCanvas(width, downH)
			if idle {
				drawIdleLine(c, pulse, false)
			} else {
				render.DrawAreaFill(c, normDown, false)
				if o.gradient {
					render.ColorRows(c, downLUT, false)
				} else {
					render.ColorRows(c, flatLUT(theme.DownloadColor(0.85)), false)
				}
				if o.grid {
					drawGridlines(c, false)
				}
				if o.glow {
					brightenNowColumn(c, downLUT, false)
				}
				if o.ripple && !o.noAnim && !o.rippleDown.IsZero() {
					applyRipple(c, o.now.Sub(o.rippleDown), downLUT, false)
				}
			}
			lines = append(lines, c.RenderLinesCap(o.colorCap)...)
		}
	}

	if mirrored {
		lines = append(lines, renderAxisRow(width))
	}

	if showUp {
		if o.glyphs != render.GlyphBraille {
			lines = append(lines, tintRows(render.RenderWaveform(normUp, width, upH, o.glyphs, true), false)...)
		} else {
			c := render.NewCanvas(width, upH)
			if idle {
				drawIdleLine(c, pulse, true)
			} else {
				render.DrawAreaFill(c, normUp, true)
				if o.gradient {
					render.ColorRows(c, upLUT, true)
				} else {
					render.ColorRows(c, flatLUT(theme.UploadColor(0.85)), true)
				}
				if o.grid {
					drawGridlines(c, true)
				}
				if o.glow {
					brightenNowColumn(c, upLUT, true)
				}
				if o.ripple && !o.noAnim && !o.rippleUp.IsZero() {
					applyRipple(c, o.now.Sub(o.rippleUp), upLUT, true)
				}
			}
			lines = append(lines, c.RenderLinesCap(o.colorCap)...)
		}
	}

	return lines
}

// drawIdleLine renders a flat dotted line along the baseline with a subtle pulse.
func drawIdleLine(c *render.Canvas, brightness float64, inverted bool) {
	baseY := 4*c.H - 1 // download: baseline at bottom
	if inverted {
		baseY = 0 // upload: baseline at top
	}
	col := theme.SubtleHex()
	if brightness > 1.0 {
		col = theme.MutedHex()
	}
	for x := 0; x < 2*c.W; x += 2 {
		c.Set(x, baseY)
		c.SetColor(x/2, baseY/4, col)
	}
}

// brightenNowColumn gives the newest columns a quiet lift. The old version
// overwrote the last two columns with the brightest LUT step, which read as a
// row of hot dots on both crests. Shading now tapers over several columns and
// stops well short of the near-white end of the palette.
func brightenNowColumn(c *render.Canvas, lut *render.LUT, inverted bool) {
	if lut == nil || lut.Empty() || c.W <= 0 {
		return
	}
	const trail = 4
	start := c.W - trail
	if start < 0 {
		start = 0
	}
	denom := max(c.H-1, 1)
	for cx := start; cx < c.W; cx++ {
		fade := 1 - float64(c.W-1-cx)/float64(trail)
		for cy := 0; cy < c.H; cy++ {
			if c.Cell(cx, cy) == ' ' {
				continue
			}
			frac := float64(c.H-1-cy) / float64(denom)
			if inverted {
				frac = float64(cy) / float64(denom)
			}
			// Lift the newest columns, tapering the lift out at the crest so
			// the edge never blows past the brightest step.
			intensity := frac + 0.12*fade*(1-frac)
			if intensity > 0.985 {
				intensity = 0.985
			}
			c.SetColor(cx, cy, lut.SampleColor(intensity))
		}
	}
}

// drawGridlines adds a single faint dotted rule at the midpoint of a half,
// but ONLY through cells that hold no data.
//
// Braille color is per-cell (2x4 dots), so a rule cannot be drawn *over* a
// filled cell without tinting that cell's other dots and producing a chunky
// band. The honest consequence is that the rule is visible only in the empty
// region above/below the fill — which is exactly where a scale reference is
// useful, and invisible when the waveform is saturated (nothing to reference).
// Because of that it defaults to OFF; `G` turns it on for sparse traffic.
func drawGridlines(c *render.Canvas, inverted bool) {
	const frac = 0.5
	dim := dimHexStr(theme.SubtleHex(), 0.5)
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
			continue // never overwrite data
		}
		c.Set(cx*2, y) // left dot only: a dotted rule, not a solid bar
		c.SetColor(cx, cy, dim)
	}
}

// cellHasDot checks the exact dot (not just any dot in the cell).
func cellHasDot(c *render.Canvas, x, y int) bool {
	r := c.Cell(x/2, y/4)
	if r == ' ' {
		return false
	}
	val := int(r) - 0x2800
	dx, dy := x%2, y%4
	var mask int
	switch {
	case dx == 0 && dy == 0:
		mask = 0x01
	case dx == 0 && dy == 1:
		mask = 0x02
	case dx == 0 && dy == 2:
		mask = 0x04
	case dx == 0 && dy == 3:
		mask = 0x40
	case dx == 1 && dy == 0:
		mask = 0x08
	case dx == 1 && dy == 1:
		mask = 0x10
	case dx == 1 && dy == 2:
		mask = 0x20
	default:
		mask = 0x80
	}
	return val&mask != 0
}

// applyRipple overlays a soft gaussian lift traveling leftward for ~400ms.
// It starts a few columns behind the edge: painting the newest columns here is
// what produced 3-4 over-bright dots on both crests in every view.
func applyRipple(c *render.Canvas, elapsed time.Duration, lut *render.LUT, inverted bool) {
	if elapsed < 0 || elapsed > 400*time.Millisecond || lut == nil || lut.Empty() {
		return
	}
	progress := elapsed.Seconds() / 0.4
	centerX := float64(c.W-4) - progress*float64(c.W)*0.45
	const sigma = 2.2
	end := c.W - 2 // leave the live edge to brightenNowColumn
	if end < 0 {
		return
	}
	const peakIntensity = 0.68
	peak := lut.SampleColor(peakIntensity)
	for cx := 0; cx < end; cx++ {
		d := float64(cx) - centerX
		if gain := math.Exp(-d * d / (2 * sigma * sigma)); gain > 0.6 {
			for cy := 0; cy < c.H; cy++ {
				hasDot := false
				for dy := 0; dy < 4 && !hasDot; dy++ {
					for dx := 0; dx < 2 && !hasDot; dx++ {
						if cellHasDot(c, cx*2+dx, cy*4+dy) {
							hasDot = true
						}
					}
				}
				if hasDot {
					c.SetColor(cx, cy, peak)
				}
			}
		}
	}
	_ = inverted
}

// renderAxisRow renders the shared centre axis. It is intentionally the
// quietest element on screen: everything else reads against it, so it stays
// in the dim tier rather than competing for attention.
func renderAxisRow(width int) string {
	if width < 1 {
		width = 1
	}
	return theme.TextDim().Render(strings.Repeat("┈", width))
}

// renderTimeLabels renders the window hints under the waveform. The right edge
// gets a quiet accent caret so "now" reads as live rather than static.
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

// humanWindow renders a compact, readable window label. Sub-hour windows keep
// the exact seconds form (matching the historical display); hour windows use
// −1h / −24h instead of −3600s / −86400s.
func humanWindow(secs int) string {
	if secs >= 3600 && secs%3600 == 0 {
		return fmt.Sprintf("%dh", secs/3600)
	}
	return fmt.Sprintf("%ds", secs)
}

// Latency bands, in one place so the header, the stats row, and the status
// line can never disagree. Bands come from the theme's Good/Warn/Bad status
// tokens rather than ad-hoc hues, which is what keeps ping color meaningful
// across every theme.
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

// renderHeroStats renders the summary rail: session totals on the left and
// the busiest process on the right. Ping lives in the header, so it is not
// repeated here.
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

// renderHeroHeader renders the top rail: the wordmark on the left, live
// session context on the right. Lowercase labels and generous spacing keep it
// quiet.
func renderHeroHeader(m Model, width int) string {
	left := theme.Title().Render("flow") + " " + theme.Dim().Render(versionLabel())

	sep := theme.TextDim().Render("  ")
	parts := make([]string, 0, 4)

	// Link dot pulses with live traffic: dim at idle, accent when moving.
	dotStyle := theme.TextDim()
	if m.rates.animDown > 1000 || m.rates.animUp > 1000 {
		dotStyle = theme.DownloadColor(0.5 + 0.5*m.rates.samplePulse)
	}
	parts = append(parts, dotStyle.Render("●")+" "+theme.Muted().Render(m.iface.name))

	switch {
	case m.rates.pingFailed && m.pingTarget() != "":
		parts = append(parts, theme.Dim().Render("timeout"))
	case m.rates.pingLatency > 0:
		ms := m.rates.pingLatency.Seconds() * 1000
		parts = append(parts, latencyStyle(ms).Render(fmt.Sprintf("%.0fms", ms)))
	case m.pingTarget() != "":
		parts = append(parts, theme.Dim().Render("measuring"))
	}

	// Surface the display filter next to the interface. Without this, hiding a
	// direction (the `d` key) made half the graph vanish with no explanation.
	switch m.displayFilter {
	case DisplayDownOnly:
		parts = append(parts, theme.DownloadColor(0.7).Render("↓ only"))
	case DisplayUpOnly:
		parts = append(parts, theme.UploadColor(0.7).Render("↑ only"))
	}

	if m.paused {
		parts = append(parts, theme.UploadColor(0.8).Render("▮ ")+
			theme.UploadColor(0.45).Render("paused"))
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

// miniContentLines builds the mini view: the same mirrored waveform and accent
// colors as the hero, but with one-line numbers instead of big digits and no
// footer. Mini previously used boxed panels with a different graph renderer,
// which made it look like a different app; unifying on one renderer keeps
// every mode in the same visual language.
func miniContentLines(m Model, contentW, termH int) []string {
	// Budget: header(1) + gap(1) + numbers(1) + gap(1) + wave(2*halfH+1)
	//       + labels(1). Shrink the wave to fit; never below 1 row per half.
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

	downSamples := render.Smooth(m.windowedSamples(m.downHist), m.cfg.Graph.Smoothing)
	upSamples := render.Smooth(m.windowedSamples(m.upHist), m.cfg.Graph.Smoothing)
	downCeil := graphScale(downSamples, m.rates.animDown)
	upCeil := graphScale(upSamples, m.rates.animUp)
	expo := scaleExponent(m.scaleMode)
	now := time.Now()
	if !m.nowOverride.IsZero() {
		now = m.nowOverride
	}
	lines = append(lines, renderMirroredWave(
		normalizeSamples(downSamples, downCeil, expo),
		normalizeSamples(upSamples, upCeil, expo),
		contentW, halfH,
		renderOpts{
			now: now, filter: m.displayFilter,
			rippleDown: m.rippleDownAt, rippleUp: m.rippleUpAt, noAnim: m.noAnim,
			glow:      m.cfg.GlowEnabled(),
			ripple:    m.cfg.RippleEnabled(),
			scaleMode: m.scaleMode, grid: m.showGrid && m.cfg.GridlinesEnabled(),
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

// heroContentLines builds the full hero view content.
// The final lines are the standard footer rows; h can hide them for clean captures.
func heroContentLines(m Model, contentW, termW, termH int) []string {
	halfH := heroHalfRows(termH)

	// Budget: header(1) + gap(1) + digits(6) + gap(1) + wave(2*halfH+1)
	//       + labels(1) + gap(1) + stats(1) + gap(1) + status(1) + gap(1)
	//       + footer(2)
	fixed := 1 + 1 + 6 + 1 + 1 + 1 + 1 + 1 + 1 + 1 + 2
	for termH-fixed-2*halfH < 0 && halfH > 1 {
		halfH--
	}

	narrow := contentW < 60

	// Launch animation progress in [0,1]; numbers count up, wave fills out.
	launchT := 1.0
	if !m.launchDone && !m.noAnim {
		elapsed := time.Since(m.launchStart).Seconds()
		launchT = easeOutCubic(math.Min(elapsed/0.6, 1.0))
	}

	lines := make([]string, 0, termH)

	// ── 1. Header ──
	if !m.hideChrome {
		lines = append(lines, renderHeroHeader(m, contentW))
		lines = append(lines, GapRow)
	}

	// ── 2. Hero numbers ──
	// Captions use the same hue as their number, dimmed. Coloring both
	// number and caption ties them together and adds the color the screen
	// needs; leaving the caption grey made it read as unrelated chrome.
	downCap := theme.DownloadColor(0.45).Render("peak ") +
		theme.DownloadColor(0.7).Bold(true).Render(m.FormatBps(maxf(m.tracker.PeakDown, m.rates.animDown)))
	upCap := theme.UploadColor(0.45).Render("session ") +
		theme.UploadColor(0.7).Bold(true).Render(formatBytes(m.tracker.TodayUp))

	downBlock := renderHeroDigits(m.rates.animDown*launchT, m.bitsMode, true, m.cfg.DigitShadingEnabled())
	upBlock := renderHeroDigits(m.rates.animUp*launchT, m.bitsMode, false, m.cfg.DigitShadingEnabled())
	// The unit + arrow live on the caption row, so every digit row keeps the
	// same width and the two blocks stay aligned.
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

	// ── 3. Mirrored waveform ──
	downSamples := m.windowedSamples(m.downHist)
	upSamples := m.windowedSamples(m.upHist)
	// Display-side EMA smoothing (raw samples stay raw for peaks/JSON/totals).
	downSamples = render.Smooth(downSamples, m.cfg.Graph.Smoothing)
	upSamples = render.Smooth(upSamples, m.cfg.Graph.Smoothing)
	downCeil := graphScale(downSamples, m.rates.animDown)
	upCeil := graphScale(upSamples, m.rates.animUp)
	expo := scaleExponent(m.scaleMode)
	if launchT < 1.0 {
		downSamples = scaleSamples(downSamples, launchT)
		upSamples = scaleSamples(upSamples, launchT)
	}
	now := time.Now()
	if !m.nowOverride.IsZero() {
		now = m.nowOverride
	}
	// Normalize against the ceiling here so the peak-hold line and the fill
	// share the exact same mapping.
	normDown := normalizeSamples(downSamples, downCeil, expo)
	normUp := normalizeSamples(upSamples, upCeil, expo)
	waveLines := renderMirroredWave(
		normDown, normUp, contentW, halfH,
		renderOpts{
			now: now, filter: m.displayFilter,
			rippleDown: m.rippleDownAt, rippleUp: m.rippleUpAt, noAnim: m.noAnim,
			glow:      m.cfg.GlowEnabled(),
			ripple:    m.cfg.RippleEnabled(),
			scaleMode: m.scaleMode, grid: m.showGrid && m.cfg.GridlinesEnabled(),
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

	// ── 4. Separator, then every summary stat below it ──
	// A single hairline divides the live graph from the readouts, so the eye
	// stops treating the numbers as part of the waveform.
	lines = append(lines, theme.TextDim().Render(strings.Repeat("─", contentW)))

	// ── 5. Stats row ──
	lines = append(lines, renderHeroStats(m, contentW))
	lines = append(lines, GapRow)

	// ── 6. Status line ──
	// The header already shows interface and latency, so this row reports only
	// deviations from the defaults. Emitting "wlan0" here repeated the header
	// verbatim; emitting an empty row wasted a line.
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
		// A transient toast borrows this row so the footer never moves.
		statusParts = []string{theme.Soft().Render(m.over.toast)}
	}
	if !m.hideChrome && len(statusParts) > 0 {
		footerStyle := lipgloss.NewStyle().Width(contentW).Align(lipgloss.Center)
		lines = append(lines, footerStyle.Render(strings.Join(statusParts, " · ")))
		lines = append(lines, GapRow)
	}

	// ── 7. footer ──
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

	_ = termW
	return lines
}
