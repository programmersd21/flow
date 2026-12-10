package sampler

import (
	"context"
	"errors"
	"math"
	"sync"
	"testing"
	"time"

	"github.com/programmersd21/flow/internal/collector"
)

type counterReader struct {
	mu      sync.Mutex
	totals  []collector.Snapshot
	reads   int
	failing error
}

type scriptedReader struct {
	mu    sync.Mutex
	items []readResult
}

type readResult struct {
	snapshot collector.Snapshot
	err      error
}

func (r *scriptedReader) Read() (collector.Snapshot, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.items) == 0 {
		return collector.Snapshot{Interface: "eth0"}, nil
	}
	item := r.items[0]
	r.items = r.items[1:]
	return item.snapshot, item.err
}

func (c *counterReader) Read() (collector.Snapshot, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.reads++
	if c.failing != nil {
		return collector.Snapshot{}, c.failing
	}
	if len(c.totals) == 0 {
		return collector.Snapshot{Interface: "eth0"}, nil
	}
	s := c.totals[0]
	if len(c.totals) > 1 {
		c.totals = c.totals[1:]
	}
	return s, nil
}

func (c *counterReader) readCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.reads
}

func collect(t *testing.T, r *counterReader, interval time.Duration, n int) []Sample {
	t.Helper()
	s := New(r, interval)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var (
		mu  sync.Mutex
		got []Sample
		wg  sync.WaitGroup
	)
	wg.Add(1)
	go func() {
		defer wg.Done()
		for sm := range s.Out {
			mu.Lock()
			got = append(got, sm)
			done := len(got) >= n
			mu.Unlock()
			if done {
				cancel()
				return
			}
		}
	}()
	s.Run(ctx)
	wg.Wait()

	mu.Lock()
	defer mu.Unlock()
	return got
}

func linearTotals(step uint64, count int) []collector.Snapshot {
	out := make([]collector.Snapshot, 0, count)
	for i := 0; i < count; i++ {
		out = append(out, collector.Snapshot{
			Interface: "eth0",
			RxBytes:   step * uint64(i),
			TxBytes:   step * uint64(i),
		})
	}
	return out
}

func TestSamplerRateIsBytesPerSecond(t *testing.T) {

	const step = 500_000
	got := collect(t, &counterReader{totals: linearTotals(step, 200)}, 10*time.Millisecond, 10)
	if len(got) == 0 {
		t.Fatal("no samples delivered")
	}
	want := float64(step) / 0.01
	for i, s := range got {
		if s.Err != nil {
			t.Fatalf("sample %d: unexpected error %v", i, s.Err)
		}
		if math.Abs(s.DownBps-want) > want*0.05 {
			t.Errorf("sample %d: DownBps = %.0f B/s, want %.0f B/s", i, s.DownBps, want)
		}
		if math.Abs(s.UpBps-want) > want*0.05 {
			t.Errorf("sample %d: UpBps = %.0f B/s, want %.0f B/s", i, s.UpBps, want)
		}
	}
}

func TestSamplerSlowIntervalReportsLowRate(t *testing.T) {

	const step = 60_000
	got := collect(t, &counterReader{totals: linearTotals(step, 400)}, 10*time.Millisecond, 6)
	if len(got) == 0 {
		t.Fatal("no samples delivered")
	}

	want := float64(step) / 0.01
	if math.Abs(got[0].DownBps-want) > want*0.05 {
		t.Errorf("DownBps = %.0f, want %.0f B/s", got[0].DownBps, want)
	}
}

func TestSamplerZeroTraffic(t *testing.T) {
	flat := make([]collector.Snapshot, 100)
	for i := range flat {
		flat[i] = collector.Snapshot{Interface: "eth0", RxBytes: 1000, TxBytes: 1000}
	}
	got := collect(t, &counterReader{totals: flat}, 10*time.Millisecond, 8)
	for i, s := range got {
		if s.DownBps != 0 || s.UpBps != 0 {
			t.Errorf("sample %d: idle link reported down=%v up=%v, want 0/0", i, s.DownBps, s.UpBps)
		}
	}
}

