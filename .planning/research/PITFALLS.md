# Pitfalls Research

**Domain:** Linux Hardware Scanner / Tech Resale Tool
**Researched:** 2026-05-14
**Confidence:** MEDIUM

## Critical Pitfalls

### Pitfall 1: ghw memory module data is Windows-only on Linux

**What goes wrong:**
`ghw.Memory().Modules` returns nil/empty on Linux. The ghw library explicitly documents this as a known gap — memory slot info (type, speed, form factor per DIMM) only works via WMI on Windows. Users see "Memory: N/A" or empty slot details.

**Why it happens:**
The ghw maintainers haven't implemented Linux sysfs traversal for DIMM details. The library uses `/sys/class/dmi/id/` on Linux but only for basic product info, not memory module details.

**How to avoid:**
In the HAL Linux implementation, fall back to parsing `/sys/class/dmi/id/` or running `dmidecode -t memory` (requires root) when ghw returns empty module data. Document this in the HAL interface.

**Warning signs:**
- `ghw.Memory().Modules` returns empty slice on Linux
- DIMM details show as "Unknown" or "N/A"

**Phase to address:**
Phase 2 (HAL Interface + Linux Implementation)

---

### Pitfall 2: S.M.A.R.T. health requires external tool

**What goes wrong:**
No mature Go library exists for S.M.A.R.T. data. Calling `smartctl --json` via `os/exec` is the standard approach, but this:
- Requires `smartmontools` installed on the system
- May require root for some S.M.A.R.T. queries
- Parsing JSON output is fragile if smartctl output format changes

**Why it happens:**
S.M.A.R.T. is a disk firmware feature — accessing it requires either privileged ioctls (root) or a tool like smartctl that already handles the protocol.

**How to avoid:**
In the HAL, make S.M.A.R.T. collection optional with graceful degradation. If `smartctl` isn't available or returns an error, set disk health to "Unavailable" rather than failing the entire scan.

**Warning signs:**
- `smartctl --json /dev/sda` returns non-zero exit code
- smartmontools package not installed

**Phase to address:**
Phase 2 (HAL Interface + Linux Implementation)

---

### Pitfall 3: Serial number retrieval without root

**What goes wrong:**
DMI/system information (serial number, product SKU, manufacturer) typically requires root access via `dmidecode`. Without root, `/sys/class/dmi/id/` may be readable but often returns "Unknown" or is empty.

**Why it happens:**
 BIOS/system firmware data is considered sensitive. Many Linux distributions restrict access to DMI data even for non-privileged users.

**How to avoid:**
The HAL must handle partial data gracefully. If serial number is unreadable without root, use the ghw product info fallback (which sometimes works without root) and document that running as root gives full details.

**Warning signs:**
- `dmidecode -s system-serial-number` requires sudo
- ghw.Product() returns serial "Unknown"

**Phase to address:**
Phase 2 (HAL Interface + Linux Implementation)

---

### Pitfall 4: Display info requires X11/Wayland session

**What goes wrong:**
Resolution, refresh rate, panel type from `xrandr --json` require an active X11 or Wayland session. Running the CLI over SSH (headless) returns no display data.

**Why it happens:**
Display hardware enumeration happens at the compositor level, not kernel level. There's no sysfs equivalent for current display mode.

**How to avoid:**
In the HAL, make display info collection fail gracefully for headless environments. Check if `$DISPLAY` is set and `xrandr` succeeds before attempting collection. On Wayland, `wlr-randr` may work for wlroots compositors but has limited support.

**Warning signs:**
- `xrandr --json` fails with "can't open display"
- `$DISPLAY` is empty or unset

**Phase to address:**
Phase 2 (HAL Interface + Linux Implementation)

---

### Pitfall 5: NVIDIA VRAM detection requires proprietary driver

**What goes wrong:**
Reading NVIDIA VRAM requires `nvidia-smi` or reading from `/proc/driver/nvidia` sysfs. If the NVIDIA driver isn't loaded, VRAM shows as 0 or unavailable.

**Why it happens:**
NVIDIA's closed-source driver doesn't expose VRAM info via standard sysfs paths like AMD does.

**How to avoid:**
In the GPU HAL section, check for NVIDIA first via `lspci | grep -i nvidia`. If found, try `nvidia-smi --query-gpu=memory.total --format=csv,noheader,nounits` as fallback. AMD and Intel have documented sysfs paths.

**Warning signs:**
- `nvidia-smi` not found or returns error
- VRAM shows 0 on NVIDIA GPU

**Phase to address:**
Phase 2 (HAL Interface + Linux Implementation)

