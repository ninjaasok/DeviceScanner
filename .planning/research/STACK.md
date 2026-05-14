# Stack Research

**Domain:** Native Linux hardware scanner with Fyne GUI (Go)
**Researched:** 2026-05-14
**Confidence:** HIGH

## Recommended Stack

### Core Technologies

| Technology | Version | Purpose | Why Recommended |
|------------|---------|---------|-----------------|
| Go | 1.24.x (1.24.4 LTS) | Programming language | Latest stable release line. Fyne requires ≥1.19, ghw requires ≥1.21. Go 1.24 is the sweet spot — mature, fast compile times, excellent cross-compilation. Go 1.26 is available but 1.24.x is the current LTS-grade stable for production projects. |
| Fyne | v2.7.4 | GUI framework | Only mature cross-platform Go GUI toolkit with native rendering. 28k+ GitHub stars, active releases (v2.7.4 released May 2026). Material Design-inspired, declarative API, supports X11/Wayland natively. Built-in `container.AppTabs` matches the tabbed layout requirement perfectly. |
| ghw | v0.24.0 | Hardware discovery library | The de facto Go library for hardware inspection. 1.9k stars, maintained by jaypipes. Covers CPU, Memory, Block (storage), GPU, Network, PCI, Chassis, BIOS, Baseboard, Product, Topology, Accelerator. Works without root. Linux + Windows support. v0.24.0 released April 2026. |
| ghw/pcidb | v1.1.1 | PCI vendor/product database | Dependency of ghw. Provides PCI ID database for looking up GPU vendors, product names, classes. Bundled locally — no external lookups needed. |

### Supporting Libraries

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `golang.org/x/sys` | latest | Low-level system calls | Required by ghw (transitive). Used for `unix.Sysctl` on macOS and other OS-specific calls. Don't import directly unless needed. |
| `github.com/dselans/dmidecode` | latest | Parse dmidecode output | Use as a **fallback** when ghw cannot retrieve serial numbers / DMI data without root. Parse `dmidecode` command output for System Info (manufacturer, model, SKU, serial). Low star count (36) but fills ghw gaps. |
| `github.com/anoopengineer/edidparser` | latest | Parse EDID display data | Use to extract resolution, refresh rate, and panel type from display EDID data. ghw does not cover display specs. Small library (29 stars) but functional for this niche. MEDIUM confidence — may need custom parsing as fallback. |
| `fyne.io/fyne/v2/cmd/fyne` | v2.7.4 | Fyne packaging tool | Required for building release packages. `fyne package` and `fyne install` commands. Dev-only dependency. |
| `github.com/fyne-io/fyne-cross` | latest | Cross-compilation | Only needed when building Windows binaries from Linux. Uses Docker. |
| `encoding/json` | stdlib | JSON serialization | Standard library. Used for structured JSON output of scan data. No third-party JSON library needed. |
| `os/exec` | stdlib | Execute system commands | Used to shell out to `smartctl` (for S.M.A.R.T. data), `xrandr` (for display info), and `dmidecode` (fallback). These tools aren't available as Go libraries. |
| `flag` | stdlib | CLI flag parsing | Used for `--cli` flag. Simple enough for this use case — no need for cobra or other CLI frameworks. |

### Development Tools

| Tool | Purpose | Notes |
|------|---------|-------|
| `gcc` / `build-essential` | C compiler for CGo | Fyne requires CGo. On Linux: `apt install build-essential`. On Fedora: `dnf install gcc`. |
| `libgl1-mesa-dev` + `libx11-dev` | X11/GL headers | Required for Fyne compilation on Linux. `apt install libgl1-mesa-dev libx11-dev libxext-dev` |
| `wayland-protocols` + `libwayland-dev` | Wayland headers | Required for Wayland backend. `apt install wayland-protocols libwayland-dev libxkbcommon-dev` |
| `smartmontools` | S.M.A.R.T. disk health | System dependency — `smartctl` binary is invoked by the scanner, not linked. Must be present on target system for disk health. |
| `dmidecode` | DMI/SMBIOS data | System dependency — used as fallback for serial numbers when ghw can't read without root. Must be present on target system (usually pre-installed). |
| `go vet` | Static analysis | Run as part of CI/linting. Built into Go toolchain. |
| `golangci-lint` | Linting | Recommended for code quality. `go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest` |

