package theme

import (
	"image/color"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"

	"github.com/charmbracelet/x/ansi"
)

// TestGradientHexRespectsANSIPalette is a regression test: the `ansi` theme
// carries terminal palette *indices* and leaves its RGB stops zeroed.
// GradientHex used to read the zeroed stops, so every waveform cell came out
// #000000 and the whole graph rendered black on that theme.
func TestGradientHexRespectsANSIPalette(t *testing.T) {
	SetTheme("ansi")
	defer SetTheme("default")

	if !UsesANSI() {
		t.Fatal("ansi theme should report ANSI palette mode")
	}
	for _, download := range []bool{true, false} {
		for _, pos := range []float64{0, 0.25, 0.5, 0.75, 1} {
			got := GradientHex(download, pos)
			if got == "" {
				t.Fatalf("GradientHex(%v, %v) returned empty", download, pos)
			}
			if got == "#000000" {
				t.Errorf("GradientHex(%v, %v) = %q — black means the zeroed RGB "+
					"stops were used instead of the palette indices", download, pos, got)
			}
			if strings.HasPrefix(got, "#") {
				t.Errorf("GradientHex(%v, %v) = %q — ANSI themes must return a "+
					"palette index, not hex", download, pos, got)
			}
		}
	}
}

// TestAccentStylesHonourANSI: Down/Up accents must not resolve to black either.
func TestAccentStylesHonourANSI(t *testing.T) {
	SetTheme("ansi")
	defer SetTheme("default")
	for name, st := range map[string]color.Color{
		"down": DownStyle().GetForeground(),
		"up":   UpStyle().GetForeground(),
	} {
		if st == nil {
			t.Errorf("%s accent on ansi theme is unset", name)
			continue
		}
		r, g, b, _ := st.RGBA()
		if r == 0 && g == 0 && b == 0 {
			t.Errorf("%s accent on ansi theme resolves to black", name)
		}
	}
}

// TestGradientHexRGBForRGBThemes guards the normal path.
func TestGradientHexRGBForRGBThemes(t *testing.T) {
	SetTheme("default")
	got := GradientHex(true, 0.5)
	if !strings.HasPrefix(got, "#") || len(got) != 7 {
		t.Errorf("RGB theme should return #rrggbb, got %q", got)
	}
	if got == "#000000" {
		t.Error("default theme returned black")
	}
}

// TestDimColorLeavesPaletteIndicesAlone: palette indices are not hex, and
// parsing them as hex silently yielded black chrome (gridlines, peak line).
func TestDimColorLeavesPaletteIndicesAlone(t *testing.T) {
	for _, idx := range []string{"4", "12", "6"} {
		if got := DimColor(idx, 0.5); got != idx {
			t.Errorf("DimColor(%q, 0.5) = %q, want unchanged", idx, got)
		}
	}
	if got := DimColor("#ffffff", 0.5); got != "#7f7f7f" {
		t.Errorf("DimColor(#ffffff, 0.5) = %q, want #7f7f7f", got)
	}
	if got := DimColor("", 0.5); got != "" {
		t.Errorf("DimColor(\"\", 0.5) = %q", got)
	}
}

// Every built-in theme must produce non-black waveform colors.
func TestAllThemesProduceVisibleWaveform(t *testing.T) {
	defer SetTheme("default")
	names := []string{}
	for _, ti := range ListThemes() {
		names = append(names, ti.Name)
	}
	for _, name := range names {
		SetTheme(name)
		down := GradientHex(true, 0.5)
		up := GradientHex(false, 0.5)
		if down == "#000000" {
			t.Errorf("theme %q: download waveform is black", name)
		}
		if up == "#000000" {
			t.Errorf("theme %q: upload waveform is black", name)
		}
	}
}

func TestAtelierHousePaletteAndLinearThemeAreAvailable(t *testing.T) {
	defer SetTheme("default")
	if len(themes) != 18 {
		t.Fatalf("built-in theme count = %d, want 18", len(themes))
	}
	if down, up := ThemeSwatches("atelier"); down != "#69c49b" || up != "#5ebfd1" {
		t.Fatalf("atelier accents = %q/%q, want bright sage/cyan", down, up)
	}
	if down, up := ThemeSwatches("linear"); down == "" || up == "" {
		t.Fatalf("linear swatches missing: %q/%q", down, up)
	}
	SetTheme("atelier")
	if got := GetTextDimColor(); got != "#a5bbb7" {
		t.Errorf("atelier supporting text = %q, want bright sea-glass gray", got)
	}
	for _, info := range ListThemes() {
		if info.Name == "linear" {
			return
		}
	}
	t.Error("linear theme is missing from the picker")
}

func TestLegacyDefaultThemeAliasesAtelier(t *testing.T) {
	SetTheme("atelier")
	wantDown, wantUp := ThemeSwatches("atelier")
	SetTheme("default")
	if GetTextDimColor() != "#a5bbb7" {
		t.Fatalf("legacy default selected text dim %q, want Atelier", GetTextDimColor())
	}
	if down, up := ThemeSwatches("default"); down != wantDown || up != wantUp {
		t.Fatalf("legacy default swatches = %q/%q, want Atelier %q/%q", down, up, wantDown, wantUp)
	}
	for _, info := range ListThemes() {
		if info.Name == "default" {
			t.Fatal("legacy default must not appear as a separate picker theme")
		}
	}
}

// The ANSI theme's signature accents must be blue (download) and green
// (upload) like every other theme. The old code sampled the middle of the
// gradient and painted the hero digits cyan and yellow; the swatches, sunken
// into the same 0.5 stop, matched the mistake instead of the theme.
func TestANSIAccentsAreBlueAndGreen(t *testing.T) {
	SetTheme("ansi")
	defer SetTheme("default")

	for name, tc := range map[string]struct {
		style lipgloss.Style
		want  int
	}{
		"down": {DownStyle(), 12},
		"up":   {UpStyle(), 10},
	} {
		got, ok := tc.style.GetForeground().(ansi.BasicColor)
		if !ok || int(got) != tc.want {
			t.Errorf("%s accent = %v, want basic color %d", name, tc.style.GetForeground(), tc.want)
		}
	}
	d, u := ThemeSwatches("ansi")
	if d != "12" || u != "10" {
		t.Errorf("ansi swatches = %q/%q, want 12/10", d, u)
	}
}

// ANSI gradients must climb to a vibrant bright stop at the crest (bright cyan
// for download, bright yellow for upload) rather than washed-out white.
func TestANSIGradientsEndBright(t *testing.T) {
	SetTheme("ansi")
	defer SetTheme("default")
	if got := GradientHex(true, 1); got != "14" {
		t.Errorf("download crest = %q, want 14", got)
	}
	if got := GradientHex(false, 1); got != "11" {
		t.Errorf("upload crest = %q, want 11", got)
	}
}

// Status tokens on the ANSI theme use the bright variants so latency bands
// stay legible on dark backgrounds.
func TestANSIStatusTokensUseBrightVariants(t *testing.T) {
	SetTheme("ansi")
	defer SetTheme("default")
	for name, tc := range map[string]struct {
		style lipgloss.Style
		want  int
	}{
		"good": {GoodStyle(), 10},
		"warn": {WarnStyle(), 11},
		"bad":  {BadStyle(), 9},
	} {
		got, ok := tc.style.GetForeground().(ansi.BasicColor)
		if !ok || int(got) != tc.want {
			t.Errorf("%s = %v, want basic color %d", name, tc.style.GetForeground(), tc.want)
		}
	}
}
