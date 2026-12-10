package collector

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	gnet "github.com/shirou/gopsutil/v4/net"
)

type Snapshot struct {
	Interface string
	RxBytes   uint64
	TxBytes   uint64
}

type Reader interface {
	Read() (Snapshot, error)
}

type counter struct {
	bytes uint64
}

type Collector struct {
	mu    sync.Mutex
	iface string

	prev    map[string]counter
	current string
	lastAt  time.Time
}

const switchRatio = 3

const switchFloor = 8 << 10

func New(iface string) *Collector {
	if iface == "" {
		iface = "auto"
	}
	return &Collector{
		iface: iface,
		prev:  make(map[string]counter),
	}
}

func (c *Collector) Read() (Snapshot, error) {

	c.mu.Lock()
	defer c.mu.Unlock()

	stats, err := gnet.IOCounters(true)
	if err != nil {
		return Snapshot{}, fmt.Errorf("collector: read interface counters: %w", err)
	}
	if len(stats) == 0 {
		return Snapshot{}, fmt.Errorf("collector: no network interfaces found")
	}

	if c.iface != "auto" {
		for _, s := range stats {
			if s.Name == c.iface {
				return Snapshot{Interface: s.Name, RxBytes: s.BytesRecv, TxBytes: s.BytesSent}, nil
			}
		}
		return Snapshot{}, fmt.Errorf("collector: interface %q not found%s",
			c.iface, availableSuffix(counterNames(stats)))
	}

	name, rx, tx := c.pickAuto(stats)
	if name == "" {
		return Snapshot{}, fmt.Errorf("collector: no usable network interface found (only loopback and virtual interfaces were found)")
	}
	return Snapshot{Interface: name, RxBytes: rx, TxBytes: tx}, nil
}

func (c *Collector) pickAuto(stats []gnet.IOCountersStat) (string, uint64, uint64) {
	now := time.Now()
	elapsed := now.Sub(c.lastAt).Seconds()
	if c.lastAt.IsZero() || elapsed <= 0 {
		elapsed = 0
	}

	candidates := make([]gnet.IOCountersStat, 0, len(stats))
	for i := range stats {
		if isVirtual(stats[i].Name) {
			continue
		}
		candidates = append(candidates, stats[i])
	}
	if len(candidates) == 0 {

		c.prev = make(map[string]counter)
		c.current = ""
		c.lastAt = time.Time{}
		return "", 0, 0
	}
	c.lastAt = now

	previous := make(map[string]uint64, len(candidates))
	for i := range candidates {
		s := candidates[i]
		if p, ok := c.prev[s.Name]; ok {
			previous[s.Name] = p.bytes
		}
	}

	seen := make(map[string]bool, len(candidates))
	for i := range candidates {
		s := candidates[i]
		seen[s.Name] = true
		c.prev[s.Name] = counter{bytes: s.BytesRecv + s.BytesSent}
	}
	for name := range c.prev {
		if !seen[name] {
			delete(c.prev, name)
		}
	}

	if elapsed == 0 {
		best := pickBest(candidates)
		if best == nil {
			return "", 0, 0
		}

		c.current = best.Name
		return best.Name, best.BytesRecv, best.BytesSent
	}

	rates := make(map[string]float64, len(candidates))
	curRate := 0.0
	for i := range candidates {
		s := candidates[i]
		prevBytes, ok := previous[s.Name]
		if !ok {
			continue
		}
		total := s.BytesRecv + s.BytesSent

		if total < prevBytes {
			continue
		}
		rates[s.Name] = float64(total-prevBytes) / elapsed
		if s.Name == c.current {
			curRate = rates[s.Name]
		}
	}

	if c.current != "" {
		if _, ok := rates[c.current]; ok {
			bestChallenger, bestRate := "", 0.0
			for name, r := range rates {
				if name == c.current {
					continue
				}

				if r > bestRate || (r == bestRate && bestChallenger != "" && name < bestChallenger) {
					bestChallenger, bestRate = name, r
				}
			}
			if bestChallenger == "" {

				return countersFor(candidates, c.current)
			}
			if bestRate >= switchFloor && bestRate > curRate*switchRatio {

				c.current = bestChallenger
				return countersFor(candidates, bestChallenger)
			}

			return countersFor(candidates, c.current)
		}
	}

	if len(rates) > 0 {
		bestName, bestRate := "", 0.0
		for name, r := range rates {
			if r > bestRate || (r == bestRate && (bestName == "" || name < bestName)) {
				bestName, bestRate = name, r
			}
		}
		if bestName != "" {
			c.current = bestName
			return countersFor(candidates, bestName)
		}
	}

	best := pickBest(candidates)
	if best == nil {
		return "", 0, 0
	}
	c.current = best.Name
	return best.Name, best.BytesRecv, best.BytesSent
}

func countersFor(candidates []gnet.IOCountersStat, name string) (string, uint64, uint64) {
	for i := range candidates {
		if candidates[i].Name == name {
			return name, candidates[i].BytesRecv, candidates[i].BytesSent
		}
	}
	return "", 0, 0
}

func counterNames(stats []gnet.IOCountersStat) []string {
	names := make([]string, 0, len(stats))
	for _, s := range stats {
		names = append(names, s.Name)
	}
	return names
}

func availableSuffix(names []string) string {
	if len(names) == 0 {
		return ""
	}
	sorted := make([]string, len(names))
	copy(sorted, names)
	sort.Strings(sorted)
	return "\n\navailable interfaces:\n  " + strings.Join(sorted, "\n  ")
}

func Interfaces() ([]string, error) {
	stats, err := gnet.IOCounters(true)
	if err != nil {
		return nil, fmt.Errorf("collector: read interface counters: %w", err)
	}
	names := counterNames(stats)
	sort.Strings(names)
	return names, nil
}

type InterfaceDetail struct {
	Name         string
	HardwareAddr string
	Addrs        []string
	IsUp         bool
	Mtu          int
}

func InterfaceDetails(name string) (*InterfaceDetail, error) {
	interfaces, err := gnet.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("collector: list interfaces: %w", err)
	}
	for _, iface := range interfaces {
		if iface.Name != name {
			continue
		}
		detail := &InterfaceDetail{
			Name:         iface.Name,
			HardwareAddr: iface.HardwareAddr,
			IsUp:         false,
			Mtu:          iface.MTU,
		}
		for _, addr := range iface.Addrs {
			detail.Addrs = append(detail.Addrs, addr.Addr)
		}
		for _, flag := range iface.Flags {
			if flag == "up" {
				detail.IsUp = true
				break
			}
		}
		return detail, nil
	}
	names := make([]string, 0, len(interfaces))
	for _, i := range interfaces {
		names = append(names, i.Name)
	}
	return nil, fmt.Errorf("collector: interface %q not found%s", name, availableSuffix(names))
}

func pickBest(stats []gnet.IOCountersStat) *gnet.IOCountersStat {
	var best *gnet.IOCountersStat
	var bestTotal uint64
	for i := range stats {
		s := &stats[i]
		if isVirtual(s.Name) {
			continue
		}
		total := s.BytesRecv + s.BytesSent
		if best == nil || total > bestTotal {
			best, bestTotal = s, total
		}
	}
	return best
}

func isVirtual(name string) bool {
	switch name {
	case "lo", "lo0":
		return true
	}
	if strings.Contains(strings.ToLower(name), "loopback") {
		return true
	}
	for _, p := range virtualPrefixes {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

var virtualPrefixes = []string{"docker", "br-", "veth", "virbr", "vmnet", "vbox", "tun", "tap", "wg", "zt"}
