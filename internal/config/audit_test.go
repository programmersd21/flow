package config

import (
	"strings"
	"testing"
)

func TestDefaultsBoolPointersIndependent(t *testing.T) {
	c := Defaults()
	ptrs := []*bool{c.UI.Animations, c.UI.LaunchAnim, c.UI.Gradient, c.UI.Glow,
		c.UI.Ripple, c.Graph.Gridlines, c.Storage.Enabled}
	for i := range ptrs {
		for j := i + 1; j < len(ptrs); j++ {
			if ptrs[i] == ptrs[j] {
				t.Fatalf("default bool pointers %d and %d share storage", i, j)
			}
		}
	}
	*c.UI.Glow = false
	if !*c.UI.Gradient || !*c.UI.Animations {
		t.Error("mutating Glow flipped other default-on flags")
	}
}

func TestHistoryClamped(t *testing.T) {
	cfg := loadFrom(t, "history = 1000000000\n")
	if cfg.History != 262144 {
		t.Errorf("History = %d, want clamped 262144", cfg.History)
	}
	if !strings.Contains(strings.Join(cfg.Warnings(), ";"), "history") {
		t.Errorf("warnings = %v, want history mention", cfg.Warnings())
	}
	cfg = loadFrom(t, "history = -5\n")
	if cfg.History != 60 {
		t.Errorf("History = %d, want default 60", cfg.History)
	}
}

func TestEnumValuesNormalised(t *testing.T) {
	cfg := loadFrom(t, "unit = \"MB\"\n[ui]\nview = \"COMPACT\"\nglyphs = \"BLOCKS\"\n[graph]\nscale = \"Linear\"\n[latency]\nmethod = \"TCP\"\n")
	if cfg.UI.View != "compact" || cfg.UI.Glyphs != "blocks" || cfg.Graph.Scale != "linear" || cfg.Latency.Method != "tcp" || cfg.Unit != "mb" {
		t.Errorf("enums not normalised: view=%q glyphs=%q scale=%q method=%q unit=%q",
			cfg.UI.View, cfg.UI.Glyphs, cfg.Graph.Scale, cfg.Latency.Method, cfg.Unit)
	}
}

func TestSaveLoadRoundTripPreservesValues(t *testing.T) {
	cfg := loadFrom(t, "smoothing = 0.123456\n[graph]\nsmoothing = 0.123456\n[export]\ndir = \"a\\u0007b\"\n")
	if err := Save(cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}
	back, err := Load()
	if err != nil {
		t.Fatalf("Reload after Save: %v", err)
	}
	if back.Graph.Smoothing != 0.123456 {
		t.Errorf("smoothing after round-trip = %v, want 0.123456", back.Graph.Smoothing)
	}
	if back.Export.Dir != "a\ab" {
		t.Errorf("export.dir after round-trip = %q, want bell preserved", back.Export.Dir)
	}
}
