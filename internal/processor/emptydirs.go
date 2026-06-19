package processor

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jtyoui/exif/internal/logger"
)

func removeEmptySourceDirs(sourceRoot, scope string, removedSourceFiles []string) error {
	dirs := dirsToCleanup(sourceRoot, scope, removedSourceFiles)
	for _, dir := range dirs {
		if err := removeDirIfEmpty(dir); err != nil {
			return err
		}
	}
	return nil
}

func dirsToCleanup(sourceRoot, scope string, removedSourceFiles []string) []string {
	if len(removedSourceFiles) == 0 {
		return nil
	}

	seen := make(map[string]struct{})
	var dirs []string

	stopAt := ""
	if scope == "all" {
		stopAt = filepath.Clean(sourceRoot)
	}

	for _, file := range removedSourceFiles {
		dir := filepath.Dir(file)
		for {
			clean := filepath.Clean(dir)
			if stopAt != "" {
				rel, err := filepath.Rel(stopAt, clean)
				if err != nil || strings.HasPrefix(rel, "..") {
					break
				}
			}
			if _, ok := seen[clean]; !ok {
				seen[clean] = struct{}{}
				dirs = append(dirs, clean)
			}
			if stopAt != "" && clean == stopAt {
				break
			}
			parent := filepath.Dir(clean)
			if parent == clean {
				break
			}
			dir = parent
		}
	}

	sort.Slice(dirs, func(i, j int) bool {
		if len(dirs[i]) != len(dirs[j]) {
			return len(dirs[i]) > len(dirs[j])
		}
		return dirs[i] > dirs[j]
	})
	return dirs
}

func removeDirIfEmpty(dir string) error {
	empty, err := isDirEmpty(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		logger.Error("检查文件夹是否为空失败 %s: %v", dir, err)
		return fmt.Errorf("检查文件夹 %s 是否为空失败: %w", dir, err)
	}
	if !empty {
		logger.Debug("保留非空文件夹 %s", dir)
		return nil
	}

	logger.Debug("删除空文件夹 %s", dir)
	if err := os.Remove(dir); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		logger.Error("删除空文件夹失败 %s: %v", dir, err)
		return fmt.Errorf("删除空文件夹 %s 失败: %w", dir, err)
	}
	return nil
}

func isDirEmpty(dir string) (bool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false, err
	}
	return len(entries) == 0, nil
}

func noteRemovedSource(removed *[]string, sourcePath string) {
	*removed = append(*removed, sourcePath)
}

func finalizeSourceMove(removed *[]string, sourcePath string, movedViaRename bool) error {
	if movedViaRename {
		noteRemovedSource(removed, sourcePath)
		return nil
	}
	if err := removeSourceAfterMove(sourcePath); err != nil {
		return err
	}
	noteRemovedSource(removed, sourcePath)
	return nil
}
