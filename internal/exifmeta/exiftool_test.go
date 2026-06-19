package exifmeta

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestNewExifToolSession(t *testing.T) {
	if _, err := exec.LookPath("exiftool"); err != nil {
		t.Skip("exiftool not installed")
	}

	session, err := NewExifToolSession()
	if err != nil {
		t.Fatalf("NewExifToolSession: %v", err)
	}
	defer session.Close()
}

func TestExifToolReadTagsQuickTimeVideo(t *testing.T) {
	if _, err := exec.LookPath("exiftool"); err != nil {
		t.Skip("exiftool not installed")
	}

	candidates := []string{
		filepath.Join(os.Getenv("HOME"), "Downloads", "相册", "2013年06月", "VID20130622001.mp4"),
	}
	var path string
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			path = candidate
			break
		}
	}
	if path == "" {
		t.Skip("no QuickTime sample video available")
	}

	session, err := NewExifToolSession()
	if err != nil {
		t.Fatalf("NewExifToolSession: %v", err)
	}
	defer session.Close()

	tags := []string{"DateTimeOriginal", "DateTimeDigitized"}
	values, err := session.ReadTags(path, tags)
	if err != nil {
		t.Fatalf("ReadTags: %v", err)
	}
	if len(values) != len(tags) {
		t.Fatalf("ReadTags returned %d values, want %d", len(values), len(tags))
	}
	for _, tag := range tags {
		if _, ok := values[tag]; !ok {
			t.Fatalf("missing tag %s in %v", tag, values)
		}
	}
}
