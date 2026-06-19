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
	{ID: "builtin-1", Label: "紧凑·日期+时间", Format: "%Y%m%d_%H%M%S", Example: "20240618_143052"},
	{ID: "builtin-2", Label: "ISO·日期+时间", Format: "%Y-%m-%d %H:%M:%S", Example: "2024-06-18 14:30:52"},
	{ID: "builtin-3", Label: "ISO·日期+点号时间", Format: "%Y-%m-%d %H.%M.%S", Example: "2024-06-18 14.30.52"},
	{ID: "builtin-4", Label: "ISO·日期+横线时间", Format: "%Y-%m-%d %H-%M-%S", Example: "2024-06-18 14-30-52"},
	{ID: "builtin-5", Label: "短年·日期+时间", Format: "%y%m%d_%H%M%S", Example: "240618_143052"},
	{ID: "builtin-10", Label: "紧凑·日期+空格时间", Format: "%Y%m%d %H%M%S", Example: "20240618 143052"},
	{ID: "builtin-11", Label: "ISO·日期+紧凑时间", Format: "%Y-%m-%d %H%M%S", Example: "2024-06-18 143052"},
	{ID: "builtin-6", Label: "紧凑·仅日期", Format: "%Y%m%d", Example: "20240618"},
	{ID: "builtin-7", Label: "ISO·仅日期", Format: "%Y-%m-%d", Example: "2024-06-18"},
	{ID: "builtin-8", Label: "时间戳·10 位秒", Format: "unix_s", Example: "1718701200"},
	{ID: "builtin-9", Label: "时间戳·13 位毫秒", Format: "unix_ms", Example: "1718701200000"},
}
