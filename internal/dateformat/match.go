package dateformat

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jtyoui/exif/internal/media"
)

// filenameSafeSep 匹配 Windows / macOS 文件名中允许的分隔符（不含冒号等非法字符）。
const filenameSafeSep = `[-_. ]?`

func extractDigits(value string) string {
	var b strings.Builder
	for _, r := range value {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func strftimeToGoLayout(format string) string {
	var b strings.Builder
	for i := 0; i < len(format); {
		if format[i] == '%' && i+1 < len(format) {
			switch format[i+1] {
			case 'Y':
				b.WriteString("2006")
			case 'y':
				b.WriteString("06")
			case 'm':
				b.WriteString("01")
			case 'd':
				b.WriteString("02")
			case 'H':
				b.WriteString("15")
			case 'M':
				b.WriteString("04")
			case 'S':
				b.WriteString("05")
			default:
				b.WriteByte(format[i])
				b.WriteByte(format[i+1])
			}
			i += 2
			continue
		}
		b.WriteByte(format[i])
		i++
	}
	return b.String()
}

func formatToRegex(format string) (string, error) {
	switch format {
	case "unix_s":
		return `\d{10}`, nil
	case "unix_ms":
		return `\d{13}`, nil
	case "ymdhms":
		// 四位年 + 月日时分秒，各部分之间可无分隔或使用文件名安全符号。
		return `\d{4}(?:` + filenameSafeSep + `\d{2}){5}`, nil
	}

	var b strings.Builder
	for i := 0; i < len(format); {
		if format[i] == '%' && i+1 < len(format) {
			switch format[i+1] {
			case 'Y':
				b.WriteString(`\d{4}`)
			case 'y', 'm', 'd', 'H', 'M', 'S':
				b.WriteString(`\d{2}`)
			default:
				b.WriteString(regexp.QuoteMeta(format[i : i+2]))
			}
			i += 2
			continue
		}
		if format[i] == ' ' {
			b.WriteString(`[ _]`)
		} else {
			b.WriteString(regexp.QuoteMeta(string(format[i])))
		}
		i++
	}
	return b.String(), nil
}

func parseLayoutsForFormat(format string) []string {
	switch format {
	case "unix_s", "unix_ms", "ymdhms":
		return nil
	}

	layout := strftimeToGoLayout(format)
	layouts := []string{layout}
	if idx := strings.Index(format, " "); idx >= 0 {
		altFormat := format[:idx] + "_" + format[idx+1:]
		layouts = append(layouts, strftimeToGoLayout(altFormat))
	}
	return layouts
}

func formatParsedTimeCST(t time.Time) string {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		loc = time.FixedZone("CST", 8*3600)
	}
	return t.In(loc).Format("2006-01-02 15:04:05")
}

var minRecognizedTime = time.Date(2000, 1, 1, 0, 0, 0, 0, time.Local)

// isRecognizedTimeValid 识别出的时间须在 2000-01-01 至当前时刻之间。
func isRecognizedTimeValid(t time.Time) bool {
	return !t.Before(minRecognizedTime) && !t.After(time.Now())
}

func ParseValue(format, value string) (time.Time, error) {
	switch format {
	case "unix_s":
		seconds, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return time.Time{}, err
		}
		return time.Unix(seconds, 0), nil
	case "unix_ms":
		millis, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return time.Time{}, err
		}
		return time.UnixMilli(millis), nil
	case "ymdhms":
		digits := extractDigits(value)
		if len(digits) != 14 {
			return time.Time{}, fmt.Errorf("ymdhms 需要 14 位数字，实际 %d 位", len(digits))
		}
		return time.ParseInLocation("20060102150405", digits, time.Local)
	}

	layouts := parseLayoutsForFormat(format)
	var lastErr error
	for _, layout := range layouts {
		t, err := time.ParseInLocation(layout, value, time.Local)
		if err == nil {
			return t, nil
		}
		lastErr = err
	}
	if lastErr != nil {
		return time.Time{}, lastErr
	}
	return time.Time{}, fmt.Errorf("unsupported format: %s", format)
}

type compiledRule struct {
	rule  Rule
	regex *regexp.Regexp
}

func compileRule(rule Rule) (compiledRule, error) {
	pattern, err := formatToRegex(rule.Format)
	if err != nil {
		return compiledRule{}, err
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return compiledRule{}, err
	}
	return compiledRule{rule: rule, regex: re}, nil
}

