# DeviceScanner

A Linux hardware scanner CLI that collects real-world hardware information for tech resale workflows. Built in pure Go with no external binary dependencies.

## What It Does

DeviceScanner reads hardware details directly from the Linux kernel (`/sys`, `/dev`, `ioctl`) and presents them the way buyers understand them — not the way the kernel reports them.

```
═══════════════════════════════════════════════════════════
                     DEVICE SCAN REPORT                    
═══════════════════════════════════════════════════════════

  Manufacturer:        HP
  Model:               EliteBook 850 G5
  Serial Number:       5CG8111BQF
  Chassis Type:        Laptop

  Name:                Intel(R) Core(TM) i7-8550U CPU @ 1.80GHz
  Cores:               4
  Threads:             8

  Total Capacity:      16 GB
  Type:                DDR4
  Slots:               2 used / 2 total

  Model:             KXG50ZNV256G TOSHIBA
  Type:              NVMe
  Capacity:          256 GB
  Serial Number:     18FB36MTK5VS
  Health Score:      5/5 (Excellent)

  Card 1: Intel Corporation UHD Graphics 620
  Max Resolution:    1920x1080

  Design Capacity:   4.6 Wh
  Cycle Count:       2
  Health Score:      4/5 (Good)

  Ethernet:          1 Gbps
  WiFi:              Wi-Fi 5 (2.4/5 GHz)
  Bluetooth:         Bluetooth 4.2
```

## Features

| Category | Details |
|---|---|
| **System** | Manufacturer, model, serial number, chassis type, BIOS |
| **CPU** | Name, architecture, cores/threads, base/turbo clock |
| **Memory** | Capacity (8+8=16 GB), type, speed, slot usage, per-module details |
| **Storage** | Model, type (NVMe/SSD/HDD), capacity, serial number, health score, SMART status |
| **GPU** | Vendor, model, integrated/dedicated, VRAM, max display resolution |
| **Battery** | Design capacity, cycle count, health score |
| **Network** | Ethernet speed, WiFi standard + bands, Bluetooth version, WWAN generation |

### Health Scores (1–5)

Both storage drives and batteries get a 1–5 health score:

| Score | Label | Storage Criteria | Battery Criteria |
|---|---|---|---|
| 5 | Excellent | No warnings, <50% life used | >90% capacity, <100 cycles |
| 4 | Good | Minor wear, 50–75% life used | 75–90% capacity, 100–300 cycles |
| 3 | Fair | Moderate wear, 75–90% life used | 60–75% capacity, 300–500 cycles |
| 2 | Poor | Heavy wear or media errors | 40–60% capacity, 500–1000 cycles |
| 1 | Failing | Critical warnings or >90% life used | <40% capacity, >1000 cycles |

## Versioning

DeviceScanner uses **CalVer** (calendar versioning): `YYYY.MM.DD`

| Version | Date | Description |
|---|---|---|
| 2026.05.22 | 2026-05-22 | Initial release — full hardware scan with health scores |

Check your version:

```bash
./devicescanner --version
# DeviceScanner 2026.05.22 (commit: abc1234, built: 2026-05-22T12:00:00Z)
```

## Installation

### Download Pre-built Binary (Linux)

