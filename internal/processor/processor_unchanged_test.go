package processor

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"

	"github.com/jtyoui/exif/internal/settings"
)

func writeTestJPEG(path string) error {
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{R: 255, G: 0, B: 0, A: 255})

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

func TestProcessSkipsUnchangedFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "20240618_143052.jpg")
	if err := writeTestJPEG(path); err != nil {
		t.Fatal(err)
	}

	cfg := settings.ProcessSettings{
		Scope:        "all",
		SourceFolder: dir,
		DateRecovery: settings.DateRecoverySettings{
			Targets:           []string{"exif_datetime_original"},
			UnmatchedStrategy: "skip",
			DetectedRules: []settings.DatePatternRule{
				{
					ID:      "detected-builtin-1",
					Format:  "ymdhms",
					Enabled: true,
					MatchedFiles: []settings.MatchedFileEntry{
						{Path: path, Match: "20240618_143052", Enabled: true},
					},
				},
			},
		},
	}

	first, err := Process(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if first.Processed != 1 || first.Unchanged != 0 {
		t.Fatalf("unexpected first summary: %+v", first)
	}

	second, err := Process(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if second.Processed != 0 || second.Unchanged != 1 {
		t.Fatalf("unexpected second summary: %+v", second)
	}
}

func TestProcessMovesUnchangedFilesToDestination(t *testing.T) {
	srcDir := t.TempDir()
	destDir := t.TempDir()
	path := filepath.Join(srcDir, "20240618_143052.jpg")
	if err := writeTestJPEG(path); err != nil {
		t.Fatal(err)
	}

	cfg := settings.ProcessSettings{
		Scope:             "all",
		SourceFolder:      srcDir,
		DestinationFolder: destDir,
		DateRecovery: settings.DateRecoverySettings{
			Targets:           []string{"exif_datetime_original"},
			UnmatchedStrategy: "skip",
			DetectedRules: []settings.DatePatternRule{
				{
					ID:      "detected-builtin-1",
					Format:  "ymdhms",
					Enabled: true,
					MatchedFiles: []settings.MatchedFileEntry{
						{Path: path, Match: "20240618_143052", Enabled: true},
					},
				},
			},
		},
	}

	first, err := Process(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if first.Processed != 1 {
		t.Fatalf("unexpected first summary: %+v", first)
	}

	destPath := filepath.Join(destDir, "20240618_143052.jpg")
	if _, err := os.Stat(destPath); err != nil {
		t.Fatalf("expected moved file in destination: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected source file removed after move, stat err=%v", err)
	}
}
