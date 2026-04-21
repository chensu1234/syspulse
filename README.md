# syspulse 📊

> System metrics collector and reporter — CPU, memory, disk, network, and load average in one glance.

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8.svg?logo=go&logoColor=white)](https://golang.org/)
[![Platform](https://img.shields.io/badge/Platform-macOS%20%7C%20Linux-ff69b4.svg)]()

`syspulse` is a fast, zero-dependency system metrics CLI that collects and displays CPU, memory, disk, network, and load average statistics. It runs on macOS and Linux, and outputs in human-readable text, JSON, or compact mode.

## ✨ Features

- 🚀 **Fast** — Uses `gopsutil` for efficient, cross-platform metric collection
- 📊 **Comprehensive** — CPU, memory, disk, network I/O, load average, uptime
- 🎨 **Color-coded output** — Terminal-friendly text mode with ANSI colors
- 📤 **Multiple formats** — `text`, `json`, `compact` output modes
- 🖥️ **Cross-platform** — macOS and Linux supported
- ⚙️ **Configurable** — YAML config file + CLI flag overrides
- 🔁 **Continuous mode** — Built-in watch/ticker mode with configurable interval

## 🏃 Quick Start

### Prerequisites

- Go 1.21 or later

### Install

```bash
# Clone and build
git clone https://github.com/chensu1234/syspulse.git
cd syspulse
go build -o bin/syspulse bin/syspulse.go

# Optional: install to PATH
sudo cp bin/syspulse /usr/local/bin/
```

### Usage

```bash
# Show all metrics once
./bin/syspulse

# Monitor continuously (default 5s interval)
./bin/syspulse -watch

# Monitor every 10 seconds
./bin/syspulse -watch -interval 10

# Output as JSON (great for piping to other tools)
./bin/syspulse -once -output json

# Compact single-line summary
./bin/syspulse -once -output compact

# Use a configuration file
./bin/syspulse -config config/syspulse.conf -watch
```

## ⚙️ Configuration

Create a `syspulse.conf` file (YAML format):

```yaml
# Refresh interval in seconds (continuous mode)
interval: 5

# Output format: text | json | compact
output: text

# Override auto-detected hostname (optional)
# hostname: "my-server-01"
```

CLI flags always take precedence over config file values.

## 📋 Command Line Options

| Flag | Description | Default |
|------|-------------|---------|
| `-config FILE` | Path to YAML configuration file | _(none)_ |
| `-interval SEC` | Refresh interval in seconds | `5` |
| `-output FORMAT` | Output format: `text`, `json`, `compact` | `text` |
| `-once` | Collect once and exit immediately | `false` |
| `-watch` | Continuous monitoring mode | auto-detect |
| `-help` | Display help message and exit | — |

## 📁 Project Structure

```
syspulse/
├── bin/
│   └── syspulse.go          # Main entry point
├── internal/
│   ├── collector/
│   │   └── collector.go     # Orchestrates metric collection
│   ├── formatter/
│   │   └── formatter.go     # Output formatters (text/json/compact)
│   └── metrics/
│       ├── snapshot.go     # Data structures
│       ├── cpu.go           # CPU & load average collection
│       ├── memory.go        # Memory stats collection
│       ├── disk.go          # Disk usage collection
│       ├── network.go       # Network I/O collection
│       ├── constants.go     # Shared constants
│       └── fallback.go      # Platform fallback helpers
├── config/
│   └── syspulse.conf        # Sample configuration file
├── var/                     # Variable data (reserved)
├── log/                     # Log directory (reserved)
│   └── .gitkeep
├── docs/                    # Documentation
├── go.mod
├── README.md
└── LICENSE
```

## 📊 Output Modes

### Text (default)

```
  syspulse  ●  my-macbook  ●  2026-04-21 09:00:00
────────────────────────────────────────────────────
  CPU
    Usage     23.5%  (user: 18.2%  sys: 5.1%  nice: 0.2%  iowait: 0.0%)
    Idle      76.5%  ● 76.5%
    Cores    10

  Memory
    Used     12.4 GB / 32.0 GB   (38.6%)
    Avail    19.6 GB
    Free     7.2 GB   Cached: 5.1 GB

  Disk
    /            234.5 GB / 500.0 GB   used 46.9%
    /Volumes/Work 89.2 GB / 1.0 TB     used 8.7%

  Network
    en0          rx 1.2 GB  tx 456.7 MB  [pkts: rx 1,234,567  tx 987,654]
    en1          rx 0 B  tx 0 B  [pkts: rx 0  tx 0]

  LoadAvg
    2.31 (1m)   1.85 (5m)   1.62 (15m)   procs: 412
    Uptime  5d 3h 22m
────────────────────────────────────────────────────
```

### JSON

```bash
syspulse -once -output json
```

```json
{
  "timestamp": "2026-04-21T09:00:00+08:00",
  "hostname": "my-macbook",
  "cpu": {
    "user_percent": 18.2,
    "system_percent": 5.1,
    "idle_percent": 76.5,
    "nice_percent": 0.2,
    "iowait_percent": 0.0,
    "steal_percent": 0.0,
    "total_percent": 23.5,
    "cores": 10
  },
  "memory": {
    "total_bytes": 34359738368,
    "used_bytes": 13256624128,
    "available_bytes": 21103114240,
    "used_percent": 38.6
  },
  ...
}
```

### Compact

```bash
syspulse -once -output compact
```

```
[09:00:00] CPU 23.5% | MEM 38.6% | DISK 46.9% | Load 2.31
```

## 🛠️ Development

```bash
# Run directly with go run
go run bin/syspulse.go -watch

# Build binary
go build -o bin/syspulse bin/syspulse.go

# Run tests
go test ./...

# Format code
go fmt ./...

# Vet code
go vet ./...
```

## 📝 CHANGELOG

### v1.0.0 (2026-04-21)

- Initial release
- CPU, memory, disk, network, load average metrics
- Three output formats: text, JSON, compact
- Continuous monitoring (watch) mode
- YAML configuration file support
- Cross-platform: macOS and Linux

## 📄 License

MIT License - see [LICENSE](LICENSE) file.

## 👤 Author

Chen Su

## 🤝 Contributing

Contributions are welcome! Please open an issue first for major changes.
