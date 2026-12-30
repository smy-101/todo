package ui

import (
	"testing"
	"time"
	_ "time/tzdata"
)

// TestCustomRangeSummaryCountsCivilDaysAcrossDST guards the day count of a
// custom View's range: 2026-03-28 to 2026-03-30 is 3 calendar days in
// Europe/Paris, though the local midnights are only 47 hours apart because
// clocks spring forward on 29 March.
func TestCustomRangeSummaryCountsCivilDaysAcrossDST(t *testing.T) {
	paris, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		t.Fatalf("load Europe/Paris: %v", err)
	}
	oldLocal := time.Local
	time.Local = paris
	t.Cleanup(func() { time.Local = oldLocal })

	if got, want := customRangeSummary("2026-03-28", "2026-03-30"), "2026-03-28 – 2026-03-30 · 3 天"; got != want {
		t.Errorf("customRangeSummary across DST = %q, want %q", got, want)
	}
}
