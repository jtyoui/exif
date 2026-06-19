package exifmeta

import "time"

const ExifTimestampLayout = "2006:01:02 15:04:05"

var RestoreTargetTags = map[string]string{
	"exif_datetime_original":  "DateTimeOriginal",
	"exif_datetime_digitized": "DateTimeDigitized",
	"file_creation":           "FileCreateDate",
	"file_modification":       "FileModifyDate",
}

func FormatTimestamp(t time.Time) string {
	return t.In(time.Local).Format(ExifTimestampLayout)
}

