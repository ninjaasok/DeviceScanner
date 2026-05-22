//go:build linux

package linux

import (
	"fmt"

	smart "github.com/anatol/smart.go"
	"github.com/user/devicescanner/internal/model"
)

// collectSMART gathers S.M.A.R.T. data for a disk using the pure-Go smart.go library.
// No external binaries required — reads directly from /dev/nvme*, /dev/sd* etc.
// Requires root/sudo for /dev access.
func (l *LinuxCollector) collectSMART(diskName string, storageType model.StorageType) (model.Field[string], model.Field[uint64], model.Field[float64], model.Field[uint8]) {
	devicePath := "/dev/" + diskName

	dev, err := smart.Open(devicePath)
	if err != nil {
		return l.handleSMARTOpenError(err)
	}
	defer dev.Close()

	switch sm := dev.(type) {
	case *smart.NVMeDevice:
		return l.readNVMeSMART(sm)
	case *smart.SataDevice:
		return l.readSataSMART(sm)
	case *smart.ScsiDevice:
		return l.readScsiSMART(sm)
	default:
		return model.Field[string]{Value: "", Status: model.Unavailable},
			model.Field[uint64]{Value: 0, Status: model.Unavailable},
			model.Field[float64]{Value: 0, Status: model.Unavailable},
			model.Field[uint8]{Value: 0, Status: model.Unavailable}
	}
}

func (l *LinuxCollector) readNVMeSMART(dev *smart.NVMeDevice) (model.Field[string], model.Field[uint64], model.Field[float64], model.Field[uint8]) {
	sm, err := dev.ReadSMART()
	if err != nil {
		return model.Field[string]{Value: "", Status: model.PermissionDenied},
			model.Field[uint64]{Value: 0, Status: model.PermissionDenied},
			model.Field[float64]{Value: 0, Status: model.PermissionDenied},
			model.Field[uint8]{Value: 0, Status: model.PermissionDenied}
	}

	smartStatus := model.Field[string]{Value: "OK", Status: model.Available}
	if sm.CritWarning != 0 {
		smartStatus = model.Field[string]{Value: "Degraded", Status: model.Available}
	}

	powerOnHours := model.Field[uint64]{Value: 0, Status: model.Unavailable}
	if len(sm.PowerOnHours.Val) > 0 && sm.PowerOnHours.Val[0] > 0 {
		powerOnHours = model.Field[uint64]{Value: sm.PowerOnHours.Val[0], Status: model.Available}
	}

	temperature := model.Field[float64]{Value: 0, Status: model.Unavailable}
	if sm.Temperature > 0 {
		celsius := float64(sm.Temperature) - 273.15
		temperature = model.Field[float64]{Value: celsius, Status: model.Available}
	}

	healthScore := model.Field[uint8]{Value: computeNVMeHealthScore(sm), Status: model.Available}

	return smartStatus, powerOnHours, temperature, healthScore
}

func (l *LinuxCollector) readSataSMART(dev *smart.SataDevice) (model.Field[string], model.Field[uint64], model.Field[float64], model.Field[uint8]) {
	data, err := dev.ReadSMARTData()
	if err != nil {
		return model.Field[string]{Value: "", Status: model.PermissionDenied},
			model.Field[uint64]{Value: 0, Status: model.PermissionDenied},
			model.Field[float64]{Value: 0, Status: model.PermissionDenied},
			model.Field[uint8]{Value: 0, Status: model.PermissionDenied}
	}

	smartStatus := model.Field[string]{Value: "OK", Status: model.Available}

	powerOnHours := model.Field[uint64]{Value: 0, Status: model.Unavailable}
	if attr, ok := data.Attrs[9]; ok {
		dur, err := attr.ParseAsDuration()
		if err == nil {
			hours := uint64(dur.Hours())
			if hours > 0 {
				powerOnHours = model.Field[uint64]{Value: hours, Status: model.Available}
			}
		} else if attr.ValueRaw > 0 {
			powerOnHours = model.Field[uint64]{Value: attr.ValueRaw, Status: model.Available}
		}
	}

	temperature := model.Field[float64]{Value: 0, Status: model.Unavailable}
	if attr, ok := data.Attrs[194]; ok {
		if temp, _, _, _, err := attr.ParseAsTemperature(); err == nil {
			temperature = model.Field[float64]{Value: float64(temp), Status: model.Available}
		}
	}

	healthScore := model.Field[uint8]{Value: computeSATAHealthScore(data.Attrs), Status: model.Available}

	return smartStatus, powerOnHours, temperature, healthScore
}

func (l *LinuxCollector) readScsiSMART(dev *smart.ScsiDevice) (model.Field[string], model.Field[uint64], model.Field[float64], model.Field[uint8]) {
	smartStatus := model.Field[string]{Value: "OK", Status: model.Available}

	a, err := dev.ReadGenericAttributes()
	if err != nil {
		return smartStatus,
			model.Field[uint64]{Value: 0, Status: model.Unavailable},
			model.Field[float64]{Value: 0, Status: model.Unavailable},
			model.Field[uint8]{Value: 3, Status: model.Available}
	}

	powerOnHours := model.Field[uint64]{Value: 0, Status: model.Unavailable}
	if a.PowerOnHours > 0 {
		powerOnHours = model.Field[uint64]{Value: uint64(a.PowerOnHours), Status: model.Available}
	}

	temperature := model.Field[float64]{Value: 0, Status: model.Unavailable}
	if a.Temperature > 0 {
		temperature = model.Field[float64]{Value: float64(a.Temperature), Status: model.Available}
	}

	healthScore := model.Field[uint8]{Value: 3, Status: model.Available}

	return smartStatus, powerOnHours, temperature, healthScore
}

