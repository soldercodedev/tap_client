package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// zipBytes builds an in-memory zip from name->content pairs.
func zipBytes(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
		if err != nil {
			t.Fatalf("zip create %q: %v", name, err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// A well-formed multi-folder archive installs cleanly and reports its top-level folders.
func TestExtractAddonHappyPath(t *testing.T) {
	addons := filepath.Join(t.TempDir(), "AddOns")
	z := zipBytes(t, map[string]string{
		"TAP/TAP.toc":           "## Version: 9.9.9",
		"TAP/core.lua":          "-- core",
		"TAP_Module/Module.toc": "## Version: 9.9.9",
		"TAP_Module/module.lua": "-- mod",
	})
	folders, err := extractAddon(z, addons)
	if err != nil {
		t.Fatalf("extractAddon: %v", err)
	}
	if len(folders) != 2 {
		t.Fatalf("got %d folders, want 2: %v", len(folders), folders)
	}
	if b, err := os.ReadFile(filepath.Join(addons, "TAP", "TAP.toc")); err != nil || string(b) != "## Version: 9.9.9" {
		t.Fatalf("TAP.toc not installed correctly: %q %v", b, err)
	}
}

// Regression guard: a "../" top-level entry must be rejected before anything is deleted. Prior to
// the fix, the clear-existing pass ran os.RemoveAll(filepath.Join(addons, "..")) and wiped the
// entire Interface directory - every installed addon - before the write-path guard was reached.
func TestExtractAddonRejectsParentEscape(t *testing.T) {
	root := t.TempDir()
	iface := filepath.Join(root, "Interface")
	addons := filepath.Join(iface, "AddOns")
	if err := os.MkdirAll(addons, 0o755); err != nil {
		t.Fatal(err)
	}
	// Content that must survive a rejected install.
	sibling := filepath.Join(addons, "SomeOtherAddon", "keep.lua")
	if err := os.MkdirAll(filepath.Dir(sibling), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sibling, []byte("-- keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	parentMarker := filepath.Join(iface, "marker.txt")
	if err := os.WriteFile(parentMarker, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}

	z := zipBytes(t, map[string]string{
		"../evil.txt": "climb",
		"TAP/TAP.toc": "## Version: 9.9.9",
	})
	if _, err := extractAddon(z, addons); err == nil {
		t.Fatal("expected the archive to be rejected, got nil error")
	}
	// Nothing outside (or inside) AddOns may have been touched.
	if _, err := os.Stat(parentMarker); err != nil {
		t.Errorf("Interface/marker.txt was deleted by a rejected archive: %v", err)
	}
	if _, err := os.Stat(sibling); err != nil {
		t.Errorf("an existing addon was deleted by a rejected archive: %v", err)
	}
	if _, err := os.Stat(filepath.Join(iface, "evil.txt")); err == nil {
		t.Errorf("a file was written outside AddOns")
	}
}

// An empty or folderless archive is refused rather than silently doing nothing.
func TestExtractAddonRejectsNoFolders(t *testing.T) {
	addons := filepath.Join(t.TempDir(), "AddOns")
	z := zipBytes(t, map[string]string{"readme.txt": "just a file"})
	if _, err := extractAddon(z, addons); err == nil {
		t.Fatal("expected an error for an archive with no addon folders")
	}
}
