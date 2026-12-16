package adapter

import "testing"

func TestComputeDiskStorageReportDeduplicatesOverlayBindTmpfsAndSplitsOtherDisks(t *testing.T) {
	// Simulate a real Debian router with:
	// - sda (128 GB physical): sda1 (/boot/efi 512M), sda2 (/ 40G), sda3 (/var 60G)
	// - bind mount of sda3 at /var/lib/docker/containers (same major:minor 8:3 -> MUST NOT double count)
	// - Docker overlayfs mount (MUST be ignored)
	// - tmpfs mount (MUST be ignored)
	// - sdb1 (/mnt/data 200G on a second physical disk -> MUST appear in OtherDisks, NOT SystemDisk)
	mountInfo := `
21 1 8:2 / / rw,relatime shared:1 - ext4 /dev/sda2 rw
22 21 8:1 / /boot/efi rw,relatime - vfat /dev/sda1 rw
23 21 8:3 / /var rw,relatime - ext4 /dev/sda3 rw
24 23 8:3 /lib/docker/containers /var/lib/docker/containers rw,relatime - ext4 /dev/sda3 rw
25 23 0:55 / /var/lib/docker/overlay2/abc/merged rw - overlay overlay rw
26 21 0:24 / /run rw,nosuid - tmpfs tmpfs rw
27 21 8:17 / /mnt/data rw,relatime - ext4 /dev/sdb1 rw
`
	const GiB = 1024 * 1024 * 1024
	statMock := func(mp string) (uint64, uint64, uint64, bool) {
		switch mp {
		case "/":
			return 40 * GiB, 10 * GiB, 28 * GiB, true
		case "/boot/efi":
			return 1 * GiB, 100 * 1024 * 1024, 900 * 1024 * 1024, true
		case "/var":
			return 60 * GiB, 20 * GiB, 37 * GiB, true
		case "/mnt/data":
			return 200 * GiB, 50 * GiB, 140 * GiB, true
		default:
			t.Fatalf("should NOT stat ignored/bind mount %q", mp)
			return 0, 0, 0, false
		}
	}
	sysBlockMock := func(disk string) uint64 {
		if disk == "sda" {
			return 128 * GiB
		}
		if disk == "sdb" {
			return 256 * GiB
		}
		return 0
	}

	rep := ComputeDiskStorageReport(mountInfo, statMock, sysBlockMock)
	if rep.SystemDisk.DiskName != "sda" {
		t.Fatalf("expected system disk sda, got %q", rep.SystemDisk.DiskName)
	}
	// sda total = 40 + 1 + 60 = 101 GiB (bind mount /var/lib/docker/containers NOT double-counted!)
	if rep.SystemDisk.FilesystemTotalBytes != 101*GiB {
		t.Fatalf("expected 101 GiB total on sda, got %d", rep.SystemDisk.FilesystemTotalBytes/GiB)
	}
	if rep.SystemDisk.UnallocatedOrReservedBytes != 27*GiB {
		t.Fatalf("expected 27 GiB unallocated/reserved (128-101), got %d", rep.SystemDisk.UnallocatedOrReservedBytes/GiB)
	}
	if rep.SystemDisk.UnallocatedBytes != 27*GiB {
		t.Fatalf("expected 27 GiB unallocated, got %d", rep.SystemDisk.UnallocatedBytes/GiB)
	}
	// Reserved blocks: (40-10-28)=2 GiB on / + (1G-100M-900M)=24 MiB on /boot/efi + (60-20-37)=3 GiB on /var
	expectedReserved := 2*GiB + (GiB - 1000*1024*1024) + 3*GiB
	if rep.SystemDisk.FilesystemReservedBytes != uint64(expectedReserved) {
		t.Fatalf("expected filesystem reserved %d, got %d", expectedReserved, rep.SystemDisk.FilesystemReservedBytes)
	}
	// FilesystemUsedPercent (~29.8%) MUST differ clearly from PhysicalUsedPercent (~23.5%)
	if rep.SystemDisk.FilesystemUsedPercent <= rep.SystemDisk.PhysicalUsedPercent {
		t.Fatalf("expected FilesystemUsedPercent (%.2f) > PhysicalUsedPercent (%.2f)", rep.SystemDisk.FilesystemUsedPercent, rep.SystemDisk.PhysicalUsedPercent)
	}
	if len(rep.SystemDisk.Mounts) != 3 {
		t.Fatalf("expected 3 deduplicated mounts on sda, got %d: %+v", len(rep.SystemDisk.Mounts), rep.SystemDisk.Mounts)
	}
	if len(rep.OtherDisks) != 1 || rep.OtherDisks[0].DiskName != "sdb" || rep.OtherDisks[0].FilesystemTotalBytes != 200*GiB {
		t.Fatalf("expected sdb separated in OtherDisks, got %+v", rep.OtherDisks)
	}
}
