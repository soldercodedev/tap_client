//go:build windows

package main

import (
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// detectWoWPath tries the Blizzard registry install path first, then scans common install
// locations across drive letters. It returns the _retail_ folder, or "" if not found.
func detectWoWPath() string {
	// 1) Blizzard's registry key points at the retail folder directly.
	for _, flags := range []uint32{registry.QUERY_VALUE | registry.WOW64_32KEY, registry.QUERY_VALUE | registry.WOW64_64KEY} {
		k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Blizzard Entertainment\World of Warcraft`, flags)
		if err != nil {
			continue
		}
		v, _, err := k.GetStringValue("InstallPath")
		k.Close()
		if err == nil {
			if p := normalizeRetail(v); p != "" {
				return p
			}
		}
	}
	// 2) Scan candidate roots across all drive letters.
	suffixes := []string{
		`World of Warcraft\_retail_`,
		`Program Files (x86)\World of Warcraft\_retail_`,
		`Program Files\World of Warcraft\_retail_`,
		`Battle.net\World of Warcraft\_retail_`,
		`Games\World of Warcraft\_retail_`,
		`Blizzard\World of Warcraft\_retail_`,
	}
	for c := 'A'; c <= 'Z'; c++ {
		drive := string(c) + `:\`
		for _, suf := range suffixes {
			cand := filepath.Join(drive, suf)
			if isRetailDir(cand) {
				return cand
			}
		}
	}
	return ""
}

// normalizeRetail accepts either a retail folder or a WoW root and returns the _retail_
// folder if it looks valid.
func normalizeRetail(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	// Blizzard's registry InstallPath carries a trailing separator; Clean drops it so the path
	// reads cleanly in the UI (and leaves a bare drive like `C:\` alone).
	p = filepath.Clean(p)
	if isRetailDir(p) {
		return p
	}
	joined := filepath.Join(p, "_retail_")
	if isRetailDir(joined) {
		return joined
	}
	return ""
}
