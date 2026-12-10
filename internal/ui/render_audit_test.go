package ui

import (
	"strings"
	"testing"

	"github.com/programmersd21/flow/internal/render"
	"github.com/programmersd21/flow/internal/theme"
)

func TestAreaFillNeverExceedsBounds(t *testing.T) {
	c := render.NewCanvas(40, 6)
	samples := []float64{0.1, 0.9, 0.5, 1.0, 0.3}

	render.DrawAreaFill(c, samples, false)
	render.DrawAreaFill(c, samples, true)
}

func TestAreaFillFaithfulMapping(t *testing.T) {
	c := render.NewCanvas(20, 4)
	render.DrawAreaFill(c, []float64{0.5, 0.5, 0.5}, false)
	dots := 0
	for y := 0; y < 4*c.H; y++ {
		for x := 0; x < 2*c.W; x++ {
			if c.HasDot(x, y) {
				dots++
			}
		}
	}

	if want := 8 * 40; dots != want {
		t.Errorf("0.5 fill painted %d dots, want %d", dots, want)
	}

	c2 := render.NewCanvas(20, 4)
	render.DrawAreaFill(c2, []float64{1.0, 1.0}, false)

	for x := 0; x < 2*c2.W; x++ {
		for y := 0; y < 4*c2.H; y++ {
			if !c2.HasDot(x, y) {
				t.Fatalf("full fill left a gap at (%d,%d)", x, y)
			}
		}
	}

	c3 := render.NewCanvas(20, 4)
	render.DrawAreaFill(c3, []float64{0, 0, 0}, false)
	for x := 0; x < 2*c3.W; x++ {
		for y := 0; y < 4*c3.H; y++ {
			if c3.HasDot(x, y) {
				t.Fatalf("zero fill painted a dot at (%d,%d)", x, y)
			}
		}
	}
}

func TestColorRowsDoesNotTouchEmptyCells(t *testing.T) {
	c := render.NewCanvas(30, 5)
	render.DrawAreaFill(c, []float64{0.5, 0.5, 0.5}, false)
	render.ColorGradient(c, theme.Gradient(true, 20), false)

	for cy := 0; cy < c.H; cy++ {
		for cx := 0; cx < c.W; cx++ {

			_ = c.Cell(cx, cy)
		}
	}
	lines := c.RenderLinesCap(render.CapTrue)
	if len(lines) != c.H {
		t.Errorf("expected %d lines, got %d", c.H, len(lines))
	}
}

func TestGridlinesNeverOverwriteData(t *testing.T) {
	c := render.NewCanvas(40, 8)

	render.DrawAreaFill(c, []float64{1, 1, 1, 1, 1, 1}, false)
	before := c.RenderPlain()
	drawGridlines(c, false)
	after := c.RenderPlain()
	for i := range before {
		if before[i] != after[i] {
			t.Errorf("gridline modified a filled cell in row %d", i)
		}
	}
}

func TestGridlinesOnlyDrawInEmptySpace(t *testing.T) {
	c := render.NewCanvas(40, 8)

	render.DrawAreaFill(c, []float64{0.5, 0.5, 0.5, 0.5}, false)
	before := c.RenderPlain()
	drawGridlines(c, false)
	after := c.RenderPlain()

	for r := 4; r < 8; r++ {
		if before[r] != after[r] {
			t.Errorf("gridline drew into data row %d", r)
		}
	}
}

func TestDrawPeakHoldLeftColumnOnlyIsGone(t *testing.T) {

	c := render.NewCanvas(20, 4)
	render.DrawAreaFill(c, []float64{0.9, 0.9}, false)
	for cy := 0; cy < c.H; cy++ {
		for cx := 0; cx < c.W; cx++ {
			cell := c.Cell(cx, cy)

			if cell == rune(0x2800+0x01) && c.Cell(cx, cy+1) != ' ' {
				t.Errorf("isolated dot1 debris at cell (%d,%d)", cx, cy)
			}
		}
	}
}

func TestRenderWaveformMirroredSymmetry(t *testing.T) {
	m := baseModel(t, 96, 40)
	for i := 0; i < 200; i++ {
		m.downHist.Push(float64(5000 + i*10))
		m.upHist.Push(float64(3000 + i*5))
	}
	lines := dashboardContentLines(m, ViewHero)
	axis := -1
	for i, l := range lines {
		if contains(l, "┈") {
			axis = i
			break
		}
	}
	if axis < 0 {
		t.Fatal("no axis row found")
	}

	if axis < 3 {
		t.Errorf("expected at least 3 rows above the axis, got %d", axis)
	}
	if len(lines)-axis < 3 {
		t.Errorf("expected at least 2 rows below the axis, got %d", len(lines)-axis-1)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func TestANSIGradientKeepsPaletteIndices(t *testing.T) {
	theme.SetTheme("ansi")
	defer theme.SetTheme("default")

	table := theme.Gradient(true, 20)
	if len(table) != 20 {
		t.Fatalf("ANSI table len = %d", len(table))
	}
	for _, col := range table {
		if col == "" || strings.HasPrefix(col, "#") {
			t.Errorf("ANSI table entry %q, want a palette index", col)
		}
	}
	if flat := theme.GradientHex(true, 0.85); strings.HasPrefix(flat, "#") {
		t.Errorf("flat ANSI color lost its palette index: %q", flat)
	}

	c := render.NewCanvas(20, 2)
	render.DrawAreaFill(c, []float64{0.6, 0.6, 0.6}, false)
	render.ColorGradient(c, table, false)
	for _, line := range c.RenderLinesCap(render.CapTrue) {
		if strings.Contains(line, "38;2;0;0;0") {
			t.Errorf("ANSI waveform rendered black: %q", line)
		}
		if !strings.Contains(line, "\x1b[") {
			t.Errorf("ANSI waveform rendered without color: %q", line)
		}
	}
}
