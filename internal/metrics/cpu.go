package metrics

import (
	"context"
	"os/exec"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/host"
)

// CollectCPU gathers CPU usage statistics using gopsutil.
// It takes two samples (with a short delay) to compute per-CPU and total usage percentages.
func CollectCPU() (*CPUStats, error) {
	// Take two CPU time samples with a short interval between them.
	// The delta between samples gives us actual usage percentages.
	times1, err := cpu.Times(true) // true = per-CPU
	if err != nil {
		return nil, err
	}
	time.Sleep(CPU_INTERVAL)
	times2, err := cpu.Times(true)
	if err != nil {
		return nil, err
	}

	// Physical/logical core count
	cores, err := cpu.Counts(true)
	if err != nil {
		cores = len(times1)
	}

	var s CPUStats
	s.Cores = cores

	// Calculate per-CPU percentages from the delta
	var totalUser, totalSystem, totalIdle, totalNice, totalIOWait, totalSteal float64
	for i, t2 := range times2 {
		if i >= len(times1) {
			break
		}
		t1 := times1[i]
		delta := func(field func(cpu.TimesStat) float64) float64 {
			d := field(t2) - field(t1)
			if d < 0 {
				return 0
			}
			return d
		}

		user := delta(func(t cpu.TimesStat) float64 { return t.User })
		system := delta(func(t cpu.TimesStat) float64 { return t.System })
		idle := delta(func(t cpu.TimesStat) float64 { return t.Idle })
		nice := delta(func(t cpu.TimesStat) float64 { return t.Nice })
		iowait := delta(func(t cpu.TimesStat) float64 { return t.Iowait })
		steal := delta(func(t cpu.TimesStat) float64 { return t.Steal })

		sum := user + system + idle + nice + iowait + steal
		if sum > 0 {
			totalUser += (user / sum) * 100
			totalSystem += (system / sum) * 100
			totalIdle += (idle / sum) * 100
			totalNice += (nice / sum) * 100
			totalIOWait += (iowait / sum) * 100
			totalSteal += (steal / sum) * 100
		}
	}

	n := float64(len(times2))
	if n > 0 {
		s.User = totalUser / n
		s.System = totalSystem / n
		s.Idle = totalIdle / n
		s.Nice = totalNice / n
		s.IOWait = totalIOWait / n
		s.Steal = totalSteal / n
		s.Total = 100 - s.Idle
	}

	return &s, nil
}

// CollectHostInfo collects host information including uptime and load average.
func CollectHostInfo() (uptime uint64, loadAvg LoadAverage, err error) {
	h, err := host.Info()
	if err != nil {
		return 0, loadAvg, err
	}

	uptime = h.Uptime
	loadAvg = getLoadAverage()
	loadAvg.Runcount = int64(h.Procs)

	return uptime, loadAvg, nil
}

// getLoadAverage retrieves the system load average using platform-specific methods.
func getLoadAverage() LoadAverage {
	switch runtime.GOOS {
	case "darwin":
		return darwinLoadAverage()
	case "linux":
		return linuxLoadAverage()
	default:
		return LoadAverage{}
	}
}

// darwinLoadAverage reads macOS load average via sysctl.
func darwinLoadAverage() LoadAverage {
	var la LoadAverage
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	out, err := exec.CommandContext(ctx, "sysctl", "-n", "vm.loadavg").Output()
	if err != nil {
		return la
	}
	// Output: { 1.23 4.56 7.89 }
	trimmed := strings.TrimSpace(string(out))
	trimmed = strings.Trim(trimmed, "{} ")
	parts := strings.Fields(trimmed)
	if len(parts) >= 3 {
		if f, err := strconv.ParseFloat(parts[0], 64); err == nil {
			la.Load1 = f
		}
		if f, err := strconv.ParseFloat(parts[1], 64); err == nil {
			la.Load5 = f
		}
		if f, err := strconv.ParseFloat(parts[2], 64); err == nil {
			la.Load15 = f
		}
	}
	return la
}

// linuxLoadAverage reads Linux load average from /proc/loadavg.
func linuxLoadAverage() LoadAverage {
	var la LoadAverage
	data, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return la
	}
	parts := strings.Fields(string(data))
	if len(parts) >= 4 {
		if f, err := strconv.ParseFloat(parts[0], 64); err == nil {
			la.Load1 = f
		}
		if f, err := strconv.ParseFloat(parts[1], 64); err == nil {
			la.Load5 = f
		}
		if f, err := strconv.ParseFloat(parts[2], 64); err == nil {
			la.Load15 = f
		}
	}
	return la
}
