package dateformat

import "testing"

func TestFormatToRegex(t *testing.T) {
	tests := []struct {
		format  string
		want    string
		matches []string
	}{
		{
			format:  "%Y%m%d_%H%M%S",
			want:    `\d{4}\d{2}\d{2}_\d{2}\d{2}\d{2}`,
			matches: []string{"20240618_143052", "DSC_20240618_143052"},
		},
		{
			format:  "%Y-%m-%d %H:%M:%S",
			want:    `\d{4}-\d{2}-\d{2}[ _]\d{2}:\d{2}:\d{2}`,
			matches: []string{"2024-06-18 14:30:52", "2024-06-18_14:30:52"},
		},
		{
			format:  "%Y%m%d %H%M%S",
			want:    `\d{4}\d{2}\d{2}[ _]\d{2}\d{2}\d{2}`,
			matches: []string{"20240618 143052", "IMG_20240618 143052"},
		},
		{
			format:  "%Y-%m-%d %H%M%S",
			want:    `\d{4}-\d{2}-\d{2}[ _]\d{2}\d{2}\d{2}`,
			matches: []string{"2024-06-18 143052", "2024-06-18_143052"},
		},
		{
			format:  "unix_s",
			want:    `\d{10}`,
			matches: []string{"1718701200", "photo_1718701200"},
		},
	}

	for _, tt := range tests {
		got, err := formatToRegex(tt.format)
		if err != nil {
			t.Fatalf("formatToRegex(%q): %v", tt.format, err)
		}
		if got != tt.want {
			t.Fatalf("formatToRegex(%q) = %q, want %q", tt.format, got, tt.want)
		}

		compiled, err := compileRule(Rule{Format: tt.format})
		if err != nil {
			t.Fatalf("compileRule(%q): %v", tt.format, err)
		}
		for _, sample := range tt.matches {
			if _, ok := matchInStem(sample, compiled); !ok {
				t.Fatalf("expected match for %q with format %q", sample, tt.format)
			}
		}
	}
}

func TestParseValue(t *testing.T) {
	tests := []struct {
		format string
		value  string
		year   int
		month  int
		day    int
		hour   int
	}{
		{format: "%Y%m%d_%H%M%S", value: "20240618_143052", year: 2024, month: 6, day: 18, hour: 14},
		{format: "%Y-%m-%d %H:%M:%S", value: "2024-06-18 14:30:52", year: 2024, month: 6, day: 18, hour: 14},
		{format: "%Y-%m-%d %H:%M:%S", value: "2024-06-18_14:30:52", year: 2024, month: 6, day: 18, hour: 14},
		{format: "%Y%m%d %H%M%S", value: "20240618 143052", year: 2024, month: 6, day: 18, hour: 14},
		{format: "%Y-%m-%d %H%M%S", value: "2024-06-18 143052", year: 2024, month: 6, day: 18, hour: 14},
		{format: "%Y%m%d", value: "20240618", year: 2024, month: 6, day: 18, hour: 0},
	}

	for _, tt := range tests {
		got, err := ParseValue(tt.format, tt.value)
		if err != nil {
			t.Fatalf("ParseValue(%q, %q): %v", tt.format, tt.value, err)
		}
		if got.Year() != tt.year || int(got.Month()) != tt.month || got.Day() != tt.day || got.Hour() != tt.hour {
			t.Fatalf("ParseValue(%q, %q) = %v", tt.format, tt.value, got)
		}
	}
}

func TestParseFromFilename(t *testing.T) {
	got, rule, ok := ParseFromFilename("/photos/DSC_20240618_143052.jpg", BuiltinRules())
	if !ok {
		t.Fatal("expected match")
	}
	if rule.Format != "%Y%m%d_%H%M%S" {
		t.Fatalf("unexpected rule format: %s", rule.Format)
	}
	if got.Year() != 2024 || got.Month() != 6 || got.Day() != 18 {
		t.Fatalf("unexpected parsed time: %v", got)
	}
}

func TestDetectFromPathsPrefersCustomOverBuiltin(t *testing.T) {
	files := []string{"/photos/20240618_143052.jpg"}
	custom := []Rule{
		{ID: "custom-1", Label: "自定义·日期+时间", Format: "%Y%m%d_%H%M%S", Example: "20240618_143052"},
	}

	detected, err := DetectFromPaths(files, custom)
	if err != nil {
		t.Fatalf("DetectFromPaths: %v", err)
	}
	if len(detected.Rules) != 1 {
		t.Fatalf("expected 1 detected rule, got %d", len(detected.Rules))
	}
	if detected.Rules[0].Source != "custom" {
		t.Fatalf("expected custom rule, got source=%s", detected.Rules[0].Source)
	}
	if detected.Rules[0].Format != "%Y%m%d_%H%M%S" {
		t.Fatalf("expected custom format, got %s", detected.Rules[0].Format)
	}
}

