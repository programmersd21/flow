package config

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/programmersd21/flow/internal/theme"
)

type UIConfig struct {
	View         string `toml:"view"`
	FPS          int    `toml:"fps"`
	Animations   *bool  `toml:"animations"`
	LaunchAnim   *bool  `toml:"launch_animation"`
	Glyphs       string `toml:"glyphs"`
	Gradient     *bool  `toml:"gradient"`
	Glow         *bool  `toml:"glow"`
	Ripple       *bool  `toml:"ripple"`
	DigitShading *bool  `toml:"digit_shading"`
	Mirrored     *bool  `toml:"mirrored"`
	IEC          bool   `toml:"iec"`
	MaxWidth     int    `toml:"max_width"`
}

type GraphConfig struct {
	Window      string  `toml:"window"`
	Scale       string  `toml:"scale"`
	FixedMax    string  `toml:"fixed_max"`
	SharedScale bool    `toml:"shared_scale"`
	Smoothing   float64 `toml:"smoothing"`
	PeakHold    *bool   `toml:"peak_hold"`
	Gridlines   *bool   `toml:"gridlines"`
	Floor       string  `toml:"floor"`
}

type LatencyConfig struct {
	Enabled bool     `toml:"enabled"`
	Targets []string `toml:"targets"`
	Method  string   `toml:"method"`
}

type StorageConfig struct {
	Enabled       *bool `toml:"enabled"`
	RetentionDays int   `toml:"retention_days"`
}

type ProcessesConfig struct {
	ResolveDNS bool `toml:"resolve_dns"`
}

type GeoIPConfig struct {
	DBPath string `toml:"db_path"`
}

type ExportConfig struct {
	Dir string `toml:"dir"`
}

type Config struct {
	Refresh    duration `toml:"refresh"`
	History    int      `toml:"history"`
	Theme      string   `toml:"theme"`
	Unit       string   `toml:"unit"`
	Interface  string   `toml:"interface"`
	NoColor    bool     `toml:"no_color"`
	Bits       bool     `toml:"bits"`
	PingTarget string   `toml:"ping_target"`
	NoAnim     bool     `toml:"no_anim"`
	View       string   `toml:"view"`
	WindowSecs int      `toml:"window_secs"`

	UI        UIConfig        `toml:"ui"`
	Graph     GraphConfig     `toml:"graph"`
	Latency   LatencyConfig   `toml:"latency"`
	Storage   StorageConfig   `toml:"storage"`
	Processes ProcessesConfig `toml:"processes"`
	GeoIP     GeoIPConfig     `toml:"geoip"`
	Export    ExportConfig    `toml:"export"`

	path string

	warnings []string

	valid bool
}

func Defaults() Config {

	yes := func() *bool { v := true; return &v }
	no := func() *bool { v := false; return &v }
	return Config{
		Refresh:   duration{100 * time.Millisecond},
		History:   60,
		Theme:     "atelier",
		Unit:      "auto",
		Interface: "auto",
		UI: UIConfig{
			View:         "hero",
			FPS:          60,
			Animations:   yes(),
			LaunchAnim:   yes(),
			Glyphs:       "auto",
			Gradient:     yes(),
			Glow:         yes(),
			Ripple:       yes(),
			DigitShading: no(),
			Mirrored:     yes(),
			MaxWidth:     100,
		},
		Graph: GraphConfig{
			Window:   "60s",
			Scale:    "auto",
			FixedMax: "100MB/s",

			Gridlines: yes(),
			Smoothing: 0.35,
			PeakHold:  yes(),
			Floor:     "10KB/s",
		},
		Latency: LatencyConfig{
			Method: "auto",
		},
		Storage:   StorageConfig{Enabled: yes(), RetentionDays: 90},
		Processes: ProcessesConfig{},
		valid:     true,
	}
}

func Load() (Config, error) {
	cfg := Defaults()

	path, err := configPath()
	if err != nil {
		return cfg, fmt.Errorf("config: resolve path: %w", err)
	}
	cfg.path = path

	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		if err2 := writeFile(path, cfg); err2 != nil {

			fmt.Fprintf(os.Stderr, "flow: could not create config file: %v\n", err2)
		}
		return cfg, nil
	}

	md, err := toml.DecodeFile(path, &cfg)
	if err != nil {

		cfg.valid = false
		return cfg, fmt.Errorf("config: parse %s: %w", path, err)
	}

	for _, k := range md.Undecoded() {
		cfg.warnings = append(cfg.warnings, "unknown config key "+k.String())
	}

	cfg.syncLegacy()
	if err := cfg.validate(); err != nil {
		cfg.warnings = append(cfg.warnings, err.Error())
	}
	return cfg, nil
}

func (c Config) Warnings() []string { return c.warnings }

func (c Config) Path() string { return c.path }

func (c *Config) syncLegacy() {
	if c.View != "" {
		c.UI.View = c.View
	}
	c.View = ""
	if c.WindowSecs > 0 {
		c.Graph.Window = fmt.Sprintf("%ds", c.WindowSecs)
		c.WindowSecs = 0
	}
	if c.NoAnim && c.UI.Animations != nil && *c.UI.Animations {
		f := false
		c.UI.Animations = &f
	}
}

