package freshness

import (
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// The status and the end that a run saved give the same answer as the schedule from which they came.
func TestUpgradeDueIsThatOfTheTarget(t *testing.T) {
	at := time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)
	for name, tc := range map[string]struct {
		status, end string
		months      int
		want        string
	}{
		"ended":                {"eol", "2025-10-31", 0, facts.UpgradeEnded},
		"ended without a date": {"eol", "", 0, facts.UpgradeEnded},
		"inside the limit":     {"ending", "2027-03", 6, facts.UpgradeWithinLimit},
		"on the last day":      {"supported", "2027-06-30", 6, facts.UpgradeWithinLimit},
		"a day later":          {"supported", "2027-07-01", 6, ""},
		"without a limit":      {"ending", "2027-03", 0, ""},
		"no date":              {"supported", "", 6, ""},
		"unknown":              {"unknown", "2027-01-01", 6, ""},
	} {
		if got := UpgradeDue(tc.status, tc.end, at, tc.months); got != tc.want {
			t.Errorf("%s: %q, want %q", name, got, tc.want)
		}
	}
}