## Installation

```bash
# Core dependencies (Debian/Ubuntu)
sudo apt install build-essential libgl1-mesa-dev libx11-dev libxext-dev \
  wayland-protocols libwayland-dev libxkbcommon-dev smartmontools dmidecode

# Core dependencies (Fedora)
sudo dnf install gcc mesa-libGL-devel libX11-devel libXext-devel \
  wayland-devel libxkbcommon-devel smartmontools dmidecode

# Go module initialization
go mod init github.com/yourorg/devicescanner

# Core libraries
go get github.com/jaypipes/ghw@v0.24.0
go get fyne.io/fyne/v2@v2.7.4

# Supporting libraries
go get github.com/dselans/dmidecode
go get github.com/anoopengineer/edidparser

# Dev tools (optional)
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
go install fyne.io/fyne/v2/cmd/fyne@latest   # only needed for packaging

# Tidy
go mod tidy
```

## Alternatives Considered

| Category | Recommended | Alternative | When to Use Alternative |
|----------|-------------|-------------|-------------------------|
| GUI Framework | Fyne v2 | Gio UI | If you need lower-level GPU control or are building for Android-first. Gio is more complex but more flexible for custom renderers. Not needed here — Fyne's AppTabs and Table widgets are a better fit. |
| GUI Framework | Fyne v2 | Wails | If you prefer HTML/CSS/JS for UI (WebView-based). Wails wraps a web renderer. Heavier binary, not truly native. Fyne gives native rendering without web runtime. |
| GUI Framework | Fyne v2 | Dear ImGui (via cimgui-go) | If building a debugging/tool UI where immediate-mode is preferred. Not suitable for end-user applications. |
| Hardware Library | ghw | Manual /proc & /sys parsing | Only if you need data ghw doesn't provide (like display resolution). ghw should be primary; manual parsing is fallback. |
| Hardware Library | ghw | lshw output parsing | Don't use — shell out to `lshw` is slower, requires root for full data, and parsing is fragile. ghw reads `/sys` and `/proc` directly. |
| CLI Framework | stdlib `flag` | cobra | Only if the CLI grows complex (subcommands, completion, help templates). For `--cli` flag only, `flag` is sufficient. |
| JSON | encoding/json | jsoniter / sonic | Only if JSON serialization becomes a bottleneck (unlikely — scan output is small). stdlib is fine. |
| Cross-compile | fyne-cross | manual GOOS/GOOS setup | fyne-cross with Docker is simpler and handles CGo cross-compilation. Manual setup is error-prone with CGo. |

## What NOT to Use

| Avoid | Why | Use Instead |
|-------|-----|-------------|
| `lshw` command parsing | Requires root for full data, slower than ghw (subprocess spawn), fragile text parsing | `ghw` library — reads `/sys` and `/proc` directly, no root needed |
| `neofetch` / `fastfetch` | Screen-scraping approach, not a library — designed for terminal display, not structured data | `ghw` for structured data, then format your own display |
| `os/exec` calls for data ghw already provides | Subprocess overhead, fragile, security risk | `ghw` API calls — direct, typed, no shell parsing |
| GTK via gotk3/gotk4 | Requires CGlib/GTK runtime on target system (violates static binary requirement). Complex CGo bindings. | Fyne — self-contained rendering, no GTK dependency |
| Qt via therecipe/qt | Heavy CGo wrapper around Qt. Massive build complexity. Binary sizes huge. | Fyne — lightweight, pure Go rendering pipeline |
| Wails | WebView runtime dependency (ships Chromium). Not native. Larger binary. No offline static binary possible. | Fyne — native OpenGL rendering, no web runtime |
| cobra | Overkill for single `--cli` flag | stdlib `flag` package |
| viper | Overkill for this tool — no complex config needed yet | Simple JSON file or environment variables if needed later |
| Custom /proc + /sys parsing for data ghw covers | Reinventing the wheel, fragile across kernel versions, duplicated effort | `ghw` — community maintained, tested across kernel versions |

## Stack Patterns by Variant

**If targeting headless Linux server (no GUI session):**
- Build with `--cli` flag as primary mode
- Fyne still compiles but won't render without a display server
- Consider `fyne.NewAppWithID()` + check for display availability, falling back to CLI
- The HAL pattern makes this clean — same data collection, different presentation

**If building Windows binary from Linux:**
- Use `fyne-cross` Docker tool for cross-compilation
- Install `gcc-mingw-w64-x86-64` for Windows target
- HAL interface means swapping `LinuxProvider` for `WindowsProvider`
- On Windows, ghw uses WMI queries instead of /proc + /sys

**If static binary is mandatory (no CGo):**
- Cannot use Fyne (Fyne requires CGo for OpenGL/GLFW)
- Would need to drop GUI requirement entirely and be CLI-only
- Alternative: build with CGo but link statically on Linux using `CGO_LDFLAGS="-static"`
- Fyne supports static builds: `CGO_ENABLED=1 CGO_LDFLAGS="-static" go build ...`

## Version Compatibility

| Package A | Compatible With | Notes |
|-----------|-----------------|-------|
| ghw v0.24.0 | Go ≥ 1.21 | go.mod specifies `go 1.21` |
| Fyne v2.7.4 | Go ≥ 1.19 | go.mod specifies `go 1.19`. Tested up to Go 1.26. |
| ghw v0.24.0 | Fyne v2.7.4 | No shared dependencies except `golang.org/x/sys` — compatible |
| ghw v0.24.0 | Linux kernel | Reads `/sys` and `/proc` — compatible with kernel 4.x+, tested extensively |
| ghw v0.24.0 | Windows | WMI-based provider works on Windows 10+, partial macOS support |
| `dselans/dmidecode` | `dmidecode` v3.x+ | Parses output format from dmidecode 3.x. System must have binary installed. |
| `anoopengineer/edidparser` | Linux `/sys/class/drm` | Reads EDID binary data from sysfs. Works on Linux with DRM/KMS. |

## Key Architecture Recommendations

### HAL (Hardware Abstraction Layer) Pattern

The project must define a `HardwareProvider` interface that the GUI and CLI both consume:

```go
package hal

type HardwareProvider interface {
    SystemInfo() (*SystemInfo, error)
    CPUInfo() (*CPUInfo, error)
    MemoryInfo() (*MemoryInfo, error)
    StorageInfo() (*StorageInfo, error)
    GPUInfo() (*GPUInfo, error)
    DisplayInfo() (*DisplayInfo, error)
}
```

- `LinuxProvider` uses ghw + system command fallbacks
- `WindowsProvider` (future) uses ghw (WMI backend) + WMI queries
- `MockProvider` for testing GUI without real hardware

### Data Sources Priority (Linux)

| Data | Primary Source | Fallback Source |
|------|---------------|-----------------|
| System (manufacturer, model, serial) | ghw `Product()` / `Baseboard()` | `dmidecode` command parsing |
| CPU (name, cores, threads) | ghw `CPU()` | `/proc/cpuinfo` parsing |
| RAM (capacity, type, slots) | ghw `Memory()` | `dmidecode -t memory` |
| Storage (type, capacity) | ghw `Block()` | `lsblk` command parsing |
| S.M.A.R.T. health | `smartctl --json` via `os/exec` | Not available otherwise |
| GPU (name, VRAM) | ghw `GPU()` + PCI db | `lspci` command parsing |
| Display (resolution, refresh) | `xrandr --json` via `os/exec` or EDID parsing | `/sys/class/drm/*/modes` |
| Serial number | ghw `Product().SerialNumber` | `dmidecode -s system-serial-number` (needs root) |

## Sources

- `/fyne-io/docs.fyne.io` — Fyne AppTabs, Table, List, data binding, installation docs (HIGH confidence)
- GitHub `jaypipes/ghw` — Hardware discovery library README, v0.24.0 release (May 2026), API coverage (HIGH confidence)
- GitHub `fyne-io/fyne` — v2.7.4 release (May 2026), 28k stars, cross-compilation docs (HIGH confidence)
- Go download page — Go 1.26.3 latest, 1.24.x recommended for stability (HIGH confidence)
- GitHub `dselans/dmidecode` — dmidecode output parser (MEDIUM confidence — 36 stars, active)
- GitHub `anoopengineer/edidparser` — EDID binary parser (LOW confidence — 29 stars, niche)

---
*Stack research for: DeviceScanner (Go/Fyne Linux hardware scanner)*
*Researched: 2026-05-14*