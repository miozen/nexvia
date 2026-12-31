package supervisor

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

// LiveMetrics captures real-time process resource usage and TUN interface readiness for NexProxy.
type LiveMetrics struct {
	Uptime      string `json:"uptime,omitempty"`
	CPUPercent  string `json:"cpu_percent,omitempty"`
	MemoryUsage string `json:"memory_usage,omitempty"`
	TUNIPv4Up   bool   `json:"tun_ipv4_up"`
	TUNIPv6Up   bool   `json:"tun_ipv6_up"`
}

func formatDurationShort(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	mins := int(d.Minutes())
	if mins < 1 {
		return fmt.Sprintf("%d 秒", int(d.Seconds()))
	}
	days := mins / (60 * 24)
	hours := (mins % (60 * 24)) / 60
	remMin := mins % 60
	if days > 0 {
		return fmt.Sprintf("%d 天 %d 小时", days, hours)
	}
	if hours > 0 {
		return fmt.Sprintf("%d 小时 %d 分", hours, remMin)
	}
	return fmt.Sprintf("%d 分钟", remMin)
}

func formatKiB(kib uint64) string {
	if kib >= 1024*1024 {
		return fmt.Sprintf("%.2f GiB", float64(kib)/(1024*1024))
	}
	if kib >= 1024 {
		return fmt.Sprintf("%.1f MiB", float64(kib)/1024)
	}
	return fmt.Sprintf("%d KiB", kib)
}

// ProbeTUNInterface checks whether the configured TUN interface currently exists and holds IPv4/IPv6 addresses.
func ProbeTUNInterface(ifaceName string) (v4Up, v6Up bool) {
	name := strings.TrimSpace(ifaceName)
	if name == "" {
		name = "tun0"
	}
	iface, err := net.InterfaceByName(name)
	if err != nil || iface.Flags&net.FlagUp == 0 {
		return false, false
	}
	addrs, err := iface.Addrs()
	if err != nil {
		return false, false
	}
	for _, a := range addrs {
		ipNet, ok := a.(*net.IPNet)
		if !ok || ipNet.IP == nil {
			continue
		}
		if ipNet.IP.To4() != nil {
			v4Up = true
		} else if !ipNet.IP.IsLinkLocalUnicast() {
			v6Up = true
		}
	}
	return v4Up, v6Up
}

// CollectProcessMetrics inspects /proc/<pid>/status and startedAt to report live uptime and RSS memory.
func CollectProcessMetrics(pid int, startedAt time.Time, tunName string) LiveMetrics {
	var m LiveMetrics
	m.TUNIPv4Up, m.TUNIPv6Up = ProbeTUNInterface(tunName)
	if pid <= 0 {
		return m
	}
	if !startedAt.IsZero() {
		m.Uptime = formatDurationShort(time.Since(startedAt))
	}
	if raw, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid)); err == nil {
		for _, line := range strings.Split(string(raw), "\n") {
			if strings.HasPrefix(line, "VmRSS:") {
				fields := strings.Fields(line)
				if len(fields) >= 2 {
					if kib, perr := strconv.ParseUint(fields[1], 10, 64); perr == nil {
						m.MemoryUsage = formatKiB(kib)
					}
				}
				break
			}
		}
	}
	return m
}
