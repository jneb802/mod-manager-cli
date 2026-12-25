package pkgarchive

import (
	"archive/zip"
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func testZIP(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	f, err := z.Create("manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.Write([]byte(`{"name":"Mod","version_number":"1.0.0"}`)); err != nil {
		t.Fatal(err)
	}
	if err = z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
func TestLegacyUpgrade(t *testing.T) {
	root := t.TempDir()
	cache := filepath.Join(root, "cache")
	if err := os.Mkdir(cache, 0700); err != nil {
		t.Fatal(err)
	}
	data := testZIP(t)
	for _, name := range []string{"Author-Mod-1.0.0.zip", "Author-Mod-2.0.0.zip", "Local-Mod-1.0.0.zip", "user.zip"} {
		if err := os.WriteFile(filepath.Join(cache, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	CleanLegacy(cache, filepath.Join(cache, "Local-Mod-1.0.0.zip"))
	CleanLegacy(cache)
	entries, err := os.ReadDir(cache)
	if err != nil || len(entries) != 4 || entries[1].Name() != "Author-Mod-2.0.0.zip" || entries[2].Name() != "Local-Mod-1.0.0.zip" || entries[3].Name() != "user.zip" {
		t.Fatalf("%v %v", entries, err)
	}
}
func TestSeparateDownloads(t *testing.T) {
	data := testZIP(t)
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		switch r.URL.Path {
		case "/missing":
			http.NotFound(w, r)
		case "/broken":
			w.Write([]byte("invalid"))
		default:
			w.Write(data)
		}
	}))
	defer server.Close()
	for _, path := range []string{"/missing", "/broken"} {
		if _, _, err := Download(server.URL + path); err == nil {
			t.Fatal(path)
		}
	}
	_, a, err := Download(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	z, b, err := Download(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if a.Name() == b.Name() || requests != 4 || len(z.File) != 1 {
		t.Fatal("downloads not isolated")
	}
}

func TestProcessExitReleasesArchive(t *testing.T) {
	if os.Getenv("MMCLI_TEST_DOWNLOAD_CHILD") == "1" {
		f, err := temporaryFile()
		if err != nil {
			t.Fatal(err)
		}
		if _, err = f.Write([]byte("partial download")); err != nil {
			t.Fatal(err)
		}
		fmt.Println(f.Name())
		os.Exit(0) // Skip Close, as on forced process termination.
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestProcessExitReleasesArchive$")
	cmd.Env = append(os.Environ(), "MMCLI_TEST_DOWNLOAD_CHILD=1")
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	path := strings.TrimSpace(string(out))
	if path == "" {
		t.Fatal("child did not create an archive")
	}
	if _, err = os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("archive survived process exit: %v", err)
	}
}
