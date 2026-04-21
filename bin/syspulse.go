// syspulse - System metrics collector and reporter
// Collects CPU, memory, disk, and network metrics; outputs in multiple formats.
//
// Author: Chen Su
// License: MIT
package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/chensu1234/syspulse/internal/collector"
	"github.com/chensu1234/syspulse/internal/formatter"
	"github.com/chensu1234/syspulse/internal/metrics"
)

var (
	version    = "1.0.0"
	configFile = flag.String("config", "", "Path to configuration file")
	interval   = flag.Int("interval", 5, "Refresh interval in seconds (continuous mode)")
	output     = flag.String("output", "text", "Output format: text, json, compact")
	once       = flag.Bool("once", false, "Collect and output metrics once, then exit")
	watch      = flag.Bool("watch", false, "Continuously monitor and display metrics")
	help       = flag.Bool("help", false, "Show this help message")
)

func main() {
	flag.Parse()

	if *help {
		showHelp()
		os.Exit(0)
	}

	// Load configuration
	cfg := collector.DefaultConfig()
	if *configFile != "" {
		if err := cfg.Load(*configFile); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to load config %s: %v\n", *configFile, err)
			os.Exit(1)
		}
	}

	// Override CLI flags over config
	if *interval != 5 {
		cfg.Interval = *interval
	}
	if *output != "text" {
		cfg.Output = *output
	}

	// Determine run mode
	runOnce := *once || (!*watch && *interval == 0)
	continuous := *watch || (!runOnce && *interval > 0)
	_ = continuous // reserved for future use

	coll := collector.New(cfg)
	if err := coll.Init(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize collector: %v\n", err)
		os.Exit(1)
	}
	defer coll.Close()

	// Handle interrupt signals gracefully
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// If using config-based interval for continuous mode, apply it
	if !*watch && !*once && *interval == 5 && cfg.Interval > 0 {
		continuous = true
		*interval = cfg.Interval
	}

	if runOnce {
		snapshot, err := coll.CollectAll()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Collection error: %v\n", err)
			os.Exit(1)
		}
		printOutput(snapshot, cfg.Output)
		return
	}

	// Continuous monitoring loop
	ticker := time.NewTicker(time.Duration(*interval) * time.Second)
	defer ticker.Stop()

	// Collect initial snapshot immediately
	current, err := coll.CollectAll()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Collection error: %v\n", err)
		os.Exit(1)
	}
	printOutput(current, cfg.Output)

	for {
		select {
		case <-sigChan:
			fmt.Println("\nReceived interrupt, exiting...")
			return
		case <-ticker.C:
			current, err = coll.CollectAll()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Collection error: %v\n", err)
				continue
			}
			printOutput(current, cfg.Output)
		}
	}
}

func printOutput(snapshot *metrics.Snapshot, outputFormat string) {
	switch outputFormat {
	case "json":
		formatter.OutputJSON(snapshot, os.Stdout)
	case "compact":
		formatter.OutputCompact(snapshot, os.Stdout)
	default:
		formatter.OutputText(snapshot, os.Stdout)
	}
	os.Stdout.Sync()
}

func showHelp() {
	fmt.Printf(`syspulse v%s - System Metrics Collector & Reporter

Usage: syspulse [options]

Options:
  -config FILE     Path to configuration file (YAML)
  -interval SEC    Refresh interval in seconds (default: 5)
  -output FORMAT   Output format: text, json, compact (default: text)
  -once            Collect once and exit (default: false)
  -watch           Continuous monitoring mode (default: auto-detect)
  -help            Show this help message

Examples:
  syspulse                       # Show metrics once
  syspulse -watch                # Monitor continuously (5s interval)
  syspulse -interval 10 -watch  # Monitor every 10 seconds
  syspulse -output json         # Output in JSON format
  syspulse -config syspulse.conf # Use configuration file

Report bugs to: https://github.com/chensu1234/syspulse
`, version)
}
