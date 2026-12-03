package format

import (
	"fmt"
	"math"
	"os"
	"strings"
	"text/template"
	"time"
	"unicode"
)

// disabled reports whether color output is suppressed.
func disabled() bool {
	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		return true
	}
	return false
}

// Data is the template context for --format.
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
	// DownSamples holds recent raw rates for the spark function.
	DownSamples []float64
}

// funcs is the small documented function set available in templates.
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
			// A negative or NaN sample must index block 0, not panic on a
			// negative slice index.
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
	if bits {
		bps *= 8
	}
	unit := "B/s"
	if bits {
		unit = "b/s"
	}
	switch {
	case bps >= 1_000_000_000:
		return fmt.Sprintf("%.2f G%s", bps/1_000_000_000, unit)
	case bps >= 1_000_000:
		return fmt.Sprintf("%.1f M%s", bps/1_000_000, unit)
	case bps >= 1_000:
		return fmt.Sprintf("%.0f K%s", bps/1_000, unit)
	default:
		return fmt.Sprintf("%.0f %s", bps, unit)
	}
}

// Bytes formats a byte count for humans ("16.9 MB").
func Bytes(b float64) string {
	return humanBytes(b)
}

func humanBytes(b float64) string {
	switch {
	case b >= 1_000_000_000:
		return fmt.Sprintf("%.1f GB", b/1_000_000_000)
	case b >= 1_000_000:
		return fmt.Sprintf("%.1f MB", b/1_000_000)
	case b >= 1_000:
		return fmt.Sprintf("%.0f KB", b/1_000)
	default:
		return fmt.Sprintf("%.0f B", b)
	}
}

// Compile parses a template once, so streaming modes do not re-parse on every
// sample. Use Render to execute it.
func Compile(tmplStr string) (*template.Template, error) {
	return template.New("format").Funcs(funcs).Parse(tmplStr)
}

// Render executes a compiled template against data.
func Render(tmpl *template.Template, data Data) (string, error) {
	var sb strings.Builder
	if err := tmpl.Execute(&sb, data); err != nil {
		return "", err
	}
	return sb.String(), nil
}

// RenderTemplate executes a user template against data. Template errors are
// returned so the caller can exit with code 2 and a clear stderr message.
func RenderTemplate(tmplStr string, data Data) (string, error) {
	tmpl, err := Compile(tmplStr)
	if err != nil {
		return "", err
	}
	return Render(tmpl, data)
}

// FormatTime renders t in RFC3339Nano, always UTC.
func FormatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

// VisibleWidth counts the terminal cells a string occupies. Rune count is not
// enough: CJK and emoji take two cells, combining marks take none, and ANSI
// escapes take none. This is an approximation of wcwidth using Unicode ranges
// available in the standard library, without pulling in a new dependency.
func VisibleWidth(s string) int {
	w := 0
	esc := false
	for _, r := range s {
		if esc {
			if r >= 0x40 && r <= 0x7e {
				esc = false
			}
			continue
		}
		if r == 0x1b {
			esc = true
			continue
		}
		w += runeCells(r)
	}
	return w
}

// PadToWidth pads or truncates s to exactly width visible terminal cells,
// keeping ANSI escape sequences intact.
func PadToWidth(s string, width int) string {
	if width <= 0 {
		return ""
	}
	var b strings.Builder
	cells, esc := 0, false
	for _, r := range s {
		if esc {
			b.WriteRune(r)
			if r >= 0x40 && r <= 0x7e {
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
			break
		}
		b.WriteRune(r)
		cells += c
	}
	for cells < width {
		b.WriteByte(' ')
		cells++
	}
	return b.String()
}

func runeCells(r rune) int {
	if r < 0x20 || (r >= 0x7f && r < 0xa0) {
		return 0
	}
	if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) || unicode.Is(unicode.Cf, r) {
		return 0
	}
	switch {
	case r == 0x2329, r == 0x232a,
		r >= 0x1100 && r <= 0x115f,
		r >= 0x2e80 && r <= 0xa4cf && r != 0x303f,
		r >= 0xac00 && r <= 0xd7a3,
		r >= 0xf900 && r <= 0xfaff,
		r >= 0xfe10 && r <= 0xfe19,
		r >= 0xfe30 && r <= 0xfe6f,
		r >= 0xff00 && r <= 0xff60,
		r >= 0xffe0 && r <= 0xffe6,
		r >= 0x1f300 && r <= 0x1f64f,
		r >= 0x1f900 && r <= 0x1f9ff,
		r >= 0x20000 && r <= 0x3fffd:
		return 2
	default:
		return 1
	}
}
