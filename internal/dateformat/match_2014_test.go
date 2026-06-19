package dateformat

import "testing"

func TestParseFromFilename_ISODateWithSuffix(t *testing.T) {
	got, rule, ok := ParseFromFilename("/photos/2014-10-17_563.jpg", BuiltinRules())
	if !ok {
		t.Fatal("expected match")
	}
	if rule.Format != "%Y-%m-%d" {
		t.Fatalf("unexpected rule format: %s", rule.Format)
	}
	if got.Year() != 2014 || got.Month() != 10 || got.Day() != 17 {
		t.Fatalf("unexpected parsed time: %v", got)
	}
}
