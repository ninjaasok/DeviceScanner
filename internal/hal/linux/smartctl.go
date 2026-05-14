//go:build linux

package linux

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/user/devicescanner/internal/model"
)

// smartctlJSON represents the JSON output structure from smartctl --json.
type smartctlJSON struct {
	SmartStatus   *smartctlSmartStatus   `json:"smart_status,omitempty"`
	PowerOnTime   *smartctlPowerOnTime   `json:"power_on_time,omitempty"`
	Temperature   *smartctlTemperature   `json:"temperature,omitempty"`
	ModelName     string                 `json:"model_name,omitempty"`
	SerialNumber  string                 `json:"serial_number,omitempty"`
	Invalid       *smartctlInvalidField  `json:"invalid,omitempty"`
}

type smartctlSmartStatus struct {
	Passed bool   `json:"passed"`
	Value  string `json:"value,omitempty"`
}

type smartctlPowerOnTime struct {
	Hours int64 `json:"hours"`
}

type smartctlTemperature struct {
	Current int `json:"current"`
}

type smartctlInvalidField struct {
	Field string `json:"field,omitempty"`
}

// collectSMART gathers S.M.A.R.T. data for a disk using smartctl --json.
// Returns (SmartStatus, PowerOnHours, Temperature) as Field types.
func (l *LinuxCollector) collectSMART(diskName string, storageType model.StorageType) (model.Field[string], model.Field[uint64], model.Field[float64]) {
	// Check if smartctl binary is available
	if !l.isSmartctlAvailable() {
		return model.Field[string]{Value: "", Status: model.Unavailable},
			model.Field[uint64]{Value: 0, Status: model.Unavailable},
			model.Field[float64]{Value: 0, Status: model.Unavailable}
	}

	// Build smartctl command based on storage type
	args := l.buildSmartctlArgs(diskName, storageType)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, l.options.SmartctlPath, args...)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return l.handleSmartctlError(err, diskName)
	}

	// Parse JSON output
	return l.parseSmartctlOutput(stdout.String())
}

// isSmartctlAvailable checks if the smartctl binary exists at the configured path.
func (l *LinuxCollector) isSmartctlAvailable() bool {
	if l.options.SmartctlPath == "" {
		return false
	}
	// Try to resolve via LookPath or check if file exists
	path := l.options.SmartctlPath
	if path != "smartctl" {
		if _, err := os.Stat(path); err != nil {
			return false
		}
		return true
	}
	// Check if smartctl is in PATH
	if _, err := exec.LookPath("smartctl"); err != nil {
		return false
	}
	return true
}

// buildSmartctlArgs builds the smartctl command arguments.
func (l *LinuxCollector) buildSmartctlArgs(diskName string, storageType model.StorageType) []string {
	args := []string{"--json"}

	// Device path
	devicePath := "/dev/" + diskName

	// For SATA drives, add -d sat to tell smartctl to use SAT layer
	if storageType == model.StorageHDD || storageType == model.StorageSSD {
		args = append(args, "-d", "sat")
	}

	args = append(args, devicePath)
	return args
}

// handleSmartctlError interprets smartctl exit codes and returns appropriate Field values.
func (l *LinuxCollector) handleSmartctlError(err error, diskName string) (model.Field[string], model.Field[uint64], model.Field[float64]) {
	var exitErr *exec.ExitError
	if ok := errorsAsExitError(err, &exitErr); ok {
		exitCode := exitErr.ExitCode()
		switch exitCode {
		case 1:
			// Device doesn't support SMART or is in a state where smartctl can't access it
			return model.Field[string]{Value: "", Status: model.Unavailable},
				model.Field[uint64]{Value: 0, Status: model.Unavailable},
				model.Field[float64]{Value: 0, Status: model.Unavailable}
		case 2:
			// Permission denied or device not found
			return model.Field[string]{Value: "", Status: model.PermissionDenied},
				model.Field[uint64]{Value: 0, Status: model.PermissionDenied},
				model.Field[float64]{Value: 0, Status: model.PermissionDenied}
		default:
			// Other errors
			return model.Field[string]{Value: "", Status: model.Unavailable},
				model.Field[uint64]{Value: 0, Status: model.Unavailable},
				model.Field[float64]{Value: 0, Status: model.Unavailable}
		}
	}
	// General execution error
	return model.Field[string]{Value: "", Status: model.Unavailable},
		model.Field[uint64]{Value: 0, Status: model.Unavailable},
		model.Field[float64]{Value: 0, Status: model.Unavailable}
}

