package adapter

import "testing"

func TestAUDP2001UnmountedPartitionNotMisclassifiedAsUnallocated(t *testing.T) {
	// 10 GiB physical disk sda with two 5 GiB partitions: sda1 mounted at / (5 GiB), sda2 unmounted (5 GiB).
	// Truly unallocated space MUST be 0, while AllocatedUnmountedBytes MUST be 5 GiB!
	const GiB = 1024 * 1024 * 1024
	mountInfo := "21 1 8:1 / / rw,relatime - ext4 /dev/sda1 rw\n"
	statMock := func(mp string) (uint64, uint64, uint64, bool) {
		if mp == "/" {
			return 5 * GiB, 2 * GiB, 2800 * 1024 * 1024, true
		}
		return 0, 0, 0, false
	}
	sysBlockMock := func(disk string) uint64 {
		if disk == "sda" {
			return 10 * GiB
		}
		return 0
	}
	sysPartTotalMock := func(disk string) uint64 {
		if disk == "sda" {
			return 10 * GiB // 5 GiB mounted sda1 + 5 GiB unmounted sda2
		}
		return 0
	}

	rep := ComputeDiskStorageReportWithPartitions(mountInfo, statMock, sysBlockMock, sysPartTotalMock)
	if rep.SystemDisk.UnallocatedBytes != 0 {
		t.Fatalf("AUD-P2-001 violation: expected UnallocatedBytes=0 when all 10 GiB are partitioned, got %d", rep.SystemDisk.UnallocatedBytes)
	}
	if rep.SystemDisk.AllocatedUnmountedBytes != 5*GiB {
		t.Fatalf("AUD-P2-001 violation: expected AllocatedUnmountedBytes=5 GiB, got %d", rep.SystemDisk.AllocatedUnmountedBytes)
	}
}
