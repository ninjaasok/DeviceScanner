# DeviceScanner

Native Linux hardware scanner for tech resale workflows. Built with Go and Fyne.

## Features

- **System Info**: Manufacturer, model, SKU, serial number
- **CPU Details**: Name, architecture, cores, threads, clock speeds
- **RAM Details**: Capacity, type, speed, slot usage, form factor
- **Storage Details**: Drive type, capacity, model, S.M.A.R.T. health status
- **GPU Details**: Dedicated/integrated GPU, VRAM, display resolution, refresh rate

## Quick Start

```bash
# Build
make build

# Run
./devicescanner

# Run in CLI mode
./devicescanner --cli

# Run tests
make test
```

## Prerequisites

- Go 1.24+
- build-essential
- libgl1-mesa-dev
- libx11-dev
- smartmontools (optional for S.M.A.R.T. data)

## Project Structure

```
DeviceScanner/
├── cmd/devicescanner/     # Entry point
├── internal/
│   ├── model/            # Domain data structures
│   ├── hal/              # Hardware abstraction layer
│   │   ├── collector.go  # HAL interface
│   │   └── linux/        # Linux implementation
│   ├── scanner/          # Scan orchestration
│   ├── cli/              # CLI presenter
│   ├── gui/              # Fyne GUI
│   └── serializer/       # JSON serialization
├── Makefile
└── go.mod
```

## Architecture

DeviceScanner uses a Hardware Abstraction Layer (HAL) pattern:
- `internal/model` defines pure data structs for all hardware categories
- `internal/hal` defines the `HardwareCollector` interface
- Platform-specific implementations (`linux`, `windows`) implement the interface
- Presenters (CLI, GUI) consume the model types without knowing the data source

This architecture enables clean Windows implementation without refactoring Linux code.