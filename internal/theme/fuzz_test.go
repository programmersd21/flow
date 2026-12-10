package theme

import "testing"

func FuzzHexToRGBStrict(f *testing.F) {
	f.Add("#a1b2c3")
	f.Add("a1b2c3")
	f.Add("#12x456")
	f.Add("")
	f.Add("#12345")
	f.Fuzz(func(t *testing.T, s string) {
		c, err := hexToRGBStrict(s)
		if err == nil {
			_ = c

			u := s
			if len(u) == 7 && u[0] == '#' {
				u = u[1:]
			}
			if len(u) != 6 {
				t.Fatalf("accepted %q with unprefixed length %d", s, len(u))
			}
		}
	})
}

func FuzzValidThemeName(f *testing.F) {
	f.Add("atelier")
	f.Add("bad\x1b[31m")
	f.Add("")
	f.Fuzz(func(t *testing.T, s string) {
		v := validThemeName(s)
		for _, r := range s {
			if (r < 0x20 || r == 0x7f) && v {
				t.Fatalf("control-char name %q validated", s)
			}
		}
		if v && (s == "" || len(s) > 64) {
			t.Fatalf("invalid name %q validated", s)
		}
	})
}
