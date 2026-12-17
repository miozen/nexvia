package adapter

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
)

// MountUsage represents a single deduplicated real persistent filesystem mount.
type MountUsage struct {
	MountPoint    string `json:"mount_point"`
	Device        string `json:"device"`
	FSType        string `json:"fs_type"`
	TotalBytes    uint64 `json:"total_bytes"`
	UsedBytes     uint64 `json:"used_bytes"`
	AvailBytes    uint64 `json:"avail_bytes"`
	ReservedBytes uint64 `json:"reserved_bytes"` // Filesystem internal root-reserved blocks (Bfree - Bavail)
}

// DiskSummary aggregates real filesystem usage for a single physical disk without
// double-counting Docker OverlayFS, bind mounts, or tmpfs (D92 / INST-R).
type DiskSummary struct {
	DiskName                   string       `json:"disk_name"`
	PhysicalBytes              uint64       `json:"physical_bytes"` // 0 when physical block size cannot be measured
	FilesystemTotalBytes       uint64       `json:"filesystem_total_bytes"`
	FilesystemUsedBytes        uint64       `json:"filesystem_used_bytes"`
	FilesystemAvailBytes       uint64       `json:"filesystem_avail_bytes"`
	FilesystemReservedBytes    uint64       `json:"filesystem_reserved_bytes"`          // Non-root available delta (Bfree - Bavail, incl. ext4 root-reserved blocks)
	EFIBytes                   uint64       `json:"efi_bytes,omitempty"`                // /boot/efi allocated partition bytes (counted inside FilesystemTotalBytes)
	SwapBytes                  uint64       `json:"swap_bytes,omitempty"`               // Active swap partition bytes on this disk (excluded from UnallocatedBytes)
	PartitionTotalBytes        uint64       `json:"partition_total_bytes,omitempty"`    // Sum of all physical partitions on this disk from /sys/block/<disk>/<part>/size (AUD-P2-001)
	AllocatedUnmountedBytes    uint64       `json:"allocated_unmounted_bytes,omitempty"`// Partition bytes allocated on disk but currently unmounted (excluded from UnallocatedBytes)
	UnallocatedBytes           uint64       `json:"unallocated_bytes"`                  // Truly unpartitioned physical disk space
	UnallocatedOrReservedBytes uint64       `json:"unallocated_or_reserved_bytes"`
	UsedPercent                float64      `json:"used_percent"`            // Backward-compatible alias for FilesystemUsedPercent
	FilesystemUsedPercent      float64      `json:"filesystem_used_percent"` // FilesystemUsedBytes / FilesystemTotalBytes * 100
	PhysicalUsedPercent        float64      `json:"physical_used_percent"`   // FilesystemUsedBytes / PhysicalBytes * 100
	Mounts                     []MountUsage `json:"mounts"`
}

// DiskStorageReport separates the physical system disk (backing /) from any additional
// physical disks so cross-disk data is never falsely counted into the system disk (D92).
type DiskStorageReport struct {
	SystemDisk DiskSummary   `json:"system_disk"`
	OtherDisks []DiskSummary `json:"other_disks,omitempty"`
	Note       string        `json:"note"`
}

var ignoredFSTypes = map[string]bool{
	"overlay":     true,
	"tmpfs":       true,
	"devtmpfs":    true,
	"proc":        true,
	"sysfs":       true,
	"cgroup":      true,
	"cgroup2":     true,
	"squashfs":    true,
	"ramfs":       true,
	"securityfs":  true,
	"pstore":      true,
	"efivarfs":    true,
	"debugfs":     true,
	"tracefs":     true,
	"configfs":    true,
	"fusectl":     true,
	"mqueue":      true,
	"hugetlbfs":   true,
	"binfmt_misc": true,
	"autofs":      true,
	"nsfs":        true,
	"devpts":      true,
	"rpc_pipefs":  true,
	"9p":          true,
	"drvfs":       true,
}

type parsedMount struct {
	DevID      string // major:minor from /proc/self/mountinfo
	MountPoint string
	FSType     string
	Source     string
}

var (
	reNVMeOrMMC = regexp.MustCompile(`^(nvme[0-9]+n[0-9]+|mmcblk[0-9]+|loop[0-9]+)p[0-9]+$`)
	reSDOrVD    = regexp.MustCompile(`^([a-z]+)[0-9]+$`)
)

// baseBlockDevice maps a Linux partition path (e.g. /dev/sda2, /dev/nvme0n1p2, /dev/vda1)
// to its parent physical disk name (sda, nvme0n1, vda).
func baseBlockDevice(devPath string) string {
	base := filepath.Base(strings.TrimSpace(devPath))
	if m := reNVMeOrMMC.FindStringSubmatch(base); m != nil {
		return m[1]
	}
	if m := reSDOrVD.FindStringSubmatch(base); m != nil {
		return m[1]
	}
	return base
}

