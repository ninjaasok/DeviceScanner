# Feature Research

**Domain:** Hardware scanner / system inventory for Linux (refurb/resale workflow)
**Researched:** 2026-05-14
**Confidence:** HIGH

## Feature Landscape

### Table Stakes (Users Expect These)

Features users assume exist. Missing these = product feels incomplete.

| Feature | Why Expected | Complexity | Notes |
|---------|--------------|------------|-------|
| System info (manufacturer, model, SKU, serial number) | Core to product identity — refurbishers need this for warranty lookups, listing, and asset tracking | LOW | `ghw.Product()`, `ghw.Chassis()`, `ghw.BIOS()`, and `/sys/class/dmi/id/` provide all of this. Serial number requires root on Linux — must handle gracefully (show warning, not crash) |
| CPU details (name, architecture, cores/threads, clock speeds) | Every hardware scanner shows this; buyers compare on cores/threads | LOW | `ghw.CPU()` provides name, vendor, cores, threads, capabilities. Clock speeds need `/proc/cpuinfo` parsing (not in `ghw`) |
| RAM details (total capacity, type, speed, slots, form factor) | Critical for resale valuation — RAM upgrade potential matters | MEDIUM | `ghw.Memory()` gives total physical/usable bytes. Slot-level DIMM detail (type, speed, form factor) requires `dmidecode` or `/sys` parsing — `ghw.MemoryInfo.Modules` is Windows-only currently, Linux support planned but not landed |
| Storage details (drive type, capacity, model) | Essential for any hardware inventory; SSD vs HDD affects value | LOW | `ghw.Block()` provides disk name, size, type (SSD/HDD), controller (NVMe/SATA), vendor, model, serial number, partitions |
| GPU details (dedicated/integrated, model, VRAM) | Buyers compare GPUs; integrated vs dedicated is a pricing tier | MEDIUM | `ghw.GPU()` provides PCI-level info (vendor, product). VRAM and display resolution/refresh rate are NOT in `ghw` — need `/sys` or `xrandr`/`drm` parsing on Linux |
| GUI with clear tabbed layout | Hardware scanners universally use tabbed interfaces (CPU-Z, HWiNFO). Users expect organized, not dumped, data | MEDIUM | Fyne's `container.NewAppTabs` provides this. Layout design is the complexity, not the widget |
| CLI mode with formatted output | Linux users expect CLI; CLI is automation-friendly for workstations | LOW | `--cli` flag, formatted terminal output. `ghw` structs already have `String()` methods. JSON output via `encoding/json` marshaling |
| JSON data export | Structured data output is expected by anyone integrating with tools, scripts, or future APIs | LOW | Go's `encoding/json` marshaling on scan result structs. Table stakes for any data-collection tool |
| Graceful permission handling | Linux hardware tools must work without root and indicate what needs elevation | MEDIUM | `ghw` already handles this pattern (warns about inaccessible data). Must replicate: show "permission denied" or "unavailable" clearly, not crash or hide fields |

### Differentiators (Competitive Advantage)

Features that set the product apart. Not required, but valuable.

| Feature | Value Proposition | Complexity | Notes |
|---------|-------------------|------------|-------|
| Refurb-optimized spec sheet | Formatted output tailored for resale listings (e.g., eBay, Swappa) — auto-generates listing-ready descriptions | MEDIUM | This is the core differentiator. No competitor targets refurb/resale. Output formats: plain text listing, Markdown, maybe HTML. Requires a "presentation layer" over raw data |
| S.M.A.R.T. health status | Drive health is critical for refurb — determines if a drive needs replacement before sale | HIGH | `ghw` does NOT provide S.M.A.R.T. data. Requires `smartctl` (from `smartmontools` package) or direct SCSI/NVMe ioctl reads. Needs root or `sudo` access. This is a genuine differentiator since most "information only" tools skip it |
| Serial number as first-class field | The PROJECT.md explicitly calls out serial number as especially important for warranty/service lookups. Making it prominent and easy to copy is a UX differentiator | LOW | Data is available via `ghw` (Product, BIOS, Baseboard, Chassis, Disk serials). The differentiator is UX: copy button, highlighted position, "open warranty lookup" link template |
| Cross-platform HAL architecture | Clean interface enabling future Windows support without refactoring | MEDIUM | Not a user-visible feature, but an architectural differentiator that makes v2 (Windows) cheap to build. Competitors are Windows-only or Linux-only, rarely both |
| Storage expansion slot detection | Refurbishers want to know "can I add another NVMe?" — upgrade potential affects resale price | MEDIUM | Not directly available from `ghw`. Requires parsing M.2/SATA slot count from `dmidecode` or `/sys`. Partially solvable: detect empty vs populated slots via `lsblk` + `dmidecode` |
| Copy-to-clipboard for any field | In a resale workflow, users constantly copy-paste model numbers, serials, specs into listings | LOW | Fyne supports clipboard natively via `fyne.CurrentApp().Driver().AllWindows()[0].Clipboard()`. Simple UX win |
| Warranty lookup link generation | Auto-generate manufacturer warranty check URLs from serial + manufacturer | LOW | Map known manufacturers (HP, Dell, Lenovo) to warranty check URLs. Requires a simple lookup table. Low complexity, high value for refurbishers |

