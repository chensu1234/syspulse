package metrics

import (
	"github.com/shirou/gopsutil/v4/mem"
)

// CollectMemory gathers memory usage statistics using gopsutil.
func CollectMemory() (*MemoryStats, error) {
	v, err := mem.VirtualMemory()
	if err != nil {
		return nil, err
	}

	return &MemoryStats{
		Total:       v.Total,
		Used:        v.Used,
		Available:   v.Available,
		UsedPercent: v.UsedPercent,
		Cached:      v.Cached,
		Buffers:     v.Buffers,
		Free:        v.Free,
	}, nil
}
