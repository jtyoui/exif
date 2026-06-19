package media

import (
	"os"
	"path/filepath"
	"strings"
)

var extensions = map[string]struct{}{
	".jpg":  {},
	".jpeg": {},
	".png":  {},
	".tif":  {},
	".tiff": {},
	".heic": {},
	".webp": {},
	".bmp":  {},
	".gif":  {},
	".mp4":  {},
	".mov":  {},
	".avi":  {},
	".mkv":  {},
	".m4v":  {},
	".3gp":  {},
}

func IsMediaFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	_, ok := extensions[ext]
	return ok
}

func ExtractFilenameStem(path string) string {
	base := filepath.Base(strings.ReplaceAll(path, "\\", "/"))
	ext := filepath.Ext(base)
	if ext == "" {
		return base
	}
	if !IsMediaFile(path) {
		return ""
	}
	return strings.TrimSuffix(base, ext)
}

func ListInFolder(folder string) ([]string, error) {
	info, err := os.Stat(folder)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, os.ErrInvalid
	}

	var files []string
	err = filepath.WalkDir(folder, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		if IsMediaFile(path) {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return files, nil
}

func parseSelectedPaths(source string) []string {
	parts := strings.Split(source, ";")
	files := make([]string, 0, len(parts))
	for _, part := range parts {
		path := strings.TrimSpace(part)
		if path == "" {
			continue
		}
		if IsMediaFile(path) {
			files = append(files, path)
		}
	}
	return files
}

func ListSourceFiles(sourceFolder, scope string) ([]string, error) {
	sourceFolder = strings.TrimSpace(sourceFolder)
	if sourceFolder == "" {
		return nil, os.ErrInvalid
	}

	if scope == "selected" {
		files := parseSelectedPaths(sourceFolder)
		if len(files) == 0 {
			return nil, os.ErrNotExist
		}
		return files, nil
	}

	return ListInFolder(sourceFolder)
}
