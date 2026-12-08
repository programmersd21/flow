package processes

import (
	"testing"

	"github.com/shirou/gopsutil/v4/net"
)

func conn(pid int32, status string) net.ConnectionStat {
	return net.ConnectionStat{Pid: pid, Status: status}
}

func TestCountByPIDGroupsAndCountsUnknown(t *testing.T) {
	counts, unknown := countByPID([]net.ConnectionStat{
		conn(10, "ESTABLISHED"),
		conn(10, "LISTEN"),
		conn(20, "ESTABLISHED"),
		conn(0, "ESTABLISHED"),
	})
	if counts[10] != 1 || counts[20] != 1 {
		t.Errorf("counts = %v, want 10:1 (LISTEN excluded) 20:1", counts)
	}
	if unknown != 1 {
		t.Errorf("unknown = %d, want 1", unknown)
	}
}

func TestCountByPIDSkipsTransientStates(t *testing.T) {
	counts, unknown := countByPID([]net.ConnectionStat{
		conn(10, "TIME_WAIT"),
		conn(10, "CLOSE_WAIT"),
		conn(0, "TIME_WAIT"),
		conn(10, "LISTEN"),
		conn(10, "ESTABLISHED"),
	})
	if counts[10] != 1 {
		t.Errorf("counts[10] = %d, want 1 (only ESTABLISHED counts)", counts[10])
	}
	if unknown != 0 {
		t.Errorf("unknown = %d, want 0 (transient unknown-PID sockets are skipped)", unknown)
	}
}
