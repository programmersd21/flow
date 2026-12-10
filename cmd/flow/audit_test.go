package main

import (
	"os"
	"testing"
	"time"

	"github.com/programmersd21/flow/internal/collector"
	"github.com/programmersd21/flow/internal/sampler"
)

func TestSampleTimeoutScalesWithRefresh(t *testing.T) {
	if got := sampleTimeout(100 * time.Millisecond); got != 3*time.Second {
		t.Errorf("sampleTimeout(100ms) = %v, want the 3s floor", got)
	}
	if got := sampleTimeout(5 * time.Second); got <= 10*time.Second {
		t.Errorf("sampleTimeout(5s) = %v, want more than two ticks (10s)", got)
	}
	if got := sampleTimeout(time.Minute); got < 2*time.Minute {
		t.Errorf("sampleTimeout(1m) = %v, want more than two ticks (2m)", got)
	}
}

func TestIsTTYDevNull(t *testing.T) {
	f, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Skipf("devnull unavailable: %v", err)
	}
	defer func() { _ = f.Close() }()
	if isTTY(f) {
		t.Error("isTTY(/dev/null) = true, want false")
	}
}

func TestAwaitSampleClosedChannel(t *testing.T) {
	smp := sampler.New(collector.New("auto"), time.Second)
	close(smp.Out)
	done := make(chan error, 1)
	go func() {
		_, err := awaitSample(smp, time.Minute)
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Error("awaitSample on closed channel returned nil error")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("awaitSample blocked on closed channel")
	}
}
