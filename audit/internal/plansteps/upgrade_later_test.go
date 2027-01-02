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

// A set of versions for the pins gives the order that was missing, so only the time is in the way of the upgrade.
func TestUpgradeWaitsBesideASet(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(*Source)
		want   int
	}{
		"a set":                   {func(*Source) {}, 5},
		"a set, and it is due":    {func(s *Source) { s.RuntimeDue = facts.UpgradeWithinLimit }, 0},
		"the search found none":   {func(s *Source) { s.PinSet = &model.PinSet{Status: model.PinSetNone, Reason: model.PinNoFixFits} }, 0},
		"nobody searched for one": {func(s *Source) { s.PinSet = nil }, 0},
	} {
		base := &facts.RuntimeBaseline{Runtime: "engine", Current: "11", CurrentStatus: "ending", CurrentEOL: "2027-10", Recommended: "17", Limits: []string{model.LimitUpgradeWithoutOrder}}
		_, b := besideIn(t, withSet(func(s *Source) {
			s.Candidates.Runtime, s.UpgradeMonths = base, 5
			tc.change(s)
		}))
		if got := b.Support[0].UpgradeMonths; got != tc.want || len(base.Limits) != 1 {
			t.Errorf("%s: %d months, want %d; limits %v", name, got, tc.want, base.Limits)
		}
	}
}
