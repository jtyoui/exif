package exifmeta

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/jtyoui/exif/internal/logger"
)

func setBirthTime(path string, birthTime time.Time) error {
	logger.Warn("%s: 设置文件创建时间需要 ExifTool（目标时间 %s）", filepath.Base(path), birthTime.Format(time.RFC3339))
	return fmt.Errorf("设置文件创建时间需要 ExifTool")
}
