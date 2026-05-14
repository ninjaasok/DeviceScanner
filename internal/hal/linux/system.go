package linux

import (
	"context"
	"fmt"
	"os"
	"runtime"

	"github.com/jaypipes/ghw"
	"github.com/user/devicescanner/internal/model"
)

// CollectSystem returns system information using ghw primary source with /sys and dmidecode fallbacks.
func (l *LinuxCollector) CollectSystem() (model.SystemInfo, error) {
	var result model.SystemInfo

	err := l.collectWithTimeout(func(ctx context.Context) error {
		// Try ghw primary source
		host, err := l.ensureGhw()
		if err != nil {
			// Log but continue with fallbacks even if ghw fails
			return nil
		}

		if host != nil {
			// Manufacturer from ghw Product
			if host.Product != nil {
				if host.Product.Vendor != "" {
					result.Manufacturer = host.Product.Vendor
				}
				if host.Product.Name != "" {
					result.ModelName = host.Product.Name
				}
				if host.Product.SKU != "" {
					result.ProductSKU = host.Product.SKU
				}
			}

			// Baseboard info for BIOS
			if host.Baseboard != nil {
				if host.Baseboard.Vendor != "" {
					result.BIOSVendor = host.Baseboard.Vendor
				}
				if host.Baseboard.Version != "" {
					result.BIOSVersion = host.Baseboard.Version
				}
			}
		}

		return nil
	})

	if err != nil {
		// Non-fatal - we continue with partial data
	}

	// Collect OS info
	result.OperatingSystem = collectOSInfo()

	// Collect ChassisType from /sys
	chassisField := readDMIField("chassis_type", false)
	result.ChassisType = chassisField.Value

	// Handle SerialNumber with fallback chain
	result.SerialNumber = l.collectSerialNumber()

	return result, nil
}

// collectSerialNumber attempts to get serial number via ghw -> /sys -> dmidecode.
// This handles the pitfall that serial numbers often require root (PITFALLS.md #3).
func (l *LinuxCollector) collectSerialNumber() model.Field[string] {
	// Try ghw first
	host, err := l.ensureGhw()
	if err == nil && host != nil && host.Product != nil {
		sn := host.Product.SerialNumber
		if sn != "" && sn != "Unknown" && sn != "Default string" {
			return model.Field[string]{Value: sn, Status: model.Available}
		}
	}

	// Try /sys/class/dmi/id/product_serial
	field := readDMIField("product_serial", true)
	if field.Status == model.Available && field.Value != "" {
		return field
	}

	// If /sys failed due to permission, return that status immediately
	if field.Status == model.PermissionDenied {
		return field
	}

	// Try dmidecode as last resort
	if l.options.DmidecodePath != "" {
		output, err := runCommand(l.options.DmidecodePath, "-s", "system-serial-number")
		if err == nil && output != "" {
			trimmed := trimString(output)
			if trimmed != "" && trimmed != "Unknown" {
				return model.Field[string]{Value: trimmed, Status: model.Available}
			}
		}
	}

	// Unable to get serial number
	if field.Status == model.PermissionDenied {
		return model.Field[string]{Value: "", Status: model.PermissionDenied}
	}
	return model.Field[string]{Value: "", Status: model.Unavailable}
}

// collectOSInfo returns the operating system information.
func collectOSInfo() string {
	// Try to read from /proc/version for kernel info
	if content, err := os.ReadFile("/proc/version"); err == nil {
		return trimString(string(content))
	}

	// Fallback to runtime.GOOS
	return runtime.GOOS
}