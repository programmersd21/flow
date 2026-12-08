package ports

import (
	"context"
	"errors"
	"fmt"
	stdnet "net"
	"sort"
	"strings"

	gopsnet "github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/process"
)

// Protocol identifies the transport protocol of a socket.
type Protocol string

const (
	ProtoTCP Protocol = "TCP"
	ProtoUDP Protocol = "UDP"
)

// IPVersion identifies whether a socket is bound to IPv4 or IPv6.
type IPVersion string

const (
	IPv4 IPVersion = "IPv4"
	IPv6 IPVersion = "IPv6"
)

// BindingScope classifies the local address a socket is bound to.
type BindingScope string

const (
	ScopeWildcard BindingScope = "wildcard"
	ScopeLoopback BindingScope = "loopback"
	ScopeSpecific BindingScope = "specific"
)

// Entry represents a single locally listening TCP or bound UDP socket.
type Entry struct {
	Protocol    Protocol
	IPVersion   IPVersion
	LocalIP     string
	LocalPort   uint32
	State       string
	Scope       BindingScope
	PID         int32
	ProcessName string
}

// Result holds the collected open ports and whether process ownership was
// partially hidden by OS permissions.
type Result struct {
	Entries           []Entry
	PermissionLimited bool
}

// Collector enumerates locally listening TCP and bound UDP sockets.
type Collector interface {
	Collect(ctx context.Context) (Result, error)
}

// SystemCollector implements Collector using gopsutil.
type SystemCollector struct{}

// NewSystemCollector returns a Collector backed by the host OS.
func NewSystemCollector() Collector {
	return SystemCollector{}
}

// Collect enumerates TCP LISTEN and UDP bound sockets on IPv4 and IPv6.
func (SystemCollector) Collect(ctx context.Context) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}

	tcpConns, err := gopsnet.ConnectionsWithContext(ctx, "tcp")
	if err != nil {
		return Result{}, fmt.Errorf("ports: tcp connections: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return Result{}, err
	}

	udpConns, err := gopsnet.ConnectionsWithContext(ctx, "udp")
	if err != nil {
		return Result{}, fmt.Errorf("ports: udp connections: %w", err)
	}

	pidNames := make(map[int32]string)
	resolve := func(pid int32) string {
		if pid <= 0 {
			return ""
		}
		if name, ok := pidNames[pid]; ok {
			return name
		}
		name := lookupProcessName(ctx, pid)
		pidNames[pid] = name
		return name
	}

	type dedupKey struct {
		proto Protocol
		ipVer IPVersion
		ip    string
		port  uint32
		state string
		pid   int32
	}

	seen := make(map[dedupKey]struct{})
	var entries []Entry
	permLimited := false

	appendConn := func(c gopsnet.ConnectionStat, proto Protocol, state string) {
		if c.Laddr.Port == 0 {
			return
		}
		ipStr := normalizeIP(c.Laddr.IP)
		ipVer := classifyIPVersion(ipStr)
		scope := classifyScope(ipStr)

		key := dedupKey{
			proto: proto,
			ipVer: ipVer,
			ip:    ipStr,
			port:  c.Laddr.Port,
			state: state,
			pid:   c.Pid,
		}
		if _, exists := seen[key]; exists {
			return
		}
		seen[key] = struct{}{}

		if c.Pid <= 0 {
			permLimited = true
		}

		entries = append(entries, Entry{
			Protocol:    proto,
			IPVersion:   ipVer,
			LocalIP:     ipStr,
			LocalPort:   c.Laddr.Port,
			State:       state,
			Scope:       scope,
			PID:         c.Pid,
			ProcessName: resolve(c.Pid),
		})
	}

	for _, c := range tcpConns {
		if !strings.EqualFold(c.Status, "LISTEN") {
			continue
		}
		appendConn(c, ProtoTCP, "LISTEN")
	}

	for _, c := range udpConns {
		// UDP sockets are connectionless; never label them LISTEN. A socket
		// with a remote peer is a connected client socket, not a bound
		// listener, so label it honestly.
		state := "BOUND"
		if c.Raddr.IP != "" && c.Raddr.IP != "0.0.0.0" && c.Raddr.IP != "::" && c.Raddr.Port != 0 {
			state = "CONNECTED"
		}
		appendConn(c, ProtoUDP, state)
	}

	SortEntries(entries)

	return Result{
		Entries:           entries,
		PermissionLimited: permLimited,
	}, nil
}

// SortMode selects how the open-ports list is ordered.
type SortMode int

const (
	SortPort SortMode = iota
	SortProcess
	SortProtocol
)

// String returns the short label shown in the ports overlay.
func (s SortMode) String() string {
	switch s {
	case SortProcess:
		return "process"
	case SortProtocol:
		return "protocol"
	default:
		return "port"
	}
}

// Next cycles port -> process -> protocol -> port.
func (s SortMode) Next() SortMode {
	switch s {
	case SortPort:
		return SortProcess
	case SortProcess:
		return SortProtocol
	default:
		return SortPort
	}
}

// SortEntries sorts entries deterministically by port.
func SortEntries(entries []Entry) {
	SortEntriesBy(entries, SortPort)
}

// SortEntriesBy sorts entries deterministically using the requested mode. All
// modes fall back to the original port ordering so equal keys never reshuffle
// between refreshes.
func SortEntriesBy(entries []Entry, mode SortMode) {
	sort.SliceStable(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		switch mode {
		case SortProcess:
			an, bn := strings.ToLower(a.ProcessName), strings.ToLower(b.ProcessName)
			if an != bn {
				if an == "" {
					return false
				}
				if bn == "" {
					return true
				}
				return an < bn
			}
			if a.PID != b.PID {
				return a.PID < b.PID
			}
		case SortProtocol:
			if a.Protocol != b.Protocol {
				return a.Protocol < b.Protocol
			}
		}
		return entryLess(a, b)
	})
}

// entryLess is the stable tie-breaker shared by every sort mode.
func entryLess(a, b Entry) bool {
	if a.LocalPort != b.LocalPort {
		return a.LocalPort < b.LocalPort
	}
	if a.Protocol != b.Protocol {
		return a.Protocol < b.Protocol
	}
	if a.IPVersion != b.IPVersion {
		return a.IPVersion < b.IPVersion
	}
	if a.LocalIP != b.LocalIP {
		return a.LocalIP < b.LocalIP
	}
	return a.PID < b.PID
}

// DescribeError turns low-level socket collection failures into a short,
// actionable message for the UI. Errors it does not recognize are returned
// unchanged.
func DescribeError(err error) string {
	if err == nil {
		return ""
	}
	msg := strings.ToLower(err.Error())
	if errors.Is(err, context.DeadlineExceeded) || strings.Contains(msg, "deadline exceeded") ||
		strings.Contains(msg, "timed out") {
		return "timed out while reading sockets; press r to retry"
	}
	switch {
	case strings.Contains(msg, "permission"),
		strings.Contains(msg, "access denied"),
		strings.Contains(msg, "operation not permitted"),
		strings.Contains(msg, "not authorized"):
		return "insufficient permissions to read sockets; try running with elevated privileges"
	case strings.Contains(msg, "not supported"),
		strings.Contains(msg, "not implemented"),
		strings.Contains(msg, "unsupported"):
		return "socket inspection is not supported on this platform"
	case strings.Contains(msg, "no such file"),
		strings.Contains(msg, "cannot find"):
		return "socket table is unavailable; press r to retry"
	}
	return err.Error()
}

func lookupProcessName(ctx context.Context, pid int32) string {
	p, err := process.NewProcessWithContext(ctx, pid)
	if err != nil {
		return ""
	}
	name, err := p.NameWithContext(ctx)
	if err != nil {
		return ""
	}
	return name
}

func normalizeIP(raw string) string {
	if raw == "" || raw == "*" {
		return "0.0.0.0"
	}
	// Keep the IPv6 zone (interface scope) in the result: two link-local
	// sockets on different interfaces differ only by zone and must not
	// collapse into one row.
	host := raw
	zone := ""
	if idx := strings.IndexByte(raw, '%'); idx != -1 {
		host = raw[:idx]
		zone = raw[idx:]
	}
	ip := stdnet.ParseIP(host)
	if ip == nil {
		return raw
	}
	if v4 := ip.To4(); v4 != nil {
		return v4.String()
	}
	return ip.String() + zone
}

func stripZone(ipStr string) string {
	if idx := strings.IndexByte(ipStr, '%'); idx != -1 {
		return ipStr[:idx]
	}
	return ipStr
}

func classifyIPVersion(ipStr string) IPVersion {
	ip := stdnet.ParseIP(stripZone(ipStr))
	if ip != nil && ip.To4() == nil {
		return IPv6
	}
	return IPv4
}

func classifyScope(ipStr string) BindingScope {
	ip := stdnet.ParseIP(stripZone(ipStr))
	if ip == nil {
		if ipStr == "::" || ipStr == "0.0.0.0" || ipStr == "*" {
			return ScopeWildcard
		}
		return ScopeSpecific
	}
	if ip.IsUnspecified() {
		return ScopeWildcard
	}
	if ip.IsLoopback() {
		return ScopeLoopback
	}
	return ScopeSpecific
}
