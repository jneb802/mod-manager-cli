package tui

import (
	"mmcli/internal/config"
	"os"
	"testing"
)

func TestBepInExStatusWithoutArchive(t *testing.T) {
	p := config.Paths{ValheimDir: t.TempDir()}
	if got := detectBepInExVersion(p, "5.4.1"); got != "" {
		t.Fatal(got)
	}
	if err := os.Mkdir(p.BepInExDir(), 0755); err != nil {
		t.Fatal(err)
	}
	for version, want := range map[string]string{"": "installed", "5.4.1": "5.4.1"} {
		if got := detectBepInExVersion(p, version); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
}