func TestDetectFromPathsExclusiveLongestMatch(t *testing.T) {
	files := []string{
		"/photos/20240618 143052.jpg",
		"/photos/20240618.jpg",
	}

	detected, err := DetectFromPaths(files, nil)
	if err != nil {
		t.Fatalf("DetectFromPaths: %v", err)
	}

	byFormat := make(map[string]DetectedRule)
	for _, rule := range detected.Rules {
		byFormat[rule.Format] = rule
	}

	datetimeRule, ok := byFormat["%Y%m%d %H%M%S"]
	if !ok {
		t.Fatal("expected datetime rule to be detected")
	}
	if datetimeRule.MatchCount != 1 || datetimeRule.SampleMatch != "20240618 143052" {
		t.Fatalf("unexpected datetime matches: %+v", datetimeRule)
	}

	dateRule, ok := byFormat["%Y%m%d"]
	if !ok {
		t.Fatal("expected date-only rule to be detected")
	}
	if dateRule.MatchCount != 1 || dateRule.SampleMatch != "20240618" {
		t.Fatalf("unexpected date-only matches: %+v", dateRule)
	}
}

func TestParseFromFilenamePrefersLongestMatch(t *testing.T) {
	_, rule, ok := ParseFromFilename("/photos/20240618 143052.jpg", BuiltinRules())
	if !ok {
		t.Fatal("expected match")
	}
	if rule.Format != "%Y%m%d %H%M%S" {
		t.Fatalf("expected longest match rule, got %s", rule.Format)
	}
}

func TestParseFromFilenameRejectsFutureTime(t *testing.T) {
	rules := []Rule{{ID: "test", Format: "%Y%m%d_%H%M%S", Example: "20990618_143052"}}
	_, _, ok := ParseFromFilename("/photos/20990618_143052.jpg", rules)
	if ok {
		t.Fatal("expected future date to be rejected")
	}
}

func TestMatchInStemRejectsFutureTime(t *testing.T) {
	compiled, err := compileRule(Rule{Format: "%Y%m%d_%H%M%S"})
	if err != nil {
		t.Fatalf("compileRule: %v", err)
	}
	if _, ok := matchInStem("20991231_235959", compiled); ok {
		t.Fatal("expected future date match to be rejected")
	}
}

func TestParseFromFilenameRejectsTimeBefore2000(t *testing.T) {
	rules := []Rule{{ID: "test", Format: "%Y%m%d_%H%M%S", Example: "19990618_143052"}}
	_, _, ok := ParseFromFilename("/photos/19990618_143052.jpg", rules)
	if ok {
		t.Fatal("expected pre-2000 date to be rejected")
	}
}

func TestDetectFromPathsReturnsUnmatchedFiles(t *testing.T) {
	files := []string{
		"/photos/20240618_143052.jpg",
		"/photos/plain_name.jpg",
	}

	result, err := DetectFromPaths(files, nil)
	if err != nil {
		t.Fatalf("DetectFromPaths: %v", err)
	}
	if len(result.Rules) != 1 {
		t.Fatalf("expected 1 detected rule, got %d", len(result.Rules))
	}
	if len(result.UnmatchedFiles) != 1 {
		t.Fatalf("expected 1 unmatched file, got %d", len(result.UnmatchedFiles))
	}
	if result.UnmatchedFiles[0].Path != "/photos/plain_name.jpg" {
		t.Fatalf("unexpected unmatched path: %s", result.UnmatchedFiles[0].Path)
	}
	if !result.UnmatchedFiles[0].Enabled {
		t.Fatal("expected unmatched file enabled by default")
	}
}

func TestMatchInStemRejectsTimeBefore2000(t *testing.T) {
	compiled, err := compileRule(Rule{Format: "%Y%m%d_%H%M%S"})
	if err != nil {
		t.Fatalf("compileRule: %v", err)
	}
	if _, ok := matchInStem("19990618_143052", compiled); ok {
		t.Fatal("expected pre-2000 date match to be rejected")
	}
}
