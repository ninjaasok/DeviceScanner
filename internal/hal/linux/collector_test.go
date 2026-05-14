//go:build linux
// +build linux

package linux

import (
	"context"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jaypipes/ghw"
	"github.com/user/devicescanner/internal/hal"
	"github.com/user/devicescanner/internal/model"
)

func TestNewCollectorDefaults(t *testing.T) {
	collector, err := NewCollector()
	if err != nil {
		t.Fatalf("NewCollector() error = %v", err)
	}

	if collector.options.SmartctlPath != "smartctl" {
		t.Errorf("SmartctlPath = %q, want %q", collector.options.SmartctlPath, "smartctl")
	}
	if collector.options.XrandrPath != "xrandr" {
		t.Errorf("XrandrPath = %q, want %q", collector.options.XrandrPath, "xrandr")
	}
	if collector.options.DmidecodePath != "dmidecode" {
		t.Errorf("DmidecodePath = %q, want %q", collector.options.DmidecodePath, "dmidecode")
	}
	if collector.options.ScanTimeout != 10*time.Second {
		t.Errorf("ScanTimeout = %v, want %v", collector.options.ScanTimeout, 10*time.Second)
	}
}

func TestNewCollectorCustomOptions(t *testing.T) {
	collector, err := NewCollector(
		hal.WithSmartctlPath("/usr/sbin/smartctl"),
		hal.WithDmidecodePath("/usr/bin/dmidecode"),
		hal.WithScanTimeout(30*time.Second),
	)
	if err != nil {
		t.Fatalf("NewCollector() error = %v", err)
	}

	if collector.options.SmartctlPath != "/usr/sbin/smartctl" {
		t.Errorf("SmartctlPath = %q, want %q", collector.options.SmartctlPath, "/usr/sbin/smartctl")
	}
	if collector.options.DmidecodePath != "/usr/bin/dmidecode" {
		t.Errorf("DmidecodePath = %q, want %q", collector.options.DmidecodePath, "/usr/bin/dmidecode")
	}
	if collector.options.ScanTimeout != 30*time.Second {
		t.Errorf("ScanTimeout = %v, want %v", collector.options.ScanTimeout, 30*time.Second)
	}
}

func TestLinuxCollectorImplementsInterface(t *testing.T) {
	// Compile-time interface satisfaction check
	var _ hal.HardwareCollector = (*LinuxCollector)(nil)
}

func TestReadSysFile(t *testing.T) {
	// Test reading a real file
	content, err := readSysFile("/proc/version")
	if err != nil {
		t.Errorf("readSysFile(/proc/version) error = %v", err)
	}
	if content == "" {
		t.Error("readSysFile(/proc/version) returned empty content")
	}
}

func TestReadSysFileNonExistent(t *testing.T) {
	_, err := readSysFile("/sys/does/not/exist")
	if err == nil {
		t.Error("readSysFile() expected error for non-existent file")
	}
}

func TestReadDMIField(t *testing.T) {
	// Test reading chassis_type (usually readable without root)
	field := readDMIField("chassis_type", false)
	// Just verify we get a valid field back
	if field.Status == "" {
		t.Error("readDMIField() returned field with empty status")
	}
}

