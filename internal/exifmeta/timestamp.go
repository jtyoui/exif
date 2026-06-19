package exifmeta

import (
	"fmt"
	"strings"
	"time"
)

func truncateToSecond(t time.Time) time.Time {
	return t.In(time.Local).Truncate(time.Second)
}

func timesEqual(a, b time.Time) bool {
	return truncateToSecond(a).Equal(truncateToSecond(b))
}

func ParseTimestamp(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" || value == "-" {
		return time.Time{}, fmt.Errorf("empty timestamp")
	}

	layouts := []string{
		ExifTimestampLayout,
		"2006:01:02 15:04:05-07:00",
		time.RFC3339,
	}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return truncateToSecond(t), nil
		}
	}

	return time.Time{}, fmt.Errorf("unsupported timestamp: %s", value)
}
