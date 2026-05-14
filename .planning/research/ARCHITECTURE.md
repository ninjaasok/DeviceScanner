# Architecture Patterns

**Domain:** Native Linux hardware scanner (Go/Fyne)
**Researched:** 2026-05-14

## Recommended Architecture

**Layered architecture with Hardware Abstraction Layer (HAL) boundary.** The app is structured as three horizontal layers — Data Collection (HAL), Domain/Service, and Presentation — with strict dependency rules: Presentation never touches HAL directly, and HAL never knows about Presentation. Domain models are the shared contract between all layers.

```
┌─────────────────────────────────────────────────────────┐
│  cmd/devicescanner  (entry point, flag parsing)         │
├─────────────────────────────────────────────────────────┤
│  Presentation Layer                                      │
│  ┌──────────────┐  ┌──────────────┐  ┌───────────────┐ │
│  │  CLI Presenter│  │ GUI (Fyne)   │  │JSON Serializer│ │
│  │  (terminal)   │  │ (tabbed)     │  │ (structured)  │ │
│  └──────┬───────┘  └──────┬───────┘  └──────┬────────┘ │
├─────────┼─────────────────┼─────────────────┼───────────┤
│         │     Domain/Service Layer          │           │
│  ┌──────┴─────────────────┴─────────────────┴────────┐  │
│  │  Scanner Service (orchestrates scan, builds report)│  │
│  └──────────────────────┬────────────────────────────┘  │
│  ┌──────────────────────┴────────────────────────────┐  │
│  │  Domain Models (SystemReport, CPUInfo, RAMInfo...) │  │
│  └───────────────────────────────────────────────────┘  │
├─────────────────────────────────────────────────────────┤
│  HAL Layer (interface boundary)                          │
│  ┌───────────────────────────────────────────────────┐  │
│  │  hal.HardwareCollector (Go interface)              │  │
│  │  - CollectCPU() → model.CPUInfo                    │  │
│  │  - CollectMemory() → model.MemoryInfo              │  │
│  │  - CollectStorage() → model.StorageInfo             │  │
│  │  - CollectGPU() → model.GPUInfo                    │  │
│  │  - CollectSystem() → model.SystemInfo              │  │
│  └──────────────────────┬────────────────────────────┘  │
│  ┌──────────────────────┴────────────────────────────┐  │
│  │           Platform Implementations                 │  │
│  │  ┌──────────────┐    ┌───────────────────┐        │  │
│  │  │ Linux HAL    │    │ Windows HAL (v2)   │        │  │
│  │  │ (ghw+/sys/   │    │ (ghw+WinAPI+      │        │  │
│  │  │  /proc/smart │    │   WMI+smartctl)    │        │  │
│  │  │  ctl/xrandr) │    │                    │        │  │
│  │  └──────────────┘    └───────────────────┘        │  │
│  └───────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────┘
```

### Component Boundaries

| Component | Package | Responsibility | Communicates With |
|-----------|---------|---------------|-------------------|
| **Entry Point** | `cmd/devicescanner` | Flag parsing, mode selection (GUI/CLI), platform detection, bootstrap | Scanner, CLI, GUI, Serializer |
| **Domain Models** | `internal/model` | Pure data structs for all hardware categories. Zero logic. | Read by every other component |
| **HAL Interface** | `internal/hal` | Go interface `HardwareCollector` defining data collection contracts | Implemented by Linux/Windows HALs |
| **Linux HAL** | `internal/hal/linux` | Collects hardware data via `ghw`, `/sys`, `/proc`, `smartctl`, `xrandr` | Implements `hal.HardwareCollector` |
| **Windows HAL** | `internal/hal/windows` | Future: collects via `ghw` + Windows APIs | Implements `hal.HardwareCollector` |
| **Scanner Service** | `internal/scanner` | Orchestrates full scan, aggregates results into `model.SystemReport`, handles errors gracefully | Depends on `hal.HardwareCollector`, produces `model.*` |
| **CLI Presenter** | `internal/cli` | Formats `model.SystemReport` as human-readable terminal output | Consumes `model.*` |
| **GUI Presenter** | `internal/gui` | Fyne tabbed layout displaying `model.SystemReport` | Consumes `model.*`, uses Fyne widgets |
| **JSON Serializer** | `internal/serializer` | Converts `model.SystemReport` to structured JSON for future API use | Consumes `model.*` |

