//go:build linux

package linux

import (
	"bufio"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/jaypipes/ghw"
	"github.com/user/devicescanner/internal/model"
)

// CollectMemory gathers memory information from ghw with dmidecode fallback for module details.
// Note: ghw.Memory().Modules is empty on Linux (known pitfall) - dmidecode is used as fallback.
func (l *LinuxCollector) CollectMemory() (model.MemoryInfo, error) {
	info := model.MemoryInfo{}

	ghwInfo, err := l.ensureGhw()
	if err != nil {
		return info, err
	}

	if ghwInfo.Memory == nil {
		return info, nil
	}

	ghwMem := ghwInfo.Memory

	// TotalBytes: prefer sum of module capacities (installed RAM) over ghw (usable RAM)
	// Users want to see 16GB installed, not 15.9 GiB usable
	memType, memSpeed, modules := l.parseMemoryModules()
	info.Type = memType
	info.Speed = memSpeed
	info.Modules = modules

	var installedTotal uint64
	for _, m := range modules {
		installedTotal += uint64(m.Capacity)
	}

	if installedTotal > 0 {
		info.TotalBytes = model.ByteSize(installedTotal)
	} else {
		info.TotalBytes = model.ByteSize(ghwMem.TotalPhysicalBytes)
	}
	info.TotalHuman = info.TotalBytes.RAMAdvertised()

	// Derive slot counts from dmidecode modules if sysfs detection failed
	info.TotalSlots = l.detectTotalSlots()
	info.UsedSlots = l.detectUsedSlots(ghwMem)
	if len(modules) > 0 {
		if info.UsedSlots == 0 {
			populated := 0
			for _, m := range modules {
				if m.Capacity > 0 {
					populated++
				}
			}
			info.UsedSlots = populated
		}
		if info.TotalSlots == 0 {
			info.TotalSlots = len(modules)
		}
	}

	// If dmidecode failed to get type, try ghw (usually empty on Linux but worth checking)
	if info.Type == model.MemoryUnknown && ghwMem.TotalPhysicalBytes > 0 {
		// ghw doesn't expose memory type on Linux - leave as Unknown
	}

	return info, nil
}

// detectTotalSlots attempts to find total memory slot count from sysfs.
func (l *LinuxCollector) detectTotalSlots() int {
	// Try /sys/class/dmi/id/memory_device_count (some systems have this)
	data, err := os.ReadFile("/sys/class/dmi/id/memory_device_count")
	if err == nil {
		if count, err := strconv.Atoi(strings.TrimSpace(string(data))); err == nil && count > 0 {
			return count
		}
	}

	// Fallback: count memory devices in /sys/class/dmi/id/
	if entries, err := os.ReadDir("/sys/class/dmi/id/"); err == nil {
		count := 0
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), "mem-") {
				count++
			}
		}
		if count > 0 {
			return count
		}
	}

	// Unable to determine - return 0 (unknown)
	return 0
}

// detectUsedSlots counts populated DIMM slots from ghw or sysfs.
func (l *LinuxCollector) detectUsedSlots(ghwMem *ghw.MemoryInfo) int {
	// ghw.Modules is empty on Linux, so we count via sysfs
	if entries, err := os.ReadDir("/sys/class/dmi/id/"); err == nil {
		count := 0
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), "mem-") {
				// Check if slot is populated by checking if size file has non-zero value
				sizePath := "/sys/class/dmi/id/" + e.Name() + "/size"
				if sizeData, err := os.ReadFile(sizePath); err == nil {
					sizeStr := strings.TrimSpace(string(sizeData))
					if size, err := strconv.ParseUint(sizeStr, 10, 64); err == nil && size > 0 {
						count++
					}
				}
			}
		}
		if count > 0 {
			return count
		}
	}

	return 0
}

// parseMemoryModules runs dmidecode and parses memory module information.
func (l *LinuxCollector) parseMemoryModules() (model.MemoryType, model.Field[uint32], []model.MemoryModule) {
	output, err := runCommand(l.options.DmidecodePath, "-t", "memory")
	if err != nil {
		// dmidecode failed (likely no root access) - return empty modules with Unknown type
		return model.MemoryUnknown, model.Field[uint32]{Value: 0, Status: model.PermissionDenied}, nil
	}

	return parseDmidecodeMemory(output)
}

