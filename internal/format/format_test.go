package format

import (
	"math"
	"strings"
	"testing"
)

// mustRender compiles and renders a template, failing the test on error. It
// exercises the same Compile+Render path the streaming modes use.
func mustRender(t *testing.T, tmplStr string, data Data) string {
	t.Helper()
	tmpl, err := Compile(tmplStr)
	if err != nil {
		t.Fatal(err)
	}
	out, err := Render(tmpl, data)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestTemplateData(t *testing.T) {
	d := Data{Iface: "wlan0", DownBps: 2_410_000, UpBps: 195_000,
		Down: "2.3 MB/s", Up: "190 KB/s", Time: "2026-10-04T12:00:00Z"}
	out := mustRender(t, `{{.Iface}} {{.Down}} {{.Up}}`, d)
	if out != "wlan0 2.3 MB/s 190 KB/s" {
		t.Errorf("got %q", out)
	}
}

func TestTemplateFuncs(t *testing.T) {
	d := Data{DownBps: 2_410_000}
	out := mustRender(t, `{{.DownBps | rate}}`, d)
	if out != "2.3 MB/s" {
		t.Errorf("rate = %q", out)
	}
	out = mustRender(t, `{{pad 6 "ab"}}|`, d)
	if out != "ab    |" {
		t.Errorf("pad = %q", out)
	}
	out = mustRender(t, `{{spark .DownSamples}}`, Data{DownSamples: []float64{1, 2, 3}})
	if len([]rune(out)) != 3 {
		t.Errorf("spark = %q", out)
	}
}

func TestTemplateParseError(t *testing.T) {
	if _, err := Compile(`{{.Nope`); err == nil {
		t.Error("expected parse error")
	}
}

func TestColorRespectsNoColor(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	out := mustRender(t, `{{color "red" "x"}}`, Data{})
	if strings.Contains(out, "\x1b") {
		t.Errorf("NO_COLOR output has escapes: %q", out)
	}
}

// Negative and NaN samples used to index the block ramp out of range and
// panic; they must clamp to the lowest block instead.
func TestSparkClampsOutOfRangeSamples(t *testing.T) {
	for name, samples := range map[string][]float64{
		"negative": {10, -10, 5},
		"nan":      {10, math.NaN(), 5},
	} {
		out := mustRender(t, `{{spark .DownSamples}}`, Data{DownSamples: samples})
		if got := len([]rune(out)); got != len(samples) {
			t.Errorf("%s: spark rendered %d runes, want %d", name, got, len(samples))
		}
	}
}

func TestPadNonPositiveWidthIsEmpty(t *testing.T) {
	for _, tmpl := range []string{`{{pad -1 "x"}}`, `{{pad 0 "x"}}`} {
		out := mustRender(t, tmpl, Data{})
		if out != "" {
			t.Errorf("%s = %q, want empty", tmpl, out)
		}
	}
}
