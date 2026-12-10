package format

import (
	"fmt"
	"math"
	"os"
	"strings"
	"text/template"

	"github.com/mattn/go-runewidth"
)

func disabled() bool {
	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		return true
	}

	return strings.EqualFold(os.Getenv("TERM"), "dumb")
}

type Data struct {
	Iface       string
	DownBps     float64
	UpBps       float64
	Down        string
	Up          string
	PeakDownBps float64
	PeakUpBps   float64
	TodayDown   string
	TodayUp     string
	PingMs      float64
	LossPct     float64
	JitterMs    float64
	Time        string

	DownSamples []float64
}

var funcs = template.FuncMap{
	"rate": func(bps float64) string {
		return humanRate(bps, false)
	},
	"bytes": func(b float64) string {
		return humanBytes(b)
	},
	"bits": func(bps float64) string {
		return humanRate(bps, true)
	},
	"pad": func(n int, s string) string {
		if n <= 0 {
			return ""
		}
		if n > 10000 {
			n = 10000
		}
		return PadToWidth(s, n)
	},
	"color": func(name, s string) string {
		if disabled() {
			return s
		}
		codes := map[string]string{
			"red": "31", "green": "32", "yellow": "33",
			"blue": "34", "magenta": "35", "cyan": "36",
			"white": "37", "dim": "2", "bold": "1",
		}
		code, ok := codes[strings.ToLower(name)]
		if !ok {
			return s
		}
		return "\x1b[" + code + "m" + s + "\x1b[0m"
	},
	"spark": func(samples []float64) string {
		if len(samples) == 0 {
			return ""
		}
		blocks := []rune{'▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}
		max := 0.0
		for _, v := range samples {
			if v > max {
				max = v
			}
		}
		if max <= 0 {
			return strings.Repeat(string(blocks[0]), len(samples))
		}
		var sb strings.Builder
		for _, v := range samples {

			if math.IsNaN(v) || v < 0 {
				v = 0
			}
			idx := int(v / max * float64(len(blocks)-1))
			if idx < 0 {
				idx = 0
			}
			if idx >= len(blocks) {
				idx = len(blocks) - 1
			}
			sb.WriteRune(blocks[idx])
		}
		return sb.String()
	},
}

func humanRate(bps float64, bits bool) string {
	if bps < 0 || math.IsNaN(bps) || math.IsInf(bps, 0) {
		bps = 0
	}
	if bits {
		bps *= 8
	}
	unit := "B/s"
	if bits {
		unit = "b/s"
	}

	switch {
	case bps >= 1<<30:
		return fmt.Sprintf("%.2f G%s", bps/(1<<30), unit)
	case bps >= 1<<20:
		return fmt.Sprintf("%.1f M%s", bps/(1<<20), unit)
	case bps >= 1<<10:
		return fmt.Sprintf("%.0f K%s", bps/(1<<10), unit)
	default:
		return fmt.Sprintf("%.0f %s", bps, unit)
	}
}

func Bytes(b float64) string {
	return humanBytes(b)
}

func humanBytes(b float64) string {
	if b < 0 || math.IsNaN(b) || math.IsInf(b, 0) {
		b = 0
	}

	switch {
	case b >= 1<<30:
		return fmt.Sprintf("%.1f GB", b/(1<<30))
	case b >= 1<<20:
		return fmt.Sprintf("%.1f MB", b/(1<<20))
	case b >= 1<<10:
		return fmt.Sprintf("%.0f KB", b/(1<<10))
	default:
		return fmt.Sprintf("%.0f B", b)
	}
}

func Compile(tmplStr string) (*template.Template, error) {
	return template.New("format").Funcs(funcs).Parse(tmplStr)
}

func Render(tmpl *template.Template, data Data) (string, error) {
	var sb strings.Builder
	if err := tmpl.Execute(&sb, data); err != nil {
		return "", err
	}
	return sb.String(), nil
}

func PadToWidth(s string, width int) string {
	if width <= 0 {
		return ""
	}
	var b strings.Builder
	cells, esc, csi := 0, false, false
	truncated := false
	for _, r := range s {
		if esc {
			b.WriteRune(r)

			switch {
			case !csi && r == '[':
				csi = true
			case csi && r >= 0x40 && r <= 0x7e:
				esc, csi = false, false
			case !csi:
				esc = false
			}
			continue
		}
		if r == 0x1b {
			esc = true
			b.WriteRune(r)
			continue
		}
		c := runeCells(r)
		if cells+c > width {
			truncated = true
			break
		}
		b.WriteRune(r)
		cells += c
	}

	if truncated && strings.Contains(b.String(), "\x1b[") {
		b.WriteString("\x1b[0m")
	}
	for cells < width {
		b.WriteByte(' ')
		cells++
	}
	return b.String()
}

func runeCells(r rune) int {
	return runewidth.RuneWidth(r)
}
