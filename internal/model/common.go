package model

import (
	"encoding/json"
	"fmt"
)

type ByteSize uint64

func (b ByteSize) String() string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := b, 0
	for n := b / unit; n >= unit; n /= unit {
		div = n
		exp++
	}
	units := "KMGTPE"
	return fmt.Sprintf("%.1f %ciB", float64(div)/unit, units[exp])
}

// Advertised returns the real-world advertised capacity using decimal (SI) units.
// Storage: 256GB, 512GB, 1TB — uses 1000-base (what drive manufacturers advertise).
func (b ByteSize) Advertised() string {
	const unit = 1000
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := b, 0
	for n := b / unit; n >= unit; n /= unit {
		div = n
		exp++
	}
	units := "KMGTPE"
	return fmt.Sprintf("%.0f %cB", float64(div)/unit, units[exp])
}

// RAMAdvertised returns RAM capacity using binary units labeled as GB/MB/TB.
// RAM is sold in binary units: 8 GB RAM = 8 * 1024³ bytes (not 8 * 1000³).
// This shows "8 GB" not "8.0 GiB" or the wrong "9 GB" from SI math.
func (b ByteSize) RAMAdvertised() string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := b, 0
	for n := b / unit; n >= unit; n /= unit {
		div = n
		exp++
	}
	units := "KMGTPE"
	return fmt.Sprintf("%.0f %cB", float64(div)/unit, units[exp])
}

type StorageType string

const (
	StorageSSD     StorageType = "SSD"
	StorageHDD     StorageType = "HDD"
	StorageNVMe    StorageType = "NVMe"
	StorageUnknown StorageType = "Unknown"
)

func (s StorageType) String() string {
	return string(s)
}

type MemoryType string

const (
	DDR3        MemoryType = "DDR3"
	DDR4        MemoryType = "DDR4"
	DDR5        MemoryType = "DDR5"
	LPDDR4x     MemoryType = "LPDDR4x"
	LPDDR5      MemoryType = "LPDDR5"
	MemoryUnknown MemoryType = "Unknown"
)

func (m MemoryType) String() string {
	return string(m)
}

type FormFactor string

const (
	DIMM           FormFactor = "DIMM"
	SODIMM         FormFactor = "SODIMM"
	FormFactorUnknown FormFactor = "Unknown"
)

func (f FormFactor) String() string {
	return string(f)
}

type GPUType string

const (
	GPUIntegrated GPUType = "Integrated"
	GPUDedicated  GPUType = "Dedicated"
	GPUTypeUnknown GPUType = "Unknown"
)

func (g GPUType) String() string {
	return string(g)
}

type AvailabilityStatus string

const (
	Available      AvailabilityStatus = "Available"
	Unavailable    AvailabilityStatus = "Unavailable"
	PermissionDenied AvailabilityStatus = "PermissionDenied"
)

func (a AvailabilityStatus) String() string {
	return string(a)
}

type Field[T any] struct {
	Value T                 `json:"value"`
	Status AvailabilityStatus `json:"status"`
}

func (f Field[T]) MarshalJSON() ([]byte, error) {
	type Alias Field[T]
	return json.Marshal(struct {
		Alias
	}{
		Alias: Alias(f),
	})
}