### Data Flow

```
1. Startup
   cmd/devicescanner/main.go
     → parse --cli flag
     → detect platform (runtime.GOOS)
     → instantiate correct HAL: linux.NewCollector() or windows.NewCollector()
     → create scanner.New(halCollector)

2. Scan (triggered on launch or refresh button)
   scanner.Scan()
     → halCollector.CollectSystem()   → model.SystemInfo
     → halCollector.CollectCPU()      → model.CPUInfo
     → halCollector.CollectMemory()   → model.MemoryInfo
     → halCollector.CollectStorage()  → model.StorageInfo
     → halCollector.CollectGPU()      → model.GPUInfo
     → aggregate into model.SystemReport
     → serializer.ToJSON(report) → store JSON internally

3. Presentation
   if --cli:
     → cli.Present(report) → formatted stdout
   else:
     → gui.NewApp(report).Show() → Fyne window with tabs
         Tab "General":  SystemInfo + CPUInfo + MemoryInfo (Form widgets)
         Tab "Storage":  StorageInfo (List/Card widgets per disk)
         Tab "Display":  GPUInfo + DisplayInfo (Form widgets)
```

**Key invariant:** Domain models flow outward only. HAL produces models. Presenters consume models. No circular dependencies.

### Directory Structure

```
DeviceScanner/
├── cmd/
│   └── devicescanner/
│       └── main.go              # Entry point
├── internal/
│   ├── model/
│   │   ├── system.go            # SystemInfo, SystemReport
│   │   ├── cpu.go               # CPUInfo
│   │   ├── memory.go            # MemoryInfo, MemoryModule
│   │   ├── storage.go           # StorageInfo, DiskInfo, PartitionInfo
│   │   ├── gpu.go               # GPUInfo, GraphicsCard, DisplayInfo
│   │   └── common.go            # Shared types (ByteSize, etc.)
│   ├── hal/
│   │   ├── collector.go         # HardwareCollector interface
│   │   ├── linux/
│   │   │   ├── collector.go     # LinuxCollector struct
│   │   │   ├── system.go        # CollectSystem implementation
│   │   │   ├── cpu.go           # CollectCPU implementation
│   │   │   ├── memory.go        # CollectMemory implementation
│   │   │   ├── storage.go       # CollectStorage implementation
│   │   │   ├── gpu.go           # CollectGPU implementation
│   │   │   └── fallback.go      # /sys, /proc, smartctl, xrandr helpers
│   │   └── windows/
│   │       └── collector.go     # Stub / future implementation
│   ├── scanner/
│   │   └── scanner.go           # Scan orchestration, SystemReport builder
│   ├── serializer/
│   │   └── json.go              # JSON serialization
│   ├── cli/
│   │   └── presenter.go         # Terminal output formatting
│   └── gui/
│       ├── app.go               # Fyne app setup, window, tabs
│       ├── general_tab.go       # System + CPU + Memory tab
│       ├── storage_tab.go       # Storage tab
│       └── display_tab.go       # GPU + Display tab
├── go.mod
├── go.sum
└── Makefile
```

## Patterns to Follow

### Pattern 1: Hardware Abstraction Layer (Interface Segregation)
**What:** Define a Go interface that decouples hardware data collection from business logic and presentation.
**When:** Always — this is a core project constraint enabling future Windows support.
**Example:**
```go
// internal/hal/collector.go
package hal

import "github.com/youruser/DeviceScanner/internal/model"

// HardwareCollector defines the contract for platform-specific hardware scanning.
// Implementations: linux.Collector, windows.Collector
type HardwareCollector interface {
    CollectSystem() (*model.SystemInfo, error)
    CollectCPU() (*model.CPUInfo, error)
    CollectMemory() (*model.MemoryInfo, error)
    CollectStorage() (*model.StorageInfo, error)
    CollectGPU() (*model.GPUInfo, error)
}
```