### Anti-Features (Commonly Requested, Often Problematic)

Features that seem good but create problems.

| Anti-Feature | Why Requested | Why Problematic | Alternative |
|--------------|---------------|-----------------|-------------|
| Real-time monitoring (CPU temp, fan speed, utilization) | HWiNFO, HWMonitor, `htop` do this; users see them and ask "why not here?" | DeviceScanner is an *inventory* tool, not a *monitoring* tool. Monitoring requires persistent daemon, polling loops, sensor drivers, and fundamentally different architecture. Scope explosion that competes with mature tools. `ghw` explicitly states "inspecting ≠ monitoring" | Defer monitoring to existing tools. Focus on accurate static inventory. Document: "For real-time monitoring, use `sensors` + `htop`" |
| Overclocking / stress testing | CPU-Z has a built-in benchmark; users may expect benchmarking | Requires platform-specific stress implementations, thermal monitoring for safety, and liability concerns. Completely different domain from inventory | Link to existing benchmark tools. Maybe v3: simple stability check pass/fail |
| Remote agent / network scanning | IT departments want to scan networked machines from central console | Requires network transport layer, authentication, agent deployment, security considerations. Entirely different product category (Lansweeper, OCS Inventory already do this) | JSON export enables future integration with remote tools. API endpoint can be added later |
| Selective scan by category (--cpu-only, --ram-only) | Seems efficient to scan only what you need | Hardware discovery is fast (sub-second). Selective scanning adds CLI complexity, partial data bugs, and "why didn't my report include X?" confusion for minimal gain | Full scan always. CLI output can filter display without changing collection. Flag could be added as v1.x enhancement if users demand it |
| Auto-update / auto-check for new versions | "Check for updates on launch" is common in Windows tools | Requires network calls on startup, update infrastructure, signing infrastructure. Adds security surface area and trust concerns for a local tool | Manual update check. Provide a `--version` flag. Version is visible in GUI. Future: simple GitHub release check |
| Pretty graphs and charts | Visual appeal; HWiNFO has sensor graphs | Monitoring territory again. Static spec display doesn't need charts. Adds rendering complexity for no inventory value | Clean tabular/list display. If v2 adds monitoring, then add charts |

## Feature Dependencies

```
System Info Scan (manufacturer, model, serial)
    └──requires──> HAL Interface (the abstraction layer)

CPU Details Scan
    └──requires──> HAL Interface
    └──enhances──> System Info (fills "processor" field in spec sheet)

RAM Details Scan
    └──requires──> HAL Interface
    └──enhances──> System Info (fills "memory" field in spec sheet)

Storage Details Scan
    └──requires──> HAL Interface
    └──requires──> S.M.A.R.T. parsing (for health status — optional dependency)

GPU Details Scan
    └──requires──> HAL Interface
    └──requires──> Display subsystem access (for resolution/refresh)

Tabbed GUI
    └──requires──> All scan modules (tabs are empty without data)
    └──requires──> Fyne AppTabs container

CLI Mode (--cli)
    └──requires──> All scan modules (same data, different display)
    └──conflicts──> Nothing (parallel mode, not alternative)

JSON Export
    └──requires──> Structured data model (all scan results as typed structs)
    └──enhances──> CLI mode (add --json flag)
    └──enhances──> Future API integration

S.M.A.R.T. Health
    └──requires──> smartmontools installed OR raw ioctl access (root)
    └──requires──> HAL Interface (must be behind abstraction for cross-platform)

Copy-to-Clipboard
    └──requires──> Fyne clipboard API (GUI mode only)
    └──conflicts──> CLI mode (use terminal's own copy mechanism)

Warranty Lookup Links
    └──requires──> System Info (manufacturer + serial must be known)
    └──enhances──> Serial Number UX (the "so what" of having serial numbers)
```

