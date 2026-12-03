package agent

import (
	"archive/zip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const thunderstoreDownloadURL = "https://thunderstore.io/package/download/%s/%s/%s/"

// extractModZip extracts a Thunderstore mod zip into the BepInEx directory.
// Uses r2modman-compatible override folder rules. Skips config/ to match
// current push behavior (mods generate defaults on first run).
func extractModZip(r *zip.Reader, bepDir, owner, name string) error {
	modSubdir := fmt.Sprintf("%s-%s", owner, name)

	type override struct {
		prefix string
		dir    string
	}
	overrides := []override{
		{"plugins/", filepath.Join(bepDir, "plugins", modSubdir)},
		{"patchers/", filepath.Join(bepDir, "patchers", modSubdir)},
		{"monomod/", filepath.Join(bepDir, "monomod", modSubdir)},
		{"core/", filepath.Join(bepDir, "core", modSubdir)},
		// config/ intentionally omitted — mods generate defaults on first run
	}

	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			continue
		}

		fname := filepath.ToSlash(f.Name)
		if !fs.ValidPath(fname) || strings.Contains(fname, "\\") || !filepath.IsLocal(fname) {
			return fmt.Errorf("invalid archive path %q", fname)
		}
		baseName := filepath.Base(fname)

		// Skip metadata
		if baseName == "icon.png" || baseName == "manifest.json" || baseName == "README.md" || baseName == "CHANGELOG.md" {
			continue
		}

		// Skip config files
		if len(fname) > len("config/") && strings.EqualFold(fname[:len("config/")], "config/") {
			continue
		}

		var destPath string
		matched := false

		for _, ov := range overrides {
			if len(fname) > len(ov.prefix) && strings.EqualFold(fname[:len(ov.prefix)], ov.prefix) {
				relPath := fname[len(ov.prefix):]
				destPath = filepath.Join(ov.dir, relPath)
				matched = true
				break
			}
		}

		if !matched {
			if strings.HasSuffix(strings.ToLower(fname), ".mm.dll") {
				destPath = filepath.Join(bepDir, "monomod", modSubdir, baseName)
			} else {
				destPath = filepath.Join(bepDir, "plugins", modSubdir, fname)
			}
		}

		if err := extractZipFile(f, destPath); err != nil {
			return fmt.Errorf("failed to extract %s: %w", fname, err)
		}
	}

	return nil
}

func extractZipFile(f *zip.File, destPath string) error {
	os.MkdirAll(filepath.Dir(destPath), 0755)

	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	out, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, rc)
	return err
}

func installedModDirs(bepDir, dirName string) []string {
	var paths []string
	if dirName == "" {
		return nil
	}
	// Extract the bare name for fallback matching (e.g. "FastLink" from "Azumatt-FastLink")
	bareName := dirName
	if idx := strings.Index(dirName, "-"); idx >= 0 {
		bareName = dirName[idx+1:]
	}
	normDirName := normalize(dirName)
	normBareName := normalize(bareName)

	for _, sub := range []string{"plugins", "patchers", "monomod", "core"} {
		// Exact match
		exact := filepath.Join(bepDir, sub, dirName)
		if _, err := os.Stat(exact); err == nil {
			paths = append(paths, exact)
			continue
		}
		// Fallback: scan for directory matching by normalized name
		entries, err := os.ReadDir(filepath.Join(bepDir, sub))
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			norm := normalize(e.Name())
			if norm == normDirName || norm == normBareName {
				paths = append(paths, filepath.Join(bepDir, sub, e.Name()))
				break
			}
		}
	}
	return paths
}
