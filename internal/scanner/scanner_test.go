package scanner

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/user/devicescanner/internal/hal"
	"github.com/user/devicescanner/internal/model"
)

// mockCollector is a mock HardwareCollector for testing.
type mockCollector struct {
	systemErr   error
	cpuErr      error
	memoryErr   error
	storageErr  error
	gpuErr      error
	batteryErr  error
	networkErr  error

	system  model.SystemInfo
	cpu     model.CPUInfo
	memory  model.MemoryInfo
	storage model.StorageInfo
	gpu     model.GPUInfo
	battery model.BatteryInfo
	network model.NetworkInfo
}

func (m *mockCollector) CollectSystem() (model.SystemInfo, error) {
	return m.system, m.systemErr
}

func (m *mockCollector) CollectCPU() (model.CPUInfo, error) {
	return m.cpu, m.cpuErr
}

func (m *mockCollector) CollectMemory() (model.MemoryInfo, error) {
	return m.memory, m.memoryErr
}

func (m *mockCollector) CollectStorage() (model.StorageInfo, error) {
	return m.storage, m.storageErr
}

func (m *mockCollector) CollectGPU() (model.GPUInfo, error) {
	return m.gpu, m.gpuErr
}

func (m *mockCollector) CollectBattery() (model.BatteryInfo, error) {
	return m.battery, m.batteryErr
}

func (m *mockCollector) CollectNetwork() (model.NetworkInfo, error) {
	return m.network, m.networkErr
}

// failingCollector is a HardwareCollector that fails on all collections.
type failingCollector struct{}

func (f *failingCollector) CollectSystem() (model.SystemInfo, error) {
	return model.SystemInfo{}, errors.New("system collection failed")
}

func (f *failingCollector) CollectCPU() (model.CPUInfo, error) {
	return model.CPUInfo{}, errors.New("cpu collection failed")
}

func (f *failingCollector) CollectMemory() (model.MemoryInfo, error) {
	return model.MemoryInfo{}, errors.New("memory collection failed")
}

func (f *failingCollector) CollectStorage() (model.StorageInfo, error) {
	return model.StorageInfo{}, errors.New("storage collection failed")
}

func (f *failingCollector) CollectGPU() (model.GPUInfo, error) {
	return model.GPUInfo{}, errors.New("gpu collection failed")
}

func (f *failingCollector) CollectBattery() (model.BatteryInfo, error) {
	return model.BatteryInfo{}, errors.New("battery collection failed")
}

func (f *failingCollector) CollectNetwork() (model.NetworkInfo, error) {
	return model.NetworkInfo{}, errors.New("network collection failed")
}

func TestNew(t *testing.T) {
	t.Run("valid collector", func(t *testing.T) {
		mc := &mockCollector{}
		s := New(mc)
		if s == nil {
			t.Fatal("New returned nil")
		}
	})

	t.Run("nil collector panics", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("New did not panic with nil collector")
			}
		}()
		New(nil)
	})
}

func TestScan(t *testing.T) {
	t.Run("successful scan", func(t *testing.T) {
		mc := &mockCollector{
			system: model.SystemInfo{
				Manufacturer:  "Test Manufacturer",
				ModelName:    "Test Model",
				SerialNumber: model.Field[string]{Value: "SN12345", Status: model.Available},
			},
			cpu: model.CPUInfo{
				Name:        "Intel Core i7-10700",
				Architecture: "x86_64",
				Cores:       8,
				Threads:     16,
			},
			memory: model.MemoryInfo{
				TotalBytes: 17179869184, // 16 GB
				Type:       model.DDR4,
			},
			storage: model.StorageInfo{
				Disks: []model.DiskInfo{
					{
						Name:  "/dev/sda",
						Model: "Samsung SSD 970",
						Type:  model.StorageNVMe,
					},
				},
			},
			gpu: model.GPUInfo{
				Cards: []model.GraphicsCard{
					{Vendor: "NVIDIA", Model: "RTX 3080"},
				},
			},
		}

		s := New(mc)
		report := s.Scan()

		if report.ScanTimestamp.IsZero() {
			t.Error("ScanTimestamp should not be zero")
		}

		if len(report.ScanErrors) != 0 {
			t.Errorf("expected no scan errors, got %v", report.ScanErrors)
		}

		if report.System.Manufacturer != "Test Manufacturer" {
			t.Errorf("expected manufacturer 'Test Manufacturer', got %q", report.System.Manufacturer)
		}

		if report.CPU.Name != "Intel Core i7-10700" {
			t.Errorf("expected CPU name 'Intel Core i7-10700', got %q", report.CPU.Name)
		}

		if len(report.Storage.Disks) != 1 {
			t.Errorf("expected 1 disk, got %d", len(report.Storage.Disks))
		}

		if len(report.GPU.Cards) != 1 {
			t.Errorf("expected 1 GPU card, got %d", len(report.GPU.Cards))
		}
	})

	t.Run("partial failure", func(t *testing.T) {
		mc := &mockCollector{
			systemErr: errors.New("system unavailable"),
			cpu: model.CPUInfo{
				Name: "Intel Core i7-10700",
			},
			// memory fails
			memoryErr: errors.New("memory access denied"),
			storage: model.StorageInfo{
				Disks: []model.DiskInfo{},
			},
			gpu: model.GPUInfo{},
		}

		s := New(mc)
		report := s.Scan()

		// Should have 2 errors: system and memory
		if len(report.ScanErrors) != 2 {
			t.Errorf("expected 2 scan errors, got %d: %v", len(report.ScanErrors), report.ScanErrors)
		}

		// CPU should still be populated
		if report.CPU.Name != "Intel Core i7-10700" {
			t.Error("CPU data should be populated despite other failures")
		}

		// System and memory should be empty (zero values)
		if report.System.Manufacturer != "" {
			t.Error("System should be empty after collection failure")
		}
	})

	t.Run("complete failure", func(t *testing.T) {
		fc := &failingCollector{}
		s := New(fc)
		report := s.Scan()

		// All 7 collection methods failed
		if len(report.ScanErrors) != 7 {
			t.Errorf("expected 7 scan errors, got %d: %v", len(report.ScanErrors), report.ScanErrors)
		}

		// All fields should be zero values
		if report.System.Manufacturer != "" {
			t.Error("System should be empty")
		}
		if report.CPU.Name != "" {
			t.Error("CPU should be empty")
		}
	})
}

func TestScanJSON(t *testing.T) {
	t.Run("valid JSON output", func(t *testing.T) {
		mc := &mockCollector{
			system: model.SystemInfo{
				Manufacturer: "Test",
			},
			cpu: model.CPUInfo{Name: "Test CPU"},
		}

		s := New(mc)
		jsonData := s.ScanJSON()

		if jsonData == nil {
			t.Fatal("ScanJSON returned nil")
		}

		// Verify it's valid JSON by unmarshaling
		var report model.SystemReport
		if err := json.Unmarshal(jsonData, &report); err != nil {
			t.Fatalf("ScanJSON output is not valid JSON: %v", err)
		}

		// Verify key fields
		if report.System.Manufacturer != "Test" {
			t.Errorf("expected manufacturer 'Test', got %q", report.System.Manufacturer)
		}
		if report.CPU.Name != "Test CPU" {
			t.Errorf("expected CPU name 'Test CPU', got %q", report.CPU.Name)
		}
	})

	t.Run("JSON has correct structure", func(t *testing.T) {
		mc := &mockCollector{
			system: model.SystemInfo{
				SerialNumber: model.Field[string]{Value: "SN123", Status: model.Available},
			},
		}

		s := New(mc)
		jsonData := s.ScanJSON()

		if jsonData == nil {
			t.Fatal("ScanJSON returned nil")
		}

		var report model.SystemReport
		if err := json.Unmarshal(jsonData, &report); err != nil {
			t.Fatalf("ScanJSON output is not valid JSON: %v", err)
		}

		// Verify top-level structure
		if report.ScanTimestamp.IsZero() {
			t.Error("ScanTimestamp should be set in JSON output")
		}
	})

	t.Run("complete failure still produces JSON", func(t *testing.T) {
		fc := &failingCollector{}
		s := New(fc)
		jsonData := s.ScanJSON()

		if jsonData == nil {
			t.Fatal("ScanJSON returned nil even with complete failure")
		}

		var report model.SystemReport
		if err := json.Unmarshal(jsonData, &report); err != nil {
			t.Fatalf("ScanJSON output is not valid JSON: %v", err)
		}

		// Should still have errors recorded
		if len(report.ScanErrors) != 7 {
			t.Errorf("expected 7 scan errors in JSON, got %d", len(report.ScanErrors))
		}
	})
}

func TestScannerInterface(t *testing.T) {
	// Verify Scanner works with the HardwareCollector interface
	// This test ensures we depend on the interface, not concrete types
	var collector hal.HardwareCollector = &mockCollector{}
	_ = New(collector) // Should not panic
}

func BenchmarkScan(b *testing.B) {
	mc := &mockCollector{
		system:  model.SystemInfo{Manufacturer: "Benchmark"},
		cpu:     model.CPUInfo{Name: "Benchmark CPU"},
		memory:  model.MemoryInfo{},
		storage: model.StorageInfo{},
		gpu:     model.GPUInfo{},
	}
	s := New(mc)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Scan()
	}
}

func BenchmarkScanJSON(b *testing.B) {
	mc := &mockCollector{
		system:  model.SystemInfo{Manufacturer: "Benchmark"},
		cpu:     model.CPUInfo{Name: "Benchmark CPU"},
		memory:  model.MemoryInfo{},
		storage: model.StorageInfo{},
		gpu:     model.GPUInfo{},
	}
	s := New(mc)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.ScanJSON()
	}
}

func BenchmarkScanTimestampPrecision(b *testing.B) {
	// Ensure timestamp is captured before any collection starts
	mc := &mockCollector{
		systemErr: errors.New("delay"),
	}
	s := New(mc)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		report := s.Scan()
		_ = report.ScanTimestamp
	}
}

// Ensure time packages are used (for timestamp validation)
var _ = time.Now