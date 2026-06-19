package processor

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jtyoui/exif/internal/settings"
)

func TestResolveOutputPathInPlace(t *testing.T) {
	cfg := settings.ProcessSettings{
		Scope:        "all",
		SourceFolder: "/tmp/source",
	}
	path, err := resolveOutputPath(cfg, "/tmp/source/a/b.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if path != "/tmp/source/a/b.jpg" {
		t.Fatalf("unexpected path: %s", path)
	}
}

func TestResolveOutputPathWithDestination(t *testing.T) {
	cfg := settings.ProcessSettings{
		Scope:             "all",
		SourceFolder:      "/tmp/source",
		DestinationFolder: t.TempDir(),
	}
	path, err := resolveOutputPath(cfg, "/tmp/source/album/photo.jpg")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(cfg.DestinationFolder, "album", "photo.jpg")
	if path != want {
		t.Fatalf("got %s want %s", path, want)
	}
}

func TestProcessSkipsUnmatchedFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "plain-name.jpg")
	if err := os.WriteFile(path, []byte("not-a-real-jpeg"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := settings.ProcessSettings{
		Scope:        "all",
		SourceFolder: dir,
		DateRecovery: settings.DateRecoverySettings{
			Targets:           []string{"exif_datetime_original"},
			MatchMode:         "priority",
			UnmatchedStrategy: "skip",
			BuiltinRules: []settings.DatePatternRule{
				{ID: "builtin-1", Format: "%Y%m%d_%H%M%S", Example: "20240618_143052", Enabled: true},
			},
		},
	}

	summary, err := Process(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Total != 1 || summary.Skipped != 1 || summary.Processed != 0 {
		t.Fatalf("unexpected summary: %+v", summary)
	}
}
