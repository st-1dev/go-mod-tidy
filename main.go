package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
)

func main() {
	exitCode, err := Main()
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
	}
	os.Exit(exitCode)
}

// Main runs go mod tidy in the current module and, if vendor/ exists, go mod vendor.
func Main() (exitCode int, err error) {
	if err = runCommand("go", "mod", "tidy"); err != nil {
		return 1, fmt.Errorf("go mod tidy failed: %w", err)
	}

	hasVendor, err := dirExists("vendor")
	if err != nil {
		return 1, fmt.Errorf("checking vendor directory failed: %w", err)
	}

	if hasVendor {
		if err = runCommand("go", "mod", "vendor"); err != nil {
			return 1, fmt.Errorf("go mod vendor failed: %w", err)
		}
	}

	return 0, nil
}

// runCommand executes a command, forwarding stdout/stderr to the current terminal.
func runCommand(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// dirExists reports whether path exists and is a directory, returning unexpected stat errors.
func dirExists(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	return info.IsDir(), nil
}
