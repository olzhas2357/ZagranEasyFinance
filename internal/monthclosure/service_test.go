package monthclosure

import "testing"

func TestParsePeriod(t *testing.T) {
	month, err := parsePeriod("2026-10")
	if err != nil {
		t.Fatalf("parsePeriod returned error: %v", err)
	}
	if got := month.Format("2006-01"); got != "2026-10" {
		t.Fatalf("parsePeriod = %s, want 2026-10", got)
	}
}

func TestParsePeriodRejectsInvalidMonth(t *testing.T) {
	for _, value := range []string{"", "2026", "2026-13", "10-2026"} {
		if _, err := parsePeriod(value); err == nil {
			t.Fatalf("parsePeriod(%q) unexpectedly succeeded", value)
		}
	}
}