// parseDmidecodeMemory parses dmidecode -t memory output into structured data.
// Handles empty and malformed output gracefully.
func parseDmidecodeMemory(output string) (model.MemoryType, model.Field[uint32], []model.MemoryModule) {
	if output == "" {
		return model.MemoryUnknown, model.Field[uint32]{Value: 0, Status: model.Unavailable}, nil
	}

	var modules []model.MemoryModule
	var detectedType model.MemoryType
	var detectedSpeed model.Field[uint32]

	// Regex patterns for dmidecode output
	typePattern := regexp.MustCompile(`(?i)^\s*Type:\s*(.+)$`)
	speedPattern := regexp.MustCompile(`(?i)^\s*Speed:\s*(\d+)\s*(MT/s|MHz)?`)
	sizePattern := regexp.MustCompile(`(?i)^\s*Size:\s*(\d+)\s*(MB|GB|GB|MiB|GiB)?`)
	locatorPattern := regexp.MustCompile(`(?i)^\s*Locator:\s*(.+)`)
	formFactorPattern := regexp.MustCompile(`(?i)^\s*Form Factor:\s*(.+)`)

	currentModule := model.MemoryModule{}
	moduleIndex := 0
	inMemoryDevice := false

	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		line := scanner.Text()

		// Track when we enter a Memory Device section
		if strings.Contains(line, "Memory Device") {
			// Save previous module if it had a size
			if currentModule.Capacity > 0 || (currentModule.Index > 0 && currentModule.FormFactor != "") {
				modules = append(modules, currentModule)
			}
			currentModule = model.MemoryModule{}
			currentModule.Index = moduleIndex
			moduleIndex++
			inMemoryDevice = true
			continue
		}

		if !inMemoryDevice {
			continue
		}

		// Parse Type
		if matches := typePattern.FindStringSubmatch(line); len(matches) > 1 {
			typeStr := strings.TrimSpace(matches[1])
			if detectedType == "" {
				detectedType = parseMemoryTypeString(typeStr)
			}
			currentModule.Type = parseMemoryTypeString(typeStr)
		}

		// Parse Speed
		if matches := speedPattern.FindStringSubmatch(line); len(matches) > 1 {
			speed, _ := strconv.ParseUint(matches[1], 10, 32)
			if detectedSpeed.Value == 0 && speed > 0 {
				detectedSpeed = model.Field[uint32]{Value: uint32(speed), Status: model.Available}
			}
			currentModule.Speed = model.Field[uint32]{Value: uint32(speed), Status: model.Available}
		}

		// Parse Size
		if matches := sizePattern.FindStringSubmatch(line); len(matches) > 1 {
			size, _ := strconv.ParseUint(matches[1], 10, 64)
			unit := strings.TrimSpace(matches[2])

			// Convert to bytes
			if strings.Contains(strings.ToLower(unit), "gb") || strings.Contains(strings.ToLower(unit), "gib") {
				size *= 1024 * 1024 * 1024
			} else if strings.Contains(strings.ToLower(unit), "mb") || strings.Contains(strings.ToLower(unit), "mib") {
				size *= 1024 * 1024
			}
			currentModule.Capacity = model.ByteSize(size)
		}

		// Parse Locator
		if matches := locatorPattern.FindStringSubmatch(line); len(matches) > 1 {
			// Locator is just for reference - we use Index
			_ = strings.TrimSpace(matches[1])
		}

		// Parse Form Factor
		if matches := formFactorPattern.FindStringSubmatch(line); len(matches) > 1 {
			ff := strings.TrimSpace(matches[1])
			currentModule.FormFactor = parseFormFactor(ff)
		}
	}

	// Don't forget the last module
	if currentModule.Capacity > 0 || currentModule.FormFactor != "" {
		if currentModule.Index == 0 {
			currentModule.Index = moduleIndex
		}
		modules = append(modules, currentModule)
	}

	if detectedType == "" {
		detectedType = model.MemoryUnknown
	}
	if detectedSpeed.Value == 0 {
		detectedSpeed = model.Field[uint32]{Value: 0, Status: model.Unavailable}
	}

	return detectedType, detectedSpeed, modules
}

// parseMemoryTypeString converts dmidecode type string to model.MemoryType.
func parseMemoryTypeString(typeStr string) model.MemoryType {
	typeStr = strings.TrimSpace(typeStr)
	upper := strings.ToUpper(typeStr)
	switch {
	case strings.Contains(upper, "LPDDR5"):
		return model.LPDDR5
	case strings.Contains(upper, "LPDDR4"):
		return model.LPDDR4x
	case strings.Contains(upper, "DDR5"):
		return model.DDR5
	case strings.Contains(upper, "DDR4"):
		return model.DDR4
	case strings.Contains(upper, "DDR3"):
		return model.DDR3
	default:
		return model.MemoryUnknown
	}
}

// parseFormFactor converts dmidecode form factor string to model.FormFactor.
func parseFormFactor(ff string) model.FormFactor {
	ff = strings.TrimSpace(ff)
	upper := strings.ToUpper(ff)
	switch {
	case strings.Contains(upper, "SODIMM"):
		return model.SODIMM
	case strings.Contains(upper, "DIMM"):
		return model.DIMM
	default:
		return model.FormFactorUnknown
	}
}