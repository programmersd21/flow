package history

import (
	"testing"
	"time"
)

func TestTrackerAccumulatesWithinDay(t *testing.T) {
	// Mock time for a single day: 2026-07-05
	mockTime := time.Date(2026, 7, 5, 10, 0, 0, 0, time.UTC)
	nowFunc = func() time.Time { return mockTime }
	defer func() { nowFunc = time.Now }()

	tracker := NewTracker()
	if tracker.Year != 2026 || tracker.Month != 7 || tracker.Day != 5 {
		t.Errorf("expected tracker initialized to 2026-07-05, got %d-%d-%d", tracker.Year, tracker.Month, tracker.Day)
	}

	tracker.RecordBytes(100, 50, 100, 50)
	tracker.RecordBytes(200, 100, 200, 100)

	if tracker.TodayDown != 300 {
		t.Errorf("expected TodayDown 300, got %f", tracker.TodayDown)
	}
	if tracker.TodayUp != 150 {
		t.Errorf("expected TodayUp 150, got %f", tracker.TodayUp)
	}
	if tracker.PeakDown != 200 {
		t.Errorf("expected PeakDown 200, got %f", tracker.PeakDown)
	}
	if tracker.PeakUp != 100 {
		t.Errorf("expected PeakUp 100, got %f", tracker.PeakUp)
	}
}

func TestTrackerResetsOnMonthChange(t *testing.T) {
	// Mock time start: Jan 15
	mockTime := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	nowFunc = func() time.Time { return mockTime }
	defer func() { nowFunc = time.Now }()

	tracker := NewTracker()
	tracker.RecordBytes(100, 50, 100, 50)

	if tracker.TodayDown != 100 {
		t.Errorf("expected TodayDown 100, got %f", tracker.TodayDown)
	}

	// Change time to Feb 15 (month change, same day number)
	mockTime = time.Date(2026, 2, 15, 12, 0, 0, 0, time.UTC)
	tracker.RecordBytes(200, 80, 200, 80)

	if tracker.TodayDown != 200 {
		t.Errorf("expected TodayDown to reset to 200 on month change, got %f", tracker.TodayDown)
	}
	if tracker.TodayUp != 80 {
		t.Errorf("expected TodayUp to reset to 80 on month change, got %f", tracker.TodayUp)
	}
	// Peaks should be retained across day changes
	if tracker.PeakDown != 200 {
		t.Errorf("expected PeakDown 200, got %f", tracker.PeakDown)
	}
}

func TestTrackerResetsOnYearChange(t *testing.T) {
	// Mock time start: Dec 31
	mockTime := time.Date(2025, 12, 31, 23, 59, 0, 0, time.UTC)
	nowFunc = func() time.Time { return mockTime }
	defer func() { nowFunc = time.Now }()

	tracker := NewTracker()
	tracker.RecordBytes(100, 50, 100, 50)

	// Change time to Jan 1 of next year
	mockTime = time.Date(2026, 1, 1, 0, 1, 0, 0, time.UTC)
	tracker.RecordBytes(300, 150, 600, 300)

	if tracker.TodayDown != 600 {
		t.Errorf("expected TodayDown to reset and be 600, got %f", tracker.TodayDown)
	}
	if tracker.TodayUp != 300 {
		t.Errorf("expected TodayUp to reset and be 300, got %f", tracker.TodayUp)
	}
}

func TestTrackerPeaksMonotonicOverSequences(t *testing.T) {
	tr := NewTracker()
	seqDown := []float64{100, 500, 200, 900, 50, 300}
	seqUp := []float64{40, 10, 80, 60, 120, 30}
	for i := range seqDown {
		tr.RecordBytes(seqDown[i], seqUp[i], uint64(seqDown[i]), uint64(seqUp[i]))
	}
	if tr.PeakDown != 900 || tr.PeakUp != 120 {
		t.Errorf("peaks = (%v, %v), want (900, 120)", tr.PeakDown, tr.PeakUp)
	}
	// Decreasing traffic must never lower the peaks.
	tr.RecordBytes(1, 1, 1, 1)
	if tr.PeakDown != 900 || tr.PeakUp != 120 {
		t.Errorf("peaks after decrease = (%v, %v), want (900, 120)", tr.PeakDown, tr.PeakUp)
	}
	tr.ResetPeaks()
	if tr.PeakDown != 0 || tr.PeakUp != 0 {
		t.Errorf("after reset peaks = (%v, %v), want (0, 0)", tr.PeakDown, tr.PeakUp)
	}
}

func TestTrackerRecordBytesUsesExactDeltas(t *testing.T) {
	fixed := time.Date(2026, 7, 5, 10, 0, 0, 0, time.UTC)
	nowFunc = func() time.Time { return fixed }
	defer func() { nowFunc = time.Now }()

	tracker := NewTracker()
	// The displayed rate is a sliding-window average; multiplying it by the
	// window duration must not decide the traffic total.
	tracker.RecordBytes(1_000, 500, 123, 45)
	tracker.RecordBytes(1_000, 500, 77, 55)
	if tracker.TodayDown != 200 || tracker.TodayUp != 100 {
		t.Fatalf("totals = %v/%v, want 200/100 exact bytes", tracker.TodayDown, tracker.TodayUp)
	}
	if tracker.PeakDown != 1_000 || tracker.PeakUp != 500 {
		t.Fatalf("peaks = %v/%v, want 1000/500", tracker.PeakDown, tracker.PeakUp)
	}
}

func TestTrackerRecordBytesRollsOverAtMidnight(t *testing.T) {
	day := time.Date(2026, 7, 5, 23, 59, 0, 0, time.UTC)
	nowFunc = func() time.Time { return day }
	defer func() { nowFunc = time.Now }()

	tracker := NewTracker()
	tracker.RecordBytes(10, 10, 100, 100)
	day = day.Add(2 * time.Minute)
	tracker.RecordBytes(20, 20, 30, 40)
	if tracker.TodayDown != 30 || tracker.TodayUp != 40 {
		t.Fatalf("totals after midnight = %v/%v, want 30/40", tracker.TodayDown, tracker.TodayUp)
	}
	if tracker.PeakDown != 20 || tracker.PeakUp != 20 {
		t.Fatalf("peaks should survive midnight: %v/%v", tracker.PeakDown, tracker.PeakUp)
	}
}

// Bytes are attributed per interface; the aggregate is their sum.
func TestRecordBytesForSeparatesInterfaces(t *testing.T) {
	tr := NewTracker()
	tr.RecordBytesFor("wlan0", 0, 0, 100, 10)
	tr.RecordBytesFor("eth0", 0, 0, 50, 5)
	tr.RecordBytesFor("wlan0", 0, 0, 25, 2)
	if tr.TodayDown != 175 || tr.TodayUp != 17 {
		t.Errorf("aggregate = %v/%v, want 175/17", tr.TodayDown, tr.TodayUp)
	}
	if d, u := tr.InterfaceToday("wlan0"); d != 125 || u != 12 {
		t.Errorf("wlan0 = %v/%v, want 125/12", d, u)
	}
	if d, u := tr.InterfaceToday("eth0"); d != 50 || u != 5 {
		t.Errorf("eth0 = %v/%v, want 50/5", d, u)
	}
}
