// Package formatter provides output formatting for syspulse metrics.
// Supports text (human-readable), JSON, and compact output modes.
package formatter

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/chensu1234/syspulse/internal/metrics"
)

// OutputText prints a human-readable text report of the system metrics.
func OutputText(snap *metrics.Snapshot, w io.Writer) {
	fmt.Fprintln(w, "")
	fmt.Fprintf(w, "  syspulse  ●  %s  ●  %s\n",
		snap.Hostname, snap.Timestamp.Format("2006-01-02 15:04:05"))
	fmt.Fprintln(w, strings.Repeat("─", 56))

	// ── CPU ──────────────────────────────────────────────────
	fmt.Fprintln(w, "  CPU")
	cpu := snap.CPU
	idleColor := colorForPercent(cpu.Idle)
	fmt.Fprintf(w, "    Usage    %6.1f%%  (user: %.1f%%  sys: %.1f%%  nice: %.1f%%  iowait: %.1f%%)\n",
		cpu.Total, cpu.User, cpu.System, cpu.Nice, cpu.IOWait)
	fmt.Fprintf(w, "    Idle     %6.1f%%  %s●%s %.1f%%\n",
		cpu.Idle, idleColor, "\033[0m", cpu.Idle)
	fmt.Fprintf(w, "    Cores    %d\n", cpu.Cores)

	// ── Memory ───────────────────────────────────────────────
	fmt.Fprintln(w, "  Memory")
	mem := snap.Memory
	fmt.Fprintf(w, "    Used     %s / %s   (%.1f%%)\n",
		formatBytes(mem.Used), formatBytes(mem.Total), mem.UsedPercent)
	fmt.Fprintf(w, "    Avail    %s\n", formatBytes(mem.Available))
	fmt.Fprintf(w, "    Free     %s   Cached: %s\n",
		formatBytes(mem.Free), formatBytes(mem.Cached))

	// ── Disk ─────────────────────────────────────────────────
	if len(snap.Disks) > 0 {
		fmt.Fprintln(w, "  Disk")
		for _, d := range snap.Disks {
			fmt.Fprintf(w, "    %-12s %s / %s   used %.1f%%\n",
				d.MountPoint, formatBytes(d.Used), formatBytes(d.Total), d.UsedPercent)
		}
	}

	// ── Network ─────────────────────────────────────────────
	if len(snap.Networks) > 0 {
		fmt.Fprintln(w, "  Network")
		for _, n := range snap.Networks {
			fmt.Fprintf(w, "    %-8s  rx %s  tx %s  [pkts: rx %d  tx %d]\n",
				n.Name, formatBytes(n.RxBytes), formatBytes(n.TxBytes),
				n.RxPackets, n.TxPackets)
		}
	}

	// ── Load & Uptime ────────────────────────────────────────
	fmt.Fprintln(w, "  LoadAvg")
	la := snap.LoadAvg
	fmt.Fprintf(w, "    %.2f (1m)   %.2f (5m)   %.2f (15m)   procs: %d\n",
		la.Load1, la.Load5, la.Load15, la.Runcount)
	fmt.Fprintf(w, "    Uptime  %s\n", formatDuration(time.Duration(snap.Uptime)*time.Second))

	fmt.Fprintln(w, strings.Repeat("─", 56))
}

// OutputJSON prints the metrics snapshot as JSON.
func OutputJSON(snap *metrics.Snapshot, w io.Writer) {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(snap); err != nil {
		fmt.Fprintf(w, `{"error": "failed to encode JSON: %v"}`, err)
	}
}

// OutputCompact prints a compact single-line summary of the system metrics.
func OutputCompact(snap *metrics.Snapshot, w io.Writer) {
	mem := snap.Memory
	disk := snap.Disks
	if len(disk) > 0 {
		fmt.Fprintf(w, "[%s] CPU %.1f%% | MEM %.1f%% | DISK %.1f%% | Load %.2f\n",
			snap.Timestamp.Format("15:04:05"),
			snap.CPU.Total,
			mem.UsedPercent,
			disk[0].UsedPercent,
			snap.LoadAvg.Load1,
		)
	} else {
		fmt.Fprintf(w, "[%s] CPU %.1f%% | MEM %.1f%% | Load %.2f\n",
			snap.Timestamp.Format("15:04:05"),
			snap.CPU.Total,
			mem.UsedPercent,
			snap.LoadAvg.Load1,
		)
	}
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

// formatBytes converts a byte count into a human-readable string (KB, MB, GB, TB).
func formatBytes(n uint64) string {
	const unit = 1024.0
	units := []string{"B", "KB", "MB", "GB", "TB", "PB"}

	if n < uint64(unit) {
		return fmt.Sprintf("%d B", n)
	}

	// Count how many times we can divide by 1024 before result < unit
	exp := 0
	f := float64(n)
	for f >= unit {
		f /= unit
		exp++
	}

	return fmt.Sprintf("%.1f%s", f, units[exp])
}

// formatDuration formats a time.Duration as a readable uptime string.
func formatDuration(d time.Duration) string {
	days := int(d.Hours() / 24)
	hours := int(d.Hours()) % 24
	mins := int(d.Minutes()) % 60
	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm", days, hours, mins)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, mins)
	}
	return fmt.Sprintf("%dm", mins)
}

// colorForPercent returns an ANSI color code for the given idle percentage.
// High idle (low usage) → green; low idle → red.
func colorForPercent(idle float64) string {
	switch {
	case idle >= 80:
		return "\033[0;32m" // green
	case idle >= 50:
		return "\033[0;33m" // yellow
	default:
		return "\033[0;31m" // red
	}
}