var validViews = map[string]bool{"hero": true, "compact": true, "mini": true, "tiny": true}
var validUnits = map[string]bool{"auto": true, "kb": true, "mb": true, "gb": true}
var validGlyphs = map[string]bool{"auto": true, "braille": true, "blocks": true, "ascii": true}

var validScales = map[string]bool{"auto": true, "linear": true, "sqrt": true}

var validMethods = map[string]bool{"auto": true, "icmp": true, "tcp": true}

func (c *Config) validate() error {
	var problems []string
	warn := func(format string, args ...any) {
		problems = append(problems, fmt.Sprintf(format, args...))
	}

	switch {
	case c.Refresh.Duration <= 0:
		warn("refresh %s invalid; using 100ms", c.Refresh.Duration)
		c.Refresh = duration{100 * time.Millisecond}
	case c.Refresh.Duration < 10*time.Millisecond:
		warn("refresh %s too small; using 10ms", c.Refresh.Duration)
		c.Refresh = duration{10 * time.Millisecond}
	case c.Refresh.Duration > time.Minute:
		warn("refresh %s too large; using 1m", c.Refresh.Duration)
		c.Refresh = duration{time.Minute}
	}

	c.Unit = strings.ToLower(strings.TrimSpace(c.Unit))
	if !validUnits[c.Unit] {
		warn("unit %q invalid; using auto", c.Unit)
		c.Unit = "auto"
	}
	if c.Theme != "" && !theme.IsKnownTheme(c.Theme) {
		warn("theme %q unknown; using atelier", c.Theme)
		c.Theme = "atelier"
	}
	c.UI.View = strings.ToLower(strings.TrimSpace(c.UI.View))
	if !validViews[c.UI.View] {
		warn("ui.view %q invalid; using hero", c.UI.View)
		c.UI.View = "hero"
	}
	c.UI.Glyphs = strings.ToLower(strings.TrimSpace(c.UI.Glyphs))
	if !validGlyphs[c.UI.Glyphs] {
		warn("ui.glyphs %q invalid; using auto", c.UI.Glyphs)
		c.UI.Glyphs = "auto"
	}
	c.Graph.Scale = strings.ToLower(strings.TrimSpace(c.Graph.Scale))
	if !validScales[c.Graph.Scale] {
		warn("graph.scale %q invalid; using auto", c.Graph.Scale)
		c.Graph.Scale = "auto"
	}
	c.Latency.Method = strings.ToLower(strings.TrimSpace(c.Latency.Method))
	if !validMethods[c.Latency.Method] {
		warn("latency.method %q invalid; using auto", c.Latency.Method)
		c.Latency.Method = "auto"
	}
	if strings.EqualFold(c.Latency.Method, "icmp") {

		warn("latency.method \"icmp\" is not implemented; measuring over TCP :443")
	}
	if c.UI.FPS < 15 {
		warn("ui.fps %d below 15; using 15", c.UI.FPS)
		c.UI.FPS = 15
	}
	if c.UI.FPS > 120 {
		warn("ui.fps %d above 120; using 120", c.UI.FPS)
		c.UI.FPS = 120
	}
	if c.UI.MaxWidth < 40 {
		warn("ui.max_width %d below 40; using 40", c.UI.MaxWidth)
		c.UI.MaxWidth = 40
	}
	if c.UI.MaxWidth > 200 {
		warn("ui.max_width %d above 200; using 200", c.UI.MaxWidth)
		c.UI.MaxWidth = 200
	}

	if math.IsNaN(c.Graph.Smoothing) || c.Graph.Smoothing < 0 || c.Graph.Smoothing > 1 {
		warn("graph.smoothing %v outside 0..1; using 0.35", c.Graph.Smoothing)
		c.Graph.Smoothing = 0.35
	}
	if c.Storage.RetentionDays < 1 {
		warn("storage.retention_days %d invalid; using 90", c.Storage.RetentionDays)
		c.Storage.RetentionDays = 90
	}

	switch {
	case c.History < 1:
		warn("history %d invalid; using 60", c.History)
		c.History = 60
	case c.History > 262144:
		warn("history %d too large; using 262144", c.History)
		c.History = 262144
	}
	if c.UI.Mirrored != nil && !*c.UI.Mirrored {
		warn("ui.mirrored is reserved and not used by flow; the value is kept but has no effect")
	}
	if (c.UI.Glow != nil && !*c.UI.Glow) || (c.UI.Ripple != nil && !*c.UI.Ripple) {
		warn("ui.glow and ui.ripple are reserved and not used by flow; the values are kept but have no effect")
	}

	if c.GeoIP.DBPath != "" {
		warn("geoip.db_path is reserved and not used by flow; the value is kept but has no effect")
	}
	if c.Processes.ResolveDNS {
		warn("processes.resolve_dns is reserved and not used by flow; the value is kept but has no effect")
	}
	c.Graph.Window = strings.ToLower(strings.TrimSpace(c.Graph.Window))
	if _, ok := parseWindowSeconds(c.Graph.Window); !ok {
		warn("graph.window %q unrecognized; using 60s", c.Graph.Window)
		c.Graph.Window = "60s"
	}
	if len(problems) == 0 {
		return nil
	}
	return fmt.Errorf("config: %s", strings.Join(problems, "; "))
}