func (l *LinuxCollector) handleSMARTOpenError(err error) (model.Field[string], model.Field[uint64], model.Field[float64], model.Field[uint8]) {
	errMsg := fmt.Sprintf("%v", err)
	if containsAny(errMsg, "permission denied", "operation not permitted", "access denied") {
		return model.Field[string]{Value: "", Status: model.PermissionDenied},
			model.Field[uint64]{Value: 0, Status: model.PermissionDenied},
			model.Field[float64]{Value: 0, Status: model.PermissionDenied},
			model.Field[uint8]{Value: 0, Status: model.PermissionDenied}
	}
	return model.Field[string]{Value: "", Status: model.Unavailable},
		model.Field[uint64]{Value: 0, Status: model.Unavailable},
		model.Field[float64]{Value: 0, Status: model.Unavailable},
		model.Field[uint8]{Value: 0, Status: model.Unavailable}
}

func containsAny(s string, substrs ...string) bool {
	for _, sub := range substrs {
		if len(s) >= len(sub) {
			for i := 0; i <= len(s)-len(sub); i++ {
				if s[i:i+len(sub)] == sub {
					return true
				}
			}
		}
	}
	return false
}

// collectSMARTSerial reads serial number from SMART data (pure Go, no smartctl needed).
func (l *LinuxCollector) collectSMARTSerial(diskName string) model.Field[string] {
	devicePath := "/dev/" + diskName

	dev, err := smart.Open(devicePath)
	if err != nil {
		errMsg := fmt.Sprintf("%v", err)
		if containsAny(errMsg, "permission denied", "operation not permitted", "access denied") {
			return model.Field[string]{Value: "", Status: model.PermissionDenied}
		}
		return model.Field[string]{Value: "", Status: model.Unavailable}
	}
	defer dev.Close()

	switch sm := dev.(type) {
	case *smart.NVMeDevice:
		c, _, err := sm.Identify()
		if err != nil {
			return model.Field[string]{Value: "", Status: model.Unavailable}
		}
		sn := c.SerialNumber()
		if sn != "" && sn != "Unknown" {
			return model.Field[string]{Value: sn, Status: model.Available}
		}

	case *smart.SataDevice:
		id, err := sm.Identify()
		if err != nil {
			return model.Field[string]{Value: "", Status: model.Unavailable}
		}
		sn := id.SerialNumber()
		if sn != "" && sn != "Unknown" {
			return model.Field[string]{Value: sn, Status: model.Available}
		}

	case *smart.ScsiDevice:
		sn, err := sm.SerialNumber()
		if err != nil {
			return model.Field[string]{Value: "", Status: model.Unavailable}
		}
		if sn != "" && sn != "Unknown" {
			return model.Field[string]{Value: sn, Status: model.Available}
		}
	}

	return model.Field[string]{Value: "", Status: model.Unavailable}
}

// computeNVMeHealthScore returns a 1-5 health score from NVMe SMART data.
// 5 = Excellent, 4 = Good, 3 = Fair, 2 = Poor, 1 = Failing
func computeNVMeHealthScore(sm *smart.NvmeSMARTLog) uint8 {
	score := uint8(5)

	if sm.CritWarning != 0 {
		if sm.CritWarning&0x08 != 0 {
			return 1
		}
		if sm.CritWarning&0x02 != 0 {
			score -= 2
		}
		if sm.CritWarning&0x01 != 0 {
			score -= 1
		}
	}

	if sm.PercentUsed >= 100 {
		if score > 1 {
			score = 1
		}
	} else if sm.PercentUsed >= 90 {
		if score > 2 {
			score = 2
		}
	} else if sm.PercentUsed >= 75 {
		if score > 3 {
			score = 3
		}
	} else if sm.PercentUsed >= 50 {
		if score > 4 {
			score = 4
		}
	}

	if sm.AvailSpare < sm.SpareThresh {
		if score > 1 {
			score = 1
		}
	} else if sm.AvailSpare < sm.SpareThresh+10 {
		if score > 3 {
			score = 3
		}
	}

	if len(sm.MediaErrors.Val) > 0 && sm.MediaErrors.Val[0] > 0 {
		if score > 2 {
			score = 2
		}
	}

	if score < 1 {
		score = 1
	}
	return score
}

// computeSATAHealthScore returns a 1-5 health score from SATA SMART attributes.
// 5 = Excellent, 4 = Good, 3 = Fair, 2 = Poor, 1 = Failing
func computeSATAHealthScore(attrs map[uint8]smart.AtaSmartAttr) uint8 {
	score := uint8(5)

	if attr, ok := attrs[5]; ok {
		if attr.ValueRaw > 0 {
			reallocated := attr.ValueRaw
			if reallocated >= 100 {
				if score > 1 {
					score = 1
				}
			} else if reallocated >= 10 {
				if score > 2 {
					score = 2
				}
			} else if reallocated > 0 {
				if score > 3 {
					score = 3
				}
			}
		}
	}

	if attr, ok := attrs[197]; ok {
		if attr.ValueRaw > 0 {
			if score > 1 {
				score = 1
			}
		}
	}

	if attr, ok := attrs[198]; ok {
		uncorrectable := attr.ValueRaw
		if uncorrectable > 0 {
			if score > 2 {
				score = 2
			}
		}
	}

	if attr, ok := attrs[187]; ok {
		if attr.ValueRaw > 0 {
			if score > 2 {
				score = 2
			}
		}
	}

	if attr, ok := attrs[196]; ok {
		if attr.ValueRaw > 10 {
			if score > 3 {
				score = 3
			}
		}
	}

	if score < 1 {
		score = 1
	}
	return score
}
