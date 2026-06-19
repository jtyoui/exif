package exifmeta

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const formatSniffLen = 12

type ImageFormat string

const (
	FormatJPEG    ImageFormat = "jpeg"
	FormatPNG     ImageFormat = "png"
	FormatWebP    ImageFormat = "webp"
	FormatGIF     ImageFormat = "gif"
	FormatUnknown ImageFormat = "unknown"
)

func detectFormatFromHeader(header []byte) ImageFormat {
	switch {
	case len(header) >= 3 && header[0] == 0xFF && header[1] == 0xD8 && header[2] == 0xFF:
		return FormatJPEG
	case len(header) >= 8 && header[0] == 0x89 && header[1] == 'P' && header[2] == 'N' && header[3] == 'G':
		return FormatPNG
	case len(header) >= 12 && string(header[:4]) == "RIFF" && string(header[8:12]) == "WEBP":
		return FormatWebP
	case len(header) >= 6 && (string(header[:6]) == "GIF87a" || string(header[:6]) == "GIF89a"):
		return FormatGIF
	default:
		return FormatUnknown
	}
}

func DetectImageFormat(path string) (ImageFormat, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	header := make([]byte, formatSniffLen)
	n, err := file.Read(header)
	if err != nil {
		return "", err
	}
	return detectFormatFromHeader(header[:n]), nil
}

func FormatLabel(format ImageFormat) string {
	switch format {
	case FormatJPEG:
		return "JPEG"
	case FormatPNG:
		return "PNG"
	case FormatWebP:
		return "WebP"
	case FormatGIF:
		return "GIF"
	default:
		return "未知"
	}
}

func PreferredExtension(format ImageFormat) string {
	switch format {
	case FormatJPEG:
		return ".jpg"
	case FormatPNG:
		return ".png"
	case FormatWebP:
		return ".webp"
	case FormatGIF:
		return ".gif"
	default:
		return ""
	}
}

func ExtensionMatchesFormat(path string, format ImageFormat) bool {
	ext := strings.ToLower(filepath.Ext(path))
	switch format {
	case FormatJPEG:
		return ext == ".jpg" || ext == ".jpeg"
	case FormatPNG:
		return ext == ".png"
	case FormatWebP:
		return ext == ".webp"
	case FormatGIF:
		return ext == ".gif"
	default:
		return true
	}
}

// PathWithCorrectExtension returns the path whose extension matches the detected format.
func PathWithCorrectExtension(path string, format ImageFormat) (string, bool) {
	preferred := PreferredExtension(format)
	if preferred == "" || ExtensionMatchesFormat(path, format) {
		return path, false
	}
	base := filepath.Base(path)
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	return filepath.Join(filepath.Dir(path), stem+preferred), true
}

// AlignPathExtension renames a file on disk when its extension does not match the content.
func AlignPathExtension(path string) (string, bool, error) {
	format, err := DetectImageFormat(path)
	if err != nil {
		return path, false, fmt.Errorf("检测文件格式失败: %w", err)
	}
	newPath, changed := PathWithCorrectExtension(path, format)
	if !changed {
		return path, false, nil
	}
	if err := renameIfAvailable(path, newPath); err != nil {
		return path, false, err
	}
	return newPath, true, nil
}

// CorrectOutputExtension adjusts a planned output path to match the source content format.
// If outputPath already exists on disk with a wrong extension, it is renamed in place.
func CorrectOutputExtension(sourcePath, outputPath string) (string, bool, error) {
	format, err := DetectImageFormat(sourcePath)
	if err != nil {
		return outputPath, false, fmt.Errorf("检测文件格式失败: %w", err)
	}
	corrected, changed := PathWithCorrectExtension(outputPath, format)
	if !changed {
		return outputPath, false, nil
	}
	if _, err := os.Stat(corrected); err == nil {
		return corrected, true, nil
	}
	if _, err := os.Stat(outputPath); err == nil {
		if err := renameIfAvailable(outputPath, corrected); err != nil {
			return corrected, false, err
		}
		return corrected, true, nil
	}
	return corrected, true, nil
}

func renameIfAvailable(from, to string) error {
	if _, err := os.Stat(to); err == nil {
		return fmt.Errorf("无法纠正后缀 %s：目标 %s 已存在", filepath.Base(from), filepath.Base(to))
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("检查目标路径失败 %s: %w", filepath.Base(to), err)
	}
	if err := os.Rename(from, to); err != nil {
		return fmt.Errorf("纠正后缀失败 %s -> %s: %w", filepath.Base(from), filepath.Base(to), err)
	}
	return nil
}

// CanWriteNatively reports whether the file content is JPEG and can use the built-in parser.
func CanWriteNatively(path string) (bool, error) {
	format, err := DetectImageFormat(path)
	if err != nil {
		return false, err
	}
	return format == FormatJPEG, nil
}

func exifToolRequiredError(path string, format ImageFormat) error {
	ext := filepath.Ext(path)
	label := FormatLabel(format)
	if ext != "" && format != FormatUnknown && format != FormatJPEG {
		return fmt.Errorf("文件 %s 扩展名为 %s 但实际格式为 %s，EXIF 读写需要 ExifTool（brew install exiftool）",
			filepath.Base(path), ext, label)
	}
	return fmt.Errorf("文件 %s 格式为 %s，EXIF 读写需要 ExifTool（brew install exiftool）",
		filepath.Base(path), label)
}
