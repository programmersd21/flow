package sampler

import (
	"context"
	"testing"
	"time"
)

func TestRunClosesOutOnCancel(t *testing.T) {
	s := New(&scriptedReader{}, 5*time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	go s.Run(ctx)
	cancel()
	deadline := time.After(2 * time.Second)
	for {
		select {
		case _, ok := <-s.Out:
			if !ok {
				return
			}
		case <-deadline:
			t.Fatal("Out was not closed after cancellation")
		}
	}
}