**Why this over `ghw.Host()` directly:** `ghw.Host()` returns ghw-specific structs (`ghw.CPUInfo`, `ghw.MemoryInfo`, etc.) which are not under our control. Our domain models are tailored to what refurbishers care about (e.g., serial number prominence, human-readable RAM speed, SMART status). The HAL translates ghw types → our domain types, and can supplement ghw data with `/sys`, `smartctl`, and `xrandr` data.

### Pattern 2: Graceful Degradation (Partial Results)
**What:** Each HAL method can return partial data. Never fail the entire scan because one subsystem is unavailable.
**When:** Every `Collect*()` call in the scanner.
**Example:**
```go
// internal/scanner/scanner.go
func (s *Scanner) Scan() *model.SystemReport {
    report := &model.SystemReport{}

    // Each collection is independent. Log errors, never abort.
    sys, err := s.collector.CollectSystem()
    if err != nil {
        log.Warn("System info partial:", err)
    }
    report.System = sys // may be nil or partially filled

    cpu, err := s.collector.CollectCPU()
    if err != nil {
        log.Warn("CPU info partial:", err)
    }
    report.CPU = cpu

    // ... same pattern for Memory, Storage, GPU
    return report
}
```

**Why:** `ghw` itself follows this pattern — it warns instead of erroring when root access is denied. Our app should be equally resilient. A refurbisher needs *any* data they can get, even if serial numbers require sudo.

### Pattern 3: Domain Model — Not Library Struct
**What:** Define our own data structs rather than exposing `ghw.*Info` types throughout the codebase.
**When:** All model definitions.
**Example:**
```go
// internal/model/memory.go — OUR model
type MemoryInfo struct {
    TotalCapacityGB  float64         `json:"total_capacity_gb"`
    TotalUsableGB    float64         `json:"total_usable_gb"`
    Modules          []MemoryModule  `json:"modules"`
}

type MemoryModule struct {
    Slot        string `json:"slot"`         // "DIMM_A0"
    Type        string `json:"type"`         // "DDR4"
    SpeedMHz    int    `json:"speed_mhz"`    // 3200
    CapacityGB  float64 `json:"capacity_gb"` // 8.0
    FormFactor  string `json:"form_factor"`  // "DIMM" or "SO-DIMM"
    Manufacturer string `json:"manufacturer"`
}

// NOT: type MemoryInfo = ghw.MemoryInfo (don't do this)
```

**Why:** `ghw.MemoryInfo.Modules` is Windows-only. On Linux we must supplement with `/sys/dmi/id/` or `dmidecode` data. Our model captures what refurbishers need (speed, type, form factor) which ghw may not expose on all platforms. The HAL implementation bridges this gap.

### Pattern 4: Fyne Tab-per-Domain (Presentation)
**What:** One AppTabs tab per hardware domain group, using Form widgets for key-value display.
**When:** All GUI construction.
**Example:**
```go
// internal/gui/app.go
func NewApp(report *model.SystemReport) *App {
    tabs := container.NewAppTabs(
        container.NewTabItem("General", newGeneralTab(report)),
        container.NewTabItem("Storage", newStorageTab(report)),
        container.NewTabItem("Display", newDisplayTab(report)),
    )
    // ...
}
```

**Why:** The PROJECT.md specifies tabbed layout (General, Storage, Display). Fyne's `AppTabs` is purpose-built for this. Using `widget.Form` inside each tab gives a clean key-value layout that refurbishers can quickly scan. No need for complex layout logic.

