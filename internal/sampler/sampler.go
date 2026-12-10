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

	At time.Time

	DownTotal uint64
	UpTotal   uint64
	Err       error
}

type entry struct {
	rx uint64
	tx uint64
	dt float64
}

const windowSlots = 4

type Sampler struct {
	col      collector.Reader
	interval time.Duration
	Out      chan Sample

	ring    [windowSlots]entry
	head    int
	full    bool
	rxSum   uint64
	txSum   uint64
	dtSum   float64
	totalRx uint64
	totalTx uint64
}

func New(col collector.Reader, interval time.Duration) *Sampler {
	if interval <= 0 {

		interval = 100 * time.Millisecond
	}
	return &Sampler{
		col:      col,
		interval: interval,
		Out:      make(chan Sample, 8),
	}
}

func (s *Sampler) resetWindow() {
	s.ring = [windowSlots]entry{}
	s.head = 0
	s.full = false
	s.rxSum = 0
	s.txSum = 0
	s.dtSum = 0
}

func (s *Sampler) Run(ctx context.Context) {
	defer close(s.Out)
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

				s.emitError(ctx, err, t)
				continue
			}

			if prevTime.IsZero() {

				prev = snap
				prevTime = t
				continue
			}

			dt := t.Sub(prevTime).Seconds()
			if dt <= 0 {
				dt = s.interval.Seconds()
			}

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

			s.totalRx += rxDelta
			s.totalTx += txDelta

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

			windowDt := s.dtSum
			if windowDt <= 0 {
				windowDt = float64(windowSlots) * s.interval.Seconds()
			}

			sample := Sample{
				DownBps:   float64(s.rxSum) / windowDt,
				UpBps:     float64(s.txSum) / windowDt,
				Interface: snap.Interface,
				At:        t,
				DownTotal: s.totalRx,
				UpTotal:   s.totalTx,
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

func (s *Sampler) emitError(ctx context.Context, err error, at time.Time) {
	select {
	case s.Out <- Sample{Err: err, At: at}:
	case <-ctx.Done():
	default:
	}
}
