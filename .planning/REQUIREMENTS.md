# Requirements: DeviceScanner

**Defined:** 2026-05-14
**Core Value:** Accurately collect and present hardware specs — especially serial number — so refurbishers can list machines, look up warranty/service info, and make informed resale decisions.

## v1 Requirements

Requirements for initial release. Each maps to roadmap phases.

### System Info

- [x] **SYS-01**: User can view Manufacturer name (e.g., HP, Lenovo, ASUS)
- [x] **SYS-02**: User can view Model Name (e.g., ThinkPad X1 Carbon Gen 9)
- [x] **SYS-03**: User can view Product Number/SKU
- [x] **SYS-04**: User can view Serial Number (critical for warranty lookups)
- [x] **SYS-05**: User can view Operating System (name and version)
- [x] **SYS-06**: Serial number is displayed prominently and is easy to copy

### Processor (CPU)

- [ ] **CPU-01**: User can view Full CPU Name (e.g., AMD Ryzen 7 5800X)
- [ ] **CPU-02**: User can view Architecture (e.g., x64, ARM)
- [ ] **CPU-03**: User can view Core/Thread count (e.g., 8 Cores / 16 Threads)
- [ ] **CPU-04**: User can view Base and Turbo clock speeds

### Memory (RAM)

- [ ] **RAM-01**: User can view Total Memory Capacity (e.g., 16 GB or 32 GB)
- [ ] **RAM-02**: User can view Memory Type (DDR4, DDR5, LPDDR4x)
- [ ] **RAM-03**: User can view Memory Speed (e.g., 3200 MHz)
- [ ] **RAM-04**: User can view Total Memory Slots on the motherboard
- [ ] **RAM-05**: User can view Used Slots (e.g., "1 of 2 used")
- [ ] **RAM-06**: User can view Form Factor (DIMM for Desktop, SO-DIMM for Laptop)

### Storage (Drive)

- [ ] **STOR-01**: User can view Drive Type (NVMe SSD, SATA SSD, or HDD)
- [ ] **STOR-02**: User can view Drive Capacity (e.g., 512 GB)
- [ ] **STOR-03**: User can view Drive Model and Serial Number
- [ ] **STOR-04**: User can view S.M.A.R.T. Health Status (or "Unavailable" if no root)
- [ ] **STOR-05**: User can view Power-on Hours for the drive

### Graphics & Display

- [ ] **GPU-01**: User can view Dedicated GPU model (if present)
- [ ] **GPU-02**: User can view Integrated GPU model (if present)
- [ ] **GPU-03**: User can view VRAM amount for each GPU
- [ ] **GPU-04**: User can view Display Resolution (e.g., 1920x1080)
- [ ] **GPU-05**: User can view Display Refresh Rate (e.g., 60Hz, 120Hz)
- [ ] **GPU-06**: User can view Panel Type (IPS, OLED, TN, VA — or "Unavailable")

### CLI Mode

- [ ] **CLI-01**: User can run `devicescanner --cli` to get full hardware scan in terminal
- [ ] **CLI-02**: CLI output displays all hardware categories in formatted, readable layout
- [ ] **CLI-03**: CLI output is also available as JSON for future API integration

### GUI Mode

- [ ] **GUI-01**: App launches in GUI mode by default (no flags needed)
- [ ] **GUI-02**: GUI displays hardware data in a tabbed layout (General, Storage, Display)
- [ ] **GUI-03**: General tab shows System Info, CPU, and RAM data
- [ ] **GUI-04**: Storage tab shows Storage drives and S.M.A.R.T. data
- [ ] **GUI-05**: Display tab shows GPU and display information
- [ ] **GUI-06**: App handles missing/inaccessible data gracefully (shows "Unavailable", not errors)
- [ ] **GUI-07**: Copy-to-clipboard works for any displayed field

### Architecture

- [ ] **ARCH-01**: Hardware collection uses a Hardware Abstraction Layer (HAL) interface
- [ ] **ARCH-02**: HAL interface enables clean Windows implementation without refactoring Linux code
- [ ] **ARCH-03**: Domain models are defined before any HAL implementation
- [ ] **ARCH-04**: All hardware data is stored as structured JSON internally

## v2 Requirements

Deferred to future release. Tracked but not in current roadmap.

### Battery & Power

