// Package metrics provides system metric collection for syspulse.
// It gathers CPU, memory, disk, and network statistics across different platforms.
package metrics

import (
	"time"
)

// Snapshot holds a complete set of system metrics at a point in time.
type Snapshot struct {
	Timestamp time.Time              `json:"timestamp"`
	Hostname  string                 `json:"hostname"`
	CPU       CPUStats               `json:"cpu"`
	Memory    MemoryStats            `json:"memory"`
	Disks     []DiskStats            `json:"disks"`
	Networks  []NetworkStats         `json:"networks"`
	LoadAvg   LoadAverage            `json:"load_average"`
	Uptime    int64                  `json:"uptime_seconds"`
}

// CPUStats holds CPU usage information.
type CPUStats struct {
	User    float64 `json:"user_percent"`   // User-space usage (%)
	System  float64 `json:"system_percent"` // Kernel-space usage (%)
	Idle    float64 `json:"idle_percent"`    // Idle (%)
	Nice    float64 `json:"nice_percent"`    // Nice-priority user usage (%)
	IOWait  float64 `json:"iowait_percent"`  // I/O wait (%)
	Steal   float64 `json:"steal_percent"`   // Virtualization steal (%)
	Total    float64 `json:"total_percent"`  // Combined usage (100 - idle)
	Cores    int     `json:"cores"`          // Physical core count
}

// MemoryStats holds memory usage information.
type MemoryStats struct {
	Total       uint64  `json:"total_bytes"`
	Used        uint64  `json:"used_bytes"`
	Available   uint64  `json:"available_bytes"`
	UsedPercent float64 `json:"used_percent"`
	Cached      uint64  `json:"cached_bytes"`
	Buffers     uint64  `json:"buffers_bytes"`
	Free        uint64  `json:"free_bytes"`
}

// DiskStats holds disk usage information for a single partition.
type DiskStats struct {
	Device       string  `json:"device"`         // Device path (e.g., /dev/disk1s1)
	MountPoint   string  `json:"mount_point"`    // Filesystem mount point
	FSType       string  `json:"fs_type"`        // Filesystem type (apfs, ext4, etc.)
	Total        uint64  `json:"total_bytes"`   // Total capacity
	Used         uint64  `json:"used_bytes"`    // Used capacity
	Available    uint64  `json:"available_bytes"`
	UsedPercent  float64 `json:"used_percent"`
	InodesTotal  uint64  `json:"inodes_total"`   // Total inodes (0 if unavailable)
	InodesUsed   uint64  `json:"inodes_used"`
	InodesAvail  uint64  `json:"inodes_available"`
	InodesPercent float64 `json:"inodes_percent"`
}

// NetworkStats holds network interface statistics.
type NetworkStats struct {
	Name      string `json:"name"`       // Interface name (e.g., en0, eth0)
	RxBytes   uint64 `json:"rx_bytes"`   // Total bytes received
	TxBytes   uint64 `json:"tx_bytes"`   // Total bytes transmitted
	RxPackets uint64 `json:"rx_packets"` // Total packets received
	TxPackets uint64 `json:"tx_packets"` // Total packets transmitted
	RxErrors  uint64 `json:"rx_errors"`  // Receive errors
	TxErrors  uint64 `json:"tx_errors"`  // Transmit errors
	RxDropped uint64 `json:"rx_dropped"` // Dropped received packets
	TxDropped uint64 `json:"tx_dropped"` // Dropped transmitted packets
}

// LoadAverage holds system load average values.
type LoadAverage struct {
	Load1  float64 `json:"load_1min"`
	Load5  float64 `json:"load_5min"`
	Load15 float64 `json:"load_15min"`
	Runcount int64 `json:"runnable_processes"`
}
