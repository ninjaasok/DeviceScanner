// Package cli provides terminal output formatting for hardware scan results.
package cli

import (
	"fmt"

	"github.com/user/devicescanner/internal/model"
)

// Presenter formats a SystemReport for human-readable terminal output.
type Presenter struct {
	report *model.SystemReport
}

// New creates a new Presenter for the given SystemReport.
func New(report *model.SystemReport) *Presenter {
	return &Presenter{report: report}
}

// Present formats the report as human-readable text and writes to stdout.
// It displays serial numbers prominently and shows sudo hints for
// PermissionDenied fields.
func (p *Presenter) Present() {
	if p.report == nil {
		fmt.Println("Error: no scan report available")
		return
	}

	p.printHeader()
	p.printSystem()
	p.printCPU()
	p.printMemory()
	p.printStorage()
	p.printGPU()
	p.printBattery()
	p.printNetwork()
	p.printFooter()
}

func (p *Presenter) printHeader() {
	fmt.Println("═══════════════════════════════════════════════════════════")
	fmt.Println("                     DEVICE SCAN REPORT                    ")
	fmt.Println("═══════════════════════════════════════════════════════════")
	fmt.Printf("Scan Time: %s\n", p.report.ScanTimestamp.Format("2006-01-02 15:04:05 MST"))
	fmt.Println()
}

func (p *Presenter) printSystem() {
	fmt.Println("┌─────────────────────────────────────────────────────────┐")
	fmt.Println("│ SYSTEM INFORMATION                                       │")
	fmt.Println("└─────────────────────────────────────────────────────────┘")

	sys := p.report.System

	p.printField("Manufacturer", sys.Manufacturer)
	p.printField("Model", sys.ModelName)
	p.printField("SKU", sys.ProductSKU)
	p.printField("Serial Number", p.formatSerialNumber(sys.SerialNumber))
	p.printField("BIOS Vendor", sys.BIOSVendor)
	p.printField("BIOS Version", sys.BIOSVersion)
	p.printField("Chassis Type", sys.ChassisType)
	fmt.Println()
}

func (p *Presenter) printCPU() {
	fmt.Println("┌─────────────────────────────────────────────────────────┐")
	fmt.Println("│ CPU                                                      │")
	fmt.Println("└─────────────────────────────────────────────────────────┘")

	cpu := p.report.CPU

	p.printField("Name", cpu.Name)
	p.printField("Architecture", cpu.Architecture)
	p.printField("Cores", fmt.Sprintf("%d", cpu.Cores))
	p.printField("Threads", fmt.Sprintf("%d", cpu.Threads))
	p.printFieldWithUnit("Base Clock", cpu.BaseClock.Value, "MHz")
	p.printFieldWithUnit("Turbo Clock", cpu.TurboClock.Value, "MHz")
	p.printField("Vendor", cpu.Vendor)
	fmt.Println()
}

func (p *Presenter) printMemory() {
	fmt.Println("┌─────────────────────────────────────────────────────────┐")
	fmt.Println("│ MEMORY                                                   │")
	fmt.Println("└─────────────────────────────────────────────────────────┘")

	mem := p.report.Memory

	p.printField("Total Capacity", mem.TotalHuman)
	p.printField("Type", string(mem.Type))
	p.printFieldWithUnit("Speed", float64(mem.Speed.Value), "MT/s")
	p.printField("Slots", fmt.Sprintf("%d used / %d total", mem.UsedSlots, mem.TotalSlots))

	if len(mem.Modules) > 0 {
		fmt.Println()
		fmt.Println("  Memory Modules:")
		for i, mod := range mem.Modules {
			fmt.Printf("    [%d] %s %s - %s\n", i, p.formatFormFactor(mod.FormFactor), p.formatMemoryType(mod.Type), mod.Capacity.RAMAdvertised())
			if mod.Speed.Status == model.PermissionDenied {
				fmt.Println("         (run with sudo for speed info)")
			}
		}
	}
	fmt.Println()
}