// errorsAsExitError checks if an error is an exec.ExitError.
func errorsAsExitError(err error, target **exec.ExitError) bool {
	if err == nil {
		return false
	}
	if exitErr, ok := err.(*exec.ExitError); ok {
		*target = exitErr
		return true
	}
	return false
}

// parseSmartctlOutput parses smartctl JSON output and returns Field values.
func (l *LinuxCollector) parseSmartctlOutput(output string) (model.Field[string], model.Field[uint64], model.Field[float64]) {
	var result smartctlJSON
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		// Malformed JSON
		return model.Field[string]{Value: "", Status: model.Unavailable},
			model.Field[uint64]{Value: 0, Status: model.Unavailable},
			model.Field[float64]{Value: 0, Status: model.Unavailable}
	}

	// Check for invalid field marker
	if result.Invalid != nil {
		return model.Field[string]{Value: "", Status: model.Unavailable},
			model.Field[uint64]{Value: 0, Status: model.Unavailable},
			model.Field[float64]{Value: 0, Status: model.Unavailable}
	}

	// SmartStatus
	smartStatus := model.Field[string]{Value: "", Status: model.Unavailable}
	if result.SmartStatus != nil {
		if result.SmartStatus.Passed {
			smartStatus = model.Field[string]{Value: "OK", Status: model.Available}
		} else {
			smartStatus = model.Field[string]{Value: "Degraded", Status: model.Available}
		}
		if result.SmartStatus.Value != "" {
			smartStatus.Value = result.SmartStatus.Value
		}
	}

	// PowerOnHours
	powerOnHours := model.Field[uint64]{Value: 0, Status: model.Unavailable}
	if result.PowerOnTime != nil && result.PowerOnTime.Hours > 0 {
		powerOnHours = model.Field[uint64]{Value: uint64(result.PowerOnTime.Hours), Status: model.Available}
	}

	// Temperature
	temperature := model.Field[float64]{Value: 0, Status: model.Unavailable}
	if result.Temperature != nil && result.Temperature.Current > 0 {
		temperature = model.Field[float64]{Value: float64(result.Temperature.Current), Status: model.Available}
	}

	return smartStatus, powerOnHours, temperature
}

// getSerialFromSmartctl runs smartctl -i to get the serial number.
func (l *LinuxCollector) getSerialFromSmartctl(diskName string, isNVMe bool) (string, model.AvailabilityStatus) {
	args := []string{"--json"}

	devicePath := "/dev/" + diskName

	// NVMe devices don't need -d sat
	if !isNVMe {
		args = append(args, "-d", "sat")
	}

	args = append(args, "-i", devicePath)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, l.options.SmartctlPath, args...)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		var exitErr *exec.ExitError
		if errorsAsExitError(err, &exitErr) {
			if exitErr.ExitCode() == 2 {
				return "", model.PermissionDenied
			}
		}
		return "", model.Unavailable
	}

	// Parse JSON to extract serial number
	var result smartctlJSON
	if err := json.Unmarshal([]byte(stdout.String()), &result); err != nil {
		return "", model.Unavailable
	}

	if result.SerialNumber != "" && result.SerialNumber != "Unknown" {
		return result.SerialNumber, model.Available
	}

	return "", model.Unavailable
}