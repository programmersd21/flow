package ui

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/programmersd21/flow/internal/history"
	"github.com/programmersd21/flow/internal/theme"
)

func baseModel(t testing.TB, w, h int) Model {
	t.Helper()
	m := newTestModel(t, w, h)
	m.rates.animDown = 2_000_000
	m.rates.animUp = 195_000
	return m
}

func TestHeroDigitsUseShadedDirectionalGradients(t *testing.T) {
	defer theme.SetTheme("atelier")
	theme.SetTheme("atelier")
	down := renderHeroDigits(2_000_000, false, true, false)
	up := renderHeroDigits(2_000_000, false, false, false)
	for row := range down {
		if lipgloss.Width(down[row]) != lipgloss.Width(up[row]) {
			t.Fatalf("row %d widths differ: down=%d up=%d", row, lipgloss.Width(down[row]), lipgloss.Width(up[row]))
		}
	}
	shadedDown := renderHeroDigits(2_000_000, false, true, true)
	shadedUp := renderHeroDigits(2_000_000, false, false, true)
	if shadedDown[0] == shadedDown[digitSize-1] {
		t.Fatal("download digits should shade across their five rows")
	}
	if shadedUp[0] == shadedUp[digitSize-1] {
		t.Fatal("upload digits should shade across their five rows")
	}
	if shadedDown[0] == shadedUp[0] {
		t.Fatal("download and upload gradients should remain distinct")
	}
}

func TestWindowCycling(t *testing.T) {
	m := baseModel(t, 80, 24)
	if m.windowSecs != 60 {
		t.Fatalf("default window should be 60s, got %d", m.windowSecs)
	}
	m.windowIdx = (m.windowIdx + 1) % len(timeWindows)
	m.windowSecs = timeWindows[m.windowIdx]
	if m.windowSecs != 300 {
		t.Errorf("after one cycle expected 300s, got %d", m.windowSecs)
	}
	m2 := m.WithWindow("1h")
	if m2.windowSecs != 3600 {
		t.Errorf("WithWindow(1h) = %d, want 3600", m2.windowSecs)
	}
	m3 := m.WithWindow("bogus")
	if m3.windowSecs != m.windowSecs {
		t.Error("WithWindow with invalid value should keep current window")
	}
}

func TestGradientAxisStaysReadable(t *testing.T) {
	defer theme.SetTheme("atelier")
	theme.SetTheme("atelier")
	table := theme.Gradient(true, 36)
	if len(table) != 36 {
		t.Fatalf("table len = %d, want 36", len(table))
	}
	if table[0] != "#4fa991" {
		t.Errorf("axis entry = %q, want first stop #4fa991", table[0])
	}
	if table[35] != "#f0f7b0" {
		t.Errorf("crest entry = %q, want last stop #f0f7b0", table[35])
	}
}

func TestHeroNarrowStacksDigits(t *testing.T) {
	m := baseModel(t, 60, 24)
	lines := dashboardContentLines(m, ViewHero)
	content := stripANSI(strings.Join(lines, "\n"))
	if !strings.Contains(content, "peak") || !strings.Contains(content, "session") {
		t.Error("narrow hero missing captions")
	}
}

func TestWindowedSamples(t *testing.T) {
	m := baseModel(t, 80, 24)
	r := history.New(1000)
	for i := 0; i < 500; i++ {
		r.Push(float64(i))
	}
	m.windowSecs = 1
	got := m.windowedSamples(r)
	if len(got) != 10 {
		t.Errorf("windowedSamples for 1s window = %d samples, want 10", len(got))
	}
	m.windowSecs = 86400
	got = m.windowedSamples(r)
	if len(got) != 500 {
		t.Errorf("24h window should return all 500 samples, got %d", len(got))
	}
}

func TestWindowedHistUsesSlowRingBeyond1h(t *testing.T) {
	if slowHistCap < 86400 {
		t.Fatalf("slowHistCap = %d, want >= 86400 (24h at 1s cadence)", slowHistCap)
	}
	m := baseModel(t, 80, 24)
	slow := history.New(slowHistCap)
	for i := 0; i < 90000; i++ {
		slow.Push(float64(i))
	}
	m.downHistSlow = slow
	m.upHistSlow = history.New(slowHistCap)
	m.windowSecs = 86400
	got := m.windowedHist(true)
	if len(got) != 86400 {
		t.Fatalf("24h window from slow ring = %d samples, want 86400", len(got))
	}
	if got[0] != 3600 || got[len(got)-1] != 89999 {
		t.Errorf("24h window coverage = [%v..%v], want [3600..89999] (last 24h)", got[0], got[len(got)-1])
	}

	m.windowSecs = 3600
	m.downHist = history.New(400000)
	for i := 0; i < 400000; i++ {
		m.downHist.Push(7)
	}
	if got := m.windowedHist(true); len(got) == 0 {
		t.Error("1h window returned no samples from the fine ring")
	}
}

