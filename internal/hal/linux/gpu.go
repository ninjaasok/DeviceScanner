//go:build linux

package linux

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jaypipes/ghw"
	"github.com/user/devicescanner/internal/model"
)

// nvidiaVRAMRegex matches nvidia-smi output lines with VRAM info.
var nvidiaVRAMRegex = regexp.MustCompile(`^\s*(\d+)\s+M\s*$`)

// devNull discards output.
var devNull = strings.Builder{}

// CollectGPU gathers GPU information using ghw GPU API as primary
// with vendor-specific VRAM detection.
func (l *LinuxCollector) CollectGPU() (model.GPUInfo, error) {
	info := model.GPUInfo{
		Cards:   []model.GraphicsCard{},
		Display: model.DisplayInfo{},
	}

	err := l.collectWithTimeout(func(ctx context.Context) error {
		host, err := l.ensureGhw()
		if err != nil {
			return fmt.Errorf("failed to get ghw host info: %w", err)
		}

		if host.GPU == nil || len(host.GPU.GraphicsCards) == 0 {
			return nil // No GPUs found
		}

		for _, card := range host.GPU.GraphicsCards {
			graphicsCard := l.collectGraphicsCard(card)
			info.Cards = append(info.Cards, graphicsCard)
		}

		// Collect display info
		info.Display = l.collectDisplay()

		return nil
	})

	if err != nil {
		return info, err
	}

	return info, nil
}

// collectGraphicsCard converts a ghw GraphicsCard into a model.GraphicsCard.
func (l *LinuxCollector) collectGraphicsCard(card *ghw.GraphicsCard) model.GraphicsCard {
	gc := model.GraphicsCard{}

	// Vendor - use DeviceInfo.Vendor.Name or PCI vendor string
	if card.DeviceInfo != nil && card.DeviceInfo.Vendor != nil {
		gc.Vendor = card.DeviceInfo.Vendor.Name
	}
	if gc.Vendor == "" {
		gc.Vendor = "Unknown"
	}

	// Model - use DeviceInfo.Product.Name or card name
	if card.DeviceInfo != nil && card.DeviceInfo.Product != nil {
		if card.DeviceInfo.Product.Name != "" {
			gc.Model = card.DeviceInfo.Product.Name
		}
	}
	if gc.Model == "" {
		gc.Model = "Unknown"
	}

	// GPU Type - detect integrated vs dedicated based on vendor and name heuristics
	gc.Type = l.detectGPUType(gc.Vendor, gc.Model)

	// VRAM - vendor-specific detection
	gc.VRAM, gc.VRAMHuman = l.detectVRAM(gc.Vendor, gc.Model)

	return gc
}

// detectGPUType determines if a GPU is integrated or dedicated based on vendor and model.
func (l *LinuxCollector) detectGPUType(vendor, modelName string) model.GPUType {
	vendorUpper := strings.ToUpper(vendor)
	modelUpper := strings.ToUpper(modelName)

	// Intel integrated GPU indicators
	if strings.Contains(vendorUpper, "INTEL") {
		// Intel integrated GPUs: UHD, Iris
		if strings.Contains(modelUpper, "UHD") ||
			strings.Contains(modelUpper, "IRIS") ||
			strings.Contains(modelUpper, "HD GRAPHICS") {
			return model.GPUIntegrated
		}
		// Intel dedicated/discrete GPUs exist (e.g., Arc)
		if strings.Contains(modelUpper, "ARC") {
			return model.GPUDedicated
		}
		// Default Intel to integrated (common case)
		return model.GPUIntegrated
	}

	// AMD integrated GPU indicators (Radeon Graphics is typically integrated)
	if strings.Contains(vendorUpper, "AMD") || strings.Contains(vendorUpper, "ADVANCED MICRO") {
		if strings.Contains(modelUpper, "RADEON GRAPHICS") ||
			strings.Contains(modelUpper, "VEGA") ||
			strings.Contains(modelUpper, "RENOIR") ||
			strings.Contains(modelUpper, "PICASSO") {
			return model.GPUIntegrated
		}
		// AMD dedicated: Radeon RX series
		if strings.Contains(modelUpper, "RX ") || strings.Contains(modelUpper, "RADEON RX") {
			return model.GPUDedicated
		}
		// Default AMD to integrated if not clearly dedicated
		return model.GPUIntegrated
	}

	// NVIDIA dedicated GPU indicators
	if strings.Contains(vendorUpper, "NVIDIA") || strings.Contains(vendorUpper, "GEFORCE") {
		// GeForce/RTX are dedicated
		return model.GPUDedicated
	}

	// Check model name for common integrated indicators
	integratedIndicators := []string{"Integrated", "Graphics", "UHD", "Iris", "HD Graphics"}
	for _, indicator := range integratedIndicators {
		if strings.Contains(modelUpper, indicator) {
			return model.GPUIntegrated
		}
	}

	// Dedicated indicators
	dedicatedIndicators := []string{"RTX", "GTX", "RX ", "RADEON RX", "Quadro", "FirePro"}
	for _, indicator := range dedicatedIndicators {
		if strings.Contains(modelUpper, indicator) {
			return model.GPUDedicated
		}
	}

	// Unknown type
	return model.GPUTypeUnknown
}

