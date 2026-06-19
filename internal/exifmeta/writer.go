package exifmeta

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/jtyoui/exif/internal/logger"
)

type Writer struct {
	exifTool *ExifToolSession
}

func NewWriter() (*Writer, error) {
	session, err := NewExifToolSession()
	if err != nil {
		logger.Warn("ExifTool 会话创建失败: %v", err)
		return &Writer{}, nil
	}
	logger.Info("ExifTool 会话已就绪")
	return &Writer{exifTool: session}, nil
}

func (w *Writer) Close() {
	if w == nil || w.exifTool == nil {
		return
	}
	w.exifTool.Close()
}

func (w *Writer) ExifToolAvailable() bool {
	return w != nil && w.exifTool != nil
}

func (w *Writer) Apply(path string, targets []string, when time.Time) error {
	if len(targets) == 0 {
		return nil
	}

	exifTargets, fileTargets := splitTargets(targets)

	if len(exifTargets) > 0 {
		useNative, err := CanWriteNatively(path)
		if err != nil {
			return fmt.Errorf("检测文件格式失败 %s: %w", filepath.Base(path), err)
		}
		switch {
		case useNative:
			logger.Debug("%s: EXIF 目标 %v 使用内置解析器", filepath.Base(path), exifTargets)
			if err := w.applyNative(path, exifTargets, when); err != nil {
				return err
			}
		case w.ExifToolAvailable():
			if format, formatErr := DetectImageFormat(path); formatErr == nil && format != FormatJPEG && format != FormatUnknown {
				logger.Debug("%s: 实际格式为 %s，使用 ExifTool 写入 EXIF", filepath.Base(path), FormatLabel(format))
			}
			logger.Debug("%s: EXIF 目标 %v 使用 ExifTool", filepath.Base(path), exifTargets)
			if err := w.applyViaExifTool(path, exifTargets, when); err != nil {
				return err
			}
		default:
			format, formatErr := DetectImageFormat(path)
			if formatErr != nil {
				return fmt.Errorf("检测文件格式失败 %s: %w", filepath.Base(path), formatErr)
			}
			logger.Warn("%s: 格式 %s 的 EXIF 写入需要 ExifTool", filepath.Base(path), FormatLabel(format))
			return exifToolRequiredError(path, format)
		}
	}

	if len(fileTargets) == 0 {
		return nil
	}
	if w.ExifToolAvailable() {
		logger.Debug("%s: 文件时间目标 %v 使用 ExifTool", filepath.Base(path), fileTargets)
		return w.applyViaExifTool(path, fileTargets, when)
	}
	logger.Debug("%s: 文件时间目标 %v 使用系统 API", filepath.Base(path), fileTargets)
	return w.applyFileTimes(path, fileTargets, when)
}

func splitTargets(targets []string) (exifTargets, fileTargets []string) {
	for _, target := range targets {
		switch target {
		case "exif_datetime_original", "exif_datetime_digitized":
			exifTargets = append(exifTargets, target)
		case "file_creation", "file_modification":
			fileTargets = append(fileTargets, target)
		}
	}
	return exifTargets, fileTargets
}

func (w *Writer) applyViaExifTool(path string, targets []string, when time.Time) error {
	tags := make(map[string]string, len(targets))
	value := FormatTimestamp(when)
	for _, target := range targets {
		tag, ok := RestoreTargetTags[target]
		if !ok {
			continue
		}
		tags[tag] = value
	}
	if len(tags) == 0 {
		return nil
	}
	return w.exifTool.WriteTags(path, tags)
}

func (w *Writer) applyNative(path string, targets []string, when time.Time) error {
	return writeJPEGDates(path, targets, when)
}

func (w *Writer) applyFileTimes(path string, targets []string, when time.Time) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}

	var lastErr error
	for _, target := range targets {
		switch target {
		case "file_modification":
			if err := os.Chtimes(path, info.ModTime(), when); err != nil {
				lastErr = err
			}
		case "file_creation":
			if err := setBirthTime(path, when); err != nil {
				lastErr = err
			}
		}
	}
	return lastErr
}
