package render

import (
	"math"
)

func CatmullRomInterpolate(samples []float64, t float64) float64 {
	n := len(samples)
	if n == 0 {
		return 0
	}
	if math.IsNaN(t) {
		return 0
	}
	if n == 1 || t <= 0 {
		return samples[0]
	}
	if t >= float64(n-1) {
		return samples[n-1]
	}

	i := int(math.Floor(t))
	u := t - float64(i)

	p0 := samples[max(0, i-1)]
	p1 := samples[i]
	p2 := samples[min(n-1, i+1)]
	p3 := samples[min(n-1, i+2)]

	val := 0.5 * ((2 * p1) +
		(-p0+p2)*u +
		(2*p0-5*p1+4*p2-p3)*u*u +
		(-p0+3*p1-3*p2+p3)*u*u*u)

	if val < 0 || math.IsNaN(val) {
		return 0
	}
	if val > 1 {
		return 1
	}
	return val
}

func DrawAreaFill(c *Canvas, samples []float64, inverted bool) {
	if c.W <= 0 || c.H <= 0 || len(samples) == 0 {
		return
	}
	totalCols := 2 * c.W
	totalRows := 4 * c.H

	for col := 0; col < totalCols; col++ {
		t := float64(col) / float64(totalCols-1) * float64(len(samples)-1)
		v := CatmullRomInterpolate(samples, t)
		fillDots := int(math.Round(v * float64(totalRows)))
		if fillDots > totalRows {
			fillDots = totalRows
		}

		for row := 0; row < fillDots; row++ {
			var y int
			if !inverted {
				y = (totalRows - 1) - row
			} else {
				y = row
			}
			c.Set(col, y)
		}
	}
}

func ColorGradient(c *Canvas, table []string, inverted bool) {
	if c == nil || len(table) == 0 || c.H <= 0 || c.W <= 0 {
		return
	}
	dotRows := 4 * c.H
	for cy := 0; cy < c.H; cy++ {
		for cx := 0; cx < c.W; cx++ {
			if c.Cell(cx, cy) == ' ' {
				continue
			}
			idx := -1
			for dy := 0; dy < 4; dy++ {
				for dx := 0; dx < 2; dx++ {
					y := cy*4 + dy
					if !c.HasDot(cx*2+dx, y) {
						continue
					}
					d := y
					if !inverted {
						d = dotRows - 1 - y
					}
					if d > idx {
						idx = d
					}
				}
			}
			if idx < 0 {
				continue
			}
			ti := 0
			if len(table) > 1 {
				ti = idx * (len(table) - 1) / (dotRows - 1)
			} else {
				ti = 0
			}
			if ti < 0 {
				ti = 0
			}
			if ti >= len(table) {
				ti = len(table) - 1
			}
			c.SetColor(cx, cy, table[ti])
		}
	}
}

func Smooth(samples []float64, factor float64) []float64 {
	if len(samples) == 0 || factor <= 0 {
		return samples
	}
	if factor > 1 {
		factor = 1
	}
	out := make([]float64, len(samples))
	prev := samples[0]
	for i, v := range samples {
		prev = prev*factor + v*(1-factor)
		out[i] = prev
	}
	return out
}
