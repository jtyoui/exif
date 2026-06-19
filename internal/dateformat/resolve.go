package dateformat

import "time"

type RuleGroups struct {
	Builtin  []Rule
	Detected []Rule
	Custom   []Rule
}

func ResolveDate(path, matchMode string, groups RuleGroups) (time.Time, Rule, bool) {
	if matchMode == "priority" {
		for _, rules := range [][]Rule{groups.Custom, groups.Builtin} {
			if len(rules) == 0 {
				continue
			}
			if t, rule, ok := ParseFromFilename(path, rules); ok {
				return t, rule, true
			}
		}
		return time.Time{}, Rule{}, false
	}

	all := make([]Rule, 0, len(groups.Detected))
	all = append(all, groups.Detected...)
	return ParseFromFilename(path, all)
}
