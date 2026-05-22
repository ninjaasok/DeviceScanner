package hal

import (
	"testing"
	"time"

	"github.com/user/devicescanner/internal/model"
)

type MockCollector struct{}

func (m *MockCollector) CollectSystem() (model.SystemInfo, error) {
	return model.SystemInfo{
		Manufacturer:  "TestCorp",
		ModelName:    "TestModel",
		ProductSKU:   "SKU-001",
		SerialNumber: model.Field[string]{Value: "TEST-SN-001", Status: model.Available},
		OperatingSystem: "Linux",
		BIOSVendor:   "TestBIOS",
		BIOSVersion:  "1.0",
		ChassisType:  "Desktop",
	}, nil
}

func (m *MockCollector) CollectCPU() (model.CPUInfo, error) {
	return model.CPUInfo{
		Name:        "Test CPU",
		Architecture: "x86_64",
		Cores:       8,
		Threads:     16,
		BaseClock:   model.Field[float64]{Value: 3.5, Status: model.Available},
		TurboClock:  model.Field[float64]{Value: 5.0, Status: model.Available},
		Vendor:      "TestVendor",
	}, nil
}

func (m *MockCollector) CollectMemory() (model.MemoryInfo, error) {
	return model.MemoryInfo{
		TotalBytes:  16 * 1024 * 1024 * 1024,
		TotalHuman:  "16.0 GiB",
		Type:        model.DDR5,
		Speed:       model.Field[uint32]{Value: 3200, Status: model.Available},
		TotalSlots:  4,
		UsedSlots:   2,
	}, nil
}

func (m *MockCollector) CollectStorage() (model.StorageInfo, error) {
	return model.StorageInfo{
		Disks: []model.DiskInfo{
			{
				Name:         "nvme0n1",
				Model:        "TestDisk",
				SerialNumber: model.Field[string]{Value: "DK-123", Status: model.Available},
				Type:         model.StorageNVMe,
				Capacity:     512 * 1024 * 1024 * 1024,
				CapacityHuman: "512.0 GiB",
				Controller:   "NVMe",
				SmartStatus:  model.Field[string]{Value: "OK", Status: model.Available},
				PowerOnHours: model.Field[uint64]{Value: 1000, Status: model.Available},
			},
		},
	}, nil
}

func (m *MockCollector) CollectGPU() (model.GPUInfo, error) {
	return model.GPUInfo{
		Cards: []model.GraphicsCard{
			{
				Vendor:   "TestGPU",
				Model:    "Test GPU 1000",
				Type:     model.GPUDedicated,
				VRAM:     model.Field[uint64]{Value: 8 * 1024 * 1024 * 1024, Status: model.Available},
				VRAMHuman: "8.0 GiB",
			},
		},
		Display: model.DisplayInfo{
			Resolution:  model.Field[string]{Value: "1920x1080", Status: model.Available},
			RefreshRate: model.Field[uint32]{Value: 60, Status: model.Available},
			PanelType:   model.Field[string]{Value: "IPS", Status: model.Available},
		},
	}, nil
}

func (m *MockCollector) CollectBattery() (model.BatteryInfo, error) {
	return model.BatteryInfo{
		Batteries: []model.BatteryDevice{
			{
				Name:           "BAT0",
				Manufacturer:   "TestBattery",
				Technology:     "Li-ion",
				DesignCapacity: model.Field[uint64]{Value: 50000000, Status: model.Available},
				CycleCount:     model.Field[uint32]{Value: 150, Status: model.Available},
				HealthScore:    model.Field[uint8]{Value: 4, Status: model.Available},
			},
		},
	}, nil
}

func (m *MockCollector) CollectNetwork() (model.NetworkInfo, error) {
	return model.NetworkInfo{
		Devices: []model.NetworkDevice{
			{
				Name:     "eth0",
				Type:     model.NetEthernet,
				Vendor:   "Intel Corporation",
				Model:    "I219-V",
				Standard: model.Field[string]{Value: "1 Gbps", Status: model.Available},
				Driver:   "e1000e",
			},
		},
	}, nil
}

var _ HardwareCollector = (*MockCollector)(nil)

func collectAll(h HardwareCollector) (model.SystemReport, error) {
	system, err := h.CollectSystem()
	if err != nil {
		return model.SystemReport{}, err
	}
	cpu, err := h.CollectCPU()
	if err != nil {
		return model.SystemReport{}, err
	}
	memory, err := h.CollectMemory()
	if err != nil {
		return model.SystemReport{}, err
	}
	storage, err := h.CollectStorage()
	if err != nil {
		return model.SystemReport{}, err
	}
	gpu, err := h.CollectGPU()
	if err != nil {
		return model.SystemReport{}, err
	}

	return model.SystemReport{
		System:  system,
		CPU:     cpu,
		Memory:  memory,
		Storage: storage,
		GPU:     gpu,
	}, nil
}

func TestCollectorOptionsDefaults(t *testing.T) {
	opts := DefaultCollectorOptions()
	if opts.XrandrPath != "xrandr" {
		t.Errorf("XrandrPath = %q, want %q", opts.XrandrPath, "xrandr")
	}
	if opts.DmidecodePath != "dmidecode" {
		t.Errorf("DmidecodePath = %q, want %q", opts.DmidecodePath, "dmidecode")
	}
	if opts.ScanTimeout != 10*time.Second {
		t.Errorf("ScanTimeout = %v, want %v", opts.ScanTimeout, 10*time.Second)
	}
}

func TestFunctionalOptions(t *testing.T) {
	opts := DefaultCollectorOptions()
	WithDmidecodePath("/usr/bin/dmidecode")(&opts)
	if opts.DmidecodePath != "/usr/bin/dmidecode" {
		t.Errorf("DmidecodePath = %q, want %q", opts.DmidecodePath, "/usr/bin/dmidecode")
	}
}

func TestMockCollector(t *testing.T) {
	m := &MockCollector{}
	report, err := collectAll(m)
	if err != nil {
		t.Fatalf("collectAll(MockCollector) failed: %v", err)
	}
	if report.System.Manufacturer != "TestCorp" {
		t.Errorf("System.Manufacturer = %q, want %q", report.System.Manufacturer, "TestCorp")
	}
	if report.CPU.Cores != 8 {
		t.Errorf("CPU.Cores = %d, want %d", report.CPU.Cores, 8)
	}
	if report.Memory.TotalSlots != 4 {
		t.Errorf("Memory.TotalSlots = %d, want %d", report.Memory.TotalSlots, 4)
	}
	if len(report.Storage.Disks) != 1 {
		t.Errorf("len(Storage.Disks) = %d, want %d", len(report.Storage.Disks), 1)
	}
	if report.GPU.Cards[0].Type != model.GPUDedicated {
		t.Errorf("GPU.Cards[0].Type = %q, want %q", report.GPU.Cards[0].Type, model.GPUDedicated)
	}
}