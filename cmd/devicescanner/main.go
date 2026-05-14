package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/user/devicescanner/internal/hal"
	"github.com/user/devicescanner/internal/model"
)

const Version = "0.1.0-dev"

func main() {
	cliMode := flag.Bool("cli", false, "Run in CLI mode")
	jsonMode := flag.Bool("json", false, "Output in JSON format")
	versionMode := flag.Bool("version", false, "Print version information")
	flag.Parse()

	if *versionMode {
		fmt.Printf("DeviceScanner v%s\n", Version)
		os.Exit(0)
	}

	_ = model.SystemReport{}
	_ = hal.HardwareCollector(nil)

	if *cliMode {
		fmt.Println("CLI mode: scanning not yet implemented")
		os.Exit(0)
	}

	fmt.Println("GUI mode: not yet implemented")
	os.Exit(0)
}