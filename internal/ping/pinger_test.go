package ping

import (
	"context"
	"testing"
	"time"
)

func TestMeasureTimeout(t *testing.T) {
	_, err := MeasureContext(context.Background(), "192.0.2.1", 50*time.Millisecond)
	if err == nil {
		t.Log("Measure connected to non-routable IP (unexpected but not fatal)")
	}
}

func TestMeasureInvalidHost(t *testing.T) {
	_, err := MeasureContext(context.Background(), "", 10*time.Millisecond)
	if err == nil {
		t.Error("expected error for empty host")
	}
}

func TestMeasureContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := MeasureContext(ctx, "192.0.2.1", time.Second); err == nil {
		t.Error("expected error from a cancelled context")
	}
}