### Dependency Notes

- **All scan modules require HAL Interface:** The Hardware Abstraction Layer is the foundation. Every data collection call goes through a `HardwareProvider` interface. This must be designed first and is a prerequisite for all scan features.
- **S.M.A.R.T. requires elevated privileges:** On Linux, S.M.A.R.T. data typically needs `root` or `sudo`. The HAL must handle this gracefully — attempt collection, fall back to "unavailable" if permission denied. Document the `sudo` requirement clearly.
- **GPU resolution/refresh requires display subsystem:** `ghw.GPU()` only gives PCI-level info (vendor, product). Display resolution and refresh rate need X11/Wayland APIs (`xrandr` for X11, `wlr-randr` or `/sys/class/drm` for Wayland). This is a genuine complexity source.
- **JSON Export enhances both modes:** In CLI mode, `--json` flag outputs raw JSON. In GUI mode, an "Export" button saves JSON. Same data model, two access points.
- **Warranty lookup depends on System Info:** Can't generate a warranty URL without manufacturer and serial number. This is a natural dependency that's also a nice v1 differentiator at low cost.

## MVP Definition

### Launch With (v1)

Minimum viable product — what's needed to validate the concept.

- [x] **System Info tab** — Manufacturer, model, SKU, serial number, OS. THE core feature per PROJECT.md
- [x] **CPU tab** — Name, architecture, cores, threads, clock speeds. Table stakes
- [x] **RAM tab** — Total capacity, type, speed, slot usage, form factor. Critical for resale
- [x] **Storage tab** — Drive type, capacity, model, serial. S.M.A.R.T. can show "N/A" if no root
- [x] **GPU/Display tab** — GPU model(s) (dedicated + integrated), VRAM, resolution, refresh rate
- [x] **Tabbed GUI** — Fyne AppTabs layout, organized by category
- [x] **CLI mode** — `--cli` flag, full scan, formatted terminal output
- [x] **JSON data model** — All scan results as typed Go structs, JSON-serializable
- [x] **Serial number prominent** — Highlighted, copyable, first-class citizen in the UI
- [x] **Graceful permission handling** — Show "unavailable" for fields needing root, don't crash

### Add After Validation (v1.x)

Features to add once core is working.

- [ ] **Copy-to-clipboard buttons** — Simple UX win; requires Fyne clipboard support
- [ ] **S.M.A.R.T. health status** — Drive health for refurbishers; requires `smartctl` or root
- [ ] **Warranty lookup links** — Auto-generate URLs from manufacturer + serial
- [ ] **Refurb listing format** — Auto-generate resale listing text/Markdown from specs
- [ ] **`--json` CLI flag** — JSON output for scripting/integration
- [ ] **Selective category filter** — Filter display in CLI without changing collection
- [ ] **dmidecode fallback** — Richer DMI data when run with root (memory module details, chassis type)

### Future Consideration (v2+)

Features to defer until product-market fit is established.

- [ ] **Windows HAL implementation** — Cross-compilation with WMI-based data collection
- [ ] **Battery & Power info** — Laptop-specific; `upower` on Linux, WMI on Windows
- [ ] **Connectivity & Ports** — Wi-Fi/Bluetooth version, USB/Thunderbolt port inventory
- [ ] **Keyboard & Security** — Backlight, layout, TPM, fingerprint
- [ ] **API integration** — Upload JSON scan results to a web service
- [ ] **Report export** — HTML/PDF formatted report generation
- [ ] **Scan history** — Compare current vs. previous scans (useful for "what changed")
- [ ] **Benchmark/stress test** — Simple stability verification (NOT monitoring)

## Feature Prioritization Matrix

