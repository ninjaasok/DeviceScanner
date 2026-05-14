---
phase: 1
plan: 01-01
subsystem: model
tags: [domain-models, structs, HAL-foundation]
key-files:
  created:
    - internal/model/common.go
    - internal/model/system.go
    - internal/model/cpu.go
    - internal/model/memory.go
    - internal/model/storage.go
    - internal/model/gpu.go
    - internal/model/doc.go
    - internal/model/model_test.go
key-decisions:
  - ByteSize custom type for human-readable storage formatting
  - Field[T] generic for graceful availability tracking (Available/Unavailable/PermissionDenied)
  - StorageType/MemoryType/FormFactor/GPUType enums as string constants
  - Serial number uses Field[string] for graceful degradation
requirements-completed: [SYS-01, SYS-02, SYS-03, SYS-04, SYS-05, SYS-06, CPU-01, CPU-02, CPU-03, CPU-04, RAM-01, RAM-02, RAM-03, RAM-04, RAM-05, RAM-06, STOR-01, STOR-02, STOR-03, STOR-04, STOR-05, GPU-01, GPU-02, GPU-03, GPU-04, GPU-05, GPU-06, ARCH-04]
duration: ~5 min
completed: 2026-05-14
---

# Phase 1 Plan 01-01: Define Domain Model Structs

**Substantive:** Domain models defined for all hardware categories (System, CPU, Memory, Storage, GPU) with Field[T] graceful degradation and ByteSize human-readable formatting.

## Commits

| Task | Commit |
|------|--------|
| Task 1-4 | 4a5301c - feat(01-01): define domain model structs |

## Deviations

None — plan executed exactly as written.

## Self-Check: PASSED

- All model structs compile
- SystemReport aggregates all 5 hardware categories
- Field[T] generic works for string, uint64, float64, uint32
- ByteSize formats correctly (16 GiB, etc.)
- All JSON tags present on every field
- No external dependencies in model package