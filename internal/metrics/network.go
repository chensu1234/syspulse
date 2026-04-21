package metrics

import (
	"github.com/shirou/gopsutil/v4/net"
)

// CollectNetworks gathers network interface statistics.
func CollectNetworks() ([]NetworkStats, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	var results []NetworkStats
	for _, iface := range ifaces {
		// Skip loopback interfaces for a cleaner view (optional)
		// We include them but flag them
		stats, err := net.IOCounters(false)
		if err != nil {
			continue
		}

		// Get per-interface counters by matching name
		for _, s := range stats {
			if s.Name == iface.Name {
				results = append(results, NetworkStats{
					Name:      iface.Name,
					RxBytes:   s.BytesRecv,
					TxBytes:   s.BytesSent,
					RxPackets: s.PacketsRecv,
					TxPackets: s.PacketsSent,
					RxErrors:  s.Errin,
					TxErrors:  s.Errout,
					RxDropped: s.Dropin,
					TxDropped: s.Dropout,
				})
				break
			}
		}
	}

	// If no per-interface stats found, try broad IOCounters
	if len(results) == 0 {
		broad, err := net.IOCounters(true) // true = per-interface
		if err != nil {
			return nil, err
		}
		for _, s := range broad {
			results = append(results, NetworkStats{
				Name:      s.Name,
				RxBytes:   s.BytesRecv,
				TxBytes:   s.BytesSent,
				RxPackets: s.PacketsRecv,
				TxPackets: s.PacketsSent,
				RxErrors:  s.Errin,
				TxErrors:  s.Errout,
				RxDropped: s.Dropin,
				TxDropped: s.Dropout,
			})
		}
	}

	return results, nil
}
