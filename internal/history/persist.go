package history

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type ifaceTotalsJSON struct {
	Down float64 `json:"down"`
	Up   float64 `json:"up"`
}

// statsData is the on-disk stats format. TodayDown/TodayUp stay as the
// aggregate so a v1.0.0 binary reading a v1.1.0 file still sees sane totals;
// Interfaces carries the per-interface breakdown and is authoritative when
// present. Files written by v1.0.0 have no Interfaces: their aggregate is
// preserved under the legacy "" bucket on migration.
type statsData struct {
	TodayDown  float64                    `json:"today_down"`
	TodayUp    float64                    `json:"today_up"`
	Interfaces map[string]ifaceTotalsJSON `json:"interfaces,omitempty"`
	Year       int                        `json:"year"`
	Month      int                        `json:"month"`
	Day        int                        `json:"day"`
}

// statsPath returns the file used to persist daily totals.
//
// FLOW_DATA overrides the location. Without it the path follows the platform
// convention under the user config dir. The override exists for the same reason
// as FLOW_CONFIG: so tests, and anyone who wants flow's data kept apart from
// its config, can point it somewhere else.
//
// The directory is created by Save, not here: Load and Reset must not have the
// side effect of creating storage just because they asked where it lives.
func statsPath() (string, error) {
	base := os.Getenv("FLOW_DATA")
	if base == "" {
		var err error
		base, err = os.UserConfigDir()
		if err != nil {
			home, err2 := os.UserHomeDir()
			if err2 != nil {
				return "", err2
			}
			base = filepath.Join(home, ".config")
		}
	}
	return filepath.Join(base, "flow", "stats.json"), nil
}

// Reset deletes the persisted stats file. Missing file is not an error.
func Reset() error {
	path, err := statsPath()
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// Save writes the tracker atomically (temp file + rename) so a crash, a full
// disk, or a concurrent reader never sees a truncated stats file. The old
// version truncated in place with os.Create and ignored Close errors.
func (t *Tracker) Save() error {
	path, err := statsPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data := statsData{
		TodayDown: t.TodayDown,
		TodayUp:   t.TodayUp,
		Year:      t.Year,
		Month:     int(t.Month),
		Day:       t.Day,
	}
	if len(t.ByInterface) > 0 {
		data.Interfaces = make(map[string]ifaceTotalsJSON, len(t.ByInterface))
		for name, it := range t.ByInterface {
			data.Interfaces[name] = ifaceTotalsJSON(it)
		}
	}
	buf, err := json.Marshal(data)
	if err != nil {
		return err
	}
	// Unique temp names let simultaneous instances write independently. A
	// fixed .tmp path would let one process rename another's partial file.
	tmp, err := os.CreateTemp(filepath.Dir(path), ".stats-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer func() { _ = os.Remove(name) }()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(buf); err != nil {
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
	return os.Rename(name, path)
}

func (t *Tracker) Load() error {
	path, err := statsPath()
	if err != nil {
		return err
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close() //nolint:errcheck
	var data statsData
	if err := json.NewDecoder(f).Decode(&data); err != nil {
		return err
	}
	t.TodayDown = data.TodayDown
	t.TodayUp = data.TodayUp
	if t.TodayDown < 0 {
		t.TodayDown = 0
	}
	if t.TodayUp < 0 {
		t.TodayUp = 0
	}
	t.Year = data.Year
	t.Month = time.Month(data.Month)
	t.Day = data.Day
	// Per-interface breakdown. A v1.0.0 file has none: preserve its aggregate
	// under the legacy "" bucket instead of discarding valid totals. When a
	// breakdown exists it is authoritative and the aggregate is its sum.
	t.ByInterface = make(map[string]InterfaceTotals, len(data.Interfaces))
	if len(data.Interfaces) > 0 {
		var down, up float64
		for name, it := range data.Interfaces {
			d, u := it.Down, it.Up
			if d < 0 {
				d = 0
			}
			if u < 0 {
				u = 0
			}
			t.ByInterface[name] = InterfaceTotals{Down: d, Up: u}
			down += d
			up += u
		}
		t.TodayDown, t.TodayUp = down, up
	} else if t.TodayDown > 0 || t.TodayUp > 0 {
		t.ByInterface[""] = InterfaceTotals{Down: t.TodayDown, Up: t.TodayUp}
	}
	// A file written on an earlier calendar day must not present yesterday's
	// totals as today's. rollDay zeroes them and stamps the current date.
	t.rollDay()
	return nil
}
