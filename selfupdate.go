package main

import (
	"fmt"
	"os"
	"os/exec"
)

// cleanupOldBinary removes the ".old" left behind by a previous self-update, if any.
func cleanupOldBinary() {
	if exe, err := os.Executable(); err == nil {
		_ = os.Remove(exe + ".old")
	}
}

// applySelfUpdate replaces the running executable with newBytes and relaunches it.
// Windows lets us rename a running exe but not overwrite it, so: current -> .old,
// write new to current path, start it, and exit this process.
func applySelfUpdate(newBytes []byte) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	old := exe + ".old"
	_ = os.Remove(old)
	if err := os.Rename(exe, old); err != nil {
		return fmt.Errorf("could not move current binary (is it running from a locked path?): %w", err)
	}
	if err := os.WriteFile(exe, newBytes, 0o755); err != nil {
		// best-effort rollback
		_ = os.Rename(old, exe)
		return fmt.Errorf("write new binary: %w", err)
	}
	cmd := exec.Command(exe)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("relaunch: %w", err)
	}
	// New process is up; this one exits so the swap completes.
	os.Exit(0)
	return nil
}
