package history

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"time"
)

type ifaceTotalsJSON struct {
	Down float64 `json:"down"`
	Up   float64 `json:"up"`
}

type statsData struct {
	TodayDown  float64                    `json:"today_down"`
	TodayUp    float64                    `json:"today_up"`
	Interfaces map[string]ifaceTotalsJSON `json:"interfaces,omitempty"`
	Year       int                        `json:"year"`
	Month      int                        `json:"month"`
	Day        int                        `json:"day"`
}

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

func (t *Tracker) toStatsData() statsData {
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
	return data
}

func (t *Tracker) mergedWithDisk() (*Tracker, error) {
	disk := NewTracker()
	if err := disk.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	out := NewTracker()
	names := map[string]bool{}
	for name := range disk.ByInterface {
		names[name] = true
	}
	for name := range t.ByInterface {
		names[name] = true
	}
	for name := range t.baseIfaces {
		names[name] = true
	}
	for name := range names {
		base := t.baseIfaces[name]
		mine := t.ByInterface[name]
		d := disk.ByInterface[name]
		merged := InterfaceTotals{
			Down: d.Down + max(0, mine.Down-base.Down),
			Up:   d.Up + max(0, mine.Up-base.Up),
		}
		if merged.Down > 0 || merged.Up > 0 {
			out.ByInterface[name] = merged
			out.TodayDown += merged.Down
			out.TodayUp += merged.Up
		}
	}

	return out, nil
}

func (t *Tracker) Save() error {
	if t.loadErr != nil {
		return fmt.Errorf("history: refusing to overwrite unreadable stats file: %w", t.loadErr)
	}
	path, err := statsPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	t.rollDay()
	data := t.toStatsData()
	if t.hasBase {
		merged, err := t.mergedWithDisk()
		if err != nil {
			return fmt.Errorf("history: refusing to overwrite unreadable stats file: %w", err)
		}
		data = merged.toStatsData()

		t.TodayDown, t.TodayUp = merged.TodayDown, merged.TodayUp
		t.ByInterface = merged.ByInterface
		t.baseDown, t.baseUp = merged.TodayDown, merged.TodayUp
		t.baseIfaces = make(map[string]InterfaceTotals, len(merged.ByInterface))
		for name, it := range merged.ByInterface {
			t.baseIfaces[name] = it
		}
	}
	buf, err := json.Marshal(data)
	if err != nil {
		return err
	}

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
	if err := os.Rename(name, path); err != nil {
		return err
	}
	syncDir(filepath.Dir(path))
	return nil
}

func syncDir(dir string) {
	d, err := os.Open(dir) //nolint:gosec
	if err != nil {
		return
	}
	_ = d.Sync()
	_ = d.Close()
}

func (t *Tracker) Load() error {
	t.loadErr = nil
	path, err := statsPath()
	if err != nil {
		t.loadErr = err
		return err
	}
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {

			t.baseIfaces = map[string]InterfaceTotals{}
			t.hasBase = true
		}
		return err
	}
	defer f.Close() //nolint:errcheck
	dec := json.NewDecoder(f)
	var data statsData
	if err := dec.Decode(&data); err != nil {
		t.loadErr = err
		return err
	}

	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			t.loadErr = errors.New("history: stats file contains more than one JSON value")
			return t.loadErr
		}
		t.loadErr = err
		return err
	}
	t.TodayDown = saneBytes(data.TodayDown)
	t.TodayUp = saneBytes(data.TodayUp)
	t.Year = data.Year
	t.Month = time.Month(data.Month)
	t.Day = data.Day

	t.ByInterface = make(map[string]InterfaceTotals, len(data.Interfaces))
	if len(data.Interfaces) > 0 {
		var down, up float64
		for name, it := range data.Interfaces {
			d, u := saneBytes(it.Down), saneBytes(it.Up)
			t.ByInterface[name] = InterfaceTotals{Down: d, Up: u}
			down += d
			up += u
		}
		t.TodayDown, t.TodayUp = down, up
	} else if t.TodayDown > 0 || t.TodayUp > 0 {
		t.ByInterface[""] = InterfaceTotals{Down: t.TodayDown, Up: t.TodayUp}
	}

	t.rollDay()

	t.baseDown, t.baseUp = t.TodayDown, t.TodayUp
	t.baseIfaces = make(map[string]InterfaceTotals, len(t.ByInterface))
	for name, it := range t.ByInterface {
		t.baseIfaces[name] = it
	}
	t.hasBase = true
	return nil
}

func saneBytes(v float64) float64 {
	if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}