func (p *Presenter) printStorage() {
	fmt.Println("┌─────────────────────────────────────────────────────────┐")
	fmt.Println("│ STORAGE                                                  │")
	fmt.Println("└─────────────────────────────────────────────────────────┘")

	storage := p.report.Storage

	if len(storage.Disks) == 0 {
		fmt.Println("  No storage devices detected")
	} else {
		for i, disk := range storage.Disks {
			fmt.Printf("  Disk %d: %s\n", i+1, disk.Name)
			p.printIndentedField("Model", disk.Model)
			p.printIndentedField("Type", string(disk.Type))
			p.printIndentedField("Capacity", disk.CapacityHuman)
			p.printIndentedField("Controller", disk.Controller)
			p.printIndentedField("Serial Number", p.formatSerialNumber(disk.SerialNumber))
			p.printIndentedField("Health Score", p.formatHealthScore(disk.HealthScore))
			p.printIndentedField("SMART Status", p.formatSmartStatus(disk.SmartStatus))
			if disk.PowerOnHours.Status == model.Available {
				p.printIndentedField("Power On Hours", fmt.Sprintf("%d", disk.PowerOnHours.Value))
			} else if disk.PowerOnHours.Status == model.PermissionDenied {
				p.printIndentedField("Power On Hours", "(run with sudo)")
			}
			fmt.Println()
		}
	}
	fmt.Println()
}

func (p *Presenter) printGPU() {
	fmt.Println("┌─────────────────────────────────────────────────────────┐")
	fmt.Println("│ GPU                                                      │")
	fmt.Println("└─────────────────────────────────────────────────────────┘")

	gpu := p.report.GPU

	if len(gpu.Cards) == 0 {
		fmt.Println("  No GPU devices detected")
	} else {
		for i, card := range gpu.Cards {
			fmt.Printf("  Card %d: %s %s\n", i+1, card.Vendor, card.Model)
			p.printIndentedField("Type", string(card.Type))
			p.printIndentedField("VRAM", card.VRAMHuman)
			fmt.Println()
		}
	}

	fmt.Println("  Display:")
	p.printIndentedField("Max Resolution", p.formatDisplayField(gpu.Display.Resolution))
	if gpu.Display.RefreshRate.Status == model.Available {
		p.printIndentedField("Refresh Rate", p.formatRefreshRate(gpu.Display.RefreshRate))
	}
	fmt.Println()
}

func (p *Presenter) printBattery() {
	bat := p.report.Battery

	if len(bat.Batteries) == 0 {
		return
	}

	fmt.Println("┌─────────────────────────────────────────────────────────┐")
	fmt.Println("│ BATTERY                                                  │")
	fmt.Println("└─────────────────────────────────────────────────────────┘")

	for i, battery := range bat.Batteries {
		if len(bat.Batteries) > 1 {
			fmt.Printf("  Battery %d: %s\n", i+1, battery.Name)
		}

		p.printIndentedField("Manufacturer", battery.Manufacturer)
		p.printIndentedField("Model", battery.Model)
		p.printIndentedField("Technology", battery.Technology)
		p.printIndentedField("Design Capacity", fmt.Sprintf("%.1f Wh", float64(battery.DesignCapacity.Value)/1000000))

		if battery.CycleCount.Status == model.Available {
			p.printIndentedField("Cycle Count", fmt.Sprintf("%d", battery.CycleCount.Value))
		}

		p.printIndentedField("Health Score", p.formatHealthScore(battery.HealthScore))

		fmt.Println()
	}
}

func (p *Presenter) printNetwork() {
	net := p.report.Network

	if len(net.Devices) == 0 {
		return
	}

	fmt.Println("┌─────────────────────────────────────────────────────────┐")
	fmt.Println("│ NETWORK                                                  │")
	fmt.Println("└─────────────────────────────────────────────────────────┘")

	for _, dev := range net.Devices {
		label := string(dev.Type)
		if dev.Vendor != "" && dev.Model != "" {
			fmt.Printf("  %s: %s %s\n", label, dev.Vendor, dev.Model)
		} else if dev.Model != "" {
			fmt.Printf("  %s: %s\n", label, dev.Model)
		} else {
			fmt.Printf("  %s\n", label)
		}

		if dev.Standard.Status == model.Available {
			p.printIndentedField("Standard", dev.Standard.Value)
		}

		fmt.Println()
	}
}

