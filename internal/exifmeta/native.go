package exifmeta

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/dsoprea/go-exif/v2"
	exifcommon "github.com/dsoprea/go-exif/v2/common"
	jpegstructure "github.com/dsoprea/go-jpeg-image-structure"
)

func writeJPEGDates(path string, targets []string, when time.Time) error {
	parser := jpegstructure.NewJpegMediaParser()
	media, err := parser.ParseFile(path)
	if err != nil {
		return fmt.Errorf("解析 JPEG 失败: %w", err)
	}

	sl, ok := media.(*jpegstructure.SegmentList)
	if !ok {
		return fmt.Errorf("无效的 JPEG 结构")
	}

	rootIb, err := getOrCreateExifBuilder(sl)
	if err != nil {
		return err
	}

	value := FormatTimestamp(when)
	if err := setExifDateTags(rootIb, targets, value); err != nil {
		return err
	}

	if err := sl.SetExif(rootIb); err != nil {
		return fmt.Errorf("写入 EXIF 失败: %w", err)
	}

	var buf bytes.Buffer
	if err := sl.Write(&buf); err != nil {
		return fmt.Errorf("编码 JPEG 失败: %w", err)
	}

	return writeAtomically(path, buf.Bytes())
}

func getOrCreateExifBuilder(sl *jpegstructure.SegmentList) (*exif.IfdBuilder, error) {
	_, _, err := sl.FindExif()
	if err == nil {
		rootIb, buildErr := sl.ConstructExifBuilder()
		if buildErr == nil {
			return rootIb, nil
		}
		// APP1 段仅有 Exif 头、无有效 TIFF 数据时无法解析，写入时覆盖该段。
	} else if !errors.Is(err, exif.ErrNoExif) {
		return nil, fmt.Errorf("读取 EXIF 失败: %w", err)
	}

	im := exif.NewIfdMappingWithStandard()
	ti := exif.NewTagIndex()
	if err := exif.LoadStandardTags(ti); err != nil {
		return nil, fmt.Errorf("初始化 EXIF 标签失败: %w", err)
	}
	return exif.NewIfdBuilder(im, ti, exifcommon.IfdStandardIfdIdentity, exifcommon.EncodeDefaultByteOrder), nil
}

func setExifDateTags(rootIb *exif.IfdBuilder, targets []string, value string) error {
	exifTargets := map[string]struct {
		ifdPath string
		tagName string
	}{
		"exif_datetime_original":  {ifdPath: "IFD/Exif", tagName: "DateTimeOriginal"},
		"exif_datetime_digitized": {ifdPath: "IFD/Exif", tagName: "DateTimeDigitized"},
	}

	for _, target := range targets {
		item, ok := exifTargets[target]
		if !ok {
			continue
		}

		ifdIb, err := exif.GetOrCreateIbFromRootIb(rootIb, item.ifdPath)
		if err != nil {
			return fmt.Errorf("准备 EXIF IFD 失败: %w", err)
		}
		if err := ifdIb.SetStandardWithName(item.tagName, value); err != nil {
			return fmt.Errorf("设置 %s 失败: %w", item.tagName, err)
		}
	}

	for _, target := range targets {
		if target == "exif_datetime_original" || target == "exif_datetime_digitized" {
			ifdIb, err := exif.GetOrCreateIbFromRootIb(rootIb, "IFD0")
			if err != nil {
				return fmt.Errorf("准备 IFD0 失败: %w", err)
			}
			if err := ifdIb.SetStandardWithName("DateTime", value); err != nil {
				return fmt.Errorf("设置 DateTime 失败: %w", err)
			}
			break
		}
	}

	return nil
}

var jpegTargetTags = map[string]string{
	"exif_datetime_original":  "DateTimeOriginal",
	"exif_datetime_digitized": "DateTimeDigitized",
}

func readJPEGTargetValues(path string, targets []string) (map[string]string, error) {
	parser := jpegstructure.NewJpegMediaParser()
	media, err := parser.ParseFile(path)
	if err != nil {
		return nil, fmt.Errorf("解析 JPEG 失败: %w", err)
	}

	sl, ok := media.(*jpegstructure.SegmentList)
	if !ok {
		return nil, fmt.Errorf("无效的 JPEG 结构")
	}

	_, _, exifTags, err := sl.DumpExif()
	if err != nil {
		if errors.Is(err, exif.ErrNoExif) {
			return make(map[string]string), nil
		}
		return nil, fmt.Errorf("读取 EXIF 失败: %w", err)
	}

	tagValues := make(map[string]string, len(exifTags))
	for _, tag := range exifTags {
		tagValues[tag.TagName] = tag.FormattedFirst
	}

	result := make(map[string]string, len(targets))
	for _, target := range targets {
		tagName, ok := jpegTargetTags[target]
		if !ok {
			continue
		}
		result[target] = tagValues[tagName]
	}
	return result, nil
}

func writeAtomically(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".exif-*"+filepath.Ext(path))
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()

	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
	}

	if _, err := tmp.Write(data); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		cleanup()
		return err
	}
	return nil
}
