package sparkline

import (
	"math"
)

func RenderBraille(samples []float64, width int, height int, maxVal float64, frac float64) []string {
	if width <= 0 || height <= 0 {
		return nil
	}

	numDotsX := width * 2
	numDotsY := height * 4

	grid := make([][]rune, height)
	for r := 0; r < height; r++ {
		grid[r] = make([]rune, width)
		for c := 0; c < width; c++ {
			grid[r][c] = 0x2800
		}
	}

	if len(samples) == 0 {
		lines := make([]string, height)
		for r := 0; r < height; r++ {
			lines[r] = string(grid[r])
		}
		return lines
	}

	if maxVal <= 0 || math.IsNaN(maxVal) || math.IsInf(maxVal, 0) {
		maxVal = 0
		for _, v := range samples {
			if !math.IsNaN(v) && !math.IsInf(v, 0) && v > maxVal {
				maxVal = v
			}
		}
	}
	if maxVal < 1 {
		maxVal = 1
	}

	if math.IsNaN(frac) || math.IsInf(frac, 0) {
		frac = 0
	}
	frac = math.Max(0, math.Min(1, frac))

	dotsY := make([]float64, numDotsX)
	for x := 0; x < numDotsX; x++ {

		idx := float64(len(samples)-(numDotsX)) + float64(x) + frac
		v := sampleAt(samples, idx)
		if math.IsNaN(v) || math.IsInf(v, 0) {
			v = 0
		}
		if v < 64.0 {
			v = 0
		}
		dotsY[x] = v
	}

	smoothed := make([]float64, numDotsX)
	for i := 0; i < numDotsX; i++ {
		sum := 0.0
		weightSum := 0.0

		val := dotsY[i]
		ratio := val / maxVal

		windowSize := 2
		if ratio < 0.3 {
			windowSize = 3
		}

		for offset := -windowSize; offset <= windowSize; offset++ {
			idx := i + offset
			if idx >= 0 && idx < numDotsX {
				w := 1.0
				switch offset {
				case 0:
					w = 3.0
				case -1, 1:
					w = 2.0
				}
				sum += dotsY[idx] * w
				weightSum += w
			}
		}

		if weightSum > 0 {
			smoothed[i] = sum / weightSum
		} else {
			smoothed[i] = dotsY[i]
		}
	}
	dotsY = smoothed

	for x := 0; x < numDotsX; x++ {
		val := dotsY[x]
		ratio := val / maxVal
		ratio = math.Max(0, math.Min(1, ratio))

		ratio = easeOutQuad(ratio)

		hDots := ratio * float64(numDotsY)
		col := x / 2
		dx := x % 2

		if col < 0 || col >= width {
			continue
		}

		for yDot := 0; yDot < numDotsY; yDot++ {
			if float64(yDot) < hDots {
				row := height - 1 - (yDot / 4)
				dy := 3 - (yDot % 4)

				if row < 0 || row >= height {
					continue
				}

				var mask int
				if dx == 0 {
					switch dy {
					case 0:
						mask = 1 << 0
					case 1:
						mask = 1 << 1
					case 2:
						mask = 1 << 2
					case 3:
						mask = 1 << 6
					}
				} else {
					switch dy {
					case 0:
						mask = 1 << 3
					case 1:
						mask = 1 << 4
					case 2:
						mask = 1 << 5
					case 3:
						mask = 1 << 7
					}
				}

				grid[row][col] = rune(int(grid[row][col]) | mask)
			}
		}
	}

	lines := make([]string, height)
	for r := 0; r < height; r++ {
		lines[r] = string(grid[r])
	}
	return lines
}

func sampleAt(samples []float64, idx float64) float64 {
	n := len(samples)
	if n == 0 {
		return 0
	}

	if math.IsNaN(idx) {
		idx = 0
	}
	if math.IsInf(idx, 1) {
		return samples[n-1]
	}
	if math.IsInf(idx, -1) {
		return 0
	}

	if idx < 0 {
		return 0
	}
	if idx == 0 {
		return samples[0]
	}
	if idx >= float64(n-1) {
		return samples[n-1]
	}
	i := int(math.Floor(idx))

	if i < 0 || i >= n-1 {
		if i >= n-1 {
			return samples[n-1]
		}
		return samples[0]
	}
	f := idx - float64(i)
	return samples[i]*(1.0-f) + samples[i+1]*f
}

func easeOutQuad(t float64) float64 {
	return t * (2.0 - t)
}

func Slope(samples []float64, n int) float64 {
	if n < 2 || len(samples) < n {
		return 0
	}
	window := samples[len(samples)-n:]
	var sumX, sumY, sumXY, sumX2 float64
	for i, v := range window {
		x := float64(i)
		sumX += x
		sumY += v
		sumXY += x * v
		sumX2 += x * x
	}
	k := float64(n)
	denom := k*sumX2 - sumX*sumX
	if math.Abs(denom) < 1e-9 {
		return 0
	}
	return (k*sumXY - sumX*sumY) / denom
}

func VelocityGlyph(samples []float64, n int) string {
	if len(samples) < 2 {
		return "→"
	}
	s := Slope(samples, n)
	cur := samples[len(samples)-1]
	if cur < 1 {
		return "→"
	}
	threshold := cur * 0.05
	switch {
	case s > threshold:
		return "↗"
	case s < -threshold:
		return "↘"
	default:
		return "→"
	}
}