1. Go to [Releases](https://github.com/ninjaasok/DeviceScanner/releases)
2. Download the latest `devicescanner-linux-amd64` binary
3. Make it executable and run:

```bash
chmod +x devicescanner-linux-amd64
sudo ./devicescanner-linux-amd64 --cli
```

### Build from Source

**Prerequisites:** [Go 1.26+](https://go.dev/dl/)

```bash
# Clone the repository
git clone https://github.com/ninjaasok/DeviceScanner.git
cd DeviceScanner

# Build (version is auto-detected from current date)
make build

# Or build with a specific version
make build VERSION=2026.05.22

# Run
sudo ./devicescanner --cli
```

### Other Make Targets

```bash
make run          # Build and run in one step
make test         # Run all tests
make lint         # Run linter
make clean        # Remove built binary
```

## Usage

```bash
# Full hardware scan (human-readable)
sudo ./devicescanner --cli

# Full hardware scan (JSON)
sudo ./devicescanner --json

# Print version
./devicescanner --version
```

**Note:** `sudo` is required to access serial numbers, SMART health data, and some DMI fields. Without sudo, the scanner still works but shows "permission denied" for protected fields.

## Requirements

- **Linux** (uses `/sys`, `/dev`, `ioctl` — no external binaries needed)
- **Root/sudo** — required for serial numbers, SMART data, and some DMI fields. Without sudo, the scanner still works but shows "permission denied" for protected fields.

### No External Dependencies

DeviceScanner does **not** require `smartctl`, `dmidecode`, `lshw`, or any other external tool. All data collection is done in pure Go:

| Data Source | Method |
|---|---|
| System info | `ghw` library + `/sys/class/dmi/id/` |
| CPU | `ghw` + `/sys/devices/system/cpu/` |
| Memory | `ghw` + `dmidecode` fallback |
| Storage | `ghw` + `smart.go` library (pure Go NVMe/SATA/SCSI) |
| GPU | `ghw` + `/sys/class/drm/` |
| Battery | `/sys/class/power_supply/` |
| Network (Ethernet) | `/sys/class/net/` + `ethtool` ioctls |
| Network (WiFi) | `/sys/class/net/` + `iw` |
| Network (Bluetooth) | `/sys/class/bluetooth/` + `hciconfig` |

## Project Structure

```
DeviceScanner/
├── cmd/devicescanner/          # CLI entry point (--cli / --json)
├── internal/
│   ├── model/                  # Domain data structures
│   │   ├── common.go           # ByteSize, Field[T], status types
│   │   ├── system.go           # SystemInfo, SystemReport
│   │   ├── cpu.go              # CPUInfo
│   │   ├── memory.go           # MemoryInfo, MemoryModule
│   │   ├── storage.go          # StorageInfo, DiskInfo, health score
│   │   ├── gpu.go              # GPUInfo, DisplayInfo
│   │   ├── battery.go          # BatteryInfo, BatteryDevice, health score
│   │   └── network.go          # NetworkInfo, NetworkDevice, standards
│   ├── hal/
│   │   ├── collector.go        # HardwareCollector interface
│   │   └── linux/              # Linux HAL implementation
│   │       ├── collector.go    # LinuxCollector, timeout handling
│   │       ├── system.go       # System info + serial number chain
│   │       ├── cpu.go          # CPU + /sys cpufreq fallback
│   │       ├── memory.go       # Memory + dmidecode fallback
│   │       ├── storage.go      # Storage + virtual disk filter
│   │       ├── smart.go        # Pure Go SMART via smart.go library
│   │       ├── gpu.go          # GPU + vendor VRAM detection
│   │       ├── display.go      # Display via /sys/class/drm, xrandr, wlr-randr
│   │       ├── battery.go      # Battery via /sys/class/power_supply
│   │       └── network.go      # Network + standard detection
│   ├── scanner/                # Scan orchestration, error aggregation
│   └── cli/                    # Terminal output formatting
├── go.mod
└── Makefile
```

## Architecture

DeviceScanner uses a **Hardware Abstraction Layer (HAL)** pattern:

1. **`internal/model`** — Pure data structs with `Field[T]` for graceful degradation
2. **`internal/hal`** — `HardwareCollector` interface (7 collection methods)
3. **Platform implementations** — `internal/hal/linux/` implements the interface
4. **Presenters** — CLI and JSON consumers that don't know the data source

The `Field[T]` type handles the reality that hardware data is often unavailable:

```go
type Field[T any] struct {
    Value  T
    Status AvailabilityStatus  // Available | Unavailable | PermissionDenied
}
```

This enables the CLI to show helpful messages like "(run with sudo)" instead of silently hiding data.

## Graceful Degradation

Without sudo, DeviceScanner still provides useful output — serial numbers and SMART data show "permission denied" hints, while all publicly readable data (CPU, memory capacity, GPU, battery, network) works fine.

## License

MIT