func parseMountInfo(raw string) []parsedMount {
	var out []parsedMount
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		sep := strings.Index(line, " - ")
		if sep < 0 {
			continue
		}
		left := strings.Fields(line[:sep])
		right := strings.Fields(line[sep+3:])
		if len(left) < 5 || len(right) < 2 {
			continue
		}
		out = append(out, parsedMount{
			DevID:      left[2],
			MountPoint: strings.ReplaceAll(left[4], `\040`, " "),
			FSType:     right[0],
			Source:     right[1],
		})
	}
	return out
}

func readSysBlockBytes(diskName string) uint64 {
	if diskName == "" || strings.Contains(diskName, "/") {
		return 0
	}
	raw, err := os.ReadFile(filepath.Join("/sys/block", diskName, "size"))
	if err != nil {
		return 0
	}
	sectors, err := strconv.ParseUint(strings.TrimSpace(string(raw)), 10, 64)
	if err != nil {
		return 0
	}
	return sectors * 512
}

// readSysPartitionTotalBytes sums all physical partition sizes for diskName from /sys/block/<disk>/<part>/size (AUD-P2-001)
// so unmounted partitions are never misclassified as unallocated disk space.
func readSysPartitionTotalBytes(diskName string) uint64 {
	if diskName == "" || strings.Contains(diskName, "/") {
		return 0
	}
	entries, err := os.ReadDir(filepath.Join("/sys/block", diskName))
	if err != nil {
		return 0
	}
	var total uint64
	for _, e := range entries {
		if !e.IsDir() || !strings.HasPrefix(e.Name(), diskName) || e.Name() == diskName {
			continue
		}
		raw, rErr := os.ReadFile(filepath.Join("/sys/block", diskName, e.Name(), "size"))
		if rErr != nil {
			continue
		}
		if sectors, pErr := strconv.ParseUint(strings.TrimSpace(string(raw)), 10, 64); pErr == nil {
			total += sectors * 512
		}
	}
	return total
}

func statfsBytes(path string) (total, used, avail uint64, ok bool) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil || st.Bsize <= 0 {
		return 0, 0, 0, false
	}
	bs := uint64(st.Bsize)
	total = st.Blocks * bs
	free := st.Bfree * bs
	avail = st.Bavail * bs
	if total >= free {
		used = total - free
	}
	return total, used, avail, true
}

// ComputeDiskStorageReport aggregates real disk usage from mountinfo lines using pluggable
// statfs and sysBlock readers (allowing deterministic unit testing without fabricating host data).
func ComputeDiskStorageReport(
	mountInfoRaw string,
	statFn func(mountPoint string) (total, used, avail uint64, ok bool),
	sysBlockFn func(diskName string) uint64,
) DiskStorageReport {
	return ComputeDiskStorageReportWithPartitions(mountInfoRaw, statFn, sysBlockFn, nil)
}

