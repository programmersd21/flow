package processes

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/process"
)

var ErrPermissionLimited = errors.New("processes: permission denied: cannot determine process owners for connections")

type Info struct {
	PID         int
	Name        string
	Connections int
}

type Result struct {
	Infos             []Info
	PermissionLimited bool
	Unknown           int
}

func ListContext(ctx context.Context) (Result, error) {
	conns, err := net.ConnectionsWithContext(ctx, "tcp")
	if err != nil {
		return Result{}, fmt.Errorf("processes: connections: %w", err)
	}

	pidCount, unknown := countByPID(conns)

	if len(pidCount) == 0 {
		if unknown > 0 {
			return Result{PermissionLimited: true, Unknown: unknown}, ErrPermissionLimited
		}
		return Result{}, nil
	}

	result := make([]Info, 0, len(pidCount))
	for pid, count := range pidCount {
		if ctx.Err() != nil {
			break
		}
		result = append(result, Info{
			PID:         pid,
			Name:        resolveName(ctx, pid),
			Connections: count,
		})
	}

	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Connections != result[j].Connections {
			return result[i].Connections > result[j].Connections
		}
		return result[i].PID < result[j].PID
	})

	return Result{Infos: result, PermissionLimited: unknown > 0, Unknown: unknown}, nil
}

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

func resolveName(ctx context.Context, pid int) string {
	p, err := process.NewProcessWithContext(ctx, int32(pid))
	if err != nil {
		return "?"
	}
	name, err := p.NameWithContext(ctx)
	if err != nil || name == "" {
		return "?"
	}
	return name
}