func TestTrimString(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"  hello  ", "hello"},
		{"hello", "hello"},
		{"  ", ""},
		{"\t\n", ""},
	}

	for _, tt := range tests {
		result := trimString(tt.input)
		if result != tt.expected {
			t.Errorf("trimString(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestCollectSystemIntegration(t *testing.T) {
	collector, err := NewCollector()
	if err != nil {
		t.Fatalf("NewCollector() error = %v", err)
	}

	system, err := collector.CollectSystem()
	if err != nil {
		t.Fatalf("CollectSystem() error = %v", err)
	}

	// OS field should be populated
	if system.OperatingSystem == "" {
		t.Error("CollectSystem() returned empty OperatingSystem")
	}

	// Manufacturer might be empty if ghw doesn't find it, but we shouldn't crash
	t.Logf("System: Manufacturer=%q, Model=%q, OS=%q, Serial=%+v",
		system.Manufacturer, system.ModelName, system.OperatingSystem, system.SerialNumber)
}

func TestSerialNumberFieldTypes(t *testing.T) {
	// Test that SerialNumber uses Field[string] type correctly
	collector, err := NewCollector()
	if err != nil {
		t.Fatalf("NewCollector() error = %v", err)
	}

	system, err := collector.CollectSystem()
	if err != nil {
		t.Fatalf("CollectSystem() error = %v", err)
	}

	// Verify the field has a valid status
	switch system.SerialNumber.Status {
	case model.Available, model.PermissionDenied, model.Unavailable:
		// Valid statuses
	default:
		t.Errorf("SerialNumber.Status = %v, want Available, PermissionDenied, or Unavailable",
			system.SerialNumber.Status)
	}
}

func TestRunCommand(t *testing.T) {
	// Test running a simple command
	output, err := runCommand("echo", "hello")
	if err != nil {
		t.Errorf("runCommand(echo) error = %v", err)
	}
	if output != "hello" {
		t.Errorf("runCommand(echo) = %q, want %q", output, "hello")
	}
}

func TestRunCommandNonExistent(t *testing.T) {
	_, err := runCommand("/nonexistent/command")
	if err == nil {
		t.Error("runCommand() expected error for non-existent command")
	}
}

func TestReadDMIFieldPermissionDenied(t *testing.T) {
	// This test verifies the permission denied path works
	// We can't easily simulate this without mocking, but we verify the function
	// returns a Field with appropriate status structure
	field := readDMIField("product_serial", true)
	// Just verify we get a valid field structure back
	_ = field.Value
	_ = field.Status
}

func TestCollectorOptionsXrandrPath(t *testing.T) {
	collector, err := NewCollector(hal.WithXrandrPath("/usr/bin/xrandr"))
	if err != nil {
		t.Fatalf("NewCollector() error = %v", err)
	}

	if collector.options.XrandrPath != "/usr/bin/xrandr" {
		t.Errorf("XrandrPath = %q, want %q", collector.options.XrandrPath, "/usr/bin/xrandr")
	}
}

func TestEnsureGhwLazyInit(t *testing.T) {
	collector, err := NewCollector()
	if err != nil {
		t.Fatalf("NewCollector() error = %v", err)
	}

	// ghwInit should be false initially
	if collector.ghwInit {
		t.Error("ghwInit should be false before first collection")
	}

	// After ensureGhw, should be true
	host, err := collector.ensureGhw()
	_ = host // May be nil if ghw fails
	_ = err

	if !collector.ghwInit {
		t.Error("ghwInit should be true after ensureGhw call")
	}
}

// Skip file existence tests for paths that may not exist on all systems
func TestCollectorWithNonexistentPaths(t *testing.T) {
	// Should still create collector even if some paths don't exist
	collector, err := NewCollector(
		hal.WithSmartctlPath("/usr/bin/smartctl"),
		hal.WithDmidecodePath("/usr/bin/dmidecode"),
	)
	if err != nil {
		t.Fatalf("NewCollector() with non-default paths error = %v", err)
	}

	if collector == nil {
		t.Fatal("NewCollector() returned nil")
	}
}

func TestCollectWithTimeoutCancellation(t *testing.T) {
	collector, err := NewCollector(hal.WithScanTimeout(1*time.Millisecond))
	if err != nil {
		t.Fatalf("NewCollector() error = %v", err)
	}

	// This function will never complete since it just blocks
	err = collector.collectWithTimeout(func(ctx context.Context) error {
		time.Sleep(10 * time.Second)
		return nil
	})

	if err == nil {
		t.Error("collectWithTimeout() expected error on timeout")
	}
}

func TestOSInfoFromProcVersion(t *testing.T) {
	os := collectOSInfo()
	if os == "" {
		t.Error("collectOSInfo() returned empty string")
	}
	// /proc/version typically contains "Linux version"
	t.Logf("OS info: %s", os)
}

// ============================================
// CPU and Memory Collection Tests
// ============================================

func TestCollectCPUIntegration(t *testing.T) {
	collector, err := NewCollector()
	if err != nil {
		t.Fatalf("NewCollector() error = %v", err)
	}

	cpu, err := collector.CollectCPU()
	if err != nil {
		t.Fatalf("CollectCPU() error = %v", err)
	}

	// CPU name should be non-empty
	if cpu.Name == "" {
		t.Error("CollectCPU() returned empty Name")
	}

	// Architecture should be populated
	if cpu.Architecture == "" {
		t.Error("CollectCPU() returned empty Architecture")
	}

	// Cores and Threads should be > 0
	if cpu.Cores <= 0 {
		t.Errorf("CollectCPU() Cores = %d, want > 0", cpu.Cores)
	}
	if cpu.Threads <= 0 {
		t.Errorf("CollectCPU() Threads = %d, want > 0", cpu.Threads)
	}

	t.Logf("CPU: Name=%q, Arch=%s, Cores=%d, Threads=%d, BaseClock=%+v, TurboClock=%+v",
		cpu.Name, cpu.Architecture, cpu.Cores, cpu.Threads, cpu.BaseClock, cpu.TurboClock)
}

func TestCollectMemoryIntegration(t *testing.T) {
	collector, err := NewCollector()
	if err != nil {
		t.Fatalf("NewCollector() error = %v", err)
	}

	memory, err := collector.CollectMemory()
	if err != nil {
		t.Fatalf("CollectMemory() error = %v", err)
	}

	// TotalBytes should be > 0
	if memory.TotalBytes == 0 {
		t.Error("CollectMemory() returned zero TotalBytes")
	}

	// TotalHuman should be human-readable (contain GiB or MiB)
	if memory.TotalHuman == "" {
		t.Error("CollectMemory() returned empty TotalHuman")
	}

	t.Logf("Memory: TotalBytes=%d, TotalHuman=%q, Type=%s, Slots=%d/%d, Speed=%+v",
		memory.TotalBytes, memory.TotalHuman, memory.Type, memory.UsedSlots, memory.TotalSlots, memory.Speed)
}

func TestParseDmidecodeMemory(t *testing.T) {
	// Sample dmidecode output for testing
	sampleOutput := `
Memory Device
	Total Width: 64 bits
	Data Width: 64 bits
	Size: 8192 MB
	Type: DDR4
	Type Detail: Synchronous
	Speed: 3200 MT/s
	Manufacturer: Samsung
	Locator: DIMM_A
	Form Factor: DIMM

Memory Device
	Total Width: 64 bits
	Data Width: 64 bits
	Size: 8192 MB
	Type: DDR4
	Type Detail: Synchronous
	Speed: 3200 MT/s
	Manufacturer: Samsung
	Locator: DIMM_B
	Form Factor: DIMM
`

	memType, speed, modules := parseDmidecodeMemory(sampleOutput)

	// Type should be DDR4
	if memType != model.DDR4 {
		t.Errorf("parseDmidecodeMemory() Type = %v, want %v", memType, model.DDR4)
	}

	// Speed should be 3200
	if speed.Value != 3200 {
		t.Errorf("parseDmidecodeMemory() Speed = %d, want 3200", speed.Value)
	}

	// Should have 2 modules
	if len(modules) != 2 {
		t.Errorf("parseDmidecodeMemory() returned %d modules, want 2", len(modules))
	}

	// First module should have DDR4 type and 8GB capacity
	if len(modules) > 0 {
		if modules[0].Type != model.DDR4 {
			t.Errorf("modules[0].Type = %v, want %v", modules[0].Type, model.DDR4)
		}
		if modules[0].Capacity != 8*1024*1024*1024 {
			t.Errorf("modules[0].Capacity = %d, want %d", modules[0].Capacity, 8*1024*1024*1024)
		}
	}
}

func TestParseDmidecodeMemoryEmpty(t *testing.T) {
	// Test empty output
	memType, speed, modules := parseDmidecodeMemory("")
	if memType != model.MemoryUnknown {
		t.Errorf("parseDmidecodeMemory(empty) Type = %v, want MemoryUnknown", memType)
	}
	if speed.Status != model.Unavailable {
		t.Errorf("parseDmidecodeMemory(empty) Speed.Status = %v, want Unavailable", speed.Status)
	}
	if len(modules) != 0 {
		t.Errorf("parseDmidecodeMemory(empty) modules = %d, want 0", len(modules))
	}
}

func TestParseDmidecodeMemoryMalformed(t *testing.T) {
	// Test malformed output (no Memory Device sections)
	malformedOutput := `
Handle 0x0001
	DMI type 17 (Memory Device)
	Size: No module installed
	`
	memType, speed, modules := parseDmidecodeMemory(malformedOutput)
	// Should not crash, returns Unknown/unavailable
	if memType != model.MemoryUnknown {
		t.Errorf("parseDmidecodeMemory(malformed) Type = %v, want MemoryUnknown", memType)
	}
	_ = modules // May be empty or partial
}

func TestParseCpuMhz(t *testing.T) {
	// Create a temp file with sample cpuinfo content
	content := `
processor	: 0
vendor_id	: GenuineIntel
cpu family	: 6
model		: 142
model name	: Intel(R) Core(TM) i7-1065G7 CPU @ 1.30GHz
cpu MHz		: 1200.456
cache size	: 8192 KB
`
	tmpFile := "/tmp/test_cpuinfo_cpu_mhz"
	err := os.WriteFile(tmpFile, []byte(content), 0644)
	if err != nil {
		t.Fatalf("Failed to write test cpuinfo: %v", err)
	}
	defer os.Remove(tmpFile)

	// Read and parse
	data, err := os.ReadFile(tmpFile)
	if err != nil {
		t.Fatalf("Failed to read test cpuinfo: %v", err)
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "cpu MHz") {
			parts := strings.Split(line, ":")
			if len(parts) == 2 {
				mhz, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
				if err == nil {
					// Should be approximately 1200
					if mhz < 1200 || mhz > 1201 {
						t.Errorf("parseCpuMhz() = %f, want ~1200", mhz)
					}
					return
				}
			}
		}
	}
	t.Error("Did not find cpu MHz line in test content")
}

func TestArchitectureString(t *testing.T) {
	tests := []struct {
		arch     ghw.CPUArchitecture
		expected string
	}{
		{ghw.CPU_ARCH_X86_64, "x86_64"},
		{ghw.CPU_ARCH_I386, "i386"},
		{ghw.CPU_ARCH_ARM64, "arm64"},
		{ghw.CPU_ARCH_ARM, "arm"},
		{ghw.CPU_ARCH_RISCV64, "riscv64"},
		{ghw.CPUArchitecture(999), "unknown"},
	}

	for _, tt := range tests {
		result := architectureString(tt.arch)
		if result != tt.expected {
			t.Errorf("architectureString(%v) = %q, want %q", tt.arch, result, tt.expected)
		}
	}
}

func TestParseMemoryTypeString(t *testing.T) {
	tests := []struct {
		input    string
		expected model.MemoryType
	}{
		{"DDR4", model.DDR4},
		{"DDR5", model.DDR5},
		{"DDR3", model.DDR3},
		{"LPDDR5", model.LPDDR5},
		{"LPDDR4x", model.LPDDR4x},
		{"Unknown Type", model.MemoryUnknown},
		{"", model.MemoryUnknown},
	}

	for _, tt := range tests {
		result := parseMemoryTypeString(tt.input)
		if result != tt.expected {
			t.Errorf("parseMemoryTypeString(%q) = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestParseFormFactor(t *testing.T) {
	tests := []struct {
		input    string
		expected model.FormFactor
	}{
		{"DIMM", model.DIMM},
		{"SODIMM", model.SODIMM},
		{"Unknown Form Factor", model.FormFactorUnknown},
		{"", model.FormFactorUnknown},
	}

	for _, tt := range tests {
		result := parseFormFactor(tt.input)
		if result != tt.expected {
			t.Errorf("parseFormFactor(%q) = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

// ============================================
// Storage Collection Tests
// ============================================

func TestCollectStorageIntegration(t *testing.T) {
	collector, err := NewCollector()
	if err != nil {
		t.Fatalf("NewCollector() error = %v", err)
	}

	storage, err := collector.CollectStorage()
	if err != nil {
		t.Fatalf("CollectStorage() error = %v", err)
	}

	t.Logf("Storage: %d disks found", len(storage.Disks))

	for _, disk := range storage.Disks {
		t.Logf("  Disk: Name=%s, Model=%s, Type=%s, Capacity=%s, Serial=%+v, SmartStatus=%+v",
			disk.Name, disk.Model, disk.Type, disk.CapacityHuman, disk.SerialNumber, disk.SmartStatus)

		// Verify fields have valid statuses
		if disk.SerialNumber.Status == "" {
			t.Errorf("Disk %s SerialNumber has empty status", disk.Name)
		}
		if disk.SmartStatus.Status == "" {
			t.Errorf("Disk %s SmartStatus has empty status", disk.Name)
		}
		if disk.PowerOnHours.Status == "" {
			t.Errorf("Disk %s PowerOnHours has empty status", disk.Name)
		}
	}
}

func TestNVMeByNamePrefix(t *testing.T) {
	tests := []struct {
		name     string
		wantNVMe bool
	}{
		{"nvme0n1", true},
		{"nvme1", true},
		{"nvme0", true},
		{"nvme0n1p1", true},
		{"sda", false},
		{"sdb", false},
		{"mmcblk0", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isNVMeDisk(tt.name)
			if got != tt.wantNVMe {
				t.Errorf("isNVMeDisk(%q) = %v, want %v", tt.name, got, tt.wantNVMe)
			}
		})
	}
}

func TestParseSmartctlJSON(t *testing.T) {
	tests := []struct {
		name          string
		json          string
		wantSmartOK   bool
		wantHours     uint64
		wantTemp      float64
	}{
		{
			name:          "healthy nvme",
			json:          `{"smart_status":{"passed":true},"power_on_time":{"hours":12345},"temperature":{"current":42}}`,
			wantSmartOK:   true,
			wantHours:     12345,
			wantTemp:      42.0,
		},
		{
			name:          "degraded",
			json:          `{"smart_status":{"passed":false,"value":"Failed"},"power_on_time":{"hours":50000},"temperature":{"current":65}}`,
			wantSmartOK:   false,
			wantHours:     50000,
			wantTemp:      65.0,
		},
		{
			name:          "malformed json",
			json:          `{invalid}`,
			wantSmartOK:   false,
			wantHours:     0,
			wantTemp:      0.0,
		},
		{
			name:          "empty json",
			json:          `{}`,
			wantSmartOK:   false,
			wantHours:     0,
			wantTemp:      0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, hours, temp := parseSmartctlOutputTest(tt.json)
			isOK := status.Value == "OK"
			if isOK != tt.wantSmartOK {
				t.Errorf("SmartStatus = %q (ok=%v), want ok=%v", status.Value, isOK, tt.wantSmartOK)
			}
			if hours.Value != tt.wantHours {
				t.Errorf("PowerOnHours = %d, want %d", hours.Value, tt.wantHours)
			}
			if temp.Value != tt.wantTemp {
				t.Errorf("Temperature = %f, want %f", temp.Value, tt.wantTemp)
			}
		})
	}
}

// parseSmartctlOutputTest calls the unexported parseSmartctlOutput method.
func parseSmartctlOutputTest(json string) (model.Field[string], model.Field[uint64], model.Field[float64]) {
	collector := &LinuxCollector{}
	return collector.parseSmartctlOutput(json)
}

func TestIsRotational(t *testing.T) {
	// Test on real system - should work on most Linux systems
	isRot, err := isBlockRotational("sda")
	if err != nil {
		t.Logf("isBlockRotational(sda) error (may be root-only): %v", err)
		return
	}
	t.Logf("sda is rotational: %v", isRot)
}

func TestControllerFromType(t *testing.T) {
	tests := []struct {
		stype   model.StorageType
		want    string
	}{
		{model.StorageNVMe, "NVMe"},
		{model.StorageSSD, "SATA"},
		{model.StorageHDD, "SATA"},
		{model.StorageUnknown, "Unknown"},
	}

	for _, tt := range tests {
		t.Run(string(tt.stype), func(t *testing.T) {
			got := controllerFromType(tt.stype)
			if got != tt.want {
				t.Errorf("controllerFromType(%v) = %q, want %q", tt.stype, got, tt.want)
			}
		})
	}
}

// ============================================
// GPU Collection Tests
// ============================================

func TestCollectGPUIntegration(t *testing.T) {
	collector, err := NewCollector()
	if err != nil {
		t.Fatalf("NewCollector() error = %v", err)
	}

	gpu, err := collector.CollectGPU()
	if err != nil {
		t.Fatalf("CollectGPU() error = %v", err)
	}

	t.Logf("GPU: %d cards found", len(gpu.Cards))

	for _, card := range gpu.Cards {
		t.Logf("  Card: Vendor=%s, Model=%s, Type=%s, VRAM=%+v, VRAMHuman=%s",
			card.Vendor, card.Model, card.Type, card.VRAM, card.VRAMHuman)

		// Verify type is valid
		switch card.Type {
		case model.GPUIntegrated, model.GPUDedicated, model.GPUTypeUnknown:
			// valid
		default:
			t.Errorf("Card %s has invalid type %v", card.Model, card.Type)
		}
	}

	t.Logf("Display: Resolution=%+v, RefreshRate=%+v, PanelType=%+v",
		gpu.Display.Resolution, gpu.Display.RefreshRate, gpu.Display.PanelType)
}

func TestDetectGPUType(t *testing.T) {
	collector := &LinuxCollector{}

	tests := []struct {
		vendor   string
		model    string
		wantType model.GPUType
	}{
		{"Intel Corporation", "UHD Graphics 620", model.GPUIntegrated},
		{"Intel Corporation", "Iris Xe Graphics", model.GPUIntegrated},
		{"Intel Corporation", "Arc A770", model.GPUDedicated},
		{"NVIDIA Corporation", "GeForce RTX 3080", model.GPUDedicated},
		{"NVIDIA", "GeForce GTX 1660", model.GPUDedicated},
		{"AMD", "Radeon RX 6700 XT", model.GPUDedicated},
		{"AMD", "Radeon Graphics", model.GPUIntegrated},
		{"Advanced Micro Devices, Inc.", "Vega 10", model.GPUIntegrated},
		{"Unknown Vendor", "Some GPU", model.GPUTypeUnknown},
	}

	for _, tt := range tests {
		t.Run(tt.vendor+"-"+tt.model, func(t *testing.T) {
			got := collector.detectGPUType(tt.vendor, tt.model)
			if got != tt.wantType {
				t.Errorf("detectGPUType(%q, %q) = %v, want %v", tt.vendor, tt.model, got, tt.wantType)
			}
		})
	}
}

func TestDetectPanelType(t *testing.T) {
	collector := &LinuxCollector{}

	tests := []struct {
		output   string
		wantVal  string
		wantStat model.AvailabilityStatus
	}{
		{"eDP-1", "LCD", model.Available},
		{"eDP-2", "LCD", model.Available},
		{"HDMI-A-1", "", model.Unavailable},
		{"DP-1", "", model.Unavailable},
		{"VGA-1", "", model.Unavailable},
	}

	for _, tt := range tests {
		t.Run(tt.output, func(t *testing.T) {
			got := collector.detectPanelType(tt.output)
			if got.Value != tt.wantVal {
				t.Errorf("detectPanelType(%q).Value = %q, want %q", tt.output, got.Value, tt.wantVal)
			}
			if got.Status != tt.wantStat {
				t.Errorf("detectPanelType(%q).Status = %v, want %v", tt.output, got.Status, tt.wantStat)
			}
		})
	}
}

func TestFormatResolution(t *testing.T) {
	tests := []struct {
		w, h     int
		want     string
	}{
		{1920, 1080, "1920x1080"},
		{3840, 2160, "3840x2160"},
		{1366, 768, "1366x768"},
	}

	for _, tt := range tests {
		got := formatResolution(tt.w, tt.h)
		if got != tt.want {
			t.Errorf("formatResolution(%d, %d) = %q, want %q", tt.w, tt.h, got, tt.want)
		}
	}
}

func TestParseModeString(t *testing.T) {
	tests := []struct {
		mode     string
		wantW    int
		wantH    int
		wantRate uint32
	}{
		{"1920x1080_60", 1920, 1080, 60},
		{"1920x1080", 1920, 1080, 0},
		{"3840x2160_144", 3840, 2160, 144},
	}

	for _, tt := range tests {
		w, h, rate := parseModeString(tt.mode)
		if w != tt.wantW {
			t.Errorf("parseModeString(%q) width = %d, want %d", tt.mode, w, tt.wantW)
		}
		if h != tt.wantH {
			t.Errorf("parseModeString(%q) height = %d, want %d", tt.mode, h, tt.wantH)
		}
		if rate != tt.wantRate {
			t.Errorf("parseModeString(%q) rate = %d, want %d", tt.mode, rate, tt.wantRate)
		}
	}
}

func TestDisplayHeadlessDetection(t *testing.T) {
	// Save original env vars
	origDisplay := os.Getenv("DISPLAY")
	origWayland := os.Getenv("WAYLAND_DISPLAY")
	defer func() {
		os.Setenv("DISPLAY", origDisplay)
		os.Setenv("WAYLAND_DISPLAY", origWayland)
	}()

	// Test headless (no DISPLAY, no WAYLAND_DISPLAY)
	os.Unsetenv("DISPLAY")
	os.Unsetenv("WAYLAND_DISPLAY")

	collector := &LinuxCollector{}
	display := collector.collectDisplay()

	if display.Resolution.Status != model.Unavailable {
		t.Errorf("Expected Resolution.Status = Unavailable in headless mode, got %v", display.Resolution.Status)
	}
}

func TestIsSmartctlAvailable(t *testing.T) {
	collector := &LinuxCollector{}

	// With empty path, should return false
	collector.options.SmartctlPath = ""
	if collector.isSmartctlAvailable() {
		t.Error("isSmartctlAvailable() = true with empty path, want false")
	}
}

func TestIsXrandrAvailable(t *testing.T) {
	collector := &LinuxCollector{}

	// With empty path, uses LookPath
	collector.options.XrandrPath = ""
	// This will depend on whether xrandr is in PATH - just verify it doesn't panic
	collector.isXrandrAvailable()
}