### Pattern 5: JSON-First Data Model (Future-Proofing)
**What:** All domain model structs use `json` tags. The serializer is a thin wrapper around `json.Marshal`.
**When:** All model definitions.
**Why:** The PROJECT.md explicitly requires "structured JSON internally for future API integration." By designing the models with JSON tags from day one, we guarantee the data model is API-ready without any refactoring. The JSON output *is* the API schema.

## Anti-Patterns to Avoid

### Anti-Pattern 1: Leaking ghw Types Past HAL Boundary
**What:** Passing `ghw.CPUInfo` or `*ghw.HostInfo` to scanner/presenter code.
**Why bad:** Couples business logic and presentation to ghw's struct layout. When Windows HAL needs different data sources, you can't change ghw structs. When ghw makes breaking changes in v0.x, your entire app breaks.
**Instead:** HAL methods return `model.*` types. ghw types are only referenced inside `internal/hal/linux/`.

### Anti-Pattern 2: Blocking GUI on Scan
**What:** Running `scanner.Scan()` on the Fyne main goroutine.
**Why bad:** Hardware scanning involves sysfs reads, smartctl subprocess calls, and xrandr execution. These can take 1-5 seconds. Fyne will freeze and become unresponsive.
**Instead:** Run scan in a goroutine, update UI via Fyne data binding or callback:
```go
go func() {
    report := scanner.Scan()
    // Update UI on main goroutine
    fyne.CurrentApp().Driver().RunWithGUI(func() {
        app.UpdateReport(report)
    })
}()
```

### Anti-Pattern 3: Requiring Root for Basic Functionality
**What:** Designing the app so it only works with `sudo`.
**Why bad:** `ghw` explicitly avoids requiring root. Serial numbers and some DMI fields need root, but CPU, RAM capacity, disk model, GPU info all work without root. Refurbishers may not have root access on every machine.
**Instead:** Follow `ghw`'s pattern: always return what's available. Mark fields as "Requires root" in the UI when data is unavailable. The CLI should print a hint: "Some data unavailable. Run with sudo for serial numbers."

### Anti-Pattern 4: Monolithic main.go
**What:** Putting all logic (flag parsing, scanning, GUI setup, CLI formatting) in a single file.
**Why bad:** Makes testing impossible. Can't test HAL without Fyne. Can't test CLI without real hardware.
**Instead:** Each component in its own package with clear interfaces. `main.go` is ~50 lines of wiring.

### Anti-Pattern 5: Smartctl as Hard Dependency
**What:** Requiring `smartctl` binary to be installed for the app to function.
**Why bad:** Not all Linux systems have smartmontools installed. The app should work without it — just without SMART data.
**Instead:** Feature-detect `smartctl` at runtime. If unavailable, set SMART fields to "N/A (smartctl not found)" in the model. Same for `xrandr` on headless systems.

## Component Dependency Graph (Build Order)

```
Build Order ──────────────────────────────────────────────

Phase 1 (no dependencies):
  internal/model/         ← Pure structs, zero imports

Phase 2 (depends on Phase 1):
  internal/hal/           ← Interface definitions, imports model types

Phase 3 (depends on Phase 1+2):
  internal/hal/linux/     ← Implements hal.HardwareCollector
                          ← Imports ghw, model, os, syscall
  internal/serializer/    ← Imports model, encoding/json
  internal/scanner/       ← Imports hal, model

Phase 4 (depends on Phase 1):
  internal/cli/           ← Imports model, fmt

Phase 5 (depends on Phase 1):
  internal/gui/           ← Imports model, fyne.io/fyne/v2

Phase 6 (depends on everything):
  cmd/devicescanner/      ← Imports scanner, cli, gui, serializer, hal/linux
```

**Critical path:** `model → hal → linux → scanner → main`
This is the minimum viable path. GUI, CLI, and serializer can be built in parallel once model is defined.

## ghw Data Coverage vs. Project Requirements

