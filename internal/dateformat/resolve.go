package dateformat

import "time"

func ResolveDate(path string, detected []Rule) (time.Time, Rule, bool) {
	return ParseFromFilename(path, detected)
}
