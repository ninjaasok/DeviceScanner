//go:build linux

package linux

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/jaypipes/ghw"
	"github.com/user/devicescanner/internal/model"
)

// nvmeNameRegex matches NVMe device names (e.g., nvme0n1, nvme1, nvme0).
var nvmeNameRegex = regexp.MustCompile(`^nvme\d+`)

// virtualDiskRegex matches virtual/pseudo devices that are not real storage.
var virtualDiskRegex = regexp.MustCompile(`^(loop\d+|zram\d+|ram\d+|sr\d+|fd\d+)$`)

// CollectStorage gathers storage information using ghw Block API as primary
// with smartctl supplement for S.M.A.R.T. data.
func (l *LinuxCollector) CollectStorage() (model.StorageInfo, error) {
	info := model.StorageInfo{
		Disks: []model.DiskInfo{},
	}

	err := l.collectWithTimeout(func(ctx context.Context) error {
		host, err := l.ensureGhw()
		if err != nil {
			return fmt.Errorf("failed to get ghw host info: %w", err)
		}

		if host.Block == nil || len(host.Block.Disks) == 0 {
			return nil // No disks found, return empty list
		}

		for _, disk := range host.Block.Disks {
			if isVirtualDisk(disk.Name) {
				continue
			}
			diskInfo := l.collectDiskInfo(disk)
			info.Disks = append(info.Disks, diskInfo)
		}

		return nil
	})

	if err != nil {
		return info, err
	}

	return info, nil
}

// collectDiskInfo converts a ghw Disk into a model DiskInfo.
func (l *LinuxCollector) collectDiskInfo(disk *ghw.Disk) model.DiskInfo {
	info := model.DiskInfo{
		Name: disk.Name,
	}

	// Model
	if disk.Model != "" {
		info.Model = disk.Model
	} else {
		info.Model = "Unknown"
	}

	// SerialNumber - try ghw first, then smartctl fallback
	info.SerialNumber = l.collectDiskSerialNumber(disk)

	// StorageType - use ghw DriveType with NVMe name prefix detection
	info.Type = l.mapDriveType(disk)

	// Capacity - use advertised (SI) units: 256GB, 512GB, 1TB
	info.Capacity = model.ByteSize(disk.SizeBytes)
	info.CapacityHuman = info.Capacity.Advertised()

	// Controller - derived from type
	info.Controller = l.controllerFromType(info.Type)

	// S.M.A.R.T. data via smartctl
	info.SmartStatus, info.PowerOnHours, info.Temperature = l.collectSMART(disk.Name, info.Type)

	return info
}

// mapDriveType maps ghw DriveType to model.StorageType with NVMe name prefix detection.
func (l *LinuxCollector) mapDriveType(disk *ghw.Disk) model.StorageType {
	// First, check device name prefix for NVMe detection
	if nvmeNameRegex.MatchString(disk.Name) {
		return model.StorageNVMe
	}

	// Check /sys/block/{name}/queue/rotational for SSD vs HDD detection
	if isRotational, err := l.isBlockRotational(disk.Name); err == nil {
		if !isRotational {
			// Not rotational = SSD or NVMe
			return model.StorageSSD
		}
	}

	// Fall back to ghw DriveType
	switch disk.DriveType {
	case ghw.DRIVE_TYPE_HDD:
		return model.StorageHDD
	case ghw.DRIVE_TYPE_SSD:
		return model.StorageSSD
	default:
		return model.StorageUnknown
	}
}

// isBlockRotational checks /sys/block/{name}/queue/rotational.
// Returns true if rotational (HDD), false if non-rotational (SSD/NVMe).
func (l *LinuxCollector) isBlockRotational(name string) (bool, error) {
	path := fmt.Sprintf("/sys/block/%s/queue/rotational", name)
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	val := strings.TrimSpace(string(data))
	return val == "1", nil
}

// controllerFromType returns the controller string based on storage type.
func (l *LinuxCollector) controllerFromType(st model.StorageType) string {
	switch st {
	case model.StorageNVMe:
		return "NVMe"
	case model.StorageSSD:
		return "SATA"
	case model.StorageHDD:
		return "SATA"
	default:
		return "Unknown"
	}
}

// collectDiskSerialNumber tries ghw disk serial first, then smartctl -i fallback.
func (l *LinuxCollector) collectDiskSerialNumber(disk *ghw.Disk) model.Field[string] {
	// Try ghw serial first
	if disk.SerialNumber != "" && disk.SerialNumber != "Unknown" && disk.SerialNumber != "Default string" && disk.SerialNumber != "unknown" {
		return model.Field[string]{Value: disk.SerialNumber, Status: model.Available}
	}

	// Try smartctl -i for serial number
	if l.options.SmartctlPath != "" {
		serial, status := l.getSerialFromSmartctl(disk.Name, isNVMeDisk(disk.Name))
		if status != model.Unavailable {
			return model.Field[string]{Value: serial, Status: status}
		}
	}

	// If ghw serial was empty but not invalid, try one more time with smartctl
	if disk.SerialNumber == "" || disk.SerialNumber == "Unknown" || disk.SerialNumber == "unknown" || disk.SerialNumber == "Default string" {
		if l.options.SmartctlPath != "" {
			serial, status := l.getSerialFromSmartctl(disk.Name, isNVMeDisk(disk.Name))
			if status == model.Available && serial != "" {
				return model.Field[string]{Value: serial, Status: status}
			}
		}
	}

	// Unable to determine - mark as unavailable (not permission denied since we tried)
	if disk.SerialNumber == "Unknown" || disk.SerialNumber == "Default string" || disk.SerialNumber == "unknown" {
		return model.Field[string]{Value: "", Status: model.Unavailable}
	}

	return model.Field[string]{Value: disk.SerialNumber, Status: model.Unavailable}
}

// isNVMeDisk returns true if the device name indicates an NVMe drive.
func isNVMeDisk(name string) bool {
	return nvmeNameRegex.MatchString(name)
}

// isVirtualDisk returns true if the device is a virtual/pseudo device (loop, zram, ram, etc.)
// that should be excluded from hardware scan results.
func isVirtualDisk(name string) bool {
	return virtualDiskRegex.MatchString(name)
}