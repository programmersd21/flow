package history

import "time"

var nowFunc = time.Now

type Ring struct {
	buf  []float64
	size int
	head int
	n    int
}

func New(cap int) *Ring {
	if cap < 1 {
		cap = 1
	}
	return &Ring{buf: make([]float64, cap), size: cap}
}

func (r *Ring) Push(v float64) {
	if r.size == 0 {
		r.buf = make([]float64, 1)
		r.size = 1
	}
	if r.n < r.size {
		r.buf[(r.head+r.n)%r.size] = v
		r.n++
	} else {
		r.buf[r.head] = v
		r.head = (r.head + 1) % r.size
	}
}

func (r *Ring) Slice() []float64 {
	out := make([]float64, r.n)
	for i := 0; i < r.n; i++ {
		out[i] = r.buf[(r.head+i)%r.size]
	}
	return out
}

func (r *Ring) Tail(n int) []float64 {
	if r == nil || r.n == 0 || r.size == 0 {
		return nil
	}
	if n < 0 || n > r.n {
		n = r.n
	}
	out := make([]float64, n)
	start := r.head + r.n - n
	for i := 0; i < n; i++ {
		out[i] = r.buf[(start+i)%r.size]
	}
	return out
}

func (r *Ring) Cap() int { return r.size }

func (r *Ring) Reset() {
	r.head = 0
	r.n = 0
}

type InterfaceTotals struct {
	Down float64
	Up   float64
}

type Tracker struct {
	PeakDown    float64
	PeakUp      float64
	TodayDown   float64
	TodayUp     float64
	ByInterface map[string]InterfaceTotals
	Year        int
	Month       time.Month
	Day         int

	baseDown   float64
	baseUp     float64
	baseIfaces map[string]InterfaceTotals
	hasBase    bool
	loadErr    error
}

func NewTracker() *Tracker {
	y, m, d := nowFunc().Date()
	return &Tracker{Year: y, Month: m, Day: d, ByInterface: make(map[string]InterfaceTotals)}
}

func (t *Tracker) rollDay() {
	y, m, d := nowFunc().Date()
	if y == t.Year && m == t.Month && d == t.Day {
		return
	}
	t.TodayDown = 0
	t.TodayUp = 0
	t.ByInterface = make(map[string]InterfaceTotals)
	t.baseDown = 0
	t.baseUp = 0
	t.baseIfaces = make(map[string]InterfaceTotals)
	t.Year = y
	t.Month = m
	t.Day = d
}

func (t *Tracker) recordPeaks(downBps, upBps float64) {
	if downBps > t.PeakDown {
		t.PeakDown = downBps
	}
	if upBps > t.PeakUp {
		t.PeakUp = upBps
	}
}

func (t *Tracker) RecordBytes(downBps, upBps float64, downBytes, upBytes uint64) {
	t.RecordBytesFor("", downBps, upBps, downBytes, upBytes)
}

func (t *Tracker) RecordBytesFor(iface string, downBps, upBps float64, downBytes, upBytes uint64) {
	t.rollDay()
	t.recordPeaks(downBps, upBps)
	t.TodayDown += float64(downBytes)
	t.TodayUp += float64(upBytes)
	if t.ByInterface == nil {
		t.ByInterface = make(map[string]InterfaceTotals)
	}
	it := t.ByInterface[iface]
	it.Down += float64(downBytes)
	it.Up += float64(upBytes)
	t.ByInterface[iface] = it
}

func (t *Tracker) InterfaceToday(iface string) (down, up float64) {
	t.rollDay()
	it := t.ByInterface[iface]
	return it.Down, it.Up
}

func (t *Tracker) ResetPeaks() {
	t.PeakDown = 0
	t.PeakUp = 0
}
