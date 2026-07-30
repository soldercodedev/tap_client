package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"sort"
)

var tocVerRE = regexp.MustCompile(`(?m)^## Version:\s*(.+)$`)

// isRetailDir reports whether p looks like a WoW _retail_ folder.
func isRetailDir(p string) bool {
	if p == "" {
		return false
	}
	if fi, err := os.Stat(filepath.Join(p, "Wow.exe")); err == nil && !fi.IsDir() {
		return true
	}
	if fi, err := os.Stat(filepath.Join(p, "Interface")); err == nil && fi.IsDir() {
		return true
	}
	return false
}

func addonsDir(retail string) string {
	return filepath.Join(retail, "Interface", "AddOns")
}

// installedAddonVersion reads the ## Version of the deployed TAP hub, or "" if not installed.
func installedAddonVersion(retail string) string {
	b, err := os.ReadFile(filepath.Join(addonsDir(retail), "TAP", "TAP.toc"))
	if err != nil {
		return ""
	}
	if m := tocVerRE.FindSubmatch(b); m != nil {
		return string(bytes.TrimSpace(m[1]))
	}
	return ""
}

// newestSavedVariables returns the most recently modified TAP_MythicLedger.lua across all
// account folders (the active account), or "" if none exists.
func newestSavedVariables(retail string) string {
	matches, _ := filepath.Glob(filepath.Join(retail, "WTF", "Account", "*", "SavedVariables", "TAP_MythicLedger.lua"))
	if len(matches) == 0 {
		return ""
	}
	sort.Slice(matches, func(i, j int) bool {
		fi, _ := os.Stat(matches[i])
		fj, _ := os.Stat(matches[j])
		if fi == nil || fj == nil {
			return false
		}
		return fi.ModTime().After(fj.ModTime())
	})
	return matches[0]
}