func TestStabilizeCeiling(t *testing.T) {

	if got := stabilizeCeiling(0, 500); got != 500 {
		t.Errorf("first ceiling = %v, want 500", got)
	}
	if got := stabilizeCeiling(500, 900); got != 900 {
		t.Errorf("rising ceiling = %v, want 900 (immediate)", got)
	}

	prev := 1000.0
	step := stabilizeCeiling(prev, 100)
	if step >= prev || step < 100 {
		t.Fatalf("falling step = %v, want between 100 and 1000", step)
	}
	if closed := prev - step; closed <= 0 || closed >= 100 {
		t.Errorf("one falling step closed %v of a 900 gap, want between 0 and 100 (slow)", closed)
	}
	cur := step
	for i := 0; i < 2000 && cur > 100; i++ {
		next := stabilizeCeiling(cur, 100)
		if next >= cur || next < 100 {
			t.Fatalf("step %d: %v -> %v, want decreasing toward 100", i, cur, next)
		}
		cur = next
	}
	if cur > 101 {
		t.Errorf("ceiling after settling = %v, want ~100", cur)
	}
}

func TestSnapIfClose(t *testing.T) {
	vel := 3.0
	if got := snapIfClose(10004, 10000, &vel); got != 10000 || vel != 0 {
		t.Errorf("snap within tolerance: got %v vel %v, want 10000/0", got, vel)
	}
	vel = 3.0
	if got := snapIfClose(11000, 10000, &vel); got != 11000 || vel != 3.0 {
		t.Errorf("no snap outside tolerance: got %v vel %v, want unchanged", got, vel)
	}
	vel = 1.0
	if got := snapIfClose(0.5, 0, &vel); got != 0 {
		t.Errorf("zero target snap: got %v, want 0", got)
	}
}

func TestScaleCycling(t *testing.T) {
	m := baseModel(t, 80, 24)
	if scaleModeName(m.scaleMode) != "auto" {
		t.Errorf("default scale = %q, want auto", scaleModeName(m.scaleMode))
	}
	if scaleExponent(1) != 1.0 {
		t.Error("linear exponent should be 1.0")
	}
	if scaleExponent(2) >= scaleExponent(0) {
		t.Error("sqrt should compress more than auto")
	}
}

func TestGraphScaleNeverClipsSteadyTraffic(t *testing.T) {

	samples := make([]float64, 200)
	for i := range samples {
		samples[i] = 10_000 + float64(i%37)*100
	}
	ceil := graphScale(samples, 13_600)
	peak := samples[len(samples)-1]
	for _, v := range samples {
		if normVal(v, ceil, scaleExponent(0)) >= 0.999 {
			t.Fatalf("value %v clips against ceiling %v (peak %v)", v, ceil, peak)
		}
	}
}

func TestGraphScaleUsesVisiblePeakNotRollingMax(t *testing.T) {
	steady := make([]float64, 200)
	for i := range steady {
		steady[i] = 8_000 + float64(i%13)*10
	}
	ceil := graphScale(steady, 50_000_000)
	peak := steady[len(steady)-1]
	if normVal(peak, ceil, scaleExponent(0)) < 0.6 {
		t.Errorf("visible peak should stay tall on screen, got %.2f (ceiling %v, peak %v)",
			normVal(peak, ceil, scaleExponent(0)), ceil, peak)
	}
}

func TestGraphScaleFloorForIdle(t *testing.T) {
	noise := []float64{200, 300, 150, 250}
	ceil := graphScale(noise, 100)
	if ceil < 10_000 {
		t.Errorf("idle ceiling should respect the 10 KB/s floor, got %v", ceil)
	}
	if got := normVal(300, ceil, scaleExponent(0)); got > 0.11 {
		t.Errorf("idle noise should stay near the axis, got %.3f", got)
	}
}

