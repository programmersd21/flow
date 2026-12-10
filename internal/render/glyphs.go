package render

import (
	"math"
	"os"
	"strings"
)

type GlyphSet int

const (
	GlyphBraille GlyphSet = iota

	GlyphBlocks

	GlyphAscii
)

func ParseGlyphSet(s string) GlyphSet {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "blocks", "block":
		return GlyphBlocks
	case "ascii":
		return GlyphAscii
	default:
		return GlyphBraille
	}
}

var blockRamp = []rune{' ', '▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}
var asciiRamp = []rune{' ', '.', ':', '-', '=', '#', '@'}

func RenderWaveform(samples []float64, width, height int, glyphs GlyphSet, inverted bool) []string {
	if width <= 0 || height <= 0 || len(samples) == 0 {
		return nil
	}
	rows := make([]string, height)

	for r := 0; r < height; r++ {
		var sb strings.Builder
		sb.Grow(width)
		var lo, hi float64
		if !inverted {
			hi = 1 - float64(r)/float64(height)
			lo = 1 - float64(r+1)/float64(height)
		} else {
			lo = float64(r) / float64(height)
			hi = float64(r+1) / float64(height)
		}
		if lo < 0 {
			lo = 0
		}
		if hi > 1 {
			hi = 1
		}

		for c := 0; c < width; c++ {
			v := CatmullRomInterpolate(samples, sampleIndex(c, width, len(samples)))
			sb.WriteRune(cellGlyph(v, lo, hi, glyphs, inverted))
		}
		rows[r] = sb.String()
	}
	return rows
}

func sampleIndex(col, width, n int) float64 {
	if width <= 1 {
		return 0
	}
	return float64(col) / float64(width-1) * float64(n-1)
}

func cellGlyph(v, lo, hi float64, glyphs GlyphSet, inverted bool) rune {
	if v < lo || hi <= lo {
		return ' '
	}
	frac := (v - lo) / (hi - lo)
	if frac < 0 {
		frac = 0
	}
	if frac > 1 {
		frac = 1
	}
	switch glyphs {
	case GlyphAscii:
		return asciiRamp[1+rampIndex(frac, len(asciiRamp)-1)]
	case GlyphBlocks:
		if inverted {
			if frac >= 0.85 {
				return '█'
			}
			return '▀'
		}
		return blockRamp[1+rampIndex(frac, len(blockRamp)-1)]
	default:
		if frac >= 1 {
			return '█'
		}

		if inverted {
			return '▀'
		}
		return '▄'
	}
}

func rampIndex(frac float64, steps int) int {
	if steps <= 1 {
		return 0
	}
	i := int(math.Round(frac * float64(steps-1)))
	if i < 0 {
		return 0
	}
	if i > steps-1 {
		return steps - 1
	}
	return i
}

type ColorCap int

const (
	CapNone ColorCap = iota
	Cap16
	Cap256
	CapTrue
)

func DetectColorCap(noColorFlag bool) ColorCap {
	if noColorFlag {
		return CapNone
	}
	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		return CapNone
	}
	term := strings.ToLower(os.Getenv("TERM"))
	if term == "dumb" {
		return CapNone
	}
	switch strings.ToLower(os.Getenv("COLORTERM")) {
	case "truecolor", "24bit":
		return CapTrue
	}
	if strings.Contains(term, "256color") {
		return Cap256
	}
	if term == "" {
		return CapNone
	}
	return Cap16
}