// ComputeDiskStorageReportWithPartitions additionally accounts for physical partition table sizes
// so unmounted partitions are reported under AllocatedUnmountedBytes instead of UnallocatedBytes (AUD-P2-001).
func ComputeDiskStorageReportWithPartitions(
	mountInfoRaw string,
	statFn func(mountPoint string) (total, used, avail uint64, ok bool),
	sysBlockFn func(diskName string) uint64,
	sysPartTotalFn func(diskName string) uint64,
) DiskStorageReport {
	mounts := parseMountInfo(mountInfoRaw)

	// Deduplicate bind mounts by DevID (major:minor) — prefer "/" then shortest mount path
	bestByDev := map[string]parsedMount{}
	for _, m := range mounts {
		if ignoredFSTypes[strings.ToLower(m.FSType)] {
			continue
		}
		if !strings.HasPrefix(m.Source, "/dev/") && m.MountPoint != "/" {
			continue
		}
		prev, exists := bestByDev[m.DevID]
		if !exists || m.MountPoint == "/" || (prev.MountPoint != "/" && len(m.MountPoint) < len(prev.MountPoint)) {
			bestByDev[m.DevID] = m
		}
	}

	// Identify which physical disk backs "/"
	sysDiskName := ""
	for _, m := range bestByDev {
		if m.MountPoint == "/" {
			sysDiskName = baseBlockDevice(m.Source)
			break
		}
	}

	byDisk := map[string]*DiskSummary{}
	for _, m := range bestByDev {
		total, used, avail, ok := statFn(m.MountPoint)
		if !ok || total == 0 {
			continue
		}
		diskName := baseBlockDevice(m.Source)
		if diskName == "" {
			diskName = "system"
		}
		ds := byDisk[diskName]
		if ds == nil {
			ds = &DiskSummary{
				DiskName:      diskName,
				PhysicalBytes: sysBlockFn(diskName),
				Mounts:        []MountUsage{},
			}
			byDisk[diskName] = ds
		}
		var fsReserved uint64
		if total >= used+avail {
			fsReserved = total - used - avail
		}
		ds.FilesystemTotalBytes += total
		ds.FilesystemUsedBytes += used
		ds.FilesystemAvailBytes += avail
		ds.FilesystemReservedBytes += fsReserved
		if m.MountPoint == "/boot/efi" {
			ds.EFIBytes += total
		}
		ds.Mounts = append(ds.Mounts, MountUsage{
			MountPoint:    m.MountPoint,
			Device:        m.Source,
			FSType:        m.FSType,
			TotalBytes:    total,
			UsedBytes:     used,
			AvailBytes:    avail,
			ReservedBytes: fsReserved,
		})
	}

	finalize := func(ds *DiskSummary) {
		sort.Slice(ds.Mounts, func(i, j int) bool {
			if ds.Mounts[i].MountPoint == "/" {
				return true
			}
			if ds.Mounts[j].MountPoint == "/" {
				return false
			}
			return ds.Mounts[i].MountPoint < ds.Mounts[j].MountPoint
		})
		allocated := ds.FilesystemTotalBytes + ds.SwapBytes
		if sysPartTotalFn != nil {
			if partTotal := sysPartTotalFn(ds.DiskName); partTotal > 0 {
				ds.PartitionTotalBytes = partTotal
				if partTotal > allocated {
					ds.AllocatedUnmountedBytes = partTotal - allocated
					allocated = partTotal
				}
			}
		}
		if ds.PhysicalBytes > allocated {
			ds.UnallocatedBytes = ds.PhysicalBytes - allocated
			ds.UnallocatedOrReservedBytes = ds.UnallocatedBytes
		}
		if ds.FilesystemTotalBytes > 0 {
			ds.FilesystemUsedPercent = float64(ds.FilesystemUsedBytes) * 100.0 / float64(ds.FilesystemTotalBytes)
			ds.UsedPercent = ds.FilesystemUsedPercent
		}
		if ds.PhysicalBytes > 0 {
			ds.PhysicalUsedPercent = float64(ds.FilesystemUsedBytes) * 100.0 / float64(ds.PhysicalBytes)
		}
	}

	report := DiskStorageReport{
		Note: "已按物理盘与挂载去重统计，自动排除 Docker Overlay、bind mount 与 tmpfs 重复计数",
	}
	var otherKeys []string
	for k, ds := range byDisk {
		finalize(ds)
		if k == sysDiskName || (sysDiskName == "" && k == "system") {
			report.SystemDisk = *ds
		} else {
			otherKeys = append(otherKeys, k)
		}
	}
	sort.Strings(otherKeys)
	for _, k := range otherKeys {
		report.OtherDisks = append(report.OtherDisks, *byDisk[k])
	}
	return report
}

// ReadDiskStorageReport collects real Linux whole-disk storage telemetry from /proc/self/mountinfo.
func ReadDiskStorageReport() DiskStorageReport {
	raw, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		// Honest minimal fallback to "/" only
		t, u, a, ok := statfsBytes("/")
		if !ok {
			return DiskStorageReport{Note: "无法读取挂载信息"}
		}
		pct := 0.0
		if t > 0 {
			pct = float64(u) * 100.0 / float64(t)
		}
		return DiskStorageReport{
			SystemDisk: DiskSummary{
				DiskName:             "system",
				FilesystemTotalBytes: t,
				FilesystemUsedBytes:  u,
				FilesystemAvailBytes: a,
				UsedPercent:          pct,
				Mounts:               []MountUsage{{MountPoint: "/", TotalBytes: t, UsedBytes: u, AvailBytes: a}},
			},
			Note: "仅读取到根挂载点信息",
		}
	}
	rep := ComputeDiskStorageReportWithPartitions(string(raw), statfsBytes, readSysBlockBytes, readSysPartitionTotalBytes)
	// INT-05: subtract active swap partitions on system disk so swap is never misclassified as unallocated space.
	if swRaw, err := os.ReadFile("/proc/swaps"); err == nil && rep.SystemDisk.DiskName != "" {
		var swapBytes uint64
		for i, line := range strings.Split(string(swRaw), "\n") {
			if i == 0 || strings.TrimSpace(line) == "" {
				continue
			}
			fields := strings.Fields(line)
			if len(fields) >= 3 && fields[1] == "partition" && baseBlockDevice(fields[0]) == rep.SystemDisk.DiskName {
				if kb, err := strconv.ParseUint(fields[2], 10, 64); err == nil {
					swapBytes += kb * 1024
				}
			}
		}
		if swapBytes > 0 {
			rep.SystemDisk.SwapBytes = swapBytes
			alloc := rep.SystemDisk.FilesystemTotalBytes + swapBytes
			if rep.SystemDisk.PhysicalBytes > alloc {
				rep.SystemDisk.UnallocatedBytes = rep.SystemDisk.PhysicalBytes - alloc
				rep.SystemDisk.UnallocatedOrReservedBytes = rep.SystemDisk.UnallocatedBytes
			} else {
				rep.SystemDisk.UnallocatedBytes = 0
				rep.SystemDisk.UnallocatedOrReservedBytes = 0
			}
		}
	}
	return rep
}
