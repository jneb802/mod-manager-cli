package operation

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofrs/flock"
)

func TestInterruptedWorkAndFailedRollback(t *testing.T) {
	parent := t.TempDir()
	w, err := Begin(parent)
	if err != nil {
		t.Fatal(err)
	}
	contender := flock.New(filepath.Join(filepath.Dir(w.Dir), "lock"))
	if ok, err := contender.TryLock(); ok || err != nil {
		t.Fatalf("active work lock: %v, %v", ok, err)
	}
	abandoned := w.Dir
	if err := w.lock.Unlock(); err != nil {
		t.Fatal(err)
	} // Equivalent lock state after process exit.
	w, err = Begin(parent)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(abandoned); !os.IsNotExist(err) {
		t.Fatalf("abandoned staging: %v", err)
	}
	dest := filepath.Join(parent, "live", "mod.dll")
	if err = os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(dest, []byte("original"), 0644); err != nil {
		t.Fatal(err)
	}
	if err = w.Replace("", dest); err != nil {
		t.Fatal(err)
	}
	if err = os.Remove(filepath.Dir(dest)); err != nil {
		t.Fatal(err)
	}
	failure := errors.New("publish failed")
	w.Finish(&failure)
	if !strings.Contains(failure.Error(), w.recovery) {
		t.Fatal(failure)
	}
	next, err := Begin(parent)
	if err != nil {
		t.Fatal(err)
	}
	defer next.Finish(&err)
	data, err := os.ReadFile(w.moves[0].backup)
	if err != nil || string(data) != "original" {
		t.Fatalf("lost recovery file: %v", err)
	}
}
