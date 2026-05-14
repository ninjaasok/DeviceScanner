# Project Research Summary

**Project:** DeviceScanner
**Domain:** Linux Hardware Scanner / Tech Resale Tool
**Researched:** 2026-05-14
**Confidence:** HIGH

## Executive Summary

DeviceScanner is a native Linux hardware scanner for tech resale workflows, built with Go + Fyne. It collects detailed hardware specs (system info, CPU, RAM, storage, GPU) and presents them in a clean tabbed GUI with a CLI fallback option. The architecture uses a Hardware Abstraction Layer (HAL) pattern — a Go interface that abstracts all hardware collection — enabling Linux implementation now and clean Windows support later without architectural refactoring.

The recommended stack is Go 1.24.x, Fyne v2.7.4, and ghw v0.24.0. ghw handles ~70% of hardware data directly; the remaining 30% (S.M.A.R.T. health, VRAM, display resolution) requires supplementing with `/sys` reads, `smartctl`, and `xrandr` calls. This is manageable and well-understood. Key risks are the ghw memory module gap on Linux (Windows-only, needs dmidecode fallback), S.M.A.R.T. requiring smartmontools as an external dependency, and display info failing headlessly — all addressable with graceful degradation.

## Key Findings

### Recommended Stack

**Go 1.24.x + Fyne v2.7.4 + ghw v0.24.0**

Go provides excellent cross-compilation and the ghw library covers most hardware data. Fyne v2.7.4 (released May 2026) is the mature Go GUI framework with native X11/Wayland rendering — no web runtime, no GTK dependency. This means truly static binaries that work on any Linux distro.

Core technologies:
- **Go 1.24.x**: Latest stable LTS-grade release line. Fyne requires ≥1.19, ghw requires ≥1.21. Excellent cross-compilation support via `GOOS=linux GOARCH=amd64`.
- **Fyne v2.7.4**: Native OpenGL rendering, built-in `AppTabs` for tabbed layout, cross-platform (Linux + Windows). 28k+ GitHub stars.
- **ghw v0.24.0**: Hardware inspection library covering CPU, Memory, Block, GPU, Network, PCI. Works without root on Linux.
- **`dselans/dmidecode`**: Fallback for serial numbers when ghw can't retrieve without root.
- **`smartctl --json`**: Via `os/exec` for S.M.A.R.T. health (no mature Go library exists).
- **`xrandr --json`**: Via `os/exec` for display resolution/refresh rate (Falls back gracefully on Wayland/headless).

### Expected Features

**Must have (table stakes):**
- System info (manufacturer, model, SKU, serial number) — serial number is the crown jewel for warranty lookups
- CPU details (name, architecture, core/thread count, clock speeds)
- RAM details (total capacity, slots used, form factor) — per-DIMM details need dmidecode fallback on Linux
- Storage details (drive type, capacity, model)
- GPU details (dedicated/integrated, model, VRAM) — VRAM needs vendor-specific handling (NVIDIA proprietary)
- Tabbed GUI (General, Storage, Display) using Fyne AppTabs
- CLI mode via `--cli` flag with formatted terminal output
- JSON data export (internal model, ready for future API integration)

**Should have (competitive):**
- S.M.A.R.T. health status — differentiates from basic scanners, critical for refurb
- Serial number as first-class prominent field with copy button
- Copy-to-clipboard for any field
- Refurb-optimized spec sheet output format

**Defer (v2+):**
- Battery & Power info
- Connectivity & Ports
- Additional Features (keyboard layout, security features like TPM/fingerprint)
- Windows HAL implementation
- Web API integration

### Architecture Approach

**Layered architecture with HAL boundary.** Three horizontal layers:
1. **Presentation Layer**: CLI Presenter (terminal), GUI Presenter (Fyne tabs), JSON Serializer
2. **Domain/Service Layer**: Scanner Service (orchestrates scan), Domain Models (pure data structs)
3. **HAL Layer**: `HardwareCollector` Go interface, Linux implementation (ghw + /sys + smartctl + xrandr), Windows implementation (future)

Key architectural constraint: Presentation never touches HAL. HAL never knows about Presentation. Domain models are the shared contract. This makes the HAL the architectural cornerstone — it must be built first and tested thoroughly before GUI/CLI work begins.

Build order: Domain Models → HAL Interface → Linux HAL → Scanner Service → CLI Presenter + JSON Serializer → GUI Presenter → main.go wiring + static build.

### Critical Pitfalls

1. **ghw Memory.Modules is Windows-only on Linux** — `ghw.Memory().Modules` returns empty on Linux. Must use dmidecode fallback for per-DIMM type/speed/form factor.

