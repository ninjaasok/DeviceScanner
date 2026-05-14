---
phase: 1
plan: 01-02
subsystem: hal
tags: [HAL, interface, architecture]
key-files:
  created:
    - internal/hal/collector.go
    - internal/hal/collector_test.go
key-decisions:
  - HardwareCollector interface with 5 methods (CollectSystem, CollectCPU, CollectMemory, CollectStorage, CollectGPU)
  - CollectorOptions struct with configurable paths for external tools (smartctl, xrandr, dmidecode)
  - Functional options pattern for collector configuration
  - MockCollector for testing
requirements-completed: [ARCH-01, ARCH-02, ARCH-03]
depends_on: [01-01]
duration: ~3 min
completed: 2026-05-14
---

# Phase 1 Plan 01-02: Define HAL Interface

**Substantive:** HardwareCollector interface defined with 5 collection methods; functional options pattern for configuration; MockCollector implementation for testing.

## Commits

| Task | Commit |
|------|--------|
| Task 1-2 | d058e4e - feat(01-02): define HAL interface with HardwareCollector |

## Deviations

None — plan executed exactly as written.

## Self-Check: PASSED

- HardwareCollector interface compiles with exactly 5 methods
- Interface returns model types (not ghw types)
- CollectorOptions has SmartctlPath, XrandrPath, DmidecodePath, ScanTimeout fields
- DefaultCollectorOptions returns sensible defaults (smartctl, xrandr, dmidecode, 10s timeout)
- Functional options pattern works correctly
- MockCollector satisfies HardwareCollector interface (compile-time check passes)