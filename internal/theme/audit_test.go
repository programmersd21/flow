package theme

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGradientTableEndpoints(t *testing.T) {
	SetTheme("atelier")
	defer SetTheme("atelier")
	tab := Gradient(true, 36)
	if len(tab) != 36 {
		t.Fatalf("len = %d, want 36", len(tab))
	}
	if tab[0] != "#4fa991" || tab[35] != "#f0f7b0" {
		t.Errorf("endpoints = %q..%q, want first/last stops", tab[0], tab[35])
	}
	if tab[0] == tab[35] {
		t.Error("gradient is constant; stops not interpolated")
	}
	one := Gradient(true, 1)
	if len(one) != 1 {
		t.Errorf("n=1 len = %d", len(one))
	}
}

func TestGradientANSIPassthrough(t *testing.T) {
	SetTheme("ansi")
	defer SetTheme("atelier")
	for _, col := range Gradient(true, 20) {
		if col == "" || col[0] == '#' {
			t.Errorf("ANSI entry %q, want palette index", col)
		}
	}
}

func TestFiveStopGradientPerceptualMidpoint(t *testing.T) {
	stops := [5][3]uint8{{255, 0, 0}, {0, 255, 0}, {0, 0, 255}, {0, 0, 0}, {255, 255, 255}}
	if r, g, b := fiveStopGradient(stops, 0); r != 255 || g != 0 || b != 0 {
		t.Errorf("t=0 = (%d,%d,%d), want exact first stop", r, g, b)
	}
	if r, g, b := fiveStopGradient(stops, 1); r != 255 || g != 255 || b != 255 {
		t.Errorf("t=1 = (%d,%d,%d), want exact last stop", r, g, b)
	}
	r, g, b := fiveStopGradient(stops, 0.125)
	if r != 128 || g != 128 || b != 0 {
		t.Errorf("midpoint = (%d,%d,%d), want naive linear (128,128,0)", r, g, b)
	}
}

func writeThemeFile(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "t.toml")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestCustomThemeRejectsControlCharName(t *testing.T) {
	p := writeThemeFile(t, "name = \"bad\\u001b[31mname\"\n")
	if _, err := parseThemeFile(p); err == nil {
		t.Fatal("theme with ESC control in name was accepted")
	}
}

func TestCustomThemeEmptyGradientInheritsDefaults(t *testing.T) {
	p := writeThemeFile(t, "name = \"bare\"\n")
	th, err := parseThemeFile(p)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if th.DownloadStops != themes[0].DownloadStops || th.UploadStops != themes[0].UploadStops {
		t.Error("empty gradient did not inherit default stops (would render black)")
	}
	if th.TextDim == "" {
		t.Error("empty text tiers did not inherit defaults")
	}
}

func TestCustomThemeRejectsBadHex(t *testing.T) {
	p := writeThemeFile(t, "name = \"badhex\"\ndownload = [\"#12x456\"]\n")
	if _, err := parseThemeFile(p); err == nil {
		t.Fatal("non-hex gradient stop was accepted")
	}
}
