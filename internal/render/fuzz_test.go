package render

import "testing"

func FuzzCanvasOps(f *testing.F) {
	f.Add(80, 24, 10, 10)
	f.Add(0, 0, 0, 0)
	f.Add(-5, 7, 100, 3)
	f.Add(100000, 100000, 1, 1)
	f.Fuzz(func(t *testing.T, w, h, x, y int) {
		c := NewCanvas(w, h)
		c.Set(x, y)
		c.SetColor(x, y, "#aabbcc")
		_ = c.Cell(x, y)
		_ = c.HasDot(x, y)
		if len(c.RenderPlain()) != c.H {
			t.Fatalf("RenderPlain rows = %d, canvas H = %d", len(c.RenderPlain()), c.H)
		}
		for _, l := range c.RenderLinesCap(CapTrue) {
			_ = l
		}
	})
}

func FuzzWaveformGlyphs(f *testing.F) {
	f.Add([]byte{26, 128, 230}, 40, 6, 2)
	f.Add([]byte{}, 10, 3, 0)
	f.Add([]byte{255, 0, 128}, 1, 1, 1)
	f.Fuzz(func(t *testing.T, raw []byte, w, h int, set int) {
		samples := make([]float64, len(raw))
		for i, b := range raw {
			samples[i] = float64(b) / 255
		}
		gs := GlyphSet(set)
		rows := RenderWaveform(samples, w, h, gs, set%2 == 0)
		if w > 0 && h > 0 && len(samples) > 0 {
			if len(rows) != h {
				t.Fatalf("rows = %d, want %d", len(rows), h)
			}
			for _, r := range rows {
				if len([]rune(r)) != w {
					t.Fatalf("row %q has %d runes, want %d", r, len([]rune(r)), w)
				}
			}
		}
	})
}
