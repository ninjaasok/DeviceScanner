# Phase 1 Research: Domain Models & HAL Foundation

**Phase:** 1 - Domain Models & HAL Foundation
**Researched:** 2026-05-14
**Confidence:** HIGH

## Key Findings

### Go Struct Design Patterns

- **Use value structs, not pointer structs** for domain models. Hardware data is read-only after collection — no need for pointer receivers or mutation methods.
- **Embed JSON tags** on every field for future API integration. Use `json:"field_name,omitempty"` pattern.
- **Use custom types for clarity**: `ByteSize` (uint64), `ClockSpeed` (float64 with MHz unit), `StorageType` (string enum).
- **Separate file per domain concept**: `system.go`, `cpu.go`, `memory.go`, `storage.go`, `gpu.go`, `common.go` — matches the architecture research recommendation.
- **SystemReport as aggregate**: Contains all category structs. This is the top-level type that Scanner produces and Presenters consume.

### HAL Interface Design

- **Interface should return (Type, error)** pattern — standard Go error handling.
- **Methods map 1:1 to hardware categories**: CollectSystem, CollectCPU, CollectMemory, CollectStorage, CollectGPU.
- **Return typed model structs, not ghw types** — this is the key insight. The HAL translates ghw's internal types into our domain models. Presenters never see ghw types.
- **Error handling: degrade gracefully** — if CollectGPU fails, return partial GPUInfo with whatever was available plus "Unavailable" for missing fields. Don't fail the entire scan.
- **NewLinuxCollector() should accept options** for future configurability (e.g., custom smartctl path, timeout settings).

### ghw Library API Mapping

Key ghw types and their Go signatures:
- `ghw.CPU()` → `*ghw.CPUInfo` with fields: Processors, TotalCores, TotalThreads
- `ghw.Memory()` → `*ghw.MemoryInfo` with fields: TotalPhysicalBytes, TotalUsableBytes, Modules (Windows-only on Linux)
- `ghw.Block()` → `*ghw.BlockInfo` with fields: Disks, Partitions
- `ghw.GPU()` → `*ghw.GPUInfo` with fields: GraphicCards (each has Device, Vendor, Product)
- `ghw.Product()` → `*ghw.ProductInfo` with fields: Vendor, Family, Name, SerialNumber, UUID, SKU
- `ghw.Chassis()` → `*ghw.ChassisInfo` with fields: Vendor, Version, SerialNumber, Type
- `ghw.BIOS()` → `*ghw.BIOSInfo` with fields: Vendor, Version, Date

### Go Project Layout

Standard Go project layout:
```
DeviceScanner/
├── cmd/
│   └── devicescanner/
│       └── main.go
├── internal/
│   ├── model/
│   │   ├── system.go
│   │   ├── cpu.go
│   │   ├── memory.go
│   │   ├── storage.go
│   │   ├── gpu.go
│   │   └── common.go
│   ├── hal/
│   │   └── collector.go
│   ├── scanner/
│   │   └── scanner.go
│   ├── cli/
│   │   └── presenter.go
│   ├── gui/
│   │   └── app.go
│   └── serializer/
│       └── json.go
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

### What NOT to Include in This Phase

- No `ghw` import in model package — models are pure data, zero dependencies
- No Linux-specific code — only the interface definition
- No Fyne imports — this phase has no GUI code
- No `main.go` bootstrapping — Phase 1 is library code only
- No tests for ghw behavior (that's Phase 2) — but interface compliance tests are appropriate

---

*Research completed: 2026-05-14*
*Ready for planning: yes*