| Feature | User Value | Implementation Cost | Priority |
|---------|------------|---------------------|----------|
| System Info (manufacturer, model, serial, OS) | HIGH | LOW | P1 |
| CPU details | HIGH | LOW | P1 |
| RAM details (total + slots) | HIGH | MEDIUM | P1 |
| Storage details (type, capacity, model) | HIGH | LOW | P1 |
| GPU details (model) | HIGH | MEDIUM | P1 |
| Tabbed GUI layout | HIGH | MEDIUM | P1 |
| CLI mode (`--cli`) | HIGH | LOW | P1 |
| JSON data model internally | HIGH | LOW | P1 |
| Serial number UX (prominent, copyable) | HIGH | LOW | P1 |
| Graceful permission handling | HIGH | MEDIUM | P1 |
| Display resolution & refresh rate | MEDIUM | MEDIUM | P2 |
| S.M.A.R.T. health status | HIGH | HIGH | P2 |
| RAM module-level detail (speed, type, form factor per DIMM) | MEDIUM | MEDIUM | P2 |
| Copy-to-clipboard buttons | MEDIUM | LOW | P2 |
| Warranty lookup link generation | MEDIUM | LOW | P2 |
| Refurb listing format output | MEDIUM | MEDIUM | P2 |
| `--json` CLI flag | MEDIUM | LOW | P2 |
| Storage expansion slot detection | LOW | MEDIUM | P3 |
| Battery & power info | MEDIUM | MEDIUM | P3 |
| Connectivity & ports info | MEDIUM | HIGH | P3 |
| Windows HAL implementation | MEDIUM | HIGH | P3 |
| Report export (HTML/PDF) | LOW | MEDIUM | P3 |

**Priority key:**
- P1: Must have for launch
- P2: Should have, add when possible
- P3: Nice to have, future consideration

## Competitor Feature Analysis

| Feature | CPU-Z (Windows) | HWiNFO (Windows) | lshw / inxi (Linux CLI) | Our Approach |
|---------|-----------------|-------------------|--------------------------|--------------|
| System info (mfr, model, serial) | ✅ Full DMI | ✅ Full DMI | ✅ `lshw -short`, `dmidecode` | `ghw.Product()` + `Chassis()` + `BIOS()` + `/sys/class/dmi/id/` fallback |
| CPU details | ✅ Full (name, cores, threads, clocks, cache) | ✅ Full + cache hierarchy | ✅ `lshw -class processor` | `ghw.CPU()` + `/proc/cpuinfo` for clock speeds |
| RAM details | ✅ Full SPD (type, speed, slots, timings) | ✅ Full SPD + XMP profiles | ⚠️ Partial (`lshw` shows total, `dmidecode` shows DIMMs) | `ghw.Memory()` for total + `dmidecode` for per-DIMM details |
| Storage details | ✅ Type, model, size | ✅ Full + S.M.A.R.T. health | ✅ `lsblk` shows type/model | `ghw.Block()` for type/model/size + `smartctl` for health (P2) |
| GPU details | ✅ Full (model, VRAM, driver) | ✅ Full + driver version | ⚠️ Basic (`lspci` shows model) | `ghw.GPU()` for model + display APIs for res/refresh |
| S.M.A.R.T. health | ❌ | ✅ Full | ⚠️ `smartctl` CLI only | P2: `smartctl` integration behind HAL |
| Display resolution/refresh | ✅ | ✅ | ❌ (CLI tools don't show this) | X11/Wayland display APIs |
| GUI | ✅ Tabbed, polished | ✅ Tree+detail panels | ❌ CLI only | Fyne AppTabs — clean, organized |
| CLI mode | ⚠️ Report generation (`-txt=`, `-html=`) | ⚠️ Report generation | ✅ Native | `--cli` flag for immediate formatted output |
| Cross-platform | Windows + Android | Windows + DOS | Linux only | Linux v1, Windows v2 via HAL |
| Real-time monitoring | ⚠️ Clock speeds | ✅ Full sensor monitoring | ❌ (separate tools) | Not in scope — `sensors`/`htop` exist |
| Export/report formats | ✅ TXT, HTML, validation | ✅ TXT, HTML, XML, CSV | ⚠️ `lshw -html`, `-json` | JSON v1, HTML/Markdown v1.x |
| Refurb/resale oriented | ❌ | ❌ | ❌ | ✅ Serial-first, listing format, warranty links |

## Sources

- **`ghw` library** (github.com/jaypipes/ghw) — Primary data source for DeviceScanner. Verified API surface via GitHub README. HIGH confidence.
- **CPU-Z** (cpuid.com) — Industry reference for hardware info tools. Windows-only. Verified feature set via official site. HIGH confidence.
- **HWiNFO** (hwinfo.com) — Most comprehensive hardware info tool. Windows-only. Verified feature claims via official site. HIGH confidence.
- **`lshw` / `inxi`** — Standard Linux CLI hardware info tools. Known from training data (verified ecosystem knowledge). MEDIUM confidence for specific flags.
- **Project context** (PROJECT.md, Hardware_Specification.md, DeviceScanner_Suggestions.md) — Project's own definition of scope and requirements. HIGH confidence.

---
*Feature research for: Hardware scanner / system inventory for Linux (refurb/resale workflow)*
*Researched: 2026-05-14*