func matchInStem(stem string, compiled compiledRule) (string, bool) {
	match := compiled.regex.FindString(stem)
	if match == "" {
		return "", false
	}
	parsed, err := ParseValue(compiled.rule.Format, match)
	if err != nil || !isRecognizedTimeValid(parsed) {
		return "", false
	}
	return match, true
}

type stemMatch struct {
	rule  Rule
	match string
}

func compileRules(rules []Rule) []compiledRule {
	var compiled []compiledRule
	for _, rule := range rules {
		item, err := compileRule(rule)
		if err != nil {
			continue
		}
		compiled = append(compiled, item)
	}
	return compiled
}

func matchBestInStem(stem string, compiled []compiledRule) (stemMatch, bool) {
	var best stemMatch
	found := false

	for _, item := range compiled {
		matched, ok := matchInStem(stem, item)
		if !ok {
			continue
		}
		if !found || len(matched) > len(best.match) ||
			(len(matched) == len(best.match) && len(item.rule.Format) > len(best.rule.Format)) {
			best = stemMatch{rule: item.rule, match: matched}
			found = true
		}
	}

	return best, found
}

func ParseMatchedValue(format, match string) (time.Time, bool) {
	t, err := ParseValue(format, match)
	if err != nil || !isRecognizedTimeValid(t) {
		return time.Time{}, false
	}
	return t, true
}

func DetectFromPaths(filePaths []string, customRules []Rule) (DetectResult, error) {
	if len(filePaths) == 0 {
		return DetectResult{}, nil
	}

	rules := append(append([]Rule(nil), customRules...), builtinRules...)
	compiled := compileRules(rules)
	detectedByRule := make(map[string]*DetectedRule)
	matchedPaths := make(map[string]struct{})

	for _, path := range filePaths {
		stem := media.ExtractFilenameStem(path)
		if stem == "" {
			continue
		}

		best, ok := matchBestInStem(stem, compiled)
		if !ok {
			continue
		}

		matchedPaths[path] = struct{}{}

		detected, exists := detectedByRule[best.rule.ID]
		if !exists {
			id, source := detectedRuleMeta(best.rule)
			detected = &DetectedRule{
				ID:           id,
				Label:        best.rule.Label,
				Format:       best.rule.Format,
				Example:      best.rule.Example,
				Enabled:      true,
				Source:       source,
				MatchedFiles: make([]MatchedFile, 0, 1),
			}
			detectedByRule[best.rule.ID] = detected
		}

		entry := MatchedFile{
			Path:    path,
			Match:   best.match,
			Enabled: true,
		}
		if parsed, err := ParseValue(best.rule.Format, best.match); err == nil {
			entry.ParsedTime = formatParsedTimeCST(parsed)
		}
		detected.MatchedFiles = append(detected.MatchedFiles, entry)
	}

	detected := make([]DetectedRule, 0, len(detectedByRule))
	for _, item := range detectedByRule {
		item.MatchCount = len(item.MatchedFiles)
		item.SampleFile = item.MatchedFiles[0].Path
		item.SampleMatch = item.MatchedFiles[0].Match
		detected = append(detected, *item)
	}

	sort.Slice(detected, func(i, j int) bool {
		return detected[i].MatchCount > detected[j].MatchCount
	})

	unmatched := make([]MatchedFile, 0)
	for _, path := range filePaths {
		if _, ok := matchedPaths[path]; ok {
			continue
		}
		unmatched = append(unmatched, MatchedFile{Path: path, Enabled: true})
	}

	return DetectResult{Rules: detected, UnmatchedFiles: unmatched}, nil
}

func detectedRuleMeta(rule Rule) (id, source string) {
	if strings.HasPrefix(rule.ID, "custom-") {
		return rule.ID, "custom"
	}
	return "detected-" + rule.ID, "detected"
}

func ParseFromFilename(path string, rules []Rule) (time.Time, Rule, bool) {
	stem := media.ExtractFilenameStem(path)
	if stem == "" {
		return time.Time{}, Rule{}, false
	}

	best, ok := matchBestInStem(stem, compileRules(rules))
	if !ok {
		return time.Time{}, Rule{}, false
	}

	t, err := ParseValue(best.rule.Format, best.match)
	if err != nil || !isRecognizedTimeValid(t) {
		return time.Time{}, Rule{}, false
	}

	return t, best.rule, true
}
