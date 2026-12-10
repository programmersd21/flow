package theme

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	"github.com/BurntSushi/toml"
)

type customTheme struct {
	Name       string   `toml:"name"`
	TextDim    string   `toml:"text_dim"`
	TextMuted  string   `toml:"text_muted"`
	TextSoft   string   `toml:"text_soft"`
	TextBase   string   `toml:"text_base"`
	TextBright string   `toml:"text_bright"`
	TextPure   string   `toml:"text_pure"`
	Border     string   `toml:"border"`
	Accent     string   `toml:"accent"`
	Download   []string `toml:"download"`
	Upload     []string `toml:"upload"`
}

func themesDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		home, err2 := os.UserHomeDir()
		if err2 != nil {
			return "", err2
		}
		base = filepath.Join(home, ".config")
	}
	dir := filepath.Join(base, "flow", "themes")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

func loadCustomThemes() []Theme {
	dir, err := themesDir()
	if err != nil {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var result []Theme
	seen := make(map[string]bool)
	for _, b := range themes {
		seen[b.Name] = true
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".toml") {
			continue
		}
		t, err := parseThemeFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}

		if seen[t.Name] || t.Name == "default" {
			continue
		}
		seen[t.Name] = true
		result = append(result, t)
	}
	return result
}

func validThemeName(name string) bool {
	if name == "" || len(name) > 64 {
		return false
	}
	for _, r := range name {
		if unicode.IsControl(r) || r == 0x7f {
			return false
		}
	}
	return true
}

func themeTextColor(s, fallback string) (string, error) {
	if s == "" {
		return fallback, nil
	}
	if _, err := hexToRGBStrict(s); err != nil {
		return "", err
	}
	return s, nil
}

func parseThemeFile(path string) (Theme, error) {
	var ct customTheme
	if _, err := toml.DecodeFile(path, &ct); err != nil {
		return Theme{}, err
	}
	ct.Name = strings.TrimSpace(ct.Name)
	if !validThemeName(ct.Name) {
		return Theme{}, fmt.Errorf("theme has missing or invalid name")
	}
	def := themes[0]
	t := Theme{Name: ct.Name}
	for _, f := range []struct {
		dst      *string
		src      string
		fallback string
	}{
		{&t.TextDim, ct.TextDim, def.TextDim},
		{&t.TextMuted, ct.TextMuted, def.TextMuted},
		{&t.TextSoft, ct.TextSoft, def.TextSoft},
		{&t.TextBase, ct.TextBase, def.TextBase},
		{&t.TextBright, ct.TextBright, def.TextBright},
		{&t.TextPure, ct.TextPure, def.TextPure},
		{&t.Border, ct.Border, def.Border},
		{&t.Accent, ct.Accent, def.Accent},
	} {
		v, err := themeTextColor(f.src, f.fallback)
		if err != nil {
			return Theme{}, err
		}
		*f.dst = v
	}
	for i, s := range ct.Download {
		if i >= 5 {
			break
		}
		c, err := hexToRGBStrict(s)
		if err != nil {
			return Theme{}, err
		}
		t.DownloadStops[i] = c
	}
	for i, s := range ct.Upload {
		if i >= 5 {
			break
		}
		c, err := hexToRGBStrict(s)
		if err != nil {
			return Theme{}, err
		}
		t.UploadStops[i] = c
	}

	fillStops := func(stops *[5][3]uint8, defStops [5][3]uint8, n int) {
		if n == 0 {
			*stops = defStops
			return
		}
		last := stops[n-1]
		for i := n; i < 5; i++ {
			stops[i] = last
		}
	}
	fillStops(&t.DownloadStops, def.DownloadStops, min(len(ct.Download), 5))
	fillStops(&t.UploadStops, def.UploadStops, min(len(ct.Upload), 5))
	t.DownloadBorderStart = t.DownloadStops[0]
	t.DownloadBorderEnd = t.DownloadStops[3]
	t.UploadBorderStart = t.UploadStops[0]
	t.UploadBorderEnd = t.UploadStops[3]
	return t, nil
}

func hexToRGBStrict(s string) ([3]uint8, error) {
	s = strings.TrimPrefix(s, "#")
	if len(s) != 6 {
		return [3]uint8{}, fmt.Errorf("invalid hex: %s", s)
	}
	var c [3]uint8
	for i := range c {
		v, err := strconv.ParseUint(s[i*2:i*2+2], 16, 8)
		if err != nil {
			return [3]uint8{}, fmt.Errorf("invalid hex: %s", s)
		}
		c[i] = uint8(v)
	}
	return c, nil
}
