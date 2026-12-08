// Fixed-size ring buffer for sparkline data. The backing buffer is allocated
// once; Push is allocation-free, while Slice allocates a snapshot copy for
// the caller.

package history

import "time"

var nowFunc = time.Now

type Ring struct {
	buf  []float64
	size int
	head int // index of the oldest element
	n    int // number of elements currently stored
}

func New(cap int) *Ring {
	if cap < 1 {
		cap = 1
	}
	return &Ring{buf: make([]float64, cap), size: cap}
}

func (r *Ring) Push(v float64) {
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

func (r *Ring) Len() int { return r.n }

func (r *Ring) Cap() int { return r.size }

func (r *Ring) Reset() {
	r.head = 0
	r.n = 0
}

// InterfaceTotals holds one interface's observed byte totals for today.
type InterfaceTotals struct {
	Down float64 // bytes
	Up   float64 // bytes
}

// Tracker keeps session peaks and today totals.
//
// TodayDown/TodayUp are aggregates across every interface flow monitored
// today (summed from ByInterface). Bytes are only counted while flow is
// running: traffic that flowed while it was not running is not reconstructed
// from OS lifetime counters, which reset on reboot and whose interface
// identities are not stable across reconnects. The map key is the interface
// name; totals recorded before per-interface accounting (v1.0.0 files and
// the legacy RecordBytes API) live under "" and stay in the aggregate.
type Tracker struct {
	PeakDown    float64
	PeakUp      float64
	TodayDown   float64 // bytes, all interfaces
	TodayUp     float64 // bytes, all interfaces
	ByInterface map[string]InterfaceTotals
	Year        int
	Month       time.Month
	Day         int
}

func NewTracker() *Tracker {
	y, m, d := nowFunc().Date()
	return &Tracker{Year: y, Month: m, Day: d, ByInterface: make(map[string]InterfaceTotals)}
}

// rollDay resets totals when the calendar date changes.
func (t *Tracker) rollDay() {
	y, m, d := nowFunc().Date()
	if y == t.Year && m == t.Month && d == t.Day {
		return
	}
	t.TodayDown = 0
	t.TodayUp = 0
	t.ByInterface = make(map[string]InterfaceTotals)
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

// RecordBytes adds exact non-overlapping byte deltas to today's totals while
// tracking peaks from the displayed rates, without interface attribution
// (legacy bucket ""). Intervals and sliding windows play no part here: the
// bytes came from actual counter differences.
func (t *Tracker) RecordBytes(downBps, upBps float64, downBytes, upBytes uint64) {
	t.RecordBytesFor("", downBps, upBps, downBytes, upBytes)
}

// RecordBytesFor is RecordBytes attributed to one interface. The aggregate
// TodayDown/TodayUp always include every interface's bytes.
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

// InterfaceToday returns the bytes recorded today for one interface.
func (t *Tracker) InterfaceToday(iface string) (down, up float64) {
	it := t.ByInterface[iface]
	return it.Down, it.Up
}

func (t *Tracker) ResetPeaks() {
	t.PeakDown = 0
	t.PeakUp = 0
}
