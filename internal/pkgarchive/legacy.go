package pkgarchive

import (
	"archive/zip"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var legacyName = regexp.MustCompile(`^(?:[A-Za-z0-9_]+-)?([A-Za-z0-9_]+)-([0-9]+\.[0-9]+\.[0-9]+)\.zip$`)

// CleanLegacy checks only direct children of the former download directory.
// Require the writer's exact name format and a matching package manifest.
func CleanLegacy(dir string, inputs ...string) {
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return
	}
	marker := filepath.Join(dir, ".mmcli-archive-migration-complete")
	if _, err := os.Lstat(marker); !os.IsNotExist(err) {
		return
	}
	canonical, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return
	}
	var protected []string
	for _, arg := range inputs {
		if strings.HasPrefix(arg, "~/") {
			if home, err := os.UserHomeDir(); err == nil {
				arg = filepath.Join(home, arg[2:])
			}
		}
		path, err := filepath.Abs(arg)
		if err != nil {
			continue
		}
		path, err = filepath.EvalSymlinks(path)
		if err == nil {
			protected = append(protected, path)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	complete := true
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		match := legacyName.FindStringSubmatch(entry.Name())
		if match == nil || (entry.Name() == match[1]+"-"+match[2]+".zip" && match[1] != "BepInExPack_Valheim") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		keep := false
		for _, input := range protected {
			rel, err := filepath.Rel(input, filepath.Join(canonical, entry.Name()))
			if err == nil && filepath.IsLocal(rel) {
				keep = true
				break
			}
		}
		if !keep && matchesManifest(path, match[1], match[2]) {
			if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
				complete = false
			}
		}
	}
	if complete {
		f, err := os.OpenFile(marker, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err == nil {
			f.Close()
		}
	}
}

func matchesManifest(path, name, version string) bool {
	z, err := zip.OpenReader(path)
	if err != nil {
		return false
	}
	defer z.Close()
	f, err := z.Open("manifest.json")
	if err != nil {
		return false
	}
	defer f.Close()
	var manifest struct {
		Name    string
		Version string `json:"version_number"`
	}
	return json.NewDecoder(io.LimitReader(f, 65536)).Decode(&manifest) == nil && manifest.Name == name && manifest.Version == version
}
