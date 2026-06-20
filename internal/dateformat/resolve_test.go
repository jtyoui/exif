package dateformat

import "testing"

func TestResolveDateUsesDetectedRules(t *testing.T) {
	detected := []Rule{
		{ID: "detected-builtin-1", Format: "ymdhms", Example: "20240618_143052"},
	}

	got, rule, ok := ResolveDate("/photos/20240618_143052.jpg", detected)
	if !ok {
		t.Fatal("expected match")
	}
	if rule.Format != "ymdhms" {
		t.Fatalf("expected detected rule, got %s", rule.Format)
	}
	if got.Hour() != 14 || got.Minute() != 30 || got.Second() != 52 {
		t.Fatalf("unexpected time: %v", got)
	}
}

func TestResolveDateIgnoresBuiltinAndCustom(t *testing.T) {
	_, _, ok := ResolveDate("/photos/20240618_143052.jpg", nil)
	if ok {
		t.Fatal("expected no match without detected rules")
	}
}
