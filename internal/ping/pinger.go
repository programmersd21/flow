package ping

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"
)

// Measure dials host on TCP port 443 and returns the connect time. It is a
// reachability latency, not an ICMP round trip; callers should treat it as
// "how long the first byte could take", nothing more precise.
func Measure(host string, timeout time.Duration) (time.Duration, error) {
	return MeasureContext(context.Background(), host, timeout)
}

// MeasureContext is Measure with cancellation. An empty host is rejected
// outright: dialing ":443" would silently probe localhost and report its
// connect time as if it were the requested target.
func MeasureContext(ctx context.Context, host string, timeout time.Duration) (time.Duration, error) {
	if strings.TrimSpace(host) == "" {
		return 0, fmt.Errorf("ping: empty host")
	}
	d := net.Dialer{Timeout: timeout}
	start := time.Now()
	conn, err := d.DialContext(ctx, "tcp", net.JoinHostPort(host, "443"))
	if err != nil {
		return 0, err
	}
	_ = conn.Close()
	return time.Since(start), nil
}
