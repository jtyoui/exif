package exifmeta

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jtyoui/exif/internal/logger"
)

func (w *Writer) NeedsUpdate(path string, targets []string, when time.Time) (bool, error) {
	if len(targets) == 0 {
		return false, nil
	}

	want := truncateToSecond(when.In(time.Local))
	exifTargets, fileTargets := splitTargets(targets)

	if len(exifTargets) > 0 {
		var (
			values map[string]string
			err    error
		)
		useNative, detectErr := CanWriteNatively(path)
		if detectErr != nil {
			return false, fmt.Errorf("检测文件格式失败 %s: %w", filepath.Base(path), detectErr)
		}
		switch {
		case useNative:
			values, err = readJPEGTargetValues(path, exifTargets)
		case w.ExifToolAvailable():
			if format, formatErr := DetectImageFormat(path); formatErr == nil && format != FormatJPEG && format != FormatUnknown {
				logger.Debug("%s: 实际格式为 %s，使用 ExifTool 读取 EXIF", filepath.Base(path), FormatLabel(format))
			}
			values, err = w.readValuesViaExifTool(path, exifTargets)
		default:
			format, formatErr := DetectImageFormat(path)
			if formatErr != nil {
				return false, fmt.Errorf("检测文件格式失败 %s: %w", filepath.Base(path), formatErr)
			}
			if format != FormatJPEG && format != FormatUnknown {
				return false, exifToolRequiredError(path, format)
			}
			return true, nil
		}
		if err != nil {
			return false, err
		}
		for _, target := range exifTargets {
			current, ok := values[target]
			if !ok || strings.TrimSpace(current) == "" || current == "-" {
				return true, nil
			}
			parsed, err := ParseTimestamp(current)
			if err != nil || !timesEqual(parsed, want) {
				return true, nil
			}
		}
	}

	for _, target := range fileTargets {
		current, err := w.readFileTargetTime(path, target)
		if err != nil || !timesEqual(current, want) {
			return true, nil
		}
	}

	return false, nil
}

func (w *Writer) readValuesViaExifTool(path string, targets []string) (map[string]string, error) {
	tagNames := make([]string, 0, len(targets))
	tagToTarget := make(map[string]string, len(targets))
	for _, target := range targets {
		tag, ok := RestoreTargetTags[target]
		if !ok {
			continue
		}
		tagNames = append(tagNames, tag)
		tagToTarget[tag] = target
	}

	raw, err := w.exifTool.ReadTags(path, tagNames)
	if err != nil {
		return nil, err
	}

	result := make(map[string]string, len(raw))
	for tag, value := range raw {
		target, ok := tagToTarget[tag]
		if !ok {
			continue
		}
		result[target] = value
	}
	return result, nil
}

func (w *Writer) readFileTargetTime(path, target string) (time.Time, error) {
	if w.ExifToolAvailable() {
		tag, ok := RestoreTargetTags[target]
		if !ok {
			return time.Time{}, fmt.Errorf("unknown target: %s", target)
		}
		values, err := w.exifTool.ReadTags(path, []string{tag})
		if err != nil {
			return time.Time{}, err
		}
		value, ok := values[tag]
		if !ok || strings.TrimSpace(value) == "" || value == "-" {
			return time.Time{}, fmt.Errorf("missing %s", tag)
		}
		return ParseTimestamp(value)
	}

	switch target {
	case "file_modification":
		info, err := os.Stat(path)
		if err != nil {
			return time.Time{}, err
		}
		return truncateToSecond(info.ModTime()), nil
	case "file_creation":
		return time.Time{}, fmt.Errorf("读取文件创建时间需要 ExifTool")
	default:
		return time.Time{}, fmt.Errorf("unknown target: %s", target)
	}
}
