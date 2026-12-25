//go:build !windows

package pkgarchive

import "os"

func temporaryFile() (*os.File, error) {
	f, err := os.CreateTemp("", "mmcli-download-")
	if err != nil {
		return nil, err
	}
	if err = os.Remove(f.Name()); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}