func TestSamplerCounterResetDoesNotSpike(t *testing.T) {

	const step = 400_000
	totals := []collector.Snapshot{{Interface: "eth0", RxBytes: 50_000_000}}
	for i := 0; i < 6; i++ {
		totals = append(totals, collector.Snapshot{Interface: "eth0", RxBytes: 50_000_000 + uint64(i+1)*step})
	}
	steady := float64(step) / 0.01
	for i := 0; i < 20; i++ {
		totals = append(totals, collector.Snapshot{Interface: "eth0", RxBytes: uint64(i+1) * step})
	}

	got := collect(t, &counterReader{totals: totals}, 10*time.Millisecond, 22)
	if len(got) == 0 {
		t.Fatal("no samples delivered")
	}
	for i, s := range got {
		if s.Err != nil {
			t.Fatalf("sample %d: error %v", i, s.Err)
		}
		if s.DownBps < 0 {
			t.Errorf("sample %d: negative rate after reset: %v", i, s.DownBps)
		}

		if s.DownBps > steady*2 {
			t.Errorf("sample %d: rate %.0f spikes far above steady %.0f after reset",
				i, s.DownBps, steady)
		}
	}
}

func TestSamplerCounterWrapAroundUint64(t *testing.T) {

	const wrapFrom = ^uint64(0) - 5000
	totals := []collector.Snapshot{{Interface: "eth0", RxBytes: wrapFrom}}
	for i := 0; i < 5; i++ {
		totals = append(totals, collector.Snapshot{Interface: "eth0", RxBytes: wrapFrom + uint64(i+1)*1000})
	}
	totals = append(totals, collector.Snapshot{Interface: "eth0", RxBytes: 10})
	got := collect(t, &counterReader{totals: totals}, 10*time.Millisecond, 10)
	for i, s := range got {
		if s.DownBps < 0 {
			t.Errorf("sample %d: negative rate across wrap: %v", i, s.DownBps)
		}
	}
}