func (c Config) RefreshDuration() time.Duration {
	if c.Refresh.Duration <= 0 {
		return 100 * time.Millisecond
	}
	return c.Refresh.Duration
}

func (c Config) AnimationsEnabled() bool {
	if c.NoAnim {
		return false
	}
	if c.UI.Animations == nil {
		return true
	}
	return *c.UI.Animations
}

func (c Config) LaunchAnimationEnabled() bool {
	if !c.AnimationsEnabled() {
		return false
	}
	if c.UI.LaunchAnim == nil {
		return true
	}
	return *c.UI.LaunchAnim
}

func (c Config) GradientEnabled() bool {
	return c.UI.Gradient == nil || *c.UI.Gradient
}

func (c Config) DigitShadingEnabled() bool {
	return c.UI.DigitShading != nil && *c.UI.DigitShading
}

func (c Config) GridlinesEnabled() bool {
	return c.Graph.Gridlines == nil || *c.Graph.Gridlines
}

func (c Config) HistoryEnabled() bool {
	if c.Storage.Enabled == nil {
		return true
	}
	return *c.Storage.Enabled
}

func (c Config) ScaleMode() int {
	switch strings.ToLower(strings.TrimSpace(c.Graph.Scale)) {
	case "linear":
		return 1
	case "sqrt":
		return 2
	default:
		return 0
	}
}

func (c Config) WindowSeconds() int {
	if secs, ok := parseWindowSeconds(c.Graph.Window); ok {
		return secs
	}
	return 60
}

func parseWindowSeconds(s string) (int, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	switch s {
	case "1m":
		return 60, true
	case "5m":
		return 300, true
	case "15m":
		return 900, true
	case "1h":
		return 3600, true
	case "24h":
		return 86400, true
	}
	unit := 0
	var num string
	switch {
	case strings.HasSuffix(s, "s"):
		unit, num = 1, strings.TrimSuffix(s, "s")
	case strings.HasSuffix(s, "m"):
		unit, num = 60, strings.TrimSuffix(s, "m")
	case strings.HasSuffix(s, "h"):
		unit, num = 3600, strings.TrimSuffix(s, "h")
	default:
		return 0, false
	}
	n, err := strconv.Atoi(num)
	if err != nil || n <= 0 {
		return 0, false
	}

	if n > (1<<31-1)/unit {
		return 0, false
	}
	return n * unit, true
}

func (c Config) LatencyTargets() []string {
	if len(c.Latency.Targets) == 1 && c.Latency.Targets[0] == "1.1.1.1" && c.PingTarget != "" && c.PingTarget != "1.1.1.1" {
		return []string{c.PingTarget}
	}
	if len(c.Latency.Targets) > 0 {
		if !c.Latency.Enabled && len(c.Latency.Targets) == 1 && c.Latency.Targets[0] == "1.1.1.1" {
			return nil
		}
		return c.Latency.Targets
	}
	if c.PingTarget != "" {
		if !c.Latency.Enabled && c.PingTarget == "1.1.1.1" {
			return nil
		}
		return []string{c.PingTarget}
	}
	if c.Latency.Enabled {
		return []string{"1.1.1.1"}
	}
	return nil
}

func configPath() (string, error) {
	if p := os.Getenv("FLOW_CONFIG"); p != "" {
		return p, nil
	}
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		base = os.Getenv("XDG_CONFIG_HOME")
		if base == "" {
			home, err2 := os.UserHomeDir()
			if err2 != nil {
				return "", err2
			}
			base = filepath.Join(home, ".config")
		}
	}
	return filepath.Join(base, "flow", "config.toml"), nil
}

func Save(cfg Config) error {
	if !cfg.valid {
		return fmt.Errorf("config: refusing to overwrite a config file that failed to parse; fix the file and restart")
	}
	path, err := configPath()
	if err != nil {
		return err
	}
	return writeFile(path, cfg)
}

func writeFile(path string, cfg Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data := []byte(render(cfg))

	tmp, err := os.CreateTemp(filepath.Dir(path), ".config-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer func() { _ = os.Remove(name) }()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(name, path); err != nil {
		return err
	}

	if d, err := os.Open(filepath.Dir(path)); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func boolPtrStr(p *bool, def bool) string {
	if p == nil {
		return boolStr(def)
	}
	return boolStr(*p)
}

type duration struct{ time.Duration }

func (d *duration) UnmarshalText(text []byte) error {
	v, err := time.ParseDuration(string(text))
	if err != nil {
		return err
	}
	d.Duration = v
	return nil
}

func (d duration) MarshalText() ([]byte, error) {
	return []byte(d.String()), nil
}

func NewDuration(d time.Duration) duration { return duration{d} }
