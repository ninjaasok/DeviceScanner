package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"

	"github.com/user/devicescanner/internal/cli"
	"github.com/user/devicescanner/internal/hal"
	"github.com/user/devicescanner/internal/hal/linux"
	"github.com/user/devicescanner/internal/model"
	"github.com/user/devicescanner/internal/scanner"
)

var (
	Version   = "2026.05.22"
	GitCommit = "dev"
	BuildDate = "unknown"
)

func main() {
	cliMode := flag.Bool("cli", false, "Run in CLI mode")
	jsonMode := flag.Bool("json", false, "Output in JSON format")
	versionMode := flag.Bool("version", false, "Print version information")
	flag.Parse()

	if *versionMode {
		fmt.Printf("DeviceScanner %s (commit: %s, built: %s)\n", Version, GitCommit, BuildDate)
		os.Exit(0)
	}

	if *cliMode {
		runCLI(*jsonMode)
		return
	}

	fmt.Println("GUI mode: not yet implemented")
	os.Exit(0)
}

func runCLI(jsonOutput bool) {
	// Get the appropriate hardware collector for this platform
	collector, err := getCollector()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to initialize hardware collector: %v\n", err)
		os.Exit(1)
	}

	// Create scanner and perform scan
	s := scanner.New(collector)

	if jsonOutput {
		data := s.ScanJSON()
		if data == nil {
			fmt.Fprintf(os.Stderr, "Error: failed to generate scan report\n")
			os.Exit(1)
		}
		fmt.Println(string(data))
	} else {
		report := s.Scan()
		cli.Present(report)

		// If there were scan errors and we're not running as root, hint at sudo
		if len(report.ScanErrors) > 0 && os.Getuid() != 0 {
			fmt.Println()
		}
	}
}

func getCollector() (hal.HardwareCollector, error) {
	switch runtime.GOOS {
	case "linux":
		return linux.NewCollector()
	default:
		return nil, fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
}

// Verify required types are used
var _ = model.SystemReport{}