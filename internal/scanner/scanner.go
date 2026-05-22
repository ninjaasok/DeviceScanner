// Package scanner provides the hardware scanning orchestration service.
// It aggregates data from a HardwareCollector into a unified SystemReport.
package scanner

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/user/devicescanner/internal/hal"
	"github.com/user/devicescanner/internal/model"
)

// Scanner orchestrates a full hardware scan using a HardwareCollector.
// It handles errors gracefully, returning partial data when individual
// collection methods fail.
type Scanner struct {
	collector hal.HardwareCollector
}

// New creates a new Scanner that uses the given HardwareCollector.
// The collector must not be nil.
func New(collector hal.HardwareCollector) *Scanner {
	if collector == nil {
		panic("scanner.New: collector cannot be nil")
	}
	return &Scanner{collector: collector}
}

// Scan performs a full hardware scan and returns a complete SystemReport.
// Individual collection failures are logged but do not abort the scan.
// The returned report will contain partial data if some collectors fail.
func (s *Scanner) Scan() *model.SystemReport {
	report := &model.SystemReport{
		ScanTimestamp: time.Now().UTC(),
		ScanErrors:    []string{},
	}

	// Collect system info
	system, err := s.collector.CollectSystem()
	if err != nil {
		log.Printf("WARN: system info collection failed: %v", err)
		report.ScanErrors = append(report.ScanErrors, fmt.Sprintf("system: %v", err))
	} else {
		report.System = system
	}

	// Collect CPU info
	cpu, err := s.collector.CollectCPU()
	if err != nil {
		log.Printf("WARN: CPU info collection failed: %v", err)
		report.ScanErrors = append(report.ScanErrors, fmt.Sprintf("cpu: %v", err))
	} else {
		report.CPU = cpu
	}

	// Collect memory info
	memory, err := s.collector.CollectMemory()
	if err != nil {
		log.Printf("WARN: memory info collection failed: %v", err)
		report.ScanErrors = append(report.ScanErrors, fmt.Sprintf("memory: %v", err))
	} else {
		report.Memory = memory
	}

	// Collect storage info
	storage, err := s.collector.CollectStorage()
	if err != nil {
		log.Printf("WARN: storage info collection failed: %v", err)
		report.ScanErrors = append(report.ScanErrors, fmt.Sprintf("storage: %v", err))
	} else {
		report.Storage = storage
	}

	// Collect GPU info
	gpu, err := s.collector.CollectGPU()
	if err != nil {
		log.Printf("WARN: GPU info collection failed: %v", err)
		report.ScanErrors = append(report.ScanErrors, fmt.Sprintf("gpu: %v", err))
	} else {
		report.GPU = gpu
	}

	// Collect battery info
	battery, err := s.collector.CollectBattery()
	if err != nil {
		log.Printf("WARN: battery info collection failed: %v", err)
		report.ScanErrors = append(report.ScanErrors, fmt.Sprintf("battery: %v", err))
	} else {
		report.Battery = battery
	}

	// Collect network info
	network, err := s.collector.CollectNetwork()
	if err != nil {
		log.Printf("WARN: network info collection failed: %v", err)
		report.ScanErrors = append(report.ScanErrors, fmt.Sprintf("network: %v", err))
	} else {
		report.Network = network
	}

	return report
}

// ScanJSON performs a full hardware scan and returns the result as JSON bytes.
// This is a convenience method that calls Scan() and serializes the result.
// Returns nil if scanning fails.
func (s *Scanner) ScanJSON() []byte {
	report := s.Scan()
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		log.Printf("ERROR: failed to serialize report to JSON: %v", err)
		return nil
	}
	return data
}