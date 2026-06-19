package exifmeta

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDetectImageFormat(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	jpegPath := filepath.Join(dir, "photo.jpg")
	if err := writeMinimalJPEG(jpegPath); err != nil {
		t.Fatal(err)
	}

	pngPath := filepath.Join(dir, "photo.png")
	if err := os.WriteFile(pngPath, []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}, 0o644); err != nil {
		t.Fatal(err)
	}

	webpPath := filepath.Join(dir, "photo.webp")
	if err := os.WriteFile(webpPath, []byte("RIFF\x24\x00\x00\x00WEBP"), 0o644); err != nil {
		t.Fatal(err)
	}

	fakeWebPAsJPG := filepath.Join(dir, "1510110849589.jpg")
	if err := os.WriteFile(fakeWebPAsJPG, []byte("RIFF\x24\x00\x00\x00WEBP"), 0o644); err != nil {
		t.Fatal(err)
	}

	fakePNGAsJPG := filepath.Join(dir, "mmexport1512791780638.jpg")
	if err := os.WriteFile(fakePNGAsJPG, []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}, 0o644); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		path string
		want ImageFormat
	}{
		{jpegPath, FormatJPEG},
		{pngPath, FormatPNG},
		{webpPath, FormatWebP},
		{fakeWebPAsJPG, FormatWebP},
		{fakePNGAsJPG, FormatPNG},
	}

	for _, tc := range cases {
		got, err := DetectImageFormat(tc.path)
		if err != nil {
			t.Fatalf("DetectImageFormat(%q): %v", tc.path, err)
		}
		if got != tc.want {
			t.Fatalf("DetectImageFormat(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}
}

func TestCanWriteNatively(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	jpegPath := filepath.Join(dir, "real.jpg")
	if err := writeMinimalJPEG(jpegPath); err != nil {
		t.Fatal(err)
	}

	fakeWebPAsJPG := filepath.Join(dir, "fake.jpg")
	if err := os.WriteFile(fakeWebPAsJPG, []byte("RIFF\x24\x00\x00\x00WEBP"), 0o644); err != nil {
		t.Fatal(err)
	}

	ok, err := CanWriteNatively(jpegPath)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("expected real JPEG to use native parser")
	}

	ok, err = CanWriteNatively(fakeWebPAsJPG)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("expected fake JPG with WebP content to not use native parser")
	}
}

func TestPathWithCorrectExtension(t *testing.T) {
	t.Parallel()

	got, changed := PathWithCorrectExtension("/tmp/1510110849589.jpg", FormatWebP)
	if !changed || got != "/tmp/1510110849589.webp" {
		t.Fatalf("PathWithCorrectExtension() = (%q, %v), want (/tmp/1510110849589.webp, true)", got, changed)
	}

	got, changed = PathWithCorrectExtension("/tmp/photo.jpeg", FormatJPEG)
	if changed {
		t.Fatalf("expected matching JPEG extension to stay unchanged, got (%q, %v)", got, changed)
	}
}

func TestAlignPathExtension(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "1510110849589.jpg")
	if err := os.WriteFile(path, []byte("RIFF\x24\x00\x00\x00WEBP"), 0o644); err != nil {
		t.Fatal(err)
	}

	corrected, changed, err := AlignPathExtension(path)
	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Fatal("expected extension correction")
	}
	want := filepath.Join(dir, "1510110849589.webp")
	if corrected != want {
		t.Fatalf("AlignPathExtension() = %q, want %q", corrected, want)
	}
	if _, err := os.Stat(want); err != nil {
		t.Fatalf("corrected file missing: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("old path should be gone: %v", err)
	}
}

func TestCorrectOutputExtension(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	source := filepath.Join(dir, "1510110849589.jpg")
	if err := os.WriteFile(source, []byte("RIFF\x24\x00\x00\x00WEBP"), 0o644); err != nil {
		t.Fatal(err)
	}

	output := filepath.Join(dir, "album", "1510110849589.jpg")
	corrected, changed, err := CorrectOutputExtension(source, output)
	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Fatal("expected output extension correction")
	}
	want := filepath.Join(dir, "album", "1510110849589.webp")
	if corrected != want {
		t.Fatalf("CorrectOutputExtension() = %q, want %q", corrected, want)
	}

	existing := filepath.Join(dir, "existing.jpg")
	if err := os.WriteFile(existing, []byte("RIFF\x24\x00\x00\x00WEBP"), 0o644); err != nil {
		t.Fatal(err)
	}
	corrected, changed, err = CorrectOutputExtension(existing, existing)
	if err != nil {
		t.Fatal(err)
	}
	if !changed || corrected != filepath.Join(dir, "existing.webp") {
		t.Fatalf("unexpected correction: (%q, %v)", corrected, changed)
	}
	if _, err := os.Stat(corrected); err != nil {
		t.Fatalf("renamed existing output missing: %v", err)
	}
}

func TestNeedsUpdateMisnamedJPEGUsesExifTool(t *testing.T) {
	writer, err := NewWriter()
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	if !writer.ExifToolAvailable() {
		t.Skip("exiftool not installed")
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "1510110849589.jpg")
	if err := os.WriteFile(path, []byte("RIFF\x24\x00\x00\x00WEBP"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err = writer.NeedsUpdate(path, []string{"exif_datetime_original"}, mustParseTime(t, "2024-03-15T10:30:00Z"))
	if err == nil {
		return
	}
	if got := err.Error(); strings.Contains(got, "解析 JPEG 失败") {
		t.Fatalf("misnamed WebP should not hit native JPEG parser: %v", err)
	}
}

func mustParseTime(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}
