package history

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadRejectsTrailingData(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FLOW_DATA", filepath.Dir(dir))
	path := filepath.Join(dir, "flow", "stats.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	body := `{"today_down":100,"today_up":50,"year":2026,"month":1,"day":2}GARBAGE`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	tr := NewTracker()
	if err := tr.Load(); err == nil {
		t.Fatal("Load accepted trailing garbage after the JSON value")
	}
	if tr.TodayDown != 0 || tr.TodayUp != 0 {
		t.Errorf("failed Load mutated receiver: %v/%v", tr.TodayDown, tr.TodayUp)
	}
}

func TestSavePreservesUnreadableStatsFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FLOW_DATA", dir)

	path := filepath.Join(dir, "flow", "stats.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	original := []byte(`{"today_down":100,"today_up":50,"year":2026,"month":1,"day":2}GARBAGE`)
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal(err)
	}

	tr := NewTracker()
	if err := tr.Load(); err == nil {
		t.Fatal("Load accepted malformed stats data")
	}
	tr.RecordBytesFor("eth0", 0, 0, 10, 5)
	if err := tr.Save(); err == nil {
		t.Fatal("Save overwrote an unreadable stats file")
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(original) {
		t.Fatalf("stats file changed after failed Load: %q", got)
	}
}

func TestSavePreservesStatsCorruptedAfterLoad(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FLOW_DATA", dir)

	first := NewTracker()
	first.RecordBytesFor("eth0", 0, 0, 100, 50)
	if err := first.Save(); err != nil {
		t.Fatalf("initial save: %v", err)
	}

	tr := NewTracker()
	if err := tr.Load(); err != nil {
		t.Fatalf("initial load: %v", err)
	}

	path := filepath.Join(dir, "flow", "stats.json")
	corrupt := []byte("{broken")
	if err := os.WriteFile(path, corrupt, 0o600); err != nil {
		t.Fatal(err)
	}

	tr.RecordBytesFor("eth0", 0, 0, 10, 5)
	if err := tr.Save(); err == nil {
		t.Fatal("Save overwrote stats that became unreadable after Load")
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(corrupt) {
		t.Fatalf("stats file changed after failed merge: %q", got)
	}
}

func TestSequentialSavesMergeInstanceDeltas(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FLOW_DATA", filepath.Dir(dir))

	a := NewTracker()
	_ = a.Load()
	b := NewTracker()
	_ = b.Load()
	a.RecordBytesFor("eth0", 0, 0, 100, 10)
	b.RecordBytesFor("wlan0", 0, 0, 200, 20)
	if err := a.Save(); err != nil {
		t.Fatal(err)
	}
	if err := b.Save(); err != nil {
		t.Fatal(err)
	}
	loaded := NewTracker()
	if err := loaded.Load(); err != nil {
		t.Fatal(err)
	}
	if loaded.TodayDown != 300 || loaded.TodayUp != 30 {
		t.Errorf("merged totals = %v/%v, want 300/30", loaded.TodayDown, loaded.TodayUp)
	}
	if d, _ := loaded.InterfaceToday("eth0"); d != 100 {
		t.Errorf("eth0 after merge = %v, want 100", d)
	}
	if d, _ := loaded.InterfaceToday("wlan0"); d != 200 {
		t.Errorf("wlan0 after merge = %v, want 200", d)
	}
}

func TestSaveAfterDayRolloverKeepsNewDayBytes(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FLOW_DATA", dir)

	day := time.Date(2026, 7, 5, 23, 59, 0, 0, time.UTC)
	nowFunc = func() time.Time { return day }
	defer func() { nowFunc = time.Now }()

	first := NewTracker()
	first.RecordBytesFor("eth0", 0, 0, 100, 50)
	if err := first.Save(); err != nil {
		t.Fatalf("save first day: %v", err)
	}

	loaded := NewTracker()
	if err := loaded.Load(); err != nil {
		t.Fatalf("load first day: %v", err)
	}

	day = day.Add(2 * time.Minute)
	loaded.RecordBytesFor("eth0", 0, 0, 25, 10)
	if err := loaded.Save(); err != nil {
		t.Fatalf("save after rollover: %v", err)
	}

	result := NewTracker()
	if err := result.Load(); err != nil {
		t.Fatalf("reload after rollover: %v", err)
	}
	if result.TodayDown != 25 || result.TodayUp != 10 {
		t.Fatalf("new-day totals = %v/%v, want 25/10", result.TodayDown, result.TodayUp)
	}
	if down, up := result.InterfaceToday("eth0"); down != 25 || up != 10 {
		t.Fatalf("new-day eth0 totals = %v/%v, want 25/10", down, up)
	}
}

func TestInterfaceTodayRollsDay(t *testing.T) {
	day := time.Date(2026, 7, 5, 23, 59, 0, 0, time.UTC)
	nowFunc = func() time.Time { return day }
	defer func() { nowFunc = time.Now }()

	tr := NewTracker()
	tr.RecordBytesFor("eth0", 0, 0, 100, 50)
	day = day.Add(2 * time.Minute)
	if d, u := tr.InterfaceToday("eth0"); d != 0 || u != 0 {
		t.Errorf("InterfaceToday after midnight = %v/%v, want 0/0", d, u)
	}
}

func TestRingZeroValueAndTail(t *testing.T) {
	var r Ring
	r.Push(1)
	r.Push(2)
	if got := r.Slice(); len(got) != 1 || got[0] != 2 {
		t.Errorf("zero-value Ring Slice = %v, want [2]", got)
	}

	r2 := New(4)
	for i := 1; i <= 6; i++ {
		r2.Push(float64(i))
	}
	tail := r2.Tail(2)
	if len(tail) != 2 || tail[0] != 5 || tail[1] != 6 {
		t.Errorf("Tail(2) = %v, want [5 6]", tail)
	}
	if got := r2.Tail(100); len(got) != 4 {
		t.Errorf("Tail(100) len = %d, want 4", len(got))
	}
}
