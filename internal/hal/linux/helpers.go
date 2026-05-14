package linux

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"github.com/user/devicescanner/internal/model"
)

// PermissionDenied errors when /sys file cannot be read due to permissions.
var PermissionDenied = errors.New("permission denied")

// readSysFile reads a single line from a /sys file, trims whitespace.
// Returns empty string and nil error if file is empty or missing.
// Returns error if file cannot be read.
func readSysFile(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return trimString(string(content)), nil
}

// readDMIField reads a DMI field from /sys/class/dmi/id/.
// If permissionSensitive is true and the file cannot be read due to permission,
// the returned Field will have PermissionDenied status.
// Otherwise, Unavailable is used for errors, and Available for successful reads.
func readDMIField(filename string, permissionSensitive bool) model.Field[string] {
	path := "/sys/class/dmi/id/" + filename

	value, err := readSysFile(path)
	if err != nil {
		if permissionSensitive && errors.Is(err, os.ErrPermission) {
			return model.Field[string]{Value: "", Status: model.PermissionDenied}
		}
		// Check for syscall error with EACCES
		if pathErr, ok := err.(*os.PathError); ok && permissionSensitive {
			if pathErr.Err == syscall.EACCES {
				return model.Field[string]{Value: "", Status: model.PermissionDenied}
			}
		}
		return model.Field[string]{Value: "", Status: model.Unavailable}
	}

	if value == "" {
		return model.Field[string]{Value: "", Status: model.Unavailable}
	}

	return model.Field[string]{Value: value, Status: model.Available}
}

// runCommand executes an external command with timeout and returns trimmed stdout.
// Returns error if command fails, times out, or produces no output.
func runCommand(name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return "", err
	}

	output := strings.TrimSpace(stdout.String())
	if output == "" {
		return "", errors.New("no output from command")
	}

	return output, nil
}

// trimString trims whitespace from a string, returning empty string for pure whitespace.
func trimString(s string) string {
	return strings.TrimSpace(s)
}