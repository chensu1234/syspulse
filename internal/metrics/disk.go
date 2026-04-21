package metrics

import (
	"github.com/shirou/gopsutil/v4/disk"
)

// CollectDisks gathers disk usage statistics for all mounted partitions.
func CollectDisks() ([]DiskStats, error) {
	parts, err := disk.Partitions(false) // false = exclude pseudo file systems
	if err != nil {
		return nil, err
	}

	var results []DiskStats
	for _, part := range parts {
		// Skip some known pseudo/virtual filesystems
		switch part.Fstype {
		case "autofs", "binfmt_misc", "cgroup", "cgroup2", "configfs",
			"debugfs", "devpts", "devtmpfs", "efivarfs", "fuse.portal",
			"hugetlbfs", "mqueue", "pstore", "rpc_pipefs", "securityfs",
			"sysfs", "tracefs", "overlay", "nsfs", "proc", "squashfs",
			"devfs", "rombios":
			continue
		}

		usage, err := disk.Usage(part.Mountpoint)
		if err != nil {
			// Skip partitions we can't read
			continue
		}

		stats := DiskStats{
			Device:        part.Device,
			MountPoint:    part.Mountpoint,
			FSType:        part.Fstype,
			Total:         usage.Total,
			Used:          usage.Used,
			Available:     usage.Free,
			UsedPercent:   usage.UsedPercent,
			InodesTotal:   usage.InodesTotal,
			InodesUsed:    usage.InodesUsed,
			InodesAvail:   usage.InodesFree,
		}
		if stats.InodesTotal > 0 {
			stats.InodesPercent = float64(stats.InodesUsed) / float64(stats.InodesTotal) * 100
		}

		results = append(results, stats)
	}

	return results, nil
}
