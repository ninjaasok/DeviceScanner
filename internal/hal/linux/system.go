package linux

import (
	"context"
	"strings"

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
					result.ModelName = stripManufacturerPrefix(host.Product.Vendor, host.Product.Name)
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

	// Collect ChassisType from /sys and translate to human-readable
	if val, err := readSysFile("/sys/class/dmi/id/chassis_type"); err == nil && val != "" {
		result.ChassisType = translateChassisType(val)
	} else {
		result.ChassisType = "Unknown"
	}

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
		if sn != "" && sn != "Unknown" && sn != "Default string" && sn != "unknown" {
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

// translateChassisType converts SMBIOS chassis type code to human-readable form.
// See DMTF SMBIOS Spec 3.2, Section 7.4.1.
func translateChassisType(code string) string {
	mapping := map[string]string{
		"1":  "Other",
		"2":  "Unknown",
		"3":  "Desktop",
		"4":  "Low Profile Desktop",
		"5":  "Pizza Box",
		"6":  "Mini Tower",
		"7":  "Tower",
		"8":  "Portable",
		"9":  "Laptop",
		"10": "Laptop",
		"11": "Notebook",
		"12": "Handheld",
		"13": "Docking Station",
		"14": "All-in-One",
		"15": "Sub Notebook",
		"16": "Space-saving",
		"17": "Lunch Box",
		"18": "Main Server Chassis",
		"19": "Expansion Chassis",
		"20": "Sub Chassis",
		"21": "Bus Expansion Chassis",
		"22": "Peripheral Chassis",
		"23": "RAID Chassis",
		"24": "Rack Mount Chassis",
		"25": "Sealed-case PC",
		"26": "Multi-system Chassis",
		"27": "Compact PCI",
		"28": "Advanced TCA",
		"29": "Blade",
		"30": "Blade Enclosure",
		"31": "Tablet",
		"32": "Convertible",
		"33": "Detachable",
		"34": "IoT Gateway",
		"35": "Embedded PC",
		"36": "Mini PC",
		"37": "Stick PC",
	}
	if name, ok := mapping[code]; ok {
		return name
	}
	return code
}

func stripManufacturerPrefix(manufacturer, model string) string {
	if manufacturer == "" || model == "" {
		return model
	}

	trimmed := strings.TrimPrefix(model, manufacturer+" ")
	if trimmed != model {
		return trimmed
	}

	lowerManu := strings.ToLower(manufacturer)
	lowerModel := strings.ToLower(model)
	if strings.HasPrefix(lowerModel, lowerManu+" ") {
		return model[len(manufacturer)+1:]
	}

	return model
}