func (p *Presenter) printFooter() {
	if len(p.report.ScanErrors) > 0 {
		fmt.Println("═══════════════════════════════════════════════════════════")
		fmt.Println("SCAN NOTES")
		fmt.Println("═══════════════════════════════════════════════════════════")
		fmt.Println("  Some data could not be collected:")
		for _, err := range p.report.ScanErrors {
			fmt.Printf("    - %s\n", err)
		}
		fmt.Println()
		fmt.Println("  Tip: Run with sudo for additional hardware access.")
	} else {
		fmt.Println("═══════════════════════════════════════════════════════════")
		fmt.Println("  Full hardware scan complete.")
	}
	fmt.Println()
}

func (p *Presenter) printField(label, value string) {
	if value == "" {
		value = "N/A"
	}
	fmt.Printf("  %-20s %s\n", label+":", value)
}

func (p *Presenter) printIndentedField(label, value string) {
	if value == "" {
		value = "N/A"
	}
	fmt.Printf("    %-18s %s\n", label+":", value)
}

func (p *Presenter) printFieldWithUnit(label string, value float64, unit string) {
	if value <= 0 {
		fmt.Printf("  %-20s %s\n", label+":", "N/A")
	} else {
		fmt.Printf("  %-20s %.0f %s\n", label+":", value, unit)
	}
}

func (p *Presenter) formatSerialNumber(field model.Field[string]) string {
	switch field.Status {
	case model.Available:
		return field.Value
	case model.PermissionDenied:
		return "(permission denied - run with sudo)"
	case model.Unavailable:
		return "(unavailable)"
	default:
		return "(unknown)"
	}
}

func (p *Presenter) formatHealthScore(field model.Field[uint8]) string {
	switch field.Status {
	case model.Available:
		labels := map[uint8]string{
			5: "5/5 (Excellent)",
			4: "4/5 (Good)",
			3: "3/5 (Fair)",
			2: "2/5 (Poor)",
			1: "1/5 (Failing)",
		}
		if label, ok := labels[field.Value]; ok {
			return label
		}
		return fmt.Sprintf("%d/5", field.Value)
	case model.PermissionDenied:
		return "(run with sudo for health data)"
	case model.Unavailable:
		return "(unavailable)"
	default:
		return "(unknown)"
	}
}

func (p *Presenter) formatSmartStatus(field model.Field[string]) string {
	switch field.Status {
	case model.Available:
		return field.Value
	case model.PermissionDenied:
		return "(permission denied - run with sudo for SMART data)"
	case model.Unavailable:
		return "(unavailable)"
	default:
		return "(unknown)"
	}
}

func (p *Presenter) formatDisplayField(field model.Field[string]) string {
	switch field.Status {
	case model.Available:
		return field.Value
	case model.PermissionDenied:
		return "(permission denied - run with sudo)"
	case model.Unavailable:
		return "(not detected)"
	default:
		return "(unknown)"
	}
}

func (p *Presenter) formatRefreshRate(field model.Field[uint32]) string {
	switch field.Status {
	case model.Available:
		return fmt.Sprintf("%d Hz", field.Value)
	case model.PermissionDenied:
		return "(permission denied - run with sudo)"
	case model.Unavailable:
		return "(not detected)"
	default:
		return "(unknown)"
	}
}

func (p *Presenter) formatMemoryType(t model.MemoryType) string {
	return string(t)
}

func (p *Presenter) formatFormFactor(f model.FormFactor) string {
	return string(f)
}

// Present is a convenience function that creates a Presenter and prints immediately.
func Present(report *model.SystemReport) {
	New(report).Present()
}

// PresentJSON prints the report as formatted JSON to stdout.
func PresentJSON(report *model.SystemReport) {
	if report == nil {
		fmt.Println("null")
		return
	}

	// Use a simple representation since this is summary output
	fmt.Println("{")
	fmt.Printf("  \"scan_timestamp\": %q,\n", report.ScanTimestamp.Format("2006-01-02T15:04:05Z07:00"))
	fmt.Printf("  \"system\": %q,\n", " {...} ")
	fmt.Printf("  \"scan_errors\": %d,\n", len(report.ScanErrors))
	fmt.Println("}")
	fmt.Println()
	fmt.Println("Use --json flag for full JSON output")
}