// detectVRAM detects VRAM amount using vendor-specific methods.
// Returns (VRAM Field, VRAMHuman string).
func (l *LinuxCollector) detectVRAM(vendor, modelName string) (model.Field[uint64], string) {
	vendorUpper := strings.ToUpper(vendor)

	// NVIDIA: try nvidia-smi
	if strings.Contains(vendorUpper, "NVIDIA") || strings.Contains(vendorUpper, "GEFORCE") {
		vram, err := l.detectNvidiaVRAM()
		if err == nil && vram > 0 {
			return model.Field[uint64]{Value: vram, Status: model.Available},
				model.ByteSize(vram).String()
		}
	}

	// AMD: try sysfs
	if strings.Contains(vendorUpper, "AMD") || strings.Contains(vendorUpper, "ADVANCED MICRO") {
		vram, err := l.detectAmdVRAM()
		if err == nil && vram > 0 {
			return model.Field[uint64]{Value: vram, Status: model.Available},
				model.ByteSize(vram).String()
		}
	}

	// Intel integrated: shares system memory, mark as unavailable
	if strings.Contains(vendorUpper, "INTEL") {
		return model.Field[uint64]{Value: 0, Status: model.Unavailable}, "N/A"
	}

	// Unknown vendor or detection failed
	return model.Field[uint64]{Value: 0, Status: model.Unavailable}, "N/A"
}

// detectNvidiaVRAM reads VRAM using nvidia-smi (returns bytes).
func (l *LinuxCollector) detectNvidiaVRAM() (uint64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "nvidia-smi", "--query-gpu=memory.total", "--format=csv,noheader,nounits")
	var stdout strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &devNull

	err := cmd.Run()
	if err != nil {
		return 0, err
	}

	output := strings.TrimSpace(stdout.String())
	// Parse MiB value
	mi64, err := strconv.ParseUint(output, 10, 64)
	if err != nil {
		return 0, err
	}

	// Convert MiB to bytes
	return mi64 * 1024 * 1024, nil
}

// detectAmdVRAM reads VRAM from sysfs (returns bytes).
func (l *LinuxCollector) detectAmdVRAM() (uint64, error) {
	// Try /sys/class/drm/card*/device/mem_info_vram_total
	// First, find the card directory
	cardDirs, err := globSysfsDrm()
	if err != nil {
		return 0, err
	}

	for _, cardDir := range cardDirs {
		vramPath := cardDir + "/device/mem_info_vram_total"
		data, err := os.ReadFile(vramPath)
		if err != nil {
			continue
		}

		vram, err := strconv.ParseUint(strings.TrimSpace(string(data)), 10, 64)
		if err != nil {
			continue
		}

		return vram, nil
	}

	return 0, fmt.Errorf("no VRAM sysfs path found")
}

// globSysfsDrm finds /sys/class/drm/card* directories.
func globSysfsDrm() ([]string, error) {
	pattern := "/sys/class/drm/card*"
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return nil, err
	}
	return matches, nil
}