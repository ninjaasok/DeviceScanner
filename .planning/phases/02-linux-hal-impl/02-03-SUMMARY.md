---
phase: 02-linux-hal-impl
plan: 03
subsystem: storage
tags: [ghw, smartctl, xrandr, linux, hardware]

# Dependency graph
requires:
  - phase: 01-domain-models-hal
    provides: Domain models (StorageInfo, GPUInfo) and HAL interface
provides:
  - CollectStorage using ghw Block API + smartctl S.M.A.R.T. fallback
  - NVMe detection via name prefix heuristic
  - CollectGPU using ghw GPU API + vendor-specific VRAM detection
  - Display collection via xrandr/wlr-randr with headless handling
affects:
  - Phase 2: Next plan (02-04) can use these collection methods
  - Phase 3: CLI presenter needs StorageInfo and GPUInfo data

# Tech tracking
tech-stack:
  added: []
  patterns:
    - Primary/fallback pattern: ghw primary source with CLI tool fallback
    - Graceful degradation: Field[T] with Unavailable/PermissionDenied status
    - Vendor-specific detection: NVIDIA (nvidia-smi), AMD (sysfs), Intel (Unavailable)

key-files:
  created:
    - internal/hal/linux/storage.go - CollectStorage implementation
    - internal/hal/linux/smartctl.go - smartctl JSON parsing
    - internal/hal/linux/gpu.go - CollectGPU + VRAM detection
    - internal/hal/linux/display.go - xrandr/wlr-randr collection
  modified:
    - internal/hal/linux/collector_test.go - Added tests for all new functionality

key-decisions:
  - "NVMe detection via name prefix (nvme0n1, nvme1) rather than ghw DriveType alone"
  - "smartctl is optional - binary not found returns Unavailable, not error"
  - "Intel VRAM marked Unavailable since integrated GPUs share system memory"
  - "Display collection skips (returns Unavailable) in headless environments"

patterns-established:
  - "Field[T] status propagation: Available, Unavailable, PermissionDenied"
  - "CLI tool fallback with graceful degradation"
  - "Name-prefix heuristics for device type detection"

requirements-completed: [STOR-01, STOR-02, STOR-03, STOR-04, STOR-05, GPU-01, GPU-02, GPU-03, GPU-04, GPU-05, GPU-06]

# Metrics
duration: 23min
completed: 2026-05-14
---

# Phase 2 Plan 03: CollectStorage and CollectGPU Summary

**CollectStorage with ghw primary, smartctl S.M.A.R.T. fallback, and NVMe by-name-prefix detection; CollectGPU with ghw primary, vendor-specific VRAM detection (NVIDIA/AMD/Intel), and display via xrandr/wlr-randr**

## Performance

- **Duration:** 23 min
- **Started:** 2026-05-14T21:00:00Z
- **Completed:** 2026-05-14T21:23:00Z
- **Tasks:** 4
- **Files modified:** 5

## Accomplishments
- Implemented CollectStorage using ghw Block API with smartctl fallback for S.M.A.R.T. data
- NVMe drives correctly identified via name prefix (nvme0n1, nvme1, etc.)
- Implemented CollectGPU using ghw GPU API with vendor-specific VRAM detection
- Display collection handles headless (no DISPLAY), X11 (xrandr), and Wayland (wlr-randr) scenarios
- All Field[T] statuses correctly set for unavailable/permission-denied scenarios

## Task Commits

Each task was committed atomically:

1. **Task 1: CollectStorage with ghw and smartctl** - `af6ba20` (feat)
2. **Task 2: smartctl integration** - `af6ba20` (feat, same commit)
3. **Task 3: CollectGPU with VRAM and display** - `59528a5` (feat)
4. **Task 4: Tests for storage and GPU** - `a816e86` (test)

**Plan metadata:** `5fdb0cd` (docs: create phase 2 plans)

## Files Created/Modified
- `internal/hal/linux/storage.go` - CollectStorage with NVMe detection, serial fallback
- `internal/hal/linux/smartctl.go` - smartctl JSON parsing with graceful degradation
- `internal/hal/linux/gpu.go` - CollectGPU with vendor-specific VRAM (nvidia-smi/sysfs)
- `internal/hal/linux/display.go` - xrandr/wlr-randr display collection with headless handling
- `internal/hal/linux/collector_test.go` - Tests for storage, GPU, display, and helpers

## Decisions Made
- NVMe detection via name prefix `^nvme\d+` ensures correct StorageType mapping
- smartctl binary validation at NewCollector - warnings logged, no error on missing binary
- Intel integrated GPUs return VRAM Unavailable since they share system memory
- Controller field: NVMe="NVMe", SSD/HDD="SATA", Unknown="Unknown"
- Display collection checks $DISPLAY and $WAYLAND_DISPLAY for headless detection

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
None - all tasks completed as specified in PLAN.md.

## Next Phase Readiness
- Storage and GPU collection complete for Phase 2
- Ready for Plan 02-04 (Memory collector implementation)
- No blockers

---
*Phase: 02-linux-hal-impl*
*Completed: 2026-05-14*