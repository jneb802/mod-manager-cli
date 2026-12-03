package agent

import (
	"archive/zip"
	"bytes"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mmcli/internal/agentapi"
)

type archiveTransport func(*http.Request) (*http.Response, error)

func (f archiveTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestManagedUpdates(t *testing.T) {
	var version string
	transport := http.DefaultTransport
	defer func() { http.DefaultTransport = transport }()
	calls := 0
	http.DefaultTransport = archiveTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if !strings.HasSuffix(r.URL.Path, "/"+version+"/") {
			t.Fatal(r.URL)
		}
		var b bytes.Buffer
		z := zip.NewWriter(&b)
		f, err := z.Create("plugins/main.dll")
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(f, version)
		z.Close()
		status := 200
		switch version {
		case "broken":
			b.Reset()
		case "missing":
			status = 404
		case "extract":
			b.Reset()
			z = zip.NewWriter(&b)
			z.Create("../invalid")
			z.Close()
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(&b)}, nil
	})
	h := Handlers{cfg: AgentConfig{ValheimDir: t.TempDir()}}
	for _, v := range []string{"1", "2", "1", "missing", "broken", "extract"} {
		version = v
		err := h.changeMod(agentapi.ModManageRequest{Action: "update", Mod: agentapi.ManifestMod{DirName: "Author-Mod", Owner: "Author", Name: "Mod", Version: v}})
		want := v
		if len(v) > 1 {
			if err == nil {
				t.Fatal(v)
			}
			want = "1"
		} else if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(h.cfg.PluginsDir(), "Author-Mod", "main.dll"))
		if err != nil || string(data) != want {
			t.Fatalf("%s: %q %v", v, data, err)
		}
		entries, err := os.ReadDir(filepath.Join(h.cfg.BepInExDir(), ".mmcli-operations"))
		if err != nil || len(entries) != 1 || entries[0].Name() != "lock" {
			t.Fatalf("%v %v", entries, err)
		}
	}
	if calls != 6 {
		t.Fatal(calls)
	}
}
