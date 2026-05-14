# Phase 2: Linux HAL Implementation — Research

**Gathered:** 2026-05-14
**Status:** Ready for planning
**Source:** Existing research (STACK.md, ARCHITECTURE.md, PITFALLS.md)

<domain>
## Phase Boundary

Phase 2 implements the Linux Hardware Abstraction Layer — the data collection layer that translates hardware data from ghw, /sys, smartctl, xrandr, and dmidecode into the domain model structs defined in Phase 1.

This phase produces a working `LinuxCollector` that implements `hal.HardwareCollector` and can perform a full hardware scan returning `model.SystemReport`.

The boundary is strict: no CLI presenter, no GUI, no JSON serializer. Only data collection and model translation.

</domain>

<decisions>
## Implementation Decisions

### D-01: ghw as primary data source
- Use `github.com/jaypipes/ghw` v0.24.0 as the primary hardware data source
- ghw covers ~70% of required data (CPU, basic memory, block storage, GPU name/vendor)
- Supplement with /sys, smartctl, xrandr, dmidecode for the remaining 30%
- All ghw types are translated to model types inside `internal/hal/linux/` — never leak ghw types past the HAL boundary

### D-02: Graceful degradation pattern
- Every `Collect*()` method must return partial data, never fail the entire scan
- Use `model.Field[T]` with `Unavailable` status when data cannot be collected
- Use `model.Field[T]` with `PermissionDenied` status when data requires root access
- Use timeout per collection method (default 10s via CollectorOptions.ScanTimeout)

### D-03: S.M.A.R.T. as optional dependency
- smartctl is NOT a hard requirement — detect its presence at runtime
- If smartctl is unavailable: set SmartStatus to `Unavailable`, PowerOnHours to `Unavailable`
- If smartctl returns errors: fall back to partial data, log to ScanErrors

### D-04: Serial number handling
- Try ghw Product() first (works without root for some systems)
- Fall back to /sys/class/dmi/id/ files (may have PermissionDenied)
- Fall back to dmidecode (requires root)
- Always use Field[string] with appropriate status

### D-05: Display info graceful absence
- Check for $DISPLAY and xrandr availability before attempting collection
- On headless systems: return Unavailable for resolution, refresh rate, panel type
- On Wayland: attempt wlr-randr fallback, degrade if unavailable

### D-06: NVIDIA VRAM handling
- Check for NVIDIA GPU via ghw or lspci
- If NVIDIA detected: try nvidia-smi for VRAM
- AMD: read from /sys/class/drm/card*/device/mem_info_vram_total
- Intel: VRAM typically shared, report as Unavailable or integrated value
- Use Field[uint64] for VRAM with appropriate status

### D-07: Testing strategy for HAL
- Unit tests use MockCollector (Phase 1) for interface compliance
- Integration tests use LinuxCollector against real hardware
- Integration tests must pass on systems without smartctl, without root, and headless
- Each Collect* method tested independently

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Domain Models (Phase 1)
- `internal/model/common.go` — Field[T], ByteSize, enum types
- `internal/model/system.go` — SystemInfo, SystemReport
- `internal/model/cpu.go` — CPUInfo
- `internal/model/memory.go` — MemoryInfo, MemoryModule
- `internal/model/storage.go` — StorageInfo, DiskInfo
- `internal/model/gpu.go` — GPUInfo, GraphicsCard, DisplayInfo

### HAL Interface (Phase 1)
- `internal/hal/collector.go` — HardwareCollector interface, CollectorOptions
- `internal/hal/collector_test.go` — MockCollector, interface tests

### Research
- `.planning/research/STACK.md` — Stack choices, ghw coverage, data source priority
- `.planning/research/ARCHITECTURE.md` — HAL pattern, data flow, ghw gaps table
- `.planning/research/PITFALLS.md` — All 5 pitfalls and recovery strategies

### Project Context
- `.planning/PROJECT.md` — Core value, requirements, constraints
- `.planning/REQUIREMENTS.md` — Full requirement traceability

</canonical_refs>

<specifics>
## Specific Ideas

- Each Collect* method should time out independently (via context with timeout from CollectorOptions)
- The scanner should collect all categories even if one fails — partial data is always better than no data
- LinuxCollector should log non-fatal collection errors to SystemReport.ScanErrors
- Package `internal/hal/linux` should not import `fyne` or any GUI dependency — only ghw, os, os/exec, strconv, io/fs

</specifics>

<deferred>
## Deferred Ideas

- Windows HAL implementation (Phase 5+ or later milestone)
- dmidecode Go library integration (using os/exec is simpler, defer library approach)
- EDID parser for display info (xrandr covers most cases, defer EDID parsing)
- Caching layer for scan results (v2 feature)

</deferred>

---
*Phase: 02-linux-hal-impl*
*Context gathered: 2026-05-14 via research synthesis*