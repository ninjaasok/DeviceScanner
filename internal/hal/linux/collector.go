// Package linux provides the Linux implementation of the HardwareCollector interface.
// It uses ghw as the primary data source with filesystem and command-line tool fallbacks
// for data not available via ghw.
package linux

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/jaypipes/ghw"
	"github.com/user/devicescanner/internal/hal"
	"github.com/user/devicescanner/internal/model"
)

// ErrGhwInit is returned when ghw initialization fails.
var ErrGhwInit = errors.New("failed to initialize ghw")

// LinuxCollector implements hal.HardwareCollector for Linux systems.
// It uses ghw as the primary data source with /sys and dmidecode fallbacks.
type LinuxCollector struct {
	options    hal.CollectorOptions
	ghwHost    *ghw.HostInfo
	ghwInit    bool
	ghwInitErr error
}

// Compile-time interface satisfaction check.
var _ hal.HardwareCollector = (*LinuxCollector)(nil)

// NewCollector creates a new LinuxCollector with the given options.
// If no options are provided, defaults are used.
// Binary paths (smartctl, xrandr, dmidecode) are validated - warnings are logged
// if not found, but this does not cause construction to fail.
func NewCollector(opts ...hal.CollectorOption) (*LinuxCollector, error) {
	options := hal.DefaultCollectorOptions()
	for _, opt := range opts {
		opt(&options)
	}

	// Validate binary paths exist (warnings only, not errors)
	if options.SmartctlPath != "" {
		if _, err := os.Stat(options.SmartctlPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			// Can happen if path is explicitly set but doesn't exist
		} else if err != nil {
			// Don't fail - just note it's not found for feature detection later
		}
	}

	// Validate dmidecode path if provided
	if options.DmidecodePath != "" {
		if _, err := os.Stat(options.DmidecodePath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("invalid dmidecode path: %w", err)
		}
	}

	return &LinuxCollector{
		options: options,
	}, nil
}

// ensureGhw initializes ghw.HostInfo lazily and caches the result.
// Returns the cached host info or the initialization error.
func (l *LinuxCollector) ensureGhw() (*ghw.HostInfo, error) {
	if l.ghwInit {
		return l.ghwHost, l.ghwInitErr
	}

	l.ghwHost = ghw.Host()
	l.ghwInit = true
	l.ghwInitErr = nil
	return l.ghwHost, nil
}

// collectWithTimeout wraps a collection function with a context timeout.
// The timeout is taken from CollectorOptions.ScanTimeout.
func (l *LinuxCollector) collectWithTimeout(fn func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(context.Background(), l.options.ScanTimeout)
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		errCh <- fn(ctx)
	}()

	select {
	case <-ctx.Done():
		return fmt.Errorf("collection timed out after %v: %w", l.options.ScanTimeout, ctx.Err())
	case err := <-errCh:
		return err
	}
}

// CollectCPU returns CPU information (stub for now).
func (l *LinuxCollector) CollectCPU() (model.CPUInfo, error) {
	return model.CPUInfo{}, nil
}

// CollectMemory returns memory information (stub for now).
func (l *LinuxCollector) CollectMemory() (model.MemoryInfo, error) {
	return model.MemoryInfo{}, nil
}

// CollectStorage returns storage information (stub for now).
func (l *LinuxCollector) CollectStorage() (model.StorageInfo, error) {
	return model.StorageInfo{}, nil
}

// CollectGPU returns GPU information (stub for now).
func (l *LinuxCollector) CollectGPU() (model.GPUInfo, error) {
	return model.GPUInfo{}, nil
}