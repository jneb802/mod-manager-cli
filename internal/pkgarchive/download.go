// Package pkgarchive opens downloads for the lifetime of one operation.
package pkgarchive

import (
	"archive/zip"
	"fmt"
	"io"
	"net/http"
	"os"
)

// Download returns a ZIP reader backed by a temporary file. Closing the file
// releases its storage. The OS also releases it when the process exits.
func Download(url string) (*zip.Reader, *os.File, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("download returned HTTP %d", resp.StatusCode)
	}
	f, err := temporaryFile()
	if err != nil {
		return nil, nil, err
	}
	size, err := io.Copy(f, resp.Body)
	if err != nil {
		f.Close()
		return nil, nil, err
	}
	archive, err := zip.NewReader(f, size)
	if err != nil {
		f.Close()
		return nil, nil, err
	}
	return archive, f, nil
}
