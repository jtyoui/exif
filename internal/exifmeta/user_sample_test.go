package exifmeta

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWriteJPEGDates_UserMalformedSample(t *testing.T) {
	src := "/Users/zhangwei/Downloads/相册/2014年10月/2014-10-17_563.jpg"
	if _, err := os.Stat(src); err != nil {
		t.Skip("sample file not available:", err)
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "2014-10-17_563.jpg")
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	when := time.Date(2014, 10, 17, 0, 0, 0, 0, time.Local)
	if err := writeJPEGDates(path, []string{"exif_datetime_original"}, when); err != nil {
		t.Fatalf("writeJPEGDates: %v", err)
	}
}
