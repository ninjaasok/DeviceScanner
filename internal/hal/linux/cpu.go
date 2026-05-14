//go:build linux

package linux

import (
	"os"
	"runtime"
	"strconv"
	"strings"

	"github.com/jaypipes/ghw"
	"github.com/user/devicescanner/internal/model"
)

// CollectCPU gathers CPU information from ghw primary source with /sys fallback for clock speeds.
func (l *LinuxCollector) CollectCPU() (model.CPUInfo, error) {
	info := model.CPUInfo{}

	ghwInfo, err := l.ensureGhw()
	if err != nil {
		return info, err
	}

	if ghwInfo.CPU == nil || len(ghwInfo.CPU.Processors) == 0 {
		return info, nil
	}

	proc := ghwInfo.CPU.Processors[0]

	// Name: use Product string or Model name
	if proc.Product != "" {
		info.Name = proc.Product
	} else if proc.Model != "" {
		info.Name = proc.Model
	} else {
		info.Name = "Unknown"
	}

	// Architecture: use ghw Architecture or runtime.GOARCH
	if proc.Architecture != 0 {
		info.Architecture = architectureString(proc.Architecture)
	} else {
		info.Architecture = runtime.GOARCH
	}

	// Vendor
	info.Vendor = proc.Vendor
	if info.Vendor == "" {
		info.Vendor = "Unknown"
	}

	// Cores and Threads
	// Sum NumCores across all processors for total cores
	// Use first processor's NumThreads for the primary thread count
	totalCores := 0
	totalThreads := 0
	for _, p := range ghwInfo.CPU.Processors {
		totalCores += p.NumCores
		totalThreads += p.NumThreads
	}
	info.Cores = totalCores
	info.Threads = totalThreads

	// BaseClock and TurboClock: use /sys cpufreq (kHz) or /proc/cpuinfo fallback (MHz)
	info.BaseClock = l.readBaseClock()
	info.TurboClock = l.readTurboClock()

	return info, nil
}

// readBaseClock reads base clock speed from /sys or /proc/cpuinfo fallback.
func (l *LinuxCollector) readBaseClock() model.Field[float64] {
	// Try /sys/devices/system/cpu/cpu0/cpufreq/base_freq (in kHz)
	baseClock, err := l.readSysCpuFreq("base_freq")
	if err == nil && baseClock > 0 {
		return model.Field[float64]{Value: baseClock, Status: model.Available}
	}

	// Fallback: parse /proc/cpuinfo for "cpu MHz"
	mhz := l.parseCpuMhz()
	if mhz > 0 {
		return model.Field[float64]{Value: mhz, Status: model.Available}
	}

	return model.Field[float64]{Value: 0, Status: model.Unavailable}
}

// readTurboClock reads max clock speed from /sys cpufreq (in kHz).
func (l *LinuxCollector) readTurboClock() model.Field[float64] {
	// Try /sys/devices/system/cpu/cpu0/cpufreq/cpuinfo_max_freq (in kHz)
	maxClock, err := l.readSysCpuFreq("cpuinfo_max_freq")
	if err == nil && maxClock > 0 {
		return model.Field[float64]{Value: maxClock, Status: model.Available}
	}

	return model.Field[float64]{Value: 0, Status: model.Unavailable}
}

// readSysCpuFreq reads a cpufreq file from /sys and returns value in MHz.
func (l *LinuxCollector) readSysCpuFreq(filename string) (float64, error) {
	path := "/sys/devices/system/cpu/cpu0/cpufreq/" + filename
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	// Value is in kHz; convert to MHz
	kHz, err := strconv.ParseFloat(strings.TrimSpace(string(data)), 64)
	if err != nil {
		return 0, err
	}
	return kHz / 1000.0, nil
}

// parseCpuMhz parses "cpu MHz" from /proc/cpuinfo as fallback.
func (l *LinuxCollector) parseCpuMhz() float64 {
	data, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return 0
	}
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "cpu MHz") {
			parts := strings.Split(line, ":")
			if len(parts) == 2 {
				mhz, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
				if err == nil {
					return mhz
				}
			}
		}
	}
	return 0
}

// architectureString converts ghw CPU architecture constant to string.
func architectureString(arch ghw.CPUArchitecture) string {
	switch arch {
	case ghw.CPU_ARCH_X86_64:
		return "x86_64"
	case ghw.CPU_ARCH_I386:
		return "i386"
	case ghw.CPU_ARCH_ARM64:
		return "arm64"
	case ghw.CPU_ARCH_ARM:
		return "arm"
	case ghw.CPU_ARCH_RISCV64:
		return "riscv64"
	default:
		return "unknown"
	}
}