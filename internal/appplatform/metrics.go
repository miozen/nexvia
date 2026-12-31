package appplatform

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// RuntimeMetrics summarizes live resource usage and uptime for a running container or systemd unit.
type RuntimeMetrics struct {
	Uptime      string `json:"uptime,omitempty"`
	CPUPercent  string `json:"cpu_percent,omitempty"`
	MemoryUsage string `json:"memory_usage,omitempty"`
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

func formatBytesShort(b uint64) string {
	const (
		kib = 1024
		mib = 1024 * kib
		gib = 1024 * mib
	)
	switch {
	case b >= gib:
		return fmt.Sprintf("%.2f GiB", float64(b)/float64(gib))
	case b >= mib:
		return fmt.Sprintf("%.1f MiB", float64(b)/float64(mib))
	case b >= kib:
		return fmt.Sprintf("%.1f KiB", float64(b)/float64(kib))
	default:
		return fmt.Sprintf("%d B", b)
	}
}

// CollectContainerMetrics reads uptime, CPU%, and memory usage for a running Docker container.
func CollectContainerMetrics(ctx context.Context, containerName string) RuntimeMetrics {
	if strings.TrimSpace(containerName) == "" {
		return RuntimeMetrics{}
	}
	dockerBin, err := exec.LookPath("docker")
	if err != nil {
		return RuntimeMetrics{}
	}
	var m RuntimeMetrics
	cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if out, err := exec.CommandContext(cctx, dockerBin, "inspect", "--format", "{{.State.StartedAt}}", containerName).Output(); err == nil {
		if ts, perr := time.Parse(time.RFC3339Nano, strings.TrimSpace(string(out))); perr == nil && !ts.IsZero() {
			m.Uptime = formatDurationShort(time.Since(ts))
		}
	}
	sctx, scancel := context.WithTimeout(ctx, 3*time.Second)
	defer scancel()
	if out, err := exec.CommandContext(sctx, dockerBin, "stats", "--no-stream", "--format", "{{.CPUPerc}}|{{.MemUsage}}", containerName).Output(); err == nil {
		parts := strings.SplitN(strings.TrimSpace(string(out)), "|", 2)
		if len(parts) == 2 {
			m.CPUPercent = strings.TrimSpace(parts[0])
			memPart := strings.TrimSpace(strings.SplitN(parts[1], "/", 2)[0])
			m.MemoryUsage = memPart
		}
	}
	return m
}

// CollectSystemdMetrics reads uptime and current memory usage for an active systemd unit.
func CollectSystemdMetrics(ctx context.Context, unit string) RuntimeMetrics {
	systemctl, err := exec.LookPath("systemctl")
	if err != nil {
		return RuntimeMetrics{}
	}
	cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, systemctl, "show", unit, "--property=ActiveEnterTimestamp,MemoryCurrent").Output()
	if err != nil {
		return RuntimeMetrics{}
	}
	var m RuntimeMetrics
	for _, line := range strings.Split(string(out), "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok {
			continue
		}
		switch k {
		case "ActiveEnterTimestamp":
			// Example: "Wed 2026-12-30 16:00:00 CST" or UTC
			v = strings.TrimSpace(v)
			for _, layout := range []string{"Mon 2006-01-02 15:04:05 MST", "2006-01-02 15:04:05 MST", time.RFC3339} {
				if ts, perr := time.Parse(layout, v); perr == nil {
					m.Uptime = formatDurationShort(time.Since(ts))
					break
				}
			}
		case "MemoryCurrent":
			if bytes, perr := strconv.ParseUint(strings.TrimSpace(v), 10, 64); perr == nil && bytes > 0 && bytes < (1<<60) {
				m.MemoryUsage = formatBytesShort(bytes)
			}
		}
	}
	return m
}