- **BATT-01**: User can view Battery Health percentage
- **BATT-02**: User can view Battery Cycle Count
- **BATT-03**: User can view Charger Wattage

### Connectivity

- **CONN-01**: User can view Wi-Fi Standard (e.g., Wi-Fi 6, Wi-Fi 6E)
- **CONN-02**: User can view Bluetooth Version
- **CONN-03**: User can view Ethernet availability and speed
- **CONN-04**: User can view I/O Ports inventory (USB-C, Thunderbolt, HDMI, DisplayPort)

### Features

- **FEAT-01**: User can view Keyboard layout (US, UK, Nordic)
- **FEAT-02**: User can view Security features (Fingerprint reader, TPM 2.0)
- **FEAT-03**: User can view Webcam resolution and IR support

### Differentiators

- **DIFF-01**: App generates warranty lookup URL from serial number and manufacturer
- **DIFF-02**: App generates refurb-optimized spec sheet for resale listings
- **DIFF-03**: App shows storage expansion slot availability (M.2/SATA bays)

## Out of Scope

Explicitly excluded. Documented to prevent scope creep.

| Feature | Reason |
|---------|--------|
| Real-time monitoring (CPU temp, fan speed) | DeviceScanner is an inventory tool, not a monitoring tool. Monitoring requires different architecture and competes with mature tools like `sensors` and `htop` |
| Overclocking/stress testing | Benchmarking is a different domain; liability concerns; completely separate from inventory |
| Remote agent/network scanning | Entirely different product category (Lansweeper, OCS Inventory). JSON export enables future integration |
| Selective CLI category scanning | Full scan is fast (sub-second); partial scans add complexity for minimal gain |
| Mobile app | Web-first, desktop-native tool; mobile later if demand exists |
| Web API/server integration | Future milestone; v1 focuses on local-only tool |

## Traceability

Which phases cover which requirements. Updated during roadmap creation.

| Requirement | Phase | Status |
|-------------|-------|--------|
| SYS-01 | Phase 2 | ✓ Complete |
| SYS-02 | Phase 2 | ✓ Complete |
| SYS-03 | Phase 2 | ✓ Complete |
| SYS-04 | Phase 2 | ✓ Complete |
| SYS-05 | Phase 2 | ✓ Complete |
| SYS-06 | Phase 2 | ✓ Complete |
| CPU-01 | Phase 1 | Pending |
| CPU-02 | Phase 1 | Pending |
| CPU-03 | Phase 1 | Pending |
| CPU-04 | Phase 1 | Pending |
| RAM-01 | Phase 1 | Pending |
| RAM-02 | Phase 1 | Pending |
| RAM-03 | Phase 1 | Pending |
| RAM-04 | Phase 1 | Pending |
| RAM-05 | Phase 1 | Pending |
| RAM-06 | Phase 1 | Pending |
| STOR-01 | Phase 1 | Pending |
| STOR-02 | Phase 1 | Pending |
| STOR-03 | Phase 1 | Pending |
| STOR-04 | Phase 1 | Pending |
| STOR-05 | Phase 1 | Pending |
| GPU-01 | Phase 1 | Pending |
| GPU-02 | Phase 1 | Pending |
| GPU-03 | Phase 1 | Pending |
| GPU-04 | Phase 1 | Pending |
| GPU-05 | Phase 1 | Pending |
| GPU-06 | Phase 1 | Pending |
| CLI-01 | Phase 3 | Pending |
| CLI-02 | Phase 3 | Pending |
| CLI-03 | Phase 3 | Pending |
| GUI-01 | Phase 4 | Pending |
| GUI-02 | Phase 4 | Pending |
| GUI-03 | Phase 4 | Pending |
| GUI-04 | Phase 4 | Pending |
| GUI-05 | Phase 4 | Pending |
| GUI-06 | Phase 4 | Pending |
| GUI-07 | Phase 4 | Pending |
| ARCH-01 | Phase 1 | Pending |
| ARCH-02 | Phase 1 | Pending |
| ARCH-03 | Phase 1 | Pending |
| ARCH-04 | Phase 1 | Pending |

**Coverage:**
- v1 requirements: 43 total
- Mapped to phases: 43
- Unmapped: 0 ✓

---
*Requirements defined: 2026-05-14*
*Last updated: 2026-05-14 after roadmap creation*