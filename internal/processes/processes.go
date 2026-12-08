// Lists active network processes and their connection counts.
// Uses gopsutil to enumerate TCP connections and resolve process info.
//
// Per-process bandwidth accounting is not available without elevated
// privileges or platform-specific APIs (e.g. eBPF, netlink). This
// package falls back to connection-count view, which works on all
// platforms without overhead.

package processes

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/process"
)

// ErrPermissionLimited reports that connections were found but the OS did not
// reveal their owning processes (unprivileged user on Linux/Windows). It is
// deliberately distinct from an empty result: "no processes" and "cannot
// tell" must not render the same.
var ErrPermissionLimited = errors.New("processes: permission denied: cannot determine process owners for connections")

type Info struct {
	PID         int
	Name        string
	Connections int
}

// List enumerates TCP connections, groups them by PID, resolves process
// names, and returns them sorted by connection count descending. Only
// peer-connected sockets count toward the ranking: listening sockets are
// served by the ports view instead, so an idle daemon holding a listener
// cannot outrank a process with real traffic. Counts are connections, not
// bytes: flow cannot attribute throughput per process on its platforms.
func List() ([]Info, error) {
	return ListContext(context.Background())
}

// ListContext is List with cancellation and a deadline honored by gopsutil.
func ListContext(ctx context.Context) ([]Info, error) {
	conns, err := net.ConnectionsWithContext(ctx, "tcp")
	if err != nil {
		return nil, fmt.Errorf("processes: connections: %w", err)
	}

	pidCount, unknown := countByPID(conns)

	if len(pidCount) == 0 {
		if unknown > 0 {
			return nil, ErrPermissionLimited
		}
		return nil, nil
	}

	result := make([]Info, 0, len(pidCount))
	for pid, count := range pidCount {
		name := resolveName(pid)
		result = append(result, Info{
			PID:         pid,
			Name:        name,
			Connections: count,
		})
	}

	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Connections != result[j].Connections {
			return result[i].Connections > result[j].Connections
		}
		return result[i].PID < result[j].PID
	})

	return result, nil
}

// countByPID groups live connections by owning PID. Connections with no PID
// (hidden by permissions) are counted separately so callers can tell
// "nothing found" from "cannot tell". Only peer-connected sockets count:
// LISTEN sockets belong to the ports view, and transient states (TIME_WAIT
// and friends) would inflate counts with long-dead sockets.
func countByPID(conns []net.ConnectionStat) (map[int]int, int) {
	pidCount := make(map[int]int)
	unknown := 0
	for _, c := range conns {
		if c.Status != "ESTABLISHED" && c.Status != "SYN_SENT" {
			continue
		}
		if c.Pid > 0 {
			pidCount[int(c.Pid)]++
		} else {
			unknown++
		}
	}
	return pidCount, unknown
}

func resolveName(pid int) string {
	p, err := process.NewProcess(int32(pid))
	if err != nil {
		return "?"
	}
	name, err := p.Name()
	if err != nil || name == "" {
		return "?"
	}
	return name
}
