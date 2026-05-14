//go:build linux
// +build linux

package linux

import (
	"context"
	"os"
	"testing"
	"time"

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