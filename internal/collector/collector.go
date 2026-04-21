// Package collector orchestrates metric collection for syspulse.
package collector

import (
	"fmt"
	"os"
	"time"

	"github.com/chensu1234/syspulse/internal/metrics"
	"gopkg.in/yaml.v3"
)

// Config holds syspulse configuration options.
type Config struct {
	Interval int    `yaml:"interval"` // Refresh interval in seconds
	Output   string `yaml:"output"`    // Output format: text, json, compact
	Hostname string `yaml:"hostname"` // Override hostname (optional)
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		Interval: 5,
		Output:   "text",
	}
}

// Load reads a YAML configuration file and populates the Config.
func (c *Config) Load(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read config: %w", err)
	}
	if err := yaml.Unmarshal(data, c); err != nil {
		return fmt.Errorf("parse YAML: %w", err)
	}
	return nil
}

// Collector is the main metrics collection engine.
type Collector struct {
	config *Config
}

// New creates a new Collector with the given configuration.
func New(cfg *Config) *Collector {
	return &Collector{config: cfg}
}

// Init prepares the collector for use. Currently a no-op but allows for future setup.
func (c *Collector) Init() error {
	return nil
}

// Close cleans up collector resources.
func (c *Collector) Close() error {
	return nil
}

// CollectAll gathers all system metrics and returns a single snapshot.
func (c *Collector) CollectAll() (*metrics.Snapshot, error) {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}
	if c.config.Hostname != "" {
		hostname = c.config.Hostname
	}

	uptime, loadAvg, err := metrics.CollectHostInfo()
	if err != nil {
		uptime = 0
	}

	cpu, err := metrics.CollectCPU()
	if err != nil {
		return nil, fmt.Errorf("collect CPU: %w", err)
	}

	mem, err := metrics.CollectMemory()
	if err != nil {
		return nil, fmt.Errorf("collect memory: %w", err)
	}

	disks, err := metrics.CollectDisks()
	if err != nil {
		// Disk collection errors are non-fatal; return empty slice
		disks = []metrics.DiskStats{}
	}

	networks, err := metrics.CollectNetworks()
	if err != nil {
		networks = []metrics.NetworkStats{}
	}

	return &metrics.Snapshot{
		Timestamp: time.Now(),
		Hostname:  hostname,
		LoadAvg:   loadAvg,
		Uptime:    int64(uptime),
		CPU:       *cpu,
		Memory:    *mem,
		Disks:     disks,
		Networks:  networks,
	}, nil
}
