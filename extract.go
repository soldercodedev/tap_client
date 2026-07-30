package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// extractAddon unpacks the platform zip into the AddOns directory. The zip holds the addon
// folders at its root; each top-level folder present is removed and replaced so files deleted
// upstream don't linger. WTF/SavedVariables is never touched. Returns the list of folders written.
func extractAddon(zipData []byte, addons string) ([]string, error) {
	zr, err := zip.NewReader(bytes.NewReader(zipData), int64(len(zipData)))
	if err != nil {
		return nil, fmt.Errorf("open zip: %w", err)
	}

	// Validate every entry BEFORE touching the filesystem, so one bad path rejects the whole
	// archive instead of leaving a half-applied - or half-deleted - install. This guards both the
	// write destinations and the top-level folders the clear pass is about to RemoveAll: a
	// "../evil" entry would otherwise make RemoveAll climb out of AddOns and delete its parent.
	base := filepath.Clean(addons)
	prefix := base + string(os.PathSeparator)
	tops := map[string]bool{}
	for _, f := range zr.File {
		rel := filepath.ToSlash(f.Name)
		dest := filepath.Join(addons, filepath.FromSlash(rel))
		if dest != base && !strings.HasPrefix(dest, prefix) {
			return nil, fmt.Errorf("unsafe path in archive: %s", f.Name)
		}
		if i := strings.IndexByte(rel, '/'); i > 0 {
			top := rel[:i]
			if top == "." || top == ".." {
				return nil, fmt.Errorf("unsafe path in archive: %s", f.Name)
			}
			tops[top] = true
		}
	}
	if len(tops) == 0 {
		return nil, fmt.Errorf("archive has no addon folders at root")
	}

	if err := os.MkdirAll(addons, 0o755); err != nil {
		return nil, err
	}
	// Clear existing copies so the install is a clean mirror. Safe now: every top was validated
	// above to stay under AddOns.
	for top := range tops {
		if err := os.RemoveAll(filepath.Join(addons, top)); err != nil {
			return nil, fmt.Errorf("clear %s: %w", top, err)
		}
	}

	for _, f := range zr.File {
		dest := filepath.Join(addons, filepath.FromSlash(filepath.ToSlash(f.Name)))
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(dest, 0o755); err != nil {
				return nil, err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return nil, err
		}
		if err := writeZipEntry(f, dest); err != nil {
			return nil, err
		}
	}

	written := make([]string, 0, len(tops))
	for top := range tops {
		written = append(written, top)
	}
	return written, nil
}

func writeZipEntry(f *zip.File, dest string) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, rc)
	return err
}
