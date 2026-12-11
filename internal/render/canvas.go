package render

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type Canvas struct {
	W, H   int
	cells  []uint8
	colors []string
}

func NewCanvas(w, h int) *Canvas {
	if w <= 0 {
		w = 1
	}
	if h <= 0 {
		h = 1
	}
	if w > 16_000_000/h {
		w, h = 1, 1
	}
	size := w * h
	return &Canvas{W: w, H: h, cells: make([]uint8, size), colors: make([]string, size)}
}

var dotMask = [2][4]uint8{
	{0x01, 0x02, 0x04, 0x40},
	{0x08, 0x10, 0x20, 0x80},
}

func (c *Canvas) Set(x, y int) {
	if x < 0 || x >= 2*c.W || y < 0 || y >= 4*c.H {
		return
	}
	c.cells[(y/4)*c.W+x/2] |= dotMask[x%2][y%4]
}

func (c *Canvas) HasDot(x, y int) bool {
	if x < 0 || x >= 2*c.W || y < 0 || y >= 4*c.H {
		return false
	}
	return c.cells[(y/4)*c.W+x/2]&dotMask[x%2][y%4] != 0
}

func (c *Canvas) SetColor(cx, cy int, col string) {
	if cx < 0 || cx >= c.W || cy < 0 || cy >= c.H {
		return
	}
	c.colors[cy*c.W+cx] = col
}

func (c *Canvas) Cell(cx, cy int) rune {
	if cx < 0 || cx >= c.W || cy < 0 || cy >= c.H {
		return ' '
	}
	if v := c.cells[cy*c.W+cx]; v != 0 {
		return rune(0x2800 + int(v))
	}
	return ' '
}

func (c *Canvas) RenderPlain() []string {
	lines := make([]string, c.H)
	var sb strings.Builder
	for cy := 0; cy < c.H; cy++ {
		sb.Reset()
		for cx := 0; cx < c.W; cx++ {
			if v := c.cells[cy*c.W+cx]; v == 0 {
				sb.WriteByte(' ')
			} else {
				sb.WriteRune(rune(0x2800 + int(v)))
			}
		}
		lines[cy] = sb.String()
	}
	return lines
}

type colorEmitter func(sb *strings.Builder, col string) bool

func emitPalette16(sb *strings.Builder, idx int) bool {
	switch {
	case idx >= 0 && idx < 8:
		fmt.Fprintf(sb, "\x1b[%dm", 30+idx)
		return true
	case idx >= 8 && idx < 16:
		fmt.Fprintf(sb, "\x1b[%dm", 90+idx-8)
		return true
	}
	return false
}

func emitIndexed(sb *strings.Builder, col string) bool {
	n, err := strconv.Atoi(col)
	if err != nil {
		return false
	}
	if emitPalette16(sb, n) {
		return true
	}
	fmt.Fprintf(sb, "\x1b[38;5;%dm", n)
	return true
}

func parseRGB(col string) (r, g, b uint8, ok bool) {
	if !strings.HasPrefix(col, "#") || len(col) != 7 {
		return 0, 0, 0, false
	}
	rv, err := strconv.ParseUint(col[1:3], 16, 8)
	if err != nil {
		return 0, 0, 0, false
	}
	gv, err := strconv.ParseUint(col[3:5], 16, 8)
	if err != nil {
		return 0, 0, 0, false
	}
	bv, err := strconv.ParseUint(col[5:7], 16, 8)
	if err != nil {
		return 0, 0, 0, false
	}
	return uint8(rv), uint8(gv), uint8(bv), true
}

func emitTruecolor(sb *strings.Builder, col string) bool {
	if r, g, b, ok := parseRGB(col); ok {
		fmt.Fprintf(sb, "\x1b[38;2;%d;%d;%dm", r, g, b)
		return true
	}
	return emitIndexed(sb, col)
}

var paletteRGB = [16][3]uint8{
	{0, 0, 0}, {205, 0, 0}, {0, 205, 0}, {205, 205, 0},
	{0, 0, 238}, {205, 0, 205}, {0, 205, 205}, {229, 229, 229},
	{127, 127, 127}, {255, 0, 0}, {0, 255, 0}, {255, 255, 0},
	{92, 92, 255}, {255, 0, 255}, {0, 255, 255}, {255, 255, 255},
}

func quantize16(r, g, b uint8) int {
	best, bestDist := 0, 1<<62
	for i, c := range paletteRGB {
		dr := int(r) - int(c[0])
		dg := int(g) - int(c[1])
		db := int(b) - int(c[2])
		if d := dr*dr + dg*dg + db*db; d < bestDist {
			best, bestDist = i, d
		}
	}
	return best
}

func quantize256(r, g, b uint8) int {
	if absDiff(r, g) < 8 && absDiff(g, b) < 8 {
		if r < 8 {
			return 16
		}
		if r > 238 {
			return 231
		}

		step := int(math.Round(float64(int(r)-8) / 10.0))
		if step > 23 {
			step = 23
		}
		return 232 + step
	}
	ri := int(float64(r)/255*5 + 0.5)
	gi := int(float64(g)/255*5 + 0.5)
	bi := int(float64(b)/255*5 + 0.5)
	return 16 + 36*ri + 6*gi + bi
}

func absDiff(a, b uint8) uint8 {
	if a > b {
		return a - b
	}
	return b - a
}

func emit256(sb *strings.Builder, col string) bool {
	if r, g, b, ok := parseRGB(col); ok {
		fmt.Fprintf(sb, "\x1b[38;5;%dm", quantize256(r, g, b))
		return true
	}
	return emitIndexed(sb, col)
}

func emit16(sb *strings.Builder, col string) bool {
	if r, g, b, ok := parseRGB(col); ok {
		emitPalette16(sb, quantize16(r, g, b))
		return true
	}
	return emitIndexed(sb, col)
}

func (c *Canvas) RenderLinesCap(cap ColorCap) []string {
	switch cap {
	case CapNone:
		return c.RenderPlain()
	case Cap16:
		return c.renderLines(emit16)
	case Cap256:
		return c.renderLines(emit256)
	default:
		return c.renderLines(emitTruecolor)
	}
}

func (c *Canvas) renderLines(emit colorEmitter) []string {
	lines := make([]string, c.H)
	var sb strings.Builder
	for cy := 0; cy < c.H; cy++ {
		sb.Reset()
		lastColor := ""
		for cx := 0; cx < c.W; cx++ {
			idx := cy*c.W + cx
			charVal := c.cells[idx]
			col := c.colors[idx]

			if charVal == 0 {
				if lastColor != "" {
					sb.WriteString("\x1b[0m")
					lastColor = ""
				}
				sb.WriteByte(' ')
				continue
			}

			if col != lastColor {
				if !emit(&sb, col) {
					sb.WriteString("\x1b[0m")
				}
				lastColor = col
			}
			sb.WriteRune(rune(0x2800 + int(charVal)))
		}
		if lastColor != "" {
			sb.WriteString("\x1b[0m")
		}
		lines[cy] = sb.String()
	}
	return lines
}
