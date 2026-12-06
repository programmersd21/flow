package ports

import (
	"context"
	"errors"
	"strings"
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

func TestSortModesAreDeterministic(t *testing.T) {
	base := []Entry{
		{Protocol: ProtoUDP, IPVersion: IPv4, LocalIP: "0.0.0.0", LocalPort: 5353, ProcessName: "mdns", PID: 300},
		{Protocol: ProtoTCP, IPVersion: IPv4, LocalIP: "127.0.0.1", LocalPort: 8080, ProcessName: "nginx", PID: 200},
		{Protocol: ProtoTCP, IPVersion: IPv4, LocalIP: "0.0.0.0", LocalPort: 80, ProcessName: "nginx", PID: 100},
		{Protocol: ProtoTCP, IPVersion: IPv4, LocalIP: "0.0.0.0", LocalPort: 22, ProcessName: "", PID: 0},
	}

	byPort := append([]Entry(nil), base...)
	SortEntriesBy(byPort, SortPort)
	if byPort[0].LocalPort != 22 || byPort[3].LocalPort != 8080 {
		t.Fatalf("port sort order = %v", []uint32{byPort[0].LocalPort, byPort[1].LocalPort, byPort[2].LocalPort, byPort[3].LocalPort})
	}

	byProcess := append([]Entry(nil), base...)
	SortEntriesBy(byProcess, SortProcess)
	if byProcess[0].ProcessName != "mdns" || byProcess[1].PID != 100 || byProcess[2].PID != 200 {
		t.Fatalf("process sort order = %+v", byProcess)
	}
	if byProcess[3].ProcessName != "" {
		t.Fatalf("unnamed process should sort last, got %+v", byProcess[3])
	}

	byProto := append([]Entry(nil), base...)
	SortEntriesBy(byProto, SortProtocol)
	if byProto[0].Protocol != ProtoTCP || byProto[3].Protocol != ProtoUDP {
		t.Fatalf("protocol sort order = %+v", byProto)
	}

	for _, mode := range []SortMode{SortPort, SortProcess, SortProtocol} {
		first := append([]Entry(nil), base...)
		second := append([]Entry(nil), base...)
		SortEntriesBy(first, mode)
		SortEntriesBy(second, mode)
		for i := range first {
			if first[i] != second[i] {
				t.Fatalf("sort mode %s is not deterministic at %d", mode, i)
			}
		}
	}
}

func TestSortModeNext(t *testing.T) {
	if got := SortPort.Next(); got != SortProcess {
		t.Fatalf("SortPort.Next() = %s, want process", got)
	}
	if got := SortProcess.Next(); got != SortProtocol {
		t.Fatalf("SortProcess.Next() = %s, want protocol", got)
	}
	if got := SortProtocol.Next(); got != SortPort {
		t.Fatalf("SortProtocol.Next() = %s, want port", got)
	}
}

func TestDescribeError(t *testing.T) {
	cases := []struct {
		err  error
		want string
	}{
		{nil, ""},
		{errors.New("permission denied"), "insufficient permissions"},
		{errors.New("operation not permitted"), "insufficient permissions"},
		{errors.New("not supported on this platform"), "not supported"},
		{context.DeadlineExceeded, "timed out"},
		{errors.New("something else"), "something else"},
	}
	for _, tc := range cases {
		got := DescribeError(tc.err)
		if tc.want != "" && !strings.Contains(got, tc.want) {
			t.Errorf("DescribeError(%v) = %q, want substring %q", tc.err, got, tc.want)
		}
		if tc.err == nil && got != "" {
			t.Errorf("DescribeError(nil) = %q, want empty", got)
		}
	}
}
