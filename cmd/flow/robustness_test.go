package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/programmersd21/flow/internal/collector"
	"github.com/programmersd21/flow/internal/format"
	"github.com/programmersd21/flow/internal/sampler"
)

func TestPadToWidthCountsTerminalCells(t *testing.T) {
	// Padding is counted in terminal cells, not runes: wide runes take two
	// cells, combining marks none, and ANSI escapes none.
	for _, tc := range []struct{ in, want string }{
		{"abc", "abc       "},
		{"网络", "网络      "},
		{"e\u0301", "e\u0301         "},
		{"\x1b[31mred\x1b[0m", "\x1b[31mred\x1b[0m       "},
	} {
		if got := format.PadToWidth(tc.in, 10); got != tc.want {
			t.Errorf("PadToWidth(%q, 10) = %q, want %q", tc.in, got, tc.want)
		}
	}
	if got := format.PadToWidth("abcdefghijkl", 6); got != "abcdef" {
		t.Errorf("truncation = %q, want abcdef", got)
	}
	if got := format.PadToWidth("网络abc", 5); got != "网络a" {
		t.Errorf("wide truncation = %q, want 网络a", got)
	}
}

type transientReader struct{ reads int }

func (r *transientReader) Read() (collector.Snapshot, error) {
	r.reads++
	if r.reads <= 2 {
		return collector.Snapshot{}, errors.New("temporary read failure")
	}
	return collector.Snapshot{Interface: "eth0", RxBytes: uint64(r.reads) * 100}, nil
}

func TestAwaitSampleRetriesTransientErrors(t *testing.T) {
	s := sampler.New(&transientReader{}, 10*time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go s.Run(ctx)

	got, err := awaitSample(s, time.Second)
	if err != nil {
		t.Fatalf("awaitSample: %v", err)
	}
	if got.Err != nil || got.DownTotal == 0 {
		t.Fatalf("unexpected sample: %+v", got)
	}
}

func TestAwaitSampleTimesOutWithClearError(t *testing.T) {
	s := sampler.New(&alwaysFailingReader{}, 10*time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go s.Run(ctx)

	_, err := awaitSample(s, 80*time.Millisecond)
	if err == nil {
		t.Fatal("awaitSample should report a permanent read failure")
	}
}

type alwaysFailingReader struct{}

func (r *alwaysFailingReader) Read() (collector.Snapshot, error) {
	return collector.Snapshot{}, errors.New("permanent failure")
}
