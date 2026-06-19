package settings

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jtyoui/exif/internal/dateformat"
)

type MatchedFileEntry struct {
	Path       string `json:"path"`
	Match      string `json:"match"`
	ParsedTime string `json:"parsedTime,omitempty"`
	Enabled    bool   `json:"enabled"`
}

type DatePatternRule struct {
	ID           string `json:"id"`
	Label        string `json:"label"`
	Format       string `json:"format"`
	Example      string `json:"example"`
	Enabled      bool   `json:"enabled"`
	Source       string `json:"source"`
	MatchCount   int    `json:"matchCount"`
	SampleFile   string `json:"sampleFile"`
	SampleMatch  string `json:"sampleMatch"`
	MatchedFiles []MatchedFileEntry `json:"matchedFiles"`
}

type DateRecoverySettings struct {
	Targets           []string          `json:"targets"`
	MatchMode         string            `json:"matchMode"`
	UnmatchedStrategy string            `json:"unmatchedStrategy"`
	CorrectExtension  bool              `json:"correctExtension"`
	BuiltinRules      []DatePatternRule `json:"builtinRules"`
	DetectedRules     []DatePatternRule `json:"detectedRules"`
	CustomRules       []DatePatternRule `json:"customRules"`
	UnmatchedFiles    []MatchedFileEntry `json:"unmatchedFiles"`
}

type ProcessSettings struct {
	Scope             string               `json:"scope"`
	SourceFolder      string               `json:"sourceFolder"`
	DestinationFolder string               `json:"destinationFolder"`
	DateRecovery      DateRecoverySettings `json:"dateRecovery"`
}

func (dr DateRecoverySettings) EnabledRules(groups ...[]DatePatternRule) []dateformat.Rule {
	total := 0
	for _, group := range groups {
		total += len(group)
	}

	rules := make([]dateformat.Rule, 0, total)
	for _, group := range groups {
		for _, item := range group {
			if !item.Enabled {
				continue
			}
			rules = append(rules, dateformat.Rule{
				ID:      item.ID,
				Label:   item.Label,
				Format:  item.Format,
				Example: item.Example,
			})
		}
	}
	return rules
}

// PreselectedTimes 返回手动识别中已勾选规则与文件的预解析时间（仅 selected_only 模式使用）。
func (dr DateRecoverySettings) PreselectedTimes() map[string]time.Time {
	result := make(map[string]time.Time)
	for _, rule := range dr.DetectedRules {
		if !rule.Enabled {
			continue
		}
		for _, file := range rule.MatchedFiles {
			if !file.Enabled || file.Path == "" || file.Match == "" {
				continue
			}
			when, ok := dateformat.ParseMatchedValue(rule.Format, file.Match)
			if !ok {
				continue
			}
			result[file.Path] = when
		}
	}
	return result
}

func ParseEnabledCustomRules(customRulesJSON string) ([]dateformat.Rule, error) {
	customRulesJSON = strings.TrimSpace(customRulesJSON)
	if customRulesJSON == "" || customRulesJSON == "[]" {
		return nil, nil
	}

	var items []DatePatternRule
	if err := json.Unmarshal([]byte(customRulesJSON), &items); err != nil {
		return nil, fmt.Errorf("JSON 格式无效: %w", err)
	}

	rules := make([]dateformat.Rule, 0, len(items))
	for _, item := range items {
		if !item.Enabled {
			continue
		}
		if strings.TrimSpace(item.Label) == "" || strings.TrimSpace(item.Format) == "" {
			continue
		}
		rules = append(rules, dateformat.Rule{
			ID:      item.ID,
			Label:   item.Label,
			Format:  item.Format,
			Example: item.Example,
		})
	}
	return rules, nil
}

func (s ProcessSettings) Validate() error {
	if s.SourceFolder == "" {
		return ErrMissingSource
	}
	if len(s.DateRecovery.Targets) == 0 {
		return ErrMissingTargets
	}
	return nil
}
