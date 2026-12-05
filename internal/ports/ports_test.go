package ports

import (
	"context"
	"testing"
)

func TestClassifyScope(t *testing.T) {
	tests := []struct {
		ip   string
		want BindingScope
	}{
		{"0.0.0.0", ScopeWildcard},
		{"::", ScopeWildcard},
		{"127.0.0.1", ScopeLoopback},
		{"::1", ScopeLoopback},
		{"192.168.1.10", ScopeSpecific},
		{"fe80::1", ScopeSpecific},
	}
	for _, tc := range tests {
		if got := classifyScope(tc.ip); got != tc.want {
			t.Errorf("classifyScope(%q) = %q, want %q", tc.ip, got, tc.want)
		}
	}
}

func TestClassifyIPVersion(t *testing.T) {
	tests := []struct {
		ip   string
		want IPVersion
	}{
		{"0.0.0.0", IPv4},
		{"127.0.0.1", IPv4},
		{"::", IPv6},
		{"::1", IPv6},
	}
	for _, tc := range tests {
		if got := classifyIPVersion(tc.ip); got != tc.want {
			t.Errorf("classifyIPVersion(%q) = %q, want %q", tc.ip, got, tc.want)
		}
	}
}

func TestNormalizeIP(t *testing.T) {
	if got := normalizeIP(""); got != "0.0.0.0" {
		t.Errorf("normalizeIP(\"\") = %q, want 0.0.0.0", got)
	}
	if got := normalizeIP("*"); got != "0.0.0.0" {
		t.Errorf("normalizeIP(\"*\") = %q, want 0.0.0.0", got)
	}
	if got := normalizeIP("::ffff:127.0.0.1"); got != "127.0.0.1" {
		t.Errorf("normalizeIP(::ffff:127.0.0.1) = %q, want 127.0.0.1", got)
	}
}

func TestSortEntriesDeterministic(t *testing.T) {
	entries := []Entry{
		{Protocol: ProtoUDP, IPVersion: IPv4, LocalIP: "0.0.0.0", LocalPort: 5353, State: "BOUND", PID: 100},
		{Protocol: ProtoTCP, IPVersion: IPv6, LocalIP: "::", LocalPort: 80, State: "LISTEN", PID: 200},
		{Protocol: ProtoTCP, IPVersion: IPv4, LocalIP: "0.0.0.0", LocalPort: 80, State: "LISTEN", PID: 200},
		{Protocol: ProtoTCP, IPVersion: IPv4, LocalIP: "127.0.0.1", LocalPort: 80, State: "LISTEN", PID: 150},
	}
	SortEntries(entries)

	if entries[0].LocalPort != 80 || entries[0].IPVersion != IPv4 || entries[0].LocalIP != "0.0.0.0" {
		t.Errorf("unexpected first entry: %+v", entries[0])
	}
	if entries[1].LocalPort != 80 || entries[1].LocalIP != "127.0.0.1" {
		t.Errorf("unexpected second entry: %+v", entries[1])
	}
	if entries[2].LocalPort != 80 || entries[2].IPVersion != IPv6 {
		t.Errorf("unexpected third entry: %+v", entries[2])
	}
	if entries[3].LocalPort != 5353 || entries[3].Protocol != ProtoUDP {
		t.Errorf("unexpected fourth entry: %+v", entries[3])
	}
}

func TestSystemCollectorCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := NewSystemCollector().Collect(ctx)
	if err == nil {
		t.Fatal("expected error for cancelled context")
	}
}
