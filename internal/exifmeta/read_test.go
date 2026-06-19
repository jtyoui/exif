package exifmeta

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestParseTimestamp(t *testing.T) {
	t.Parallel()

	cases := []struct {
		input string
		want  time.Time
	}{
		{"2014:09:06 19:45:59", time.Date(2014, 9, 6, 19, 45, 59, 0, time.Local)},
		{"2014:09:06 19:45:59+08:00", time.Date(2014, 9, 6, 19, 45, 59, 0, time.FixedZone("CST", 8*3600))},
	}

	for _, tc := range cases {
		got, err := ParseTimestamp(tc.input)
		if err != nil {
			t.Fatalf("ParseTimestamp(%q): %v", tc.input, err)
		}
		if !timesEqual(got, tc.want) {
			t.Fatalf("ParseTimestamp(%q) = %v, want %v", tc.input, got, tc.want)
		}
	}
}

func TestNeedsUpdateJPEG(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "photo.jpg")
	if err := writeMinimalJPEG(path); err != nil {
		t.Fatal(err)
	}

	when := time.Date(2024, 3, 15, 10, 30, 0, 0, time.UTC)
	targets := []string{"exif_datetime_original", "exif_datetime_digitized"}

	writer, err := NewWriter()
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()

	needsUpdate, err := writer.NeedsUpdate(path, targets, when)
	if err != nil {
		t.Fatal(err)
	}
	if !needsUpdate {
		t.Fatal("expected missing EXIF to require update")
	}

	if err := writeJPEGDates(path, targets, when); err != nil {
		t.Fatal(err)
	}

	needsUpdate, err = writer.NeedsUpdate(path, targets, when)
	if err != nil {
		t.Fatal(err)
	}
	if needsUpdate {
		t.Fatal("expected matching EXIF to skip update")
	}
}

func TestNeedsUpdateFileModification(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "photo.txt")
	when := time.Date(2024, 3, 15, 10, 30, 0, 0, time.Local)
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, when, when); err != nil {
		t.Fatal(err)
	}

	writer, err := NewWriter()
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()

	needsUpdate, err := writer.NeedsUpdate(path, []string{"file_modification"}, when)
	if err != nil {
		t.Fatal(err)
	}
	if needsUpdate {
		t.Fatal("expected matching file modification time to skip update")
	}
}
