package dateformat

import "testing"

func TestResolveDatePriorityMode(t *testing.T) {
	groups := RuleGroups{
		Builtin: []Rule{
			{ID: "builtin-6", Format: "%Y%m%d", Example: "20240618"},
		},
		Custom: []Rule{
			{ID: "custom-1", Format: "%Y%m%d_%H%M%S", Example: "20240618_120000"},
		},
	}

	got, rule, ok := ResolveDate("/photos/20240618_143052.jpg", "priority", groups)
	if !ok {
		t.Fatal("expected match from custom group")
	}
	if rule.Format != "%Y%m%d_%H%M%S" {
		t.Fatalf("expected custom rule, got %s", rule.Format)
	}
	if got.Hour() != 14 || got.Minute() != 30 || got.Second() != 52 {
		t.Fatalf("unexpected time: %v", got)
	}
}

func TestResolveDatePriorityModeSkipsDetected(t *testing.T) {
	groups := RuleGroups{
		Builtin: []Rule{
			{ID: "builtin-6", Format: "%Y%m%d", Example: "20240618"},
		},
		Detected: []Rule{
			{ID: "detected-builtin-1", Format: "%Y%m%d_%H%M%S", Example: "20240618_143052"},
		},
		Custom: []Rule{
			{ID: "custom-1", Format: "%Y-%m-%d", Example: "2024-06-18"},
		},
	}

	_, rule, ok := ResolveDate("/photos/20240618_143052.jpg", "priority", groups)
	if !ok {
		t.Fatal("expected match")
	}
	if rule.Format != "%Y%m%d" {
		t.Fatalf("expected builtin rule in priority mode, got %s", rule.Format)
	}
}

func TestResolveDateSelectedOnlyUsesDetectedRules(t *testing.T) {
	groups := RuleGroups{
		Builtin: []Rule{
			{ID: "builtin-6", Format: "%Y%m%d", Example: "20240618"},
		},
		Detected: []Rule{
			{ID: "detected-builtin-1", Format: "%Y%m%d_%H%M%S", Example: "20240618_143052"},
		},
		Custom: []Rule{
			{ID: "custom-1", Format: "%Y%m%d_%H%M%S", Example: "20240618_120000"},
		},
	}

	_, rule, ok := ResolveDate("/photos/20240618_143052.jpg", "selected_only", groups)
	if !ok {
		t.Fatal("expected match")
	}
	if rule.Format != "%Y%m%d_%H%M%S" {
		t.Fatalf("expected detected rule, got %s", rule.Format)
	}
}

func TestResolveDateSelectedOnlyIgnoresBuiltinAndCustom(t *testing.T) {
	groups := RuleGroups{
		Builtin: []Rule{
			{ID: "builtin-6", Format: "%Y%m%d", Example: "20240618"},
		},
		Custom: []Rule{
			{ID: "custom-1", Format: "%Y%m%d_%H%M%S", Example: "20240618_120000"},
		},
	}

	_, _, ok := ResolveDate("/photos/20240618_143052.jpg", "selected_only", groups)
	if ok {
		t.Fatal("expected no match without detected rules")
	}
}
