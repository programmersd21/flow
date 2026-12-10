package render

import (
	"fmt"
	"testing"
)

func TestColorGradientByFurthestDot(t *testing.T) {
	c := NewCanvas(2, 2)
	c.Set(0, 0)
	c.Set(0, 7)
	table := make([]string, 8)
	for i := range table {
		table[i] = fmt.Sprintf("#%02x0000", i)
	}
	ColorGradient(c, table, false)
	if got := c.colors[1*c.W+0]; got != "#000000" {
		t.Errorf("axis cell color = %q, want table[0]", got)
	}
	if got := c.colors[0*c.W+0]; got != "#070000" {
		t.Errorf("crest cell color = %q, want table[7]", got)
	}
}

func TestCellGlyphBandFractions(t *testing.T) {

	if got := cellGlyph(0.24, 0, 0.25, GlyphBlocks, false); got != '█' {
		t.Errorf("blocks at frac .96 = %q, want full block", got)
	}

	if got := cellGlyph(0.01, 0, 0.25, GlyphBlocks, false); got != '▁' {
		t.Errorf("blocks at frac .04 = %q, want lowest step", got)
	}
	if cellGlyph(0.05, 0, 0.25, GlyphBraille, false) != '▄' {
		t.Error("download half-block should anchor to the bottom (▄)")
	}
	if cellGlyph(0.05, 0, 0.25, GlyphBraille, true) != '▀' {
		t.Error("upload half-block should anchor to the top (▀)")
	}
}
