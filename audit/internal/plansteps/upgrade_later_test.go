package plansteps

import (
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// The record says how many months before the end of support Audit adds the upgrade, and only where nothing but the time
// is in the way.
func TestSupportSaysWhenTheUpgradeComes(t *testing.T) {
	type baseline = facts.RuntimeBaseline
	for name, tc := range map[string]struct {
		change func(*baseline)
		want   int
	}{
		"a day":                      {func(b *baseline) {}, 5},
		"a month":                    {func(b *baseline) { b.Runtime, b.Current, b.CurrentEOL = "python", "3.11", "2027-10" }, 5},
		"another limit":              {func(b *baseline) { b.Runtime, b.Limits = "php", []string{"a_note"} }, 5},
		"support for long":           {func(b *baseline) { b.CurrentStatus = "supported" }, 0},
		"ended":                      {func(b *baseline) { b.CurrentStatus = "eol" }, 0},
		"no end":                     {func(b *baseline) { b.CurrentEOL = "" }, 0},
		"no version of today":        {func(b *baseline) { b.Current = "" }, 0},
		"planned":                    {func(b *baseline) { b.Upgrade = facts.UpgradeWithinLimit }, 0},
		"no order":                   {func(b *baseline) { b.Limits = []string{model.LimitUpgradeWithoutOrder} }, 0},
		"no line has longer support": {func(b *baseline) { b.Limits = []string{freshness.LimitNoLongerSupport} }, 0},
		"no line is maintained":      {func(b *baseline) { b.Limits = []string{freshness.LimitNoMaintainedLine} }, 0},
	} {
		base := baseline{Runtime: "node", Current: "22.1.0", CurrentStatus: "ending", CurrentEOL: "2027-04-30", Recommended: "24.x"}
		tc.change(&base)
		got := supportIn(t, &base, func(s *Source) { s.UpgradeMonths = 5 })
		if got.UpgradeMonths != tc.want {
			t.Errorf("%s: %d months, want %d", name, got.UpgradeMonths, tc.want)
		}
	}
}
