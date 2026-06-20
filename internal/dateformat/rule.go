package dateformat

type Rule struct {
	ID      string
	Label   string
	Format  string
	Example string
}

type MatchedFile struct {
	Path       string `json:"path"`
	Match      string `json:"match"`
	ParsedTime string `json:"parsedTime,omitempty"`
	Enabled    bool   `json:"enabled"`
}

type DetectResult struct {
	Rules          []DetectedRule
	UnmatchedFiles []MatchedFile
}

type DetectedRule struct {
	ID           string        `json:"id"`
	Label        string        `json:"label"`
	Format       string        `json:"format"`
	Example      string        `json:"example"`
	Enabled      bool          `json:"enabled"`
	Source       string        `json:"source"`
	MatchCount   int           `json:"matchCount"`
	SampleFile   string        `json:"sampleFile"`
	SampleMatch  string        `json:"sampleMatch"`
	MatchedFiles []MatchedFile `json:"matchedFiles"`
}

func BuiltinRules() []Rule {
	return append([]Rule(nil), builtinRules...)
}

var builtinRules = []Rule{
	{ID: "builtin-1", Label: "通用·年月日时分秒", Format: "ymdhms", Example: "20240618_143052"},
	{ID: "builtin-5", Label: "短年·日期+时间", Format: "%y%m%d_%H%M%S", Example: "240618_143052"},
	{ID: "builtin-6", Label: "紧凑·仅日期", Format: "%Y%m%d", Example: "20240618"},
	{ID: "builtin-7", Label: "ISO·仅日期", Format: "%Y-%m-%d", Example: "2024-06-18"},
	{ID: "builtin-8", Label: "时间戳·10 位秒", Format: "unix_s", Example: "1718701200"},
	{ID: "builtin-9", Label: "时间戳·13 位毫秒", Format: "unix_ms", Example: "1718701200000"},
}
