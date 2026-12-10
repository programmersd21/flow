package collector

import (
	"testing"
	"time"

	gnet "github.com/shirou/gopsutil/v4/net"
)

func TestPickAutoEmptyCandidatesClearsState(t *testing.T) {
	c := New("auto")
	c.pickAutoForTest(stats(
		gnet.IOCountersStat{Name: "eth0", BytesRecv: 1000, BytesSent: 500},
	))
	if len(c.prev) == 0 {
		t.Fatal("precondition: prev should hold eth0 after first read")
	}
	c.lastAt = time.Now()
	got := c.pickAutoForTest(stats(
		gnet.IOCountersStat{Name: "lo", BytesRecv: 1000, BytesSent: 500},
	))
	if got != "" {
		t.Errorf("virtual-only read picked %q, want empty", got)
	}
	if len(c.prev) != 0 || !c.lastAt.IsZero() || c.current != "" {
		t.Errorf("state after empty read: prev=%v lastAt=%v current=%q, want cleared",
			c.prev, c.lastAt, c.current)
	}
}
