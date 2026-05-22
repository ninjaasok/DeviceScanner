//go:build linux

package linux

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/user/devicescanner/internal/model"
)

func (l *LinuxCollector) CollectBattery() (model.BatteryInfo, error) {
	info := model.BatteryInfo{
		Batteries: []model.BatteryDevice{},
	}

	err := l.collectWithTimeout(func(ctx context.Context) error {
		entries, err := os.ReadDir("/sys/class/power_supply")
		if err != nil {
			return fmt.Errorf("failed to read power_supply: %w", err)
		}

		for _, entry := range entries {
			name := entry.Name()
			basePath := filepath.Join("/sys/class/power_supply", name)

			typ := readSysFileTrimmed(filepath.Join(basePath, "type"))
			if typ != "Battery" {
				continue
			}

			if !strings.HasPrefix(name, "BAT") {
				continue
			}

			bat := l.collectBatteryDevice(name, basePath)
			info.Batteries = append(info.Batteries, bat)
		}

		return nil
	})

	if err != nil {
		return info, err
	}

	return info, nil
}

func (l *LinuxCollector) collectBatteryDevice(name, basePath string) model.BatteryDevice {
	bat := model.BatteryDevice{
		Name: name,
	}

	bat.Manufacturer = readSysFileTrimmed(filepath.Join(basePath, "manufacturer"))
	bat.Model = readSysFileTrimmed(filepath.Join(basePath, "model_name"))
	bat.Technology = readSysFileTrimmed(filepath.Join(basePath, "technology"))

	sn := readSysFileTrimmed(filepath.Join(basePath, "serial_number"))
	if sn != "" {
		bat.SerialNumber = model.Field[string]{Value: sn, Status: model.Available}
	} else {
		bat.SerialNumber = model.Field[string]{Value: "", Status: model.Unavailable}
	}

	if val := readSysFileUint64(filepath.Join(basePath, "charge_full_design")); val > 0 {
		bat.DesignCapacity = model.Field[uint64]{Value: val, Status: model.Available}
	} else if val := readSysFileUint64(filepath.Join(basePath, "energy_full_design")); val > 0 {
		bat.DesignCapacity = model.Field[uint64]{Value: val, Status: model.Available}
	}
	if bat.DesignCapacity.Status == "" {
		bat.DesignCapacity = model.Field[uint64]{Value: 0, Status: model.Unavailable}
	}

	if val := readSysFileUint64(filepath.Join(basePath, "charge_full")); val > 0 {
		bat.FullChargeCapacity = model.Field[uint64]{Value: val, Status: model.Available}
	} else if val := readSysFileUint64(filepath.Join(basePath, "energy_full")); val > 0 {
		bat.FullChargeCapacity = model.Field[uint64]{Value: val, Status: model.Available}
	}
	if bat.FullChargeCapacity.Status == "" {
		bat.FullChargeCapacity = model.Field[uint64]{Value: 0, Status: model.Unavailable}
	}

	if val := readSysFileUint64(filepath.Join(basePath, "cycle_count")); val > 0 {
		bat.CycleCount = model.Field[uint32]{Value: uint32(val), Status: model.Available}
	} else {
		bat.CycleCount = model.Field[uint32]{Value: 0, Status: model.Unavailable}
	}

	bat.HealthScore = model.Field[uint8]{Value: computeBatteryHealthScore(bat), Status: model.Available}

	return bat
}

func computeBatteryHealthScore(bat model.BatteryDevice) uint8 {
	score := uint8(5)

	if bat.DesignCapacity.Status == model.Available && bat.FullChargeCapacity.Status == model.Available && bat.DesignCapacity.Value > 0 {
		healthPct := (bat.FullChargeCapacity.Value * 100) / bat.DesignCapacity.Value
		switch {
		case healthPct >= 90:
			score = 5
		case healthPct >= 75:
			score = 4
		case healthPct >= 60:
			score = 3
		case healthPct >= 40:
			score = 2
		default:
			score = 1
		}
	}

	if bat.CycleCount.Status == model.Available {
		cycles := bat.CycleCount.Value
		switch {
		case cycles >= 1000:
			if score > 1 {
				score = 1
			}
		case cycles >= 500:
			if score > 2 {
				score = 2
			}
		case cycles >= 300:
			if score > 3 {
				score = 3
			}
		case cycles >= 100:
			if score > 4 {
				score = 4
			}
		}
	}

	return score
}

func readSysFileTrimmed(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func readSysFileUint64(path string) uint64 {
	s := readSysFileTrimmed(path)
	if s == "" {
		return 0
	}
	val, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return 0
	}
	return val
}