---

## Technical Debt Patterns

| Shortcut | Immediate Benefit | Long-term Cost | When Acceptable |
|----------|-------------------|----------------|-----------------|
| Skip HAL, call ghw directly in UI | Faster Phase 1 delivery | Windows support impossible without full refactor | Never — HAL is project requirement |
| Hard-code smartctl path | Simpler code | Won't work if smartctl isn't in PATH | Only if we bundle smartmontools |
| Assume X11 always available | Simpler display detection | Breaks on headless servers, Wayland-only | Never — must handle gracefully |
| Parse smartctl text output | Works without json flag | Fragile if output format changes | Only as fallback if --json fails |

## Integration Gotchas

| Integration | Common Mistake | Correct Approach |
|-------------|----------------|------------------|
| ghw library | Using ghw types directly in domain | Translate ghw types to internal models in HAL adapter |
| smartctl | Assuming it's always installed | Check `which smartctl` before calling; degrade gracefully |
| dmidecode | Running without checking root | Check if output contains "Unknown"; fall back to ghw product |

## Performance Traps

| Trap | Symptoms | Prevention | When It Breaks |
|------|----------|------------|-----------------|
| Multi-disk scan blocking UI | GUI freezes during scan | Make hardware collection async; show loading state | On machines with many disks |
| Blocking `dmidecode` calls | Slow startup (2-5s for full scan) | Run in goroutine with timeout; cache results | When dmidecode takes long |
| Synchronous S.M.A.R.T. scan | Each drive adds 1-2s to total scan | Parallel disk scans with goroutines | Systems with many drives |

## Security Mistakes

| Mistake | Risk | Prevention |
|---------|------|------------|
| Storing serial numbers in plain text | Privacy leak if device data is compromised | Document that data is for local use only; don't auto-upload |
| Running dmidecode without validation | Could crash on malformed DMI data | Wrap in recover(); fall back to partial data |
| Shell injection in smartctl path | RCE if path is user-controlled | Never pass unsanitized user input to exec.Command |

## UX Pitfalls

| Pitfall | User Impact | Better Approach |
|---------|-------------|------------------|
| "N/A" everywhere on permission error | Confusing — user doesn't know what to fix | Show "Run with sudo for full details" message |
| Empty display tab on headless | User thinks app is broken | Detect headless mode; show "Display info requires X11/Wayland" |
| Slow scan with no progress indicator | User clicks away thinking it's hung | Show "Scanning..." with progress; report what it's checking |

## "Looks Done But Isn't" Checklist

- [ ] **Serial number:** Often shows "Unknown" — verify it actually retrieves real serial on test hardware
- [ ] **S.M.A.R.T.:** Returns empty on SSDs without power-on hours support — verify with `smartctl -a`
- [ ] **RAM slots:** Shows empty on Linux without root — test with `dmidecode -t memory`
- [ ] **GPU VRAM:** NVIDIA may show 0 unless driver is loaded — test on NVIDIA and AMD systems
- [ ] **Display info:** Fails silently over SSH — test headless scenario

## Recovery Strategies

| Pitfall | Recovery Cost | Recovery Steps |
|---------|---------------|----------------|
| ghw Memory.Modules empty | LOW | Add dmidecode fallback in HAL; no structural changes |
| smartctl not installed | MEDIUM | Document as runtime dependency; detect and warn user |
| Serial returns "Unknown" | LOW | Document that root may be needed; ghw fallback is already in place |
| Display info unavailable | LOW | Graceful degradation; show "unavailable" not error |

## Pitfall-to-Phase Mapping

| Pitfall | Prevention Phase | Verification |
|---------|------------------|--------------|
| ghw memory module gap | Phase 2 (HAL Linux) | Test on real hardware with multiple DIMMs; verify slot count matches |
| smartctl external dep | Phase 2 (HAL Linux) | Verify on system without smartmontools; should degrade gracefully |
| Serial without root | Phase 2 (HAL Linux) | Test as non-root user; verify "Unknown" vs missing |
| Display headless | Phase 2 (HAL Linux) | Test over SSH; verify "unavailable" message, not crash |
| NVIDIA VRAM | Phase 2 (HAL Linux) | Test on NVIDIA system; verify VRAM shows non-zero |

## Sources

- ghw GitHub issues: Linux memory module detection gap
- smartmontools documentation: smartctl JSON output format
- Go forum: Graceful degradation patterns for hardware detection
- Hardware scanner best practices: lshw, inxi source code

---
*Pitfalls research for: DeviceScanner*
*Researched: 2026-05-14*