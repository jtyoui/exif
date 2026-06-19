package exifmeta

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
	"time"

	jpegstructure "github.com/dsoprea/go-jpeg-image-structure"
)

func TestWriteJPEGDates_NoExistingExif(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "no-exif.jpg")
	if err := writeMinimalJPEG(path); err != nil {
		t.Fatalf("write minimal jpeg: %v", err)
	}

	when := time.Date(2024, 3, 15, 10, 30, 0, 0, time.UTC)
	targets := []string{"exif_datetime_original", "exif_datetime_digitized"}
	if err := writeJPEGDates(path, targets, when); err != nil {
		t.Fatalf("writeJPEGDates: %v", err)
	}

	parser := jpegstructure.NewJpegMediaParser()
	media, err := parser.ParseFile(path)
	if err != nil {
		t.Fatalf("parse jpeg: %v", err)
	}
	sl := media.(*jpegstructure.SegmentList)
	_, _, exifTags, err := sl.DumpExif()
	if err != nil {
		t.Fatalf("dump exif after write: %v", err)
	}

	expected := FormatTimestamp(when)
	found := map[string]string{}
	for _, tag := range exifTags {
		found[tag.TagName] = tag.FormattedFirst
	}
	for _, tagName := range []string{"DateTimeOriginal", "DateTimeDigitized", "DateTime"} {
		value, ok := found[tagName]
		if !ok {
			t.Fatalf("tag %s not found in exif", tagName)
		}
		if value != expected {
			t.Fatalf("tag %s = %q, want %q", tagName, value, expected)
		}
	}
}

func TestWriteJPEGDates_MalformedExifSegment(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "malformed-exif.jpg")
	if err := writeMalformedExifJPEG(path); err != nil {
		t.Fatalf("write malformed exif jpeg: %v", err)
	}

	when := time.Date(2014, 10, 17, 0, 0, 0, 0, time.Local)
	targets := []string{"exif_datetime_original", "exif_datetime_digitized"}
	if err := writeJPEGDates(path, targets, when); err != nil {
		t.Fatalf("writeJPEGDates: %v", err)
	}

	parser := jpegstructure.NewJpegMediaParser()
	media, err := parser.ParseFile(path)
	if err != nil {
		t.Fatalf("parse jpeg: %v", err)
	}
	sl := media.(*jpegstructure.SegmentList)
	_, _, exifTags, err := sl.DumpExif()
	if err != nil {
		t.Fatalf("dump exif after write: %v", err)
	}

	expected := FormatTimestamp(when)
	found := map[string]string{}
	for _, tag := range exifTags {
		found[tag.TagName] = tag.FormattedFirst
	}
	for _, tagName := range []string{"DateTimeOriginal", "DateTimeDigitized", "DateTime"} {
		value, ok := found[tagName]
		if !ok {
			t.Fatalf("tag %s not found in exif", tagName)
		}
		if value != expected {
			t.Fatalf("tag %s = %q, want %q", tagName, value, expected)
		}
	}
}

func writeMalformedExifJPEG(path string) error {
	if err := writeMinimalJPEG(path); err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if len(data) < 2 || data[0] != 0xff || data[1] != 0xd8 {
		return fmt.Errorf("invalid JPEG")
	}
	malformed := []byte{0xff, 0xe1, 0x00, 0x08, 'E', 'x', 'i', 'f', 0x00, 0x00}
	patched := append([]byte{0xff, 0xd8}, malformed...)
	patched = append(patched, data[2:]...)
	return os.WriteFile(path, patched, 0o644)
}

func writeMinimalJPEG(path string) error {
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{R: 255, G: 0, B: 0, A: 255})

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}
