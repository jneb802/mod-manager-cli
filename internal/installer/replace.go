package installer

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"mmcli/internal/config"
	"mmcli/internal/operation"
	"mmcli/internal/thunderstore"
)

// replaceMod prepares the complete archive before touching installed files.
// Directory backups permit rollback if publishing any part of the mod fails.
func replaceMod(paths config.Paths, cfg config.Config, pkg *thunderstore.Package, disabled bool) (files []string, err error) {
	work, err := operation.Begin(paths.ConfigDir)
	if err != nil {
		return nil, err
	}
	defer work.Finish(&err)
	stage := work.Dir
	staged := paths
	staged.ProfilesDir = filepath.Join(stage, "profiles")
	staged.ValheimDir = filepath.Join(stage, "game")
	stagedFiles, err := downloadAndExtract(staged, cfg, pkg)
	if err != nil {
		return nil, err
	}
	profile := cfg.ActiveProfile
	name := fmt.Sprintf("%s-%s", pkg.Owner, pkg.Name)
	sources := modDirs(staged, profile, name)
	destinations := modDirs(paths, profile, name)
	if disabled {
		for _, dir := range sources {
			if err := renameDLLs(dir, ".dll", ".dll.old"); err != nil {
				return nil, err
			}
		}
	}

	var addedConfigs []string
	defer func() {
		if err != nil {
			for _, path := range addedConfigs {
				err = errors.Join(err, os.Remove(path))
			}
		}
	}()
	for i, destination := range destinations {
		source := sources[i]
		if _, e := os.Stat(source); os.IsNotExist(e) {
			source = ""
		} else if e != nil {
			return nil, e
		}
		if err = work.Replace(source, destination); err != nil {
			return nil, err
		}
	}

	// Publish only missing config files. Never overwrite user configuration.
	roots := append(append([]string{}, sources...), staged.ProfileConfigDir(profile))
	targets := append(append([]string{}, destinations...), paths.ProfileConfigDir(profile))
	for _, stagedFile := range stagedFiles {
		for i, root := range roots {
			relative, relErr := filepath.Rel(root, stagedFile)
			if relErr != nil || !filepath.IsLocal(relative) {
				continue
			}
			destination := filepath.Join(targets[i], relative)
			if i == len(sources) {
				if err = os.MkdirAll(filepath.Dir(destination), 0755); err != nil {
					return nil, err
				}
				data, readErr := os.ReadFile(stagedFile)
				if readErr != nil {
					return nil, readErr
				}
				out, openErr := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
				if openErr == nil {
					addedConfigs = append(addedConfigs, destination)
					_, writeErr := out.Write(data)
					if err = errors.Join(writeErr, out.Close()); err != nil {
						return nil, err
					}
				} else if !os.IsExist(openErr) {
					return nil, openErr
				}
			}
			files = append(files, destination)
			break
		}
	}
	return files, nil
}