func TestSamplerPropagatesReadError(t *testing.T) {
	boom := errors.New("boom")
	r := &counterReader{failing: boom}
	s := New(r, 10*time.Millisecond)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	go s.Run(ctx)

	select {
	case sm := <-s.Out:
		if sm.Err == nil {
			t.Fatal("expected an error sample")
		}
		if !errors.Is(sm.Err, boom) {
			t.Errorf("error not wrapped: %v", sm.Err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no error sample delivered")
	}
}

func TestSamplerRecoversAfterTransientReadError(t *testing.T) {
	boom := errors.New("temporary interface read failure")
	r := &scriptedReader{items: []readResult{
		{snapshot: collector.Snapshot{Interface: "eth0", RxBytes: 1_000}},
		{err: boom},
		{snapshot: collector.Snapshot{Interface: "eth0", RxBytes: 2_000}},
		{snapshot: collector.Snapshot{Interface: "eth0", RxBytes: 3_000}},
	}}
	s := New(r, 10*time.Millisecond)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	go s.Run(ctx)

	got := make([]Sample, 0, 3)
	for len(got) < 3 {
		select {
		case sample := <-s.Out:
			got = append(got, sample)
		case <-ctx.Done():
			t.Fatalf("received %d samples before timeout", len(got))
		}
	}
	if !errors.Is(got[0].Err, boom) {
		t.Fatalf("first sample error = %v, want %v", got[0].Err, boom)
	}
	for i, sample := range got[1:] {
		if sample.Err != nil {
			t.Fatalf("recovery sample %d: %v", i, sample.Err)
		}
		if sample.DownBps <= 0 {
			t.Errorf("recovery sample %d rate = %v, want positive", i, sample.DownBps)
		}
	}
}

func TestSamplerDoesNotBlockOnSlowConsumer(t *testing.T) {

	r := &counterReader{totals: linearTotals(1000, 5000)}
	s := New(r, time.Millisecond)

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	done := make(chan struct{})
	go func() { s.Run(ctx); close(done) }()

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("sampler did not return; channel send appears to block")
	}
	if r.readCount() < 2 {
		t.Errorf("expected repeated reads, got %d", r.readCount())
	}
}

func TestSamplerHonoursContextCancellation(t *testing.T) {
	r := &counterReader{totals: linearTotals(1000, 5000)}
	s := New(r, time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { s.Run(ctx); close(done) }()
	time.Sleep(30 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not return after context cancellation")
	}
}

func TestSamplerNaNAndInfAreNotProduced(t *testing.T) {

	got := collect(t, &counterReader{totals: linearTotals(250_000, 200)}, 10*time.Millisecond, 10)
	for i, s := range got {
		if math.IsNaN(s.DownBps) || math.IsInf(s.DownBps, 0) {
			t.Errorf("sample %d: DownBps is not finite: %v", i, s.DownBps)
		}
		if math.IsNaN(s.UpBps) || math.IsInf(s.UpBps, 0) {
			t.Errorf("sample %d: UpBps is not finite: %v", i, s.UpBps)
		}
	}
}

func TestSamplerRateTracksSteadyInput(t *testing.T) {
	const step = 200_000
	got := collect(t, &counterReader{totals: linearTotals(step, 400)}, 10*time.Millisecond, 20)
	steady := float64(step) / 0.01
	for i, s := range got {
		if s.Err != nil {
			t.Fatalf("sample %d: %v", i, s.Err)
		}
		if i < windowSlots {
			continue
		}
		if s.DownBps < steady*0.5 || s.DownBps > steady*2 {
			t.Errorf("sample %d: DownBps = %.0f, want near steady %.0f", i, s.DownBps, steady)
		}
	}
}

func TestSamplerInterfaceChangeDoesNotSpike(t *testing.T) {
	const step = 100_000
	totals := []collector.Snapshot{{Interface: "eth0", RxBytes: 1_000_000}}
	for i := 1; i <= 6; i++ {
		totals = append(totals, collector.Snapshot{Interface: "eth0", RxBytes: 1_000_000 + uint64(i)*step})
	}

	totals = append(totals, collector.Snapshot{Interface: "wlan0", RxBytes: 50_000_000})
	for i := 1; i <= 6; i++ {
		totals = append(totals, collector.Snapshot{Interface: "wlan0", RxBytes: 50_000_000 + uint64(i)*step/2})
	}

	got := collect(t, &counterReader{totals: totals}, 10*time.Millisecond, 12)
	if len(got) == 0 {
		t.Fatal("no samples delivered")
	}
	steady := float64(step) / 0.01
	for i, s := range got {
		if s.Err != nil {
			t.Fatalf("sample %d: %v", i, s.Err)
		}
		if s.DownBps > steady*1.5 {
			t.Errorf("sample %d: %.0f B/s after interface switch, want <= %.0f",
				i, s.DownBps, steady*1.5)
		}
	}
}

func TestNewClampsNonPositiveInterval(t *testing.T) {
	for _, d := range []time.Duration{0, -time.Second} {
		if got := New(&counterReader{}, d).interval; got <= 0 {
			t.Errorf("New(_, %v).interval = %v, want a positive default", d, got)
		}
	}
}

func TestSamplerExposesCumulativeAccountingTotals(t *testing.T) {

	const step = 1_000
	got := collect(t, &counterReader{totals: linearTotals(step, 40)}, 10*time.Millisecond, 6)
	if len(got) != 6 {
		t.Fatalf("got %d samples, want 6", len(got))
	}
	last := got[len(got)-1]
	want := uint64(len(got)) * step
	if last.DownTotal != want || last.UpTotal != want {
		t.Fatalf("cumulative totals = %d/%d, want %d", last.DownTotal, last.UpTotal, want)
	}
}

func TestSamplerCumulativeTotalsSurviveInterfaceSwitch(t *testing.T) {
	const step = 10_000
	totals := []collector.Snapshot{{Interface: "eth0", RxBytes: 1_000_000, TxBytes: 500_000}}
	for i := 1; i <= 5; i++ {
		totals = append(totals, collector.Snapshot{
			Interface: "eth0",
			RxBytes:   1_000_000 + uint64(i)*step,
			TxBytes:   500_000 + uint64(i)*step,
		})
	}

	totals = append(totals, collector.Snapshot{Interface: "wlan0", RxBytes: 90_000_000, TxBytes: 80_000_000})
	for i := 1; i <= 5; i++ {
		totals = append(totals, collector.Snapshot{
			Interface: "wlan0",
			RxBytes:   90_000_000 + uint64(i)*step,
			TxBytes:   80_000_000 + uint64(i)*step,
		})
	}

	got := collect(t, &counterReader{totals: totals}, 10*time.Millisecond, 11)
	if len(got) == 0 {
		t.Fatal("no samples delivered")
	}
	var prev uint64
	for i, s := range got {
		if s.Err != nil {
			t.Fatalf("sample %d: %v", i, s.Err)
		}
		if s.DownTotal < prev {
			t.Fatalf("sample %d: DownTotal went backwards %d -> %d across interface switch", i, prev, s.DownTotal)
		}
		prev = s.DownTotal
	}

	want := uint64(10) * step
	if last := got[len(got)-1]; last.DownTotal != want {
		t.Errorf("final DownTotal = %d, want %d (bytes before the switch must be retained)", last.DownTotal, want)
	}
}
