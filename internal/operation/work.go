// Package operation keeps replacement files until publication or rollback finishes.
package operation

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/gofrs/flock"
)

var discardName = regexp.MustCompile(`^discard-[A-Z2-7a-z]{26}$`)

type Work struct {
	Dir      string
	recovery string
	lock     *flock.Flock
	moves    []move
}
type move struct {
	destination, backup string
	installed           bool
}

func Begin(parent string) (*Work, error) {
	root := filepath.Join(parent, ".mmcli-operations")
	if err := os.MkdirAll(root, 0700); err != nil {
		return nil, err
	}
	info, err := os.Lstat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("operation directory is not a directory: %s", root)
	}
	lock := flock.New(filepath.Join(root, "lock"))
	if err := lock.Lock(); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(root)
	if err == nil {
		for _, e := range entries {
			if e.IsDir() && discardName.MatchString(e.Name()) {
				if err = os.RemoveAll(filepath.Join(root, e.Name())); err != nil {
					break
				}
			}
		}
	}
	dir := filepath.Join(root, "discard-"+rand.Text())
	if err == nil {
		err = os.Mkdir(dir, 0700)
	}
	if err != nil {
		lock.Unlock()
		return nil, err
	}
	return &Work{Dir: dir, lock: lock}, nil
}

// Replace moves an existing destination aside, then publishes a staged directory.
// An empty source removes the destination for the duration of the operation.
func (w *Work) Replace(source, destination string) error {
	if err := os.MkdirAll(filepath.Dir(destination), 0755); err != nil {
		return err
	}
	m := move{destination: destination}
	if _, err := os.Lstat(destination); err == nil {
		if w.recovery == "" {
			dir, err := os.MkdirTemp(filepath.Dir(w.Dir), "recover-")
			if err != nil {
				return err
			}
			w.recovery = dir
		}
		m.backup = filepath.Join(w.recovery, fmt.Sprintf("backup-%d-%s", len(w.moves), filepath.Base(destination)))
		// Keep the original path beside the backup for recovery after a crash.
		if err = os.WriteFile(m.backup+".destination", []byte(destination), 0600); err != nil {
			return err
		}
		if err = os.Rename(destination, m.backup); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	w.moves = append(w.moves, m)
	if source != "" {
		if err := os.Rename(source, destination); err != nil {
			return err
		}
		w.moves[len(w.moves)-1].installed = true
	}
	return nil
}
func (w *Work) Finish(result *error) {
	defer w.lock.Unlock()
	defer func() { *result = errors.Join(*result, os.RemoveAll(w.Dir)) }()
	var rollback error
	if *result != nil {
		for i := len(w.moves) - 1; i >= 0; i-- {
			m := w.moves[i]
			if m.installed {
				if err := os.RemoveAll(m.destination); err != nil {
					rollback = errors.Join(rollback, err)
					continue
				}
			}
			if m.backup != "" {
				rollback = errors.Join(rollback, os.Rename(m.backup, m.destination))
			}
		}
	}
	if rollback != nil {
		*result = errors.Join(*result, fmt.Errorf("rollback failed; recover files from %s: %w", w.recovery, rollback))
		return
	}
	if w.recovery == "" {
		return
	}
	discard := filepath.Join(filepath.Dir(w.Dir), "discard-"+rand.Text())
	if err := os.Rename(w.recovery, discard); err != nil {
		*result = errors.Join(*result, err)
		return
	}
	*result = errors.Join(*result, os.RemoveAll(discard))
}
