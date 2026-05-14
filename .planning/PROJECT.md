# DeviceScanner

## What This Is

DeviceScanner is a native Linux application that collects and displays detailed hardware specifications from a computer. Built for tech resale and refurb workflows, it presents specs in a clean, human-readable format while storing structured JSON data internally for future API integration. It runs as a GUI by default (Fyne) or as a CLI with a `--cli` flag.

## Core Value

Accurately collect and present hardware specs — especially serial number — so refurbishers can list machines, look up warranty/service info, and make informed resale decisions.

## Requirements

### Validated

(None yet — ship to validate)

### Active

- [ ] Scan and display System Info (manufacturer, model name, SKU, serial number)
- [ ] Scan and display CPU details (name, architecture, core/thread count, clock speeds)
- [ ] Scan and display RAM details (capacity, type, speed, slot usage, form factor)
- [ ] Scan and display Storage details (drive type, capacity, health/S.M.A.R.T status)
- [ ] Scan and display GPU details (dedicated/integrated, VRAM, resolution, refresh rate)
- [ ] Display all specs in a tabbed GUI layout (General, Storage, Display tabs)
- [ ] Support CLI mode via `--cli` flag (full scan, formatted output to terminal)
- [ ] Use Hardware Abstraction Layer (HAL) pattern for hardware data collection
- [ ] Store collected data as structured JSON for future API integration
- [ ] Cross-compilation support for Windows (HAL interface enables clean Windows implementation)

### Out of Scope

- Battery & Power info — deferred to v2 (laptop-specific, not critical for refurb listing)
- Connectivity & Ports — deferred to v2 (useful but not core to resale)
- Additional Features (keyboard, security) — deferred to v2
- Web API / server integration — future milestone, not v1
- Mobile app — out of scope entirely
- Selective CLI category scanning — full scan only for v1

## Context

- Target is Linux (primary), with Windows cross-compilation planned as next milestone
- Language: Go with Fyne GUI framework
- Hardware data sources: `ghw` library, `/proc`, `/sys`, `dmidecode`
- Serial number is especially important for looking up brand computer warranties and service info online
- Single user tool for now, but JSON data model designed for future API upload
- The Hardware Specification List document defines the full spec coverage target across all versions

## Constraints

- **Tech Stack**: Go + Fyne — native performance and cross-compilation
- **Platform**: Linux first, Windows later via cross-compilation
- **Data Sources**: Linux system files and libraries (`ghw`, `/proc`, `/sys`, `dmidecode`)
- **HAL Required**: Hardware collection must be behind an interface so Windows support is a clean add, not a refactor
- **Static Binary**: Build should produce statically linked binaries requiring no external libraries

## Key Decisions

| Decision | Rationale | Outcome |
|----------|-----------|---------|
| Go over Rust | Simpler development, excellent `ghw` library, faster time-to-value | — Pending |
| Fyne for GUI | Native rendering on X11/Wayland, cross-platform, good Go ecosystem | — Pending |
| HAL architecture pattern | Enables clean Windows implementation later without refactoring Linux code | — Pending |
| Core specs first (v1) | System/CPU/RAM/Storage/GPU are what buyers care about most | — Pending |
| JSON data model internally | Future-proofs for API integration without changing scan logic | — Pending |

## Evolution

This document evolves at phase transitions and milestone boundaries.

**After each phase transition** (via `/gsd-transition`):
1. Requirements invalidated? → Move to Out of Scope with reason
2. Requirements validated? → Move to Validated with phase reference
3. New requirements emerged? → Add to Active
4. Decisions to log? → Add to Key Decisions
5. "What This Is" still accurate? → Update if drifted

**After each milestone** (via `/gsd-complete-milestone`):
1. Full review of all sections
2. Core Value check — still the right priority?
3. Audit Out of Scope — reasons still valid?
4. Update Context with current state

---
*Last updated: 2026-05-14 after initialization*