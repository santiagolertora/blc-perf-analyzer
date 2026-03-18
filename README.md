# BLC Perf Analyzer

<div align="center">

![License](https://img.shields.io/badge/license-MIT-blue.svg)
![Go Version](https://img.shields.io/badge/go-%3E%3D1.19-00ADD8.svg)
![Platform](https://img.shields.io/badge/platform-Linux-lightgrey.svg)

**Enterprise-grade CPU performance analysis tool for Linux systems**

Automated capture and analysis of CPU traces using `perf`, with interactive visualizations and pattern detection.

[Features](#features) • [Installation](#installation) • [Usage](#usage) • [Examples](#examples) • [Documentation](#documentation)

</div>

---

## Overview

BLC Perf Analyzer is an open-source tool written in Go that automates the complex workflow of CPU performance profiling on Linux systems. It wraps the powerful `perf` tool and provides intelligent analysis, classification, and visualization of performance data.

### When to Use It

- **Production Issues**: Troubleshooting high CPU usage in production or staging environments
- **Database Tuning**: Performance analysis of databases (MariaDB, PostgreSQL, MySQL)
- **Bottleneck Detection**: Quickly identifying userland vs. kernel bottlenecks
- **Performance Reports**: Generating flamegraphs and heatmaps for visualization
- **Real-time Analysis**: Understanding process behavior under load without manual perf scripting

### Target Users

- Site Reliability Engineers (SREs)
- Database Administrators (DBAs)
- Performance Engineers
- DevOps Teams
- System Administrators
- Anyone needing deep insights into Linux process performance

---

## Features

### Core Capabilities

- **Automatic System Detection**: Detects OS distribution and installs `perf` if needed
- **Permission Management**: Verifies and guides on required kernel permissions
- **Flexible Targeting**: Analyze by process name or PID
- **Configurable Duration**: Capture from seconds to hours
- **Organized Output**: Timestamped directories with all analysis artifacts

### Advanced Analysis

- **Flamegraph Generation**: Interactive SVG flamegraphs using Brendan Gregg's scripts
- **Temporal Heatmaps**: See CPU usage patterns evolve over time
- **Automatic Classification**: Categorizes functions as kernel/userland/libc/pthread/mysql
- **Pattern Detection**: Identifies lock contention, syscall storms, and CPU spikes
- **Interactive Visualizations**: HTML-based heatmaps with Plotly.js
- **Statistical Analysis**: Top functions, time distribution, thread activity

### Output Formats

- **JSON**: Machine-readable data for integration with other tools
- **Text**: Human-readable summaries and reports
- **SVG**: Interactive flamegraphs
- **HTML**: Interactive temporal heatmaps with multiple views

---

## Screenshots

### Interactive Temporal Heatmap

![CPU Performance Heatmap](docs/images/heatmap-function-activity.png)

The heatmap shows function activity over time with:
- Color-coded intensity (hot functions = brighter)
- Multiple analysis views (functions, threads, kernel/userland)
- Interactive zoom and filtering
- Automatic pattern detection

**[See more examples and detailed analysis →](docs/EXAMPLES.md)**

---

## Installation

### Option 1: Download Pre-compiled Binary (Recommended)

**Linux (amd64):**
```bash
wget https://github.com/santiagolertora/blc-perf-analyzer/releases/latest/download/blc-perf-analyzer-linux-amd64
chmod +x blc-perf-analyzer-linux-amd64
sudo mv blc-perf-analyzer-linux-amd64 /usr/local/bin/blc-perf-analyzer
```

**Linux (arm64):**
```bash
wget https://github.com/santiagolertora/blc-perf-analyzer/releases/latest/download/blc-perf-analyzer-linux-arm64
chmod +x blc-perf-analyzer-linux-arm64
sudo mv blc-perf-analyzer-linux-arm64 /usr/local/bin/blc-perf-analyzer
```

**Verify installation:**
```bash
blc-perf-analyzer --help
```

### Option 2: Build from Source

**Prerequisites:**
- OS: Linux (any distribution)
- Go: 1.19 or higher

```bash
# Clone the repository
git clone https://github.com/santiagolertora/blc-perf-analyzer.git
cd blc-perf-analyzer

# Build
make build

# Install to system
sudo make install
```

### Option 3: Go Install

```bash
go install github.com/santiagolertora/blc-perf-analyzer/cmd/blc-perf-analyzer@latest
```

**Note:** Root/sudo is required for perf capture operations.

---

## Usage

### Basic Syntax

```bash
blc-perf-analyzer [command] [flags]
```

### Commands

- `blc-perf-analyzer` - Capture and analyze CPU profile
- `blc-perf-analyzer compare <before> <after>` - Compare two profiling runs
- `blc-perf-analyzer doctor` - Check system configuration and permissions

### Flags

#### Target Selection
| Flag | Short | Type | Default | Description |
|------|-------|------|---------|-------------|
| `--process` | `-p` | string | - | Process name to analyze (e.g., 'mariadbd') |
| `--pid` | - | int | - | Process ID to analyze |

#### Timing Control
| Flag | Short | Type | Default | Description |
|------|-------|------|---------|-------------|
| `--duration` | `-d` | int | 30 | Capture duration in seconds |
| `--profile-window` | - | int | - | Alternative to --duration for clarity |
| `--delay-start` | - | int | 0 | Wait N seconds before capture (excludes warm-up) |

#### Output Control
| Flag | Short | Type | Default | Description |
|------|-------|------|---------|-------------|
| `--output-dir` | - | string | auto | Output directory path |
| `--quiet` | `-q` | bool | false | Minimal output, prints only result path |

#### Analysis Options
| Flag | Short | Type | Default | Description |
|------|-------|------|---------|-------------|
| `--generate-flamegraph` | - | bool | false | Generate flamegraph visualization |
| `--generate-heatmap` | - | bool | false | Generate temporal heatmap |
| `--heatmap-window-size` | - | float | 1.0 | Time window size for heatmap (seconds) |

---

## Examples

### Quick Start

**Basic CPU profiling:**
```bash
sudo blc-perf-analyzer --process mariadbd --duration 30
```

**With flamegraph:**
```bash
sudo blc-perf-analyzer --process nginx --duration 60 --generate-flamegraph
```

**Full analysis with temporal heatmap:**
```bash
sudo blc-perf-analyzer --pid 1234 --duration 120 --generate-heatmap --generate-flamegraph
```

### Benchmark Integration

**Exclude warm-up period (30s delay):**
```bash
sudo blc-perf-analyzer \
  --process mariadbd \
  --delay-start 30 \
  --profile-window 60 \
  --generate-flamegraph
```

**Automated testing (quiet mode):**
```bash
RESULT_DIR=$(sudo blc-perf-analyzer \
  --process myapp \
  --delay-start 10 \
  --profile-window 30 \
  --generate-heatmap \
  --quiet)
echo "Results saved to: $RESULT_DIR"
```

**Custom output directory:**
```bash
sudo blc-perf-analyzer \
  --process postgres \
  --duration 60 \
  --output-dir /var/log/perf-analysis/run-001 \
  --generate-flamegraph
```

### Real-World Results

**Tested in production environments:**
- **MariaDB**: 740,652 samples captured, 3 anomalies detected
- **ScyllaDB**: 22,725 samples captured, kernel/userland distribution analyzed
- **Demo workload**: 951,087 samples captured, 5 distinct patterns identified

**Output includes:**
- Interactive HTML heatmaps (see screenshots above)
- SVG flamegraphs
- JSON data for integration
- Text summaries with recommendations

**[See detailed examples with screenshots →](docs/EXAMPLES.md)**

---

## Understanding the Output

### Summary Text (`summary.txt`)

```
Performance Analysis Summary
==========================

Process: mariadbd (PID: 12345)
Duration: 60 seconds
Total Samples: 45234

Time Distribution:
- Userland: 65.3%
- Kernel: 32.1%
- Unknown: 2.6%

Top Functions:
1. pthread_mutex_lock (15.2%)
2. _int_malloc (8.7%)
3. do_syscall_64 (7.3%)
...
```

### Patterns JSON (`patterns.json`)

Automatically detects:
- **Lock Contention**: High mutex/futex activity
- **Syscall Storms**: Excessive kernel time
- **CPU Spikes**: Sudden increases in activity
- **Anomalies**: Unusual patterns with severity levels

```json
{
  "lock_contention_windows": [12, 15, 18],
  "high_syscall_windows": [8, 22],
  "cpu_spikes": [25],
  "anomalies": [
    {
      "window_index": 12,
      "type": "lock_contention",
      "description": "High lock contention detected: 67% of samples",
      "severity": "high",
      "value": 67.3
    }
  ]
}
```

### Interactive Heatmap

The HTML heatmap includes:
- **Function Activity**: Top 30 functions over time
- **Kernel vs Userland**: Distribution timeline
- **Thread Activity**: Per-thread CPU usage
- **Sample Distribution**: Activity intensity per window
- **Anomaly Highlights**: Visual indicators of detected issues

---

## 🔧 Advanced Configuration

### Adjusting Kernel Permissions

If you encounter permission errors:

```bash
# Check current settings
cat /proc/sys/kernel/perf_event_paranoid
cat /proc/sys/kernel/kptr_restrict

# Temporarily allow profiling (requires root)
sudo sysctl -w kernel.perf_event_paranoid=-1
sudo sysctl -w kernel.kptr_restrict=0

# Permanently (add to /etc/sysctl.conf)
kernel.perf_event_paranoid=-1
kernel.kptr_restrict=0
```

### Custom Perf Events

For advanced users who want to modify perf parameters, edit:
```
internal/capture/capture.go
```

---

## 🏗️ Architecture

```
blc-perf-analyzer/
├── cmd/blc-perf-analyzer/     # Main entry point
│   └── main.go
├── internal/
│   ├── analysis/              # Report generation
│   │   └── analyzer.go
│   ├── capture/               # Perf execution
│   │   └── capture.go
│   ├── detector/              # System detection
│   │   └── detector.go
│   ├── heatmap/               # Heatmap generation
│   │   ├── generator.go
│   │   └── generator_test.go
│   ├── parser/                # Perf script parser
│   │   ├── perfscript.go
│   │   └── perfscript_test.go
│   └── process/               # Process utilities
│       └── process.go
├── go.mod
├── go.sum
├── README.md
├── CHANGELOG.md
└── LICENSE
```

---

## 🧪 Testing

Run the test suite:

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run with verbose output
go test -v ./...

# Run benchmarks
go test -bench=. ./internal/parser
go test -bench=. ./internal/heatmap
```

---

## Contributing

Contributions are welcome! Please follow these guidelines:

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Write tests for new functionality
4. Ensure all tests pass (`go test ./...`)
5. Commit with clear messages
6. Push to your fork
7. Open a Pull Request

### Code Standards

- Follow Go conventions and idioms
- Add tests for all new features
- Update documentation
- No hardcoded values - use configuration
- Enterprise-grade quality only

---

## Known Issues & Roadmap

### Known Issues

- Linux-only (no macOS/Windows support)
- Large captures (>1GB) may be slow to parse

### Roadmap

#### Completed (Phase 1)
- [x] Delayed profiling with warm-up exclusion
- [x] Compare mode for regression detection
- [x] Non-root execution with CAP_PERFMON
- [x] Enhanced symbol resolution guidance
- [x] Structured exit codes for automation

#### Planned
- Database-specific profiles (MariaDB, PostgreSQL, MySQL, ScyllaDB)
- Container/Docker awareness
- Monitoring integration (Prometheus/Grafana)
- Advanced trigger mechanisms

---

## Author

**Santiago Lertora**

- Website: [santiagolertora.com](https://www.santiagolertora.com)
- Email: [santiagolertora@gmail.com](mailto:santiagolertora@gmail.com)
- GitHub: [@santiagolertora](https://github.com/santiagolertora)

---

## Acknowledgments

- [Brendan Gregg](http://www.brendangregg.com/) for FlameGraph scripts and performance methodology
- The Linux `perf` development team
- The Go community

## Additional Resources

- [Linux perf Wiki](https://perf.wiki.kernel.org/)
- [Brendan Gregg's Blog](http://www.brendangregg.com/blog/)
- [FlameGraph Repository](https://github.com/brendangregg/FlameGraph)

---

## Support This Project

If you find this tool useful, consider supporting its development:

### GitHub Sponsors
[Sponsor on GitHub](https://github.com/sponsors/santiagolertora)

### Cryptocurrency

- **Bitcoin (BTC):** `bc1q0hxzrpryty3y8rjz79qad7t4wddhljqevgs242`
- **Ethereum (ETH):** `0x4C8B03bB1AE1924Ab0c68fe91efe0353295140A5`
- **Solana (SOL):** `6aSFvGDtLnFijEprzJCjvXJXCk6D6Mwy7i9pfLMATBwv`

Your support helps maintain and improve this tool. Thank you! 🙏

---

## License

This project is licensed under the Apache License 2.0 - see the [LICENSE](LICENSE) file for details.

Copyright 2024-2026 Santiago Lertora

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.

---

<div align="center">

**Star this repo if you find it useful**

[Report Bug](https://github.com/santiagolertora/blc-perf-analyzer/issues) • [Request Feature](https://github.com/santiagolertora/blc-perf-analyzer/issues)

</div>
