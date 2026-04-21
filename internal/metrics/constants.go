package metrics

import "time"

// CPU_INTERVAL is the duration used for interval-based CPU percentage calculation.
// gopsutil's Percent() with interval > 0 measures delta over that period.
const CPU_INTERVAL = 100 * time.Millisecond
