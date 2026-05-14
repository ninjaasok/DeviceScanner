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

// xrandrOutput represents the JSON output from xrandr --json.
type xrandrOutput struct {
	Outputs map[string]xrandrOutputInfo `json:"outputs"`
}

type xrandrOutputInfo struct {
	Connected    bool           `json:"connected"`
	Position     string         `json:"position,omitempty"`
	Mode         string         `json:"mode,omitempty"`
	Modes       []xrandrMode   `json:"modes,omitempty"`
	Primary      bool           `json:"primary,omitempty"`
	RefreshRate  float64        `json:"refreshRate,omitempty"`
	Width        int            `json:"width,omitempty"`
	Height       int            `json:"height,omitempty"`
}

// xrandrMode represents a display mode in xrandr output.
type xrandrMode struct {
	Name     string  `json:"name"`
	Width    int     `json:"width"`
	Height   int     `json:"height"`
	Rate     float64 `json:"rate"`
}

// collectDisplay gathers display information using xrandr or wlr-randr.
func (l *LinuxCollector) collectDisplay() model.DisplayInfo {
	info := model.DisplayInfo{
		Resolution:  model.Field[string]{Value: "", Status: model.Unavailable},
		RefreshRate: model.Field[uint32]{Value: 0, Status: model.Unavailable},
		PanelType:   model.Field[string]{Value: "", Status: model.Unavailable},
	}

	// Check for headless mode (no DISPLAY)
	if os.Getenv("DISPLAY") == "" {
		// Also check WAYLAND_DISPLAY for Wayland sessions
		if os.Getenv("WAYLAND_DISPLAY") == "" {
			return info
		}
	}

	// Try xrandr first
	if l.isXrandrAvailable() {
		xrandrInfo := l.runXrandr()
		if xrandrInfo.Resolution.Status == model.Available {
			return xrandrInfo
		}
	}

	// Try wlr-randr for Wayland
	if l.isWlrRandrAvailable() {
		wlrInfo := l.runWlrRandr()
		if wlrInfo.Resolution.Status == model.Available {
			return wlrInfo
		}
	}

	return info
}

// isXrandrAvailable checks if xrandr is available.
func (l *LinuxCollector) isXrandrAvailable() bool {
	path := l.options.XrandrPath
	if path == "" {
		path = "xrandr"
	}
	if _, err := exec.LookPath(path); err != nil {
		return false
	}
	return true
}

// isWlrRandrAvailable checks if wlr-randr is available.
func (l *LinuxCollector) isWlrRandrAvailable() bool {
	if _, err := exec.LookPath("wlr-randr"); err != nil {
		return false
	}
	return true
}

// runXrandr executes xrandr --json and parses the output.
func (l *LinuxCollector) runXrandr() model.DisplayInfo {
	info := model.DisplayInfo{
		Resolution:  model.Field[string]{Value: "", Status: model.Unavailable},
		RefreshRate: model.Field[uint32]{Value: 0, Status: model.Unavailable},
		PanelType:   model.Field[string]{Value: "", Status: model.Unavailable},
	}

	path := l.options.XrandrPath
	if path == "" {
		path = "xrandr"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, path, "--json")
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return info
	}

	// Parse JSON output
	var output xrandrOutput
	if err := json.Unmarshal([]byte(stdout.String()), &output); err != nil {
		return info
	}

	// Find connected output with highest resolution
	for name, outputInfo := range output.Outputs {
		if !outputInfo.Connected {
			continue
		}

		// Get resolution from current mode
		resolution := ""
		var refreshRate uint32 = 0

		if outputInfo.Width > 0 && outputInfo.Height > 0 {
			resolution = formatResolution(outputInfo.Width, outputInfo.Height)
			refreshRate = uint32(outputInfo.RefreshRate)
		} else if outputInfo.Mode != "" {
			// Parse mode string (e.g., "1920x1080")
			if w, h, rate := parseModeString(outputInfo.Mode); w > 0 && h > 0 {
				resolution = formatResolution(w, h)
				refreshRate = rate
			}
		}

		if resolution != "" {
			info.Resolution = model.Field[string]{Value: resolution, Status: model.Available}
			if refreshRate > 0 {
				info.RefreshRate = model.Field[uint32]{Value: refreshRate, Status: model.Available}
			}
			// Try to detect panel type from output name
			info.PanelType = l.detectPanelType(name)
			break // Use first connected output
		}
	}

	return info
}

