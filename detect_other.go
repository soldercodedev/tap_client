//go:build !windows

package main

import (
	"path/filepath"
	"strings"
)

// Non-Windows stubs so the package builds on any host for tooling/tests.
// The shipped client targets Windows retail WoW.

func detectWoWPath() string { return "" }

func normalizeRetail(p string) string {
	p = filepath.Clean(strings.TrimSpace(p))
	if isRetailDir(p) {
		return p
	}
	return ""
}
