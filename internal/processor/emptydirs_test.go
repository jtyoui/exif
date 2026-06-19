package processor

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDirsToCleanupDeepestFirst(t *testing.T) {
	sourceRoot := filepath.Join("photos", "trip")
	removed := []string{
		filepath.Join(sourceRoot, "2024", "img.jpg"),
		filepath.Join(sourceRoot, "2024", "vid.mp4"),
	}

	dirs := dirsToCleanup(sourceRoot, "all", removed)
	if len(dirs) != 2 {
		t.Fatalf("expected 2 dirs, got %d: %v", len(dirs), dirs)
	}
	wantDeep := filepath.Join(sourceRoot, "2024")
	wantRoot := sourceRoot
	if dirs[0] != wantDeep || dirs[1] != wantRoot {
		t.Fatalf("unexpected order: %v", dirs)
	}
}

func TestRemoveEmptySourceDirsOnlyRemovesEmpty(t *testing.T) {
	root := t.TempDir()
	sourceRoot := filepath.Join(root, "source")
	subDir := filepath.Join(sourceRoot, "2024")
	keepDir := filepath.Join(sourceRoot, "keep")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(keepDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(keepDir, "stay.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	removed := []string{filepath.Join(subDir, "img.jpg")}
	if err := removeEmptySourceDirs(sourceRoot, "all", removed); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(subDir); !os.IsNotExist(err) {
		t.Fatalf("expected empty subdir removed, stat err=%v", err)
	}
	if _, err := os.Stat(keepDir); err != nil {
		t.Fatalf("expected keepDir to remain: %v", err)
	}
	if _, err := os.Stat(sourceRoot); err != nil {
		t.Fatalf("expected source root to remain because keepDir is not empty: %v", err)
	}
}

func TestRemoveEmptySourceDirsRemovesNestedChain(t *testing.T) {
	root := t.TempDir()
	sourceRoot := filepath.Join(root, "source")
	subDir := filepath.Join(sourceRoot, "a", "b")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatal(err)
	}

	removed := []string{filepath.Join(subDir, "img.jpg")}
	if err := removeEmptySourceDirs(sourceRoot, "all", removed); err != nil {
		t.Fatal(err)
	}

	for _, dir := range []string{subDir, filepath.Join(sourceRoot, "a"), sourceRoot} {
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Fatalf("expected %s removed, stat err=%v", dir, err)
		}
	}
}