| Requirement | ghw Coverage | Gap | HAL Supplement |
|-------------|-------------|-----|----------------|
| System manufacturer/model | `ghw.Product()` + `ghw.Baseboard()` | Serial needs root | `/sys/class/dmi/id/` files |
| System serial number | `ghw.Product().SerialNumber` | Needs root on Linux | `dmidecode` fallback or warn |
| System SKU | `ghw.Product().SKU` | Partial | `/sys/class/dmi/id/product_sku` |
| CPU name/arch/cores/threads | `ghw.CPU()` | ✓ Full coverage | None needed |
| CPU clock speeds | `ghw.CPU()` has no clock speed | **Missing** | `/sys/devices/system/cpu/cpu*/cpufreq/` or `/proc/cpuinfo` |
| RAM capacity | `ghw.Memory()` | ✓ Total bytes | None needed |
| RAM type/speed/slots/form factor | `ghw.Memory().Modules` | **Linux: Modules empty** | `/sys/dmi/id/` or `dmidecode -t memory` |
| Storage drive type | `ghw.Block().Disks[].DriveType` | ✓ HDD/SSD | None needed |
| Storage capacity | `ghw.Block().Disks[].SizeBytes` | ✓ Full | None needed |
| Storage serial number | `ghw.Block().Disks[].SerialNumber` | Needs root | `smartctl -i` fallback |
| Storage SMART health | **Not available** | **Missing entirely** | `smartctl -H` shellout |
| GPU vendor/product | `ghw.GPU().GraphicsCards[].DeviceInfo` | ✓ Via PCI | None needed |
| GPU VRAM | **Not available** | **Missing** | `/sys/class/drm/card*/device/mem_info_vram_total` (AMD) or `nvidia-smi` (NVIDIA) |
| Display resolution | **Not available** | **Missing** | `xrandr` shellout or `/sys/class/drm/card*-*/modes` |
| Display refresh rate | **Not available** | **Missing** | `xrandr` shellout |

**Key insight:** ghw provides ~60% of required data directly. The remaining 40% (clock speeds, RAM modules on Linux, SMART health, VRAM, display info) must come from `/sys` filesystem reads and CLI tool shellouts (`smartctl`, `xrandr`, `nvidia-smi`). This is exactly why the HAL pattern is critical — all this Linux-specific supplemental logic lives inside `internal/hal/linux/` and is invisible to the rest of the app.

## Scalability Considerations

| Concern | At 1 scan (current) | At 10 scans (batch) | At API scale (future) |
|---------|--------------------|--------------------|-----------------------|
| Scan time | 1-3 sec | 10-30 sec | N/A (single machine tool) |
| Memory usage | <50MB | <50MB (sequential) | N/A |
| JSON output size | ~5-15KB | ~50-150KB | Schema is API-ready |
| HAL swap | runtime.GOOS check | Same | Same — Windows HAL just implements interface |

This is fundamentally a single-machine, single-user tool. The architecture doesn't need to optimize for concurrent scans or high throughput. The important scalability axis is **platform scalability** (adding Windows support) which the HAL handles cleanly.

## Sources

- ghw library README & pkg.go.dev (github.com/jaypipes/ghw v0.24.0) — **HIGH confidence** (official docs via Context7 + pkg.go.dev)
- ghw host.go source — **HIGH confidence** (GitHub source code)
- Fyne AppTabs, Form, data/binding docs — **HIGH confidence** (Context7 verified)
- Fyne Preferences API — **HIGH confidence** (Context7 verified)
- Linux `/sys/class/dmi/id/` and `/proc/cpuinfo` as data sources — **MEDIUM confidence** (well-known Linux kernel interfaces, not library-documented)
- `smartctl` as SMART data source — **HIGH confidence** (smartmontools is the standard Linux SMART tool)
- `xrandr` as display resolution source — **MEDIUM confidence** (X11-specific; Wayland alternatives exist but are fragmented)
- ghw Memory Modules Linux gap — **HIGH confidence** (explicitly documented in ghw README + open issue)