2. **S.M.A.R.T. requires smartmontools external dependency** — No mature Go S.M.A.R.T. library exists. Must shell out to `smartctl --json`. Make this graceful degradation, not a hard requirement.

3. **Serial number may return "Unknown" without root** — DMI data often requires root. Use ghw product info as primary, dmidecode fallback, and show "Run with sudo for full details" when data is partial.

4. **Display info fails headlessly** — `xrandr --json` requires X11/Wayland session. Detect headless and show "unavailable" gracefully, not an error.

5. **NVIDIA VRAM needs proprietary driver** — `nvidia-smi` or `/proc/driver/nvidia` sysfs only. AMD has `/sys/class/drm/card*/device/mem_info_vram_total`. Handle all three GPU vendors differently.

## Implications for Roadmap

Based on research, suggested phase structure:

### Phase 1: Domain Models & HAL Foundation
**Rationale:** Everything depends on domain models. No work can proceed without them.
**Delivers:** `internal/model/` package with all hardware data structs. `internal/hal/` interface definition.
**Addresses:** Critical architecture — must be done first

### Phase 2: Linux HAL Implementation
**Rationale:** Core data collection. Must be proven before UI work begins.
**Delivers:** `internal/hal/linux/` implementation using ghw + /sys + smartctl + xrandr. Full scan via CLI.
**Avoids:** ghw memory gap, smartmontools dep, serial number permission, display headless, NVIDIA VRAM

### Phase 3: CLI Presenter & JSON Serializer
**Rationale:** First usable output. Validates data collection works end-to-end.
**Delivers:** `devicescanner --cli` full scan output. JSON export for future API.
**Implements:** Scanner Service, CLI Presenter, JSON Serializer

### Phase 4: Fyne GUI
**Rationale:** Main user experience. Requires stable models and scan logic.
**Delivers:** Tabbed GUI (General, Storage, Display). Refresh button. Copy-to-clipboard.
**Uses:** Fyne AppTabs, Form widgets, clipboard API

### Phase 5: Build & Release
**Rationale:** Deliver a shippable artifact.
**Delivers:** Static binary for Linux. Cross-compilation Docker setup for future Windows builds.
**Uses:** fyne-cross, Makefile, version info

### Phase Ordering Rationale
- **Models before HAL**: Interface depends on model types — no circular dependency possible
- **HAL before Scanner**: Scanner needs something to call
- **CLI before GUI**: CLI is simpler to test and validates data collection. GUI builds on proven data
- **Build last**: Nothing ships until statically linked binary works

### Research Flags

Phases likely needing deeper research during planning:
- **Phase 2 (Linux HAL)**: RAM per-DIMM without root — need to test `/sys/class/dmi/id/` vs dmidecode access patterns
- **Phase 4 (Fyne GUI)**: EDID parser library (29 stars, niche) — may need custom fallback

Phases with standard patterns (skip research-phase):
- **Phase 3 (CLI Presenter)**: Well-documented Go CLI patterns
- **Phase 5 (Build)**: fyne-cross handles cross-compilation

## Confidence Assessment

| Area | Confidence | Notes |
|------|------------|-------|
| Stack | HIGH | Go 1.24.x, Fyne v2.7.4, ghw v0.24.0 all verified via official sources |
| Features | HIGH | Table stakes well-established; differentiators validated by resale use case |
| Architecture | HIGH | Layered HAL pattern confirmed by ghw library design; build order unambiguous |
| Pitfalls | MEDIUM | ghw memory gap confirmed; smartctl dep confirmed; permission model needs testing |

**Overall confidence:** HIGH

### Gaps to Address

- **RAM DIMM details on Linux without root**: Test what `/sys/class/dmi/id/` exposes vs what requires dmidecode. Document "sudo recommended for full RAM details" in UX.
- **Display resolution in Wayland**: Verify `wlr-randr` as alternative to `xrandr` on wlroots compositors. May need to fall back to EDID parsing.

## Sources

### Primary (HIGH confidence)
- ghw GitHub: github.com/jaypipes/ghw — confirmed memory modules Windows-only
- Fyne docs: fyne.io — v2.7.4, AppTabs, cross-platform
- Go release history: go.dev — 1.24.x LTS confirmed

### Secondary (MEDIUM confidence)
- smartmontools docs: smartctl --json output format
- dmidecode man page: Linux DMI access patterns

### Tertiary (LOW confidence)
- EDID parser library: anoopengineer/edidparser — 29 stars, needs validation

---
*Research completed: 2026-05-14*
*Ready for roadmap: yes*