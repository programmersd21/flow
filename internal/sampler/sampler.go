package sampler

import (
	"context"
	"time"

	"github.com/programmersd21/flow/internal/collector"
)

type Sample struct {
	DownBps   float64
	UpBps     float64
	Interface string
	// At is the tick the sample was computed for.
	At time.Time
	// Interval is the seconds of real time this sample's rates cover: the
	// sliding-window duration, not the configured refresh. Consumers that
	// accumulate totals must use it, otherwise daily totals drift whenever
	// ticks lag (loaded machine, suspended laptop, coarse timer).
	Interval float64
	Err      error
}

type entry struct {
	rx uint64
	tx uint64
	dt float64 // elapsed seconds for this slot
}

// windowSlots: targets ~1 s window. At 250 ms default = 4 slots.
const windowSlots = 4

// Sampler turns OS counter readings into smoothed rates.
//
// Ownership: Run is the only writer, and it runs in the caller's goroutine.
// Out is read by the consumer (UI or CLI). The send on Out is deliberately
// non-blocking: a sample that cannot be delivered immediately is dropped.
// The UI is freshness-oriented — a stale sample is worse than a missing one,
// because the display would not match the moment it names — and blocking here
// would let a stalled consumer stop sampling altogether. That lossiness is a
// decision, not an oversight, and TestSamplerDoesNotBlockOnSlowConsumer locks
// it in.
type Sampler struct {
	col      collector.Reader
	interval time.Duration
	Out      chan Sample

	ring  [windowSlots]entry
	head  int
	full  bool
	rxSum uint64
	txSum uint64
	dtSum float64
}

// New returns a sampler reading counters from col. Sampling cadence is set by
// interval; Out carries every computed Sample.
func New(col collector.Reader, interval time.Duration) *Sampler {
	if interval <= 0 {
		// time.NewTicker panics on a non-positive interval; callers pass the
		// validated config refresh, but the constructor is exported and must
		// not carry a panic it can prevent.
		interval = 100 * time.Millisecond
	}
	return &Sampler{
		col:      col,
		interval: interval,
		Out:      make(chan Sample, 8),
	}
}

// resetWindow clears the sliding window. It is used when the sampled
// interface changes: the window holds deltas for the old link and averaging
// them into the new one would misreport both.
func (s *Sampler) resetWindow() {
	s.ring = [windowSlots]entry{}
	s.head = 0
	s.full = false
	s.rxSum = 0
	s.txSum = 0
	s.dtSum = 0
}

func (s *Sampler) Run(ctx context.Context) {
	prev, err := s.col.Read()
	prevTime := time.Time{}
	if err == nil {
		prevTime = time.Now()
	} else {
		s.emitError(ctx, err, time.Now())
	}

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case t := <-ticker.C:
			snap, err := s.col.Read()
			if err != nil {
				// Interface counters can fail briefly during device sleep, link
				// renegotiation, or platform refresh. Report the fault and retry
				// on the next cadence; a single OS read error must not terminate
				// an otherwise healthy monitor.
				s.emitError(ctx, err, t)
				continue
			}

			if prevTime.IsZero() {
				// Startup may have begun while the interface list was unavailable.
				// Use this successful read as a baseline and wait for the next tick
				// before reporting a rate.
				prev = snap
				prevTime = t
				continue
			}

			dt := t.Sub(prevTime).Seconds()
			if dt <= 0 {
				dt = s.interval.Seconds()
			}

			// An interface switch means the counters are unrelated: they are
			// per-interface lifetime totals, so subtracting across the switch
			// fabricates a multi-terabyte spike (the old NIC's total minus the
			// new NIC's). Drop the window and report a zero-baseline tick
			// instead of a lie.
			switched := snap.Interface != prev.Interface
			if switched {
				s.resetWindow()
			}

			var rxDelta, txDelta uint64
			if !switched {
				if snap.RxBytes >= prev.RxBytes {
					rxDelta = snap.RxBytes - prev.RxBytes
				}
				if snap.TxBytes >= prev.TxBytes {
					txDelta = snap.TxBytes - prev.TxBytes
				}
			}

			// Update the sliding window.
			slot := &s.ring[s.head]
			if s.full {
				s.rxSum -= slot.rx
				s.txSum -= slot.tx
				s.dtSum -= slot.dt
			}
			slot.rx = rxDelta
			slot.tx = txDelta
			slot.dt = dt
			s.rxSum += rxDelta
			s.txSum += txDelta
			s.dtSum += dt
			s.head = (s.head + 1) % windowSlots
			if s.head == 0 {
				s.full = true
			}

			// Window seconds this sample's rates are averaged over. Used both as the
			// divisor and as the reporting interval, so the two can never disagree.
			windowDt := s.dtSum
			if windowDt <= 0 {
				windowDt = float64(windowSlots) * s.interval.Seconds()
			}

			sample := Sample{
				DownBps:   float64(s.rxSum) / windowDt,
				UpBps:     float64(s.txSum) / windowDt,
				Interface: snap.Interface,
				At:        t,
				Interval:  windowDt,
			}

			select {
			case s.Out <- sample:
			default:
			}

			prev = snap
			prevTime = t
		}
	}
}

// emitError reports a failed read without blocking the sampler if the UI is
// busy. Samples are freshness-first, so a dropped error is preferable to
// letting presentation delay counter collection.
func (s *Sampler) emitError(ctx context.Context, err error, at time.Time) {
	select {
	case s.Out <- Sample{Err: err, At: at}:
	case <-ctx.Done():
	default:
	}
}
