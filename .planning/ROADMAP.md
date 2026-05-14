# Roadmap: DeviceScanner

## Overview

Build a native Linux hardware scanner for tech resale workflows. The journey goes from foundational architecture (domain models + HAL interface) through data collection (Linux HAL), then presentation layers (CLI, GUI), and finally a shippable static binary. Every phase builds on the previous — no phase is independently deployable until Phase 5.

## Phases

- [x] **Phase 1: Domain Models & HAL Foundation** - Define data structures and interface contracts
- [ ] **Phase 2: Linux HAL Implementation** - Implement hardware collection via ghw + /sys + smartctl + xrandr
- [ ] **Phase 3: CLI Presenter & JSON Serializer** - Build `devicescanner --cli` full scan terminal output
- [ ] **Phase 4: Fyne GUI** - Build tabbed GUI (General, Storage, Display) with copy-to-clipboard
- [ ] **Phase 5: Build & Release** - Create static binary, verify it runs on clean Linux

## Phase Details

### Phase 1: Domain Models & HAL Foundation
**Goal**: All hardware data represented as typed Go structs; HAL interface defines collection contract
**Depends on**: Nothing (first phase)
**Requirements**: ARCH-01, ARCH-02, ARCH-03, ARCH-04, SYS-01, SYS-02, SYS-03, SYS-04, SYS-05, SYS-06, CPU-01, CPU-02, CPU-03, CPU-04, RAM-01, RAM-02, RAM-03, RAM-04, RAM-05, RAM-06, STOR-01, STOR-02, STOR-03, STOR-04, STOR-05, GPU-01, GPU-02, GPU-03, GPU-04, GPU-05, GPU-06
**Success Criteria** (what must be TRUE):
  1. `model.SystemReport` struct exists and contains all hardware categories
  2. `model.CPUInfo`, `model.MemoryInfo`, `model.StorageInfo`, `model.GPUInfo`, `model.SystemInfo` structs are defined
  3. `hal.HardwareCollector` interface defines `CollectSystem()`, `CollectCPU()`, `CollectMemory()`, `CollectStorage()`, `CollectGPU()` methods
  4. Go compiler confirms all model types implement the HAL interface
  5. No hardware collection code exists yet — only interfaces and models
**Plans**: 3 plans

Plans:
- [x] 01-01: Define domain model structs (SystemReport, CPUInfo, MemoryInfo, StorageInfo, GPUInfo, SystemInfo)
- [x] 01-02: Define HAL interface (HardwareCollector with 5 collection methods)
- [x] 01-03: Create project structure and Go module initialization

### Phase 2: Linux HAL Implementation
**Goal**: Functional hardware data collection on Linux using ghw + supplemental sources
**Depends on**: Phase 1
**Requirements**: (all hardware collection via HAL — validates the interface)
**Success Criteria** (what must be TRUE):
  1. `hal.NewLinuxCollector()` returns a collector that implements `HardwareCollector`
  2. Running the scanner produces output for all hardware categories (System, CPU, RAM, Storage, GPU)
  3. Serial number is retrieved (or "Unknown" if no root — no crash)
  4. S.M.A.R.T. health is retrieved via smartctl or shows "Unavailable"
  5. GPU VRAM is retrieved for AMD/Intel (NVIDIA flagged as requiring proprietary driver)
**Plans**: 4 plans

Plans:
- [x] 02-01: Implement CollectSystem() — manufacturer, model, SKU, serial, OS via ghw + dmidecode fallback
- [x] 02-02: Implement CollectCPU() and CollectMemory() — CPU details via ghw + /sys fallback; RAM via ghw + dmidecode for DIMM details
- [ ] 02-03: Implement CollectStorage() and CollectGPU() — block storage via ghw, S.M.A.R.T. via smartctl, GPU/VRAM via ghw + /sys; display via xrandr
- [ ] 02-04: Wire LinuxCollector to Scanner Service and Entry Point — Scanner service, CLI formatter, end-to-end scan

### Phase 3: CLI Presenter & JSON Serializer
**Goal**: `devicescanner --cli` outputs full hardware scan in readable terminal format; JSON export available
**Depends on**: Phase 2
**Requirements**: CLI-01, CLI-02, CLI-03
**Success Criteria** (what must be TRUE):
  1. `devicescanner --cli` runs without arguments and outputs all hardware categories
  2. CLI output is formatted with clear section headers and readable values
  3. `devicescanner --cli --json` outputs valid JSON representing the SystemReport
  4. CLI handles missing data gracefully (shows "Unavailable", not errors)
  5. CLI response time is under 5 seconds on typical hardware
**Plans**: 2 plans

Plans:
- [ ] 03-01: Build CLI presenter with formatted terminal output and section headers
- [ ] 03-02: Add JSON serializer with `--json` flag for structured output

### Phase 4: Fyne GUI
**Goal**: Tabbed GUI displays all hardware specs; copy-to-clipboard works on any field
**Depends on**: Phase 3
**Requirements**: GUI-01, GUI-02, GUI-03, GUI-04, GUI-05, GUI-06, GUI-07
**Success Criteria** (what must be TRUE):
  1. App launches without flags and shows a window with tabbed layout
  2. General tab shows System Info, CPU, and RAM data in organized form
  3. Storage tab shows all drives with type, capacity, model, S.M.A.R.T. status
  4. Display tab shows GPU models (dedicated + integrated), VRAM, resolution, refresh rate
  5. Serial number is displayed prominently at the top of System Info
  6. Clicking any field copies its value to system clipboard
  7. App handles missing data gracefully — shows "Unavailable" not error dialogs
**Plans**: 3 plans

Plans:
- [ ] 04-01: Build Fyne app skeleton with AppTabs (General, Storage, Display tabs)
- [ ] 04-02: Wire HAL collector to GUI — populate tabs with hardware data
- [ ] 04-03: Add copy-to-clipboard on field click; ensure graceful degradation for missing data

### Phase 5: Build & Release
**Goal**: Static Linux binary that runs on any Linux distro without external dependencies
**Depends on**: Phase 4
**Requirements**: (shipping the product)
**Success Criteria** (what must be TRUE):
  1. `make build` produces a statically linked binary named `devicescanner`
  2. Binary runs on a clean Linux system (no Go installation, no Fyne runtime)
  3. Binary works in both GUI mode (default) and CLI mode (`--cli`)
  4. Version information is accessible via `--version` flag
  5. Cross-compilation Docker setup is in place for future Windows builds
**Plans**: 2 plans

Plans:
- [ ] 05-01: Configure static build with appropriate CGO flags for fully static binary
- [ ] 05-02: Create Makefile with build, test, and package targets; document run requirements

## Progress

| Phase | Plans Complete | Status | Completed |
|-------|----------------|--------|-----------|
| 1. Domain Models & HAL Foundation | 3/3 | ✓ Complete | 2026-05-14 |
| 2. Linux HAL Implementation | 2/4 | In progress | - |
| 3. CLI Presenter & JSON Serializer | 0/2 | Not started | - |
| 4. Fyne GUI | 0/3 | Not started | - |
| 5. Build & Release | 0/2 | Not started | - |