func TestGraphScaleIsolatesLoneSpike(t *testing.T) {
	samples := make([]float64, 200)
	for i := range samples {
		samples[i] = 70_000 + float64(i%17)*500
	}
	samples[100] = 8_000_000

	ceil := graphScale(samples, 70_000)
	if ceil > 300_000 {
		t.Fatalf("lone spike raised ceiling to %v, want body-scale", ceil)
	}
	for _, v := range samples {
		if v >= 1_000_000 {
			continue
		}
		if got := normVal(v, ceil, scaleExponent(0)); got >= 0.999 {
			t.Fatalf("body value %v clips against ceiling %v", v, ceil)
		}
	}
}

func TestGraphScaleTracksSustainedBurst(t *testing.T) {
	samples := make([]float64, 200)
	for i := range samples {
		samples[i] = 70_000
	}
	for i := 160; i < 200; i++ {
		samples[i] = 7_000_000
	}

	ceil := graphScale(samples, 7_000_000)
	if ceil < 7_000_000 {
		t.Fatalf("sustained burst clipped: ceiling %v, peak 7000000", ceil)
	}
}

func TestGraphScaleLiveSpikeDoesNotFlattenHistory(t *testing.T) {
	samples := make([]float64, 200)
	for i := range samples {
		samples[i] = 80_000 + float64(i%11)*300
	}
	ceil := graphScale(samples, 12_000_000)
	if ceil > 200_000 {
		t.Fatalf("live spike raised ceiling to %v, want body-scale", ceil)
	}
}

func TestJoinCenteredStableAcrossValues(t *testing.T) {
	theme.SetTheme("default")
	width := 96
	groups := [][]float64{{0, 4, 9}, {9_880, 11_200, 40_000}, {248_000, 500_000}, {2_410_000, 5_000_000}}
	for _, group := range groups {
		var baseline []int
		for _, down := range group {
			pair := [2]float64{down, 197}
			dn := renderHeroDigits(pair[0], false, true, false)
			up := renderHeroDigits(pair[1], false, false, false)
			dn = append(dn, renderHeroCaption(pair[0], false, true, "peak 4.5 MB/s"))
			up = append(up, renderHeroCaption(pair[1], false, false, "session 1.1 GB"))
			rows := joinCentered(dn, up, width)
			widths := make([]int, len(rows))
			for i, r := range rows {
				w := lipgloss.Width(r)
				widths[i] = w
				if w > width {
					t.Errorf("value %v row %d: width %d exceeds %d", pair, i, w, width)
				}
			}
			if baseline == nil {
				baseline = widths
				continue
			}
			for i := range widths {
				if widths[i] != baseline[i] {
					t.Errorf("value %v row %d: width %d, want %d (layout moved)",
						pair, i, widths[i], baseline[i])
				}
			}

			for i := 1; i < len(widths); i++ {
				if widths[i] != widths[0] {
					t.Errorf("value %v: row %d width %d != row 0 width %d (unit not rigid)",
						pair, i, widths[i], widths[0])
				}
			}
		}
	}
}

func TestHeroPairCenteredOnScreen(t *testing.T) {
	theme.SetTheme("default")
	for _, w := range []int{80, 96, 120} {
		m := goldenModel(w, 30)
		m.rates.animDown, m.rates.animUp = 248_000, 197
		out := stripANSI(m.View().Content)
		var first string
		for _, line := range strings.Split(out, "\n") {
			if strings.Contains(line, "█████") {
				first = line
				break
			}
		}
		if first == "" {
			t.Fatalf("w=%d: no digit row found", w)
		}
		runes := []rune(first)
		lm := 0
		for lm < len(runes) && runes[lm] == ' ' {
			lm++
		}
		rm := len(runes)
		for rm > 0 && runes[rm-1] == ' ' {
			rm--
		}
		if d := lm - (w - rm); d < -2 || d > 2 {
			t.Errorf("w=%d: digit pair not centered (margins %d/%d)", w, lm, w-rm)
		}
	}
}

func TestBigDigitShadingIsOptIn(t *testing.T) {
	flat := renderHeroDigits(1_000_000, false, true, false)
	shaded := renderHeroDigits(1_000_000, false, true, true)
	if len(flat) != digitSize || len(shaded) != digitSize {
		t.Fatalf("row counts flat=%d shaded=%d", len(flat), len(shaded))
	}

	for i := range flat {
		shadedNorm := strings.ReplaceAll(stripANSI(shaded[i]), "▀", "█")
		if stripANSI(flat[i]) != shadedNorm {
			t.Errorf("row %d glyphs differ between flat and shaded", i)
		}
	}
}
