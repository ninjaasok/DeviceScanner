package hal

import (
	"time"

	"github.com/user/devicescanner/internal/model"
)

type HardwareCollector interface {
	CollectSystem() (model.SystemInfo, error)
	CollectCPU() (model.CPUInfo, error)
	CollectMemory() (model.MemoryInfo, error)
	CollectStorage() (model.StorageInfo, error)
	CollectGPU() (model.GPUInfo, error)
	CollectBattery() (model.BatteryInfo, error)
	CollectNetwork() (model.NetworkInfo, error)
}

type CollectorOptions struct {
	XrandrPath    string
	DmidecodePath string
	ScanTimeout   time.Duration
}

type CollectorOption func(*CollectorOptions)

func DefaultCollectorOptions() CollectorOptions {
	return CollectorOptions{
		XrandrPath:    "xrandr",
		DmidecodePath: "dmidecode",
		ScanTimeout:   10 * time.Second,
	}
}

func WithXrandrPath(path string) CollectorOption {
	return func(o *CollectorOptions) {
		o.XrandrPath = path
	}
}

func WithDmidecodePath(path string) CollectorOption {
	return func(o *CollectorOptions) {
		o.DmidecodePath = path
	}
}

func WithScanTimeout(timeout time.Duration) CollectorOption {
	return func(o *CollectorOptions) {
		o.ScanTimeout = timeout
	}
}