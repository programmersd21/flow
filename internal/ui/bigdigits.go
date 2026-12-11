package ui

import (
	"fmt"
	"math"
	"strings"
)

const digitSize = 5

var digitPatterns = map[rune][digitSize * digitSize]uint8{
	'0': {
		1, 1, 1, 1, 1,
		1, 1, 0, 1, 1,
		1, 1, 0, 1, 1,
		1, 1, 0, 1, 1,
		1, 1, 1, 1, 1,
	},
	'1': {
		0, 0, 0, 1, 1,
		0, 0, 0, 1, 1,
		0, 0, 0, 1, 1,
		0, 0, 0, 1, 1,
		0, 0, 0, 1, 1,
	},
	'2': {
		1, 1, 1, 1, 1,
		0, 0, 0, 1, 1,
		1, 1, 1, 1, 1,
		1, 1, 0, 0, 0,
		1, 1, 1, 1, 1,
	},
	'3': {
		1, 1, 1, 1, 1,
		0, 0, 0, 1, 1,
		1, 1, 1, 1, 1,
		0, 0, 0, 1, 1,
		1, 1, 1, 1, 1,
	},
	'4': {
		1, 1, 0, 1, 1,
		1, 1, 0, 1, 1,
		1, 1, 1, 1, 1,
		0, 0, 0, 1, 1,
		0, 0, 0, 1, 1,
	},
	'5': {
		1, 1, 1, 1, 1,
		1, 1, 0, 0, 0,
		1, 1, 1, 1, 1,
		0, 0, 0, 1, 1,
		1, 1, 1, 1, 1,
	},
	'6': {
		1, 1, 1, 1, 1,
		1, 1, 0, 0, 0,
		1, 1, 1, 1, 1,
		1, 1, 0, 1, 1,
		1, 1, 1, 1, 1,
	},
	'7': {
		1, 1, 1, 1, 1,
		0, 0, 0, 1, 1,
		0, 0, 0, 1, 1,
		0, 0, 0, 1, 1,
		0, 0, 0, 1, 1,
	},
	'8': {
		1, 1, 1, 1, 1,
		1, 1, 0, 1, 1,
		1, 1, 1, 1, 1,
		1, 1, 0, 1, 1,
		1, 1, 1, 1, 1,
	},
	'9': {
		1, 1, 1, 1, 1,
		1, 1, 0, 1, 1,
		1, 1, 1, 1, 1,
		0, 0, 0, 1, 1,
		1, 1, 1, 1, 1,
	},
	' ': {
		0, 0, 0, 0, 0,
		0, 0, 0, 0, 0,
		0, 0, 0, 0, 0,
		0, 0, 0, 0, 0,
		0, 0, 0, 0, 0,
	},
}

func splitHeroNumber(val float64, bits bool) (string, string) {
	if val < 0 || math.IsNaN(val) || math.IsInf(val, 0) {
		val = 0
	}
	if bits {
		val *= 8
	}

	units := []string{"B/s", "KB/s", "MB/s", "GB/s", "TB/s", "PB/s"}
	if bits {
		units = []string{"b/s", "Kb/s", "Mb/s", "Gb/s", "Tb/s", "Pb/s"}
	}

	ui := 0
	for val >= 1024 && ui < len(units)-1 {
		val /= 1024
		ui++
	}

	if val > 9999 {
		val = 9999
	}

	var num string
	switch {
	case val >= 100:
		num = fmt.Sprintf("%.0f", val)
	case val >= 10:
		num = fmt.Sprintf("%.1f", val)
	case val > 0.05:
		num = fmt.Sprintf("%.2f", val)
	default:
		num = "0"
	}
	if num != "0" {
		if strings.Contains(num, ".") {
			num = strings.TrimRight(num, "0")
			num = strings.TrimRight(num, ".")
		}
		if num == "" {
			num = "0"
		}
	}
	if len(num) > 4 {
		num = fmt.Sprintf("%.0f", val)
	}
	return num, units[ui]
}

func renderBigDigits(num string) [digitSize]string {
	var rows [digitSize]strings.Builder
	for i, ch := range num {
		if i > 0 {
			for r := 0; r < digitSize; r++ {
				rows[r].WriteByte(' ')
			}
		}
		if ch == '.' {
			for r := 0; r < digitSize-1; r++ {
				rows[r].WriteString("  ")
			}
			rows[digitSize-1].WriteString("██")
			continue
		}
		pattern, ok := digitPatterns[ch]
		if !ok {
			pattern = digitPatterns[' ']
		}
		for r := 0; r < digitSize; r++ {
			for c := 0; c < digitSize; c++ {
				if pattern[r*digitSize+c] == 1 {
					rows[r].WriteString("█")
				} else {
					rows[r].WriteByte(' ')
				}
			}
		}
	}
	return [digitSize]string{rows[0].String(), rows[1].String(), rows[2].String(), rows[3].String(), rows[4].String()}
}