// runWlrRandr executes wlr-randr and parses the output.
func (l *LinuxCollector) runWlrRandr() model.DisplayInfo {
	info := model.DisplayInfo{
		Resolution:  model.Field[string]{Value: "", Status: model.Unavailable},
		RefreshRate: model.Field[uint32]{Value: 0, Status: model.Unavailable},
		PanelType:   model.Field[string]{Value: "", Status: model.Unavailable},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "wlr-randr")
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return info
	}

	// wlr-randr outputs text format, not JSON
	// Parse resolution and refresh rate from output
	output := stdout.String()
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		// Look for resolution line (e.g., "1920x1080 @ 60.000000 Hz")
		if strings.Contains(line, "x") && strings.Contains(line, "Hz") {
			if w, h, rate := parseWlrRandrLine(line); w > 0 && h > 0 {
				info.Resolution = model.Field[string]{Value: formatResolution(w, h), Status: model.Available}
				if rate > 0 {
					info.RefreshRate = model.Field[uint32]{Value: rate, Status: model.Available}
				}
				break
			}
		}
	}

	return info
}

// formatResolution creates a resolution string (e.g., "1920x1080").
func formatResolution(width, height int) string {
	return strings.TrimSpace(fmt.Sprintf("%dx%d", width, height))
}

// parseModeString parses a mode string like "1920x1080_60.00".
func parseModeString(mode string) (width, height int, refreshRate uint32) {
	// Remove possible refresh suffix after underscore
	mode = strings.TrimSpace(mode)
	parts := strings.Split(mode, "_")
	if len(parts) >= 1 {
		resParts := strings.Split(parts[0], "x")
		if len(resParts) == 2 {
			fmt.Sscanf(resParts[0], "%d", &width)
			fmt.Sscanf(resParts[1], "%d", &height)
		}
	}
	if len(parts) >= 2 {
		var rate float64
		fmt.Sscanf(parts[1], "%f", &rate)
		refreshRate = uint32(rate)
	}
	return
}

// parseWlrRandrLine parses a wlr-randr output line for resolution.
func parseWlrRandrLine(line string) (width, height int, refreshRate uint32) {
	// Format: "  1920x1080 @ 60.000000 Hz, position 0x0"
	line = strings.TrimSpace(line)
	parts := strings.Fields(line)
	for i, part := range parts {
		if strings.Contains(part, "x") {
			resParts := strings.Split(part, "x")
			if len(resParts) == 2 {
				fmt.Sscanf(resParts[0], "%d", &width)
				fmt.Sscanf(resParts[1], "%d", &height)
			}
		}
		if strings.Contains(part, "Hz") && i > 0 {
			hzPart := strings.TrimSuffix(parts[i-1], ",")
			var hz float64
			fmt.Sscanf(hzPart, "%f", &hz)
			refreshRate = uint32(hz)
		}
	}
	return
}

// detectPanelType attempts to detect panel type from output name.
// Common naming: eDP-1, DP-1, HDMI-A-1, etc. Built-in displays (eDP) are typically IPS or TN.
func (l *LinuxCollector) detectPanelType(outputName string) model.Field[string] {
	upperName := strings.ToUpper(outputName)

	// eDP (embedded DisplayPort) is typically a laptop panel
	if strings.HasPrefix(upperName, "EDP") || strings.HasPrefix(upperName, "EDP") {
		// Can't determine IPS vs TN from name alone
		// Return "LCD" as generic panel type
		return model.Field[string]{Value: "LCD", Status: model.Available}
	}

	// HDMI, DP, VGA are external monitors
	if strings.HasPrefix(upperName, "HDMI") {
		return model.Field[string]{Value: "Unknown", Status: model.Unavailable}
	}
	if strings.HasPrefix(upperName, "DP") {
		return model.Field[string]{Value: "Unknown", Status: model.Unavailable}
	}

	// Default
	return model.Field[string]{Value: "", Status: model.Unavailable}
}