package model

import (
	"encoding/json"
	"testing"
	"time"
)

func TestByteSizeString(t *testing.T) {
	tests := []struct {
		input    ByteSize
		expected string
	}{
		{ByteSize(0), "0 B"},
		{ByteSize(512), "512 B"},
		{ByteSize(1024), "1.0 KiB"},
		{ByteSize(16 * 1024 * 1024 * 1024), "16.0 GiB"},
		{ByteSize(512 * 1024 * 1024 * 1024), "512.0 GiB"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			got := tt.input.String()
			if got != tt.expected {
				t.Errorf("ByteSize(%d).String() = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestStorageTypeString(t *testing.T) {
	if StorageSSD.String() != "SSD" {
		t.Errorf("StorageSSD.String() = %q, want %q", StorageSSD.String(), "SSD")
	}
	if StorageHDD.String() != "HDD" {
		t.Errorf("StorageHDD.String() = %q, want %q", StorageHDD.String(), "HDD")
	}
	if StorageNVMe.String() != "NVMe" {
		t.Errorf("StorageNVMe.String() = %q, want %q", StorageNVMe.String(), "NVMe")
	}
}

func TestSystemReportJSON(t *testing.T) {
	report := SystemReport{
		System: SystemInfo{
			Manufacturer:    "TestCorp",
			ModelName:       "TestModel",
			ProductSKU:      "SKU-001",
			SerialNumber:    Field[string]{Value: "SN-12345", Status: Available},
			OperatingSystem: "Linux",
			BIOSVendor:      "BIOSVendor",
			BIOSVersion:     "1.0",
			ChassisType:     "Desktop",
		},
		CPU: CPUInfo{
			Name:        "Test CPU",
			Architecture: "x86_64",
			Cores:       8,
			Threads:     16,
			BaseClock:   Field[float64]{Value: 3.5, Status: Available},
			TurboClock:  Field[float64]{Value: 5.0, Status: Available},
			Vendor:      "TestVendor",
		},
		Memory: MemoryInfo{
			TotalBytes:  16 * 1024 * 1024 * 1024,
			TotalHuman:  "16.0 GiB",
			Type:        DDR5,
			Speed:       Field[uint32]{Value: 3200, Status: Available},
			TotalSlots:  4,
			UsedSlots:   2,
		},
		Storage: StorageInfo{
			Disks: []DiskInfo{
				{
					Name:         "nvme0n1",
					Model:        "TestDisk",
					SerialNumber: Field[string]{Value: "DK-123", Status: Available},
					Type:         StorageNVMe,
					Capacity:     512 * 1024 * 1024 * 1024,
					CapacityHuman: "512.0 GiB",
					Controller:   "NVMe",
					SmartStatus:  Field[string]{Value: "OK", Status: Available},
					PowerOnHours: Field[uint64]{Value: 1000, Status: Available},
				},
			},
		},
		GPU: GPUInfo{
			Cards: []GraphicsCard{
				{
					Vendor:   "TestGPU",
					Model:    "GPU 1000",
					Type:     GPUDedicated,
					VRAM:     Field[uint64]{Value: 8 * 1024 * 1024 * 1024, Status: Available},
					VRAMHuman: "8.0 GiB",
				},
			},
			Display: DisplayInfo{
				Resolution:  Field[string]{Value: "1920x1080", Status: Available},
				RefreshRate: Field[uint32]{Value: 60, Status: Available},
				PanelType:   Field[string]{Value: "IPS", Status: Available},
			},
		},
		ScanTimestamp: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("json.Marshal(SystemReport) failed: %v", err)
	}

	var roundtrip SystemReport
	if err := json.Unmarshal(data, &roundtrip); err != nil {
		t.Fatalf("json.Unmarshal(SystemReport) failed: %v", err)
	}

	if roundtrip.System.Manufacturer != report.System.Manufacturer {
		t.Errorf("System.Manufacturer = %q, want %q", roundtrip.System.Manufacturer, report.System.Manufacturer)
	}
	if roundtrip.System.SerialNumber.Value != report.System.SerialNumber.Value {
		t.Errorf("System.SerialNumber.Value = %q, want %q", roundtrip.System.SerialNumber.Value, report.System.SerialNumber.Value)
	}
	if roundtrip.System.SerialNumber.Status != report.System.SerialNumber.Status {
		t.Errorf("System.SerialNumber.Status = %q, want %q", roundtrip.System.SerialNumber.Status, report.System.SerialNumber.Status)
	}
	if roundtrip.CPU.Name != report.CPU.Name {
		t.Errorf("CPU.Name = %q, want %q", roundtrip.CPU.Name, report.CPU.Name)
	}
	if roundtrip.Memory.Type != report.Memory.Type {
		t.Errorf("Memory.Type = %q, want %q", roundtrip.Memory.Type, report.Memory.Type)
	}
	if roundtrip.Storage.Disks[0].Type != report.Storage.Disks[0].Type {
		t.Errorf("Storage.Disks[0].Type = %q, want %q", roundtrip.Storage.Disks[0].Type, report.Storage.Disks[0].Type)
	}
	if roundtrip.GPU.Cards[0].Type != report.GPU.Cards[0].Type {
		t.Errorf("GPU.Cards[0].Type = %q, want %q", roundtrip.GPU.Cards[0].Type, report.GPU.Cards[0].Type)
	}
}

func TestFieldStringWithPermissionDenied(t *testing.T) {
	field := Field[string]{Value: "", Status: PermissionDenied}
	data, err := json.Marshal(field)
	if err != nil {
		t.Fatalf("json.Marshal(Field[string]) failed: %v", err)
	}

	var roundtrip Field[string]
	if err := json.Unmarshal(data, &roundtrip); err != nil {
		t.Fatalf("json.Unmarshal(Field[string]) failed: %v", err)
	}

	if roundtrip.Status != PermissionDenied {
		t.Errorf("Field.Status = %q, want %q", roundtrip.Status, PermissionDenied)
	}
}

func TestAllTypes(t *testing.T) {
	_ = MemoryType("DDR5")
	_ = FormFactor("DIMM")
	_ = GPUType("Dedicated")
	_ = AvailabilityStatus("Available")
	_ = StorageType("NVMe")
}