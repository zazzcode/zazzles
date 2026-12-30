package plansteps

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// withSet has the packages of pinned, two more and a set of versions. c has a fix that is not in the set, d has
// none, and b needs the move of f.
func withSet(change func(*Source)) Source {
	s := pinned(affected("c", "1.0", model.Fix{Target: "2.0"}, "A-3"), affected("d", "4", model.Fix{}, "A-4"))
	s.Candidates.Groups = append(s.Candidates.Groups, facts.CandidateGroup{Package: "c", Current: "1.0", Target: "2.0"})
	s.Candidates.Runtime = &facts.RuntimeBaseline{Runtime: "engine", Current: "11", CurrentStatus: "supported", Evaluated: "11", Recommended: "11.x"}
	s.PinSet = &model.PinSet{Status: model.PinSetFound, Python: "11", Changes: []model.PinChange{
		{Package: "a", From: "1.0.0", To: "1.1.0", Why: model.PinFix, Clear: true, At: []model.PinLine{{File: "one.txt", Line: 3, Hashes: true}, {File: "two.txt", Line: 1}}},
		{Package: "b", From: "2.0.0", To: "3.0.0", Why: model.PinFix, Clear: true, At: []model.PinLine{{File: "one.txt", Line: 4}}},
		{Package: "f", From: "1.9", To: "2.1", Why: "needed", Clear: true, At: []model.PinLine{{File: "one.txt", Line: 9}}, By: []model.PinBlock{{Package: "b", Release: "3.0.0", Range: ">=2"}}}},
		LeftOut: []model.PinLeftOut{{Package: "c", From: "1.0", To: "2.0", By: []model.PinBlock{{Package: "g", Release: "5", Range: "<2"}}}}}
	if change != nil {
		change(&s)
	}
	return s
}

// openCodes gives each package that stays open with its reason and its way.
func openCodes(b remediationplan.Beside) []string {
	var out []string
	for _, e := range b.StaysOpen {
		out = append(out, e.Packages[0].Name+" "+e.Reason.Code+" "+e.Way.Action)
	}
	return out
}

// Each change of a set is a step that writes the lines of its package, and all steps are one unit.
func TestASetIsThePlan(t *testing.T) {
	p, b := besideIn(t, withSet(nil))
	if p.NoPlan != nil || len(p.Units) != 2 || p.Units[1].Kind != remediationplan.UnitSteps || len(p.Units[1].Steps) != 3 {
		t.Fatalf("no plan %+v, units %+v", p.NoPlan, p.Units)
	}
	a := stepOf(t, p, "pin:a")
	same(t, "the edits", a.Edits, []remediationplan.Edit{{File: "app/one.txt", Value: "a", Before: "1.0.0", After: "1.1.0", Target: "1.1.0"},
		{File: "app/two.txt", Value: "a", Before: "1.0.0", After: "1.1.0", Target: "1.1.0"}})
	same(t, "what a step needs", stepOf(t, p, "pin:b").Needs, []string{"pin:f"})
	same(t, "the fixes", []int{*a.Clears.Value, *stepOf(t, p, "pin:b").Clears.Value, *stepOf(t, p, "pin:f").Clears.Value, *p.Ends[0].Cleared.Value}, []int{1, 1, 0, 2})
	same(t, "the severity", b.Severity, []remediationplan.SeverityRow{{At: "today", High: 4}, {At: "common", High: 2}})
	same(t, "what stays open", openCodes(b), []string{"c does_not_fit none", "d no_fix_found none"})
	same(t, "the moves", b.Set.Moves, []remediationplan.SetMove{{Step: "pin:a", Fixes: true, Hashes: []string{"one.txt"}, Because: []remediationplan.SetCause{}},
		{Step: "pin:b", Fixes: true, Large: true, Hashes: []string{}, Because: []remediationplan.SetCause{}},
		{Step: "pin:f", Large: true, Hashes: []string{}, Because: []remediationplan.SetCause{{By: remediationplan.SetPart{Package: "b", Version: "3.0.0"}, Needs: "f", Range: ">=2"}}}})
	same(t, "what is left out", b.Set.LeftOut, []remediationplan.SetLeftOut{{Package: "c", Today: "1.0", Release: "2.0", Advisories: []remediationplan.Advisory{shownID("A-3")},
		Because: []remediationplan.SetCause{{By: remediationplan.SetPart{Package: "g", Version: "5"}, Needs: "c", Range: "<2"}}}})
}

// The runtime comes first when the set is for its new line, and after the set when that is for today's.
func TestASetAndTheRuntime(t *testing.T) {
	for name, tc := range map[string]struct {
		due, line string
		want      []string
	}{
		"not due":               {"", "11", []string{"tests", "steps"}},
		"for the line of today": {remediationplan.UpgradeEnded, "11", []string{"tests", "steps", "runtime"}},
		"for the new line":      {remediationplan.UpgradeEnded, "17", []string{"tests", "runtime", "steps"}},
	} {
		p, _ := besideIn(t, withSet(func(s *Source) {
			s.RuntimeDue, s.PinSet.Python = tc.due, tc.line
			s.Candidates.Runtime.Recommended, s.Candidates.Runtime.CurrentStatus = "17.x", "eol"
		}))
		var got []string
		for _, u := range p.Units {
			got = append(got, u.Kind)
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: %q, want %q", name, got, tc.want)
		}
	}
}

// Every reason for which a package stays open is its own, and the counts follow it.
func TestWhatASetLeavesOpen(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(*Source)
		want   string
	}{
		"left out for the limit":                     {func(s *Source) { s.PinSet.LeftOut[0].Reason = model.PinTries }, "c " + model.PinTries + " none, d no_fix_found none"},
		"the search does not say it":                 {func(s *Source) { s.PinSet.LeftOut = nil }, "c not_in_set upgrade, d no_fix_found none"},
		"the evaluation could not check the release": {func(s *Source) { s.Candidates.Groups = nil }, "c does_not_fit none, d no_fix_found none"},
		"the new release was not compared": {func(s *Source) { s.PinSet.Changes[0].Clear, s.PinSet.Changes[0].Reason = false, "advisories_limit" },
			"a advisories_not_known none, c does_not_fit none, d no_fix_found none"},
		"a build that did not compare": {func(s *Source) { s.PinSet.Changes[0].Clear = false },
			"a advisories_not_known none, c does_not_fit none, d no_fix_found none"},
		"no release is clear": {func(s *Source) {
			s.PinSet.LeftOut[0].By = []model.PinBlock{{Package: "c", Release: "2.0", Problem: model.PinAffected}}
		},
			"c no_clear_release none, d no_fix_found none"},
		"the next release does not fit": {func(s *Source) {
			s.PinSet.LeftOut[0].By = []model.PinBlock{{Package: "c", Release: "2.0", Problem: model.PinAffected}, {Package: "c", Release: "3.0", Of: "g", Range: ">5"}}
		}, "c does_not_fit none, d no_fix_found none"},
	} {
		p, b := besideIn(t, withSet(tc.change))
		if got := strings.Join(openCodes(b), ", "); got != tc.want {
			t.Errorf("%s: %s, want %s", name, got, tc.want)
		}
		if open := b.Severity[1].High; open != len(b.StaysOpen) || *p.Affected.Value-*p.Ends[0].Cleared.Value != open {
			t.Errorf("%s: %d open, %d listed, %d of %d fixed", name, open, len(b.StaysOpen), *p.Ends[0].Cleared.Value, *p.Affected.Value)
		}
	}
}

// The record says that a release waits for the new runtime only when that one allows it, and the set is not for it.
func TestAReleaseThatWaitsForTheRuntime(t *testing.T) {
	needs := func(of, spec string) []model.PinBlock {
		return []model.PinBlock{{Package: "c", Release: "2.0", Of: of, Range: spec}}
	}
	for name, tc := range map[string]struct {
		due, line string
		by        []model.PinBlock
		want      bool
	}{
		"the new runtime allows it":         {remediationplan.UpgradeEnded, "11", needs(model.OfPython, ">=12"), true},
		"it needs a newer one":              {remediationplan.UpgradeEnded, "11", needs(model.OfPython, ">=18"), false},
		"the range cannot be read":          {remediationplan.UpgradeEnded, "11", needs(model.OfPython, "?"), false},
		"the set is for the new one":        {remediationplan.UpgradeEnded, "17", needs(model.OfPython, ">=12"), false},
		"no change of the runtime":          {"", "11", needs(model.OfPython, ">=12"), false},
		"another package is in the way":     {remediationplan.UpgradeEnded, "11", needs("g", ">=12"), false},
		"another package is in the way too": {remediationplan.UpgradeEnded, "11", append(needs(model.OfPython, ">=12"), needs("g", ">=12")...), false},
	} {
		_, b := besideIn(t, withSet(func(s *Source) {
			s.RuntimeDue, s.PinSet.Python, s.PinSet.LeftOut[0].By = tc.due, tc.line, tc.by
			s.Candidates.Runtime.Recommended, s.Candidates.Runtime.CurrentStatus = "17.x", "eol"
			s.Ranges = func(version, spec string) (bool, bool) {
				least, understood := strings.CutPrefix(spec, ">=")
				return version >= least, understood
			}
		}))
		if got := b.Set.LeftOut[0].Later; got != tc.want {
			t.Errorf("%s: %t, want %t", name, got, tc.want)
		}
	}
}

// What the record says of the comparison with the advisories is true for every step, or it names what is open.
func TestASetSaysWhatWasCompared(t *testing.T) {
	const compared = "Each new version of a listed package was compared with the advisories."
	p, b := besideIn(t, withSet(nil))
	if !slices.Contains(b.Checks.Done, compared) || b.Set.Moves[0].Open != nil {
		t.Errorf("compared: %q, %+v", b.Checks.Done, b.Set.Moves[0])
	}
	same(t, "fixed", *p.Ends[0].Cleared.Value, 2)
	p, b = besideIn(t, withSet(func(s *Source) { s.PinSet.Changes[0].Clear, s.PinSet.Changes[0].Reason = false, "advisories_offline" }))
	if slices.Contains(b.Checks.Done, compared) || b.Set.Moves[0].Open == nil || b.Set.Moves[0].Open.Code != "advisories_offline" {
		t.Errorf("not compared: %q, %+v", b.Checks.Done, b.Set.Moves[0])
	}
	same(t, "fixed without the comparison", *p.Ends[0].Cleared.Value, 1)
	if text := b.StaysOpen[0].Reason.Text; !strings.HasPrefix(text, "whether 1.1.0 has advisories of its own is not known: ") {
		t.Errorf("the reason is %q", text)
	}
}

// Without a set the project keeps its pins without an order, and the record has the reason.
func TestNoSetKeepsThePins(t *testing.T) {
	for status, reason := range map[string]string{model.PinSetNone: "no_fix_fits", model.PinSetNotKnown: "address"} {
		p, b := besideIn(t, withSet(func(s *Source) {
			s.PinSet = &model.PinSet{Status: status, Reason: reason, Python: "11", File: "one.txt", Line: 2, LeftOut: s.PinSet.LeftOut}
		}))
		if p.NoPlan == nil || p.NoPlan.Reason != remediationplan.NoPlanPinsWithoutOrder || len(b.Pins) == 0 {
			t.Errorf("%s: %+v, pins %+v", status, p.NoPlan, b.Pins)
		}
		if b.Set.None != (status == model.PinSetNone) || b.Set.Reason.Code != reason || b.Set.At == nil || b.Set.At.Line != 2 {
			t.Errorf("%s: %+v", status, b.Set)
		}
	}
	// The evaluation can have confirmed no release, and the package stands there with the one that Audit names.
	p, b := besideIn(t, withSet(func(s *Source) {
		s.PinSet = &model.PinSet{Status: model.PinSetNone, Reason: "no_fix_fits", LeftOut: s.PinSet.LeftOut}
		s.Candidates.Groups, s.Candidates.Reasons = nil, []string{"candidate_metadata_incomplete"}
	}))
	if p.NoPlan == nil || p.NoPlan.Reason != remediationplan.NoPlanPinsWithoutOrder || len(b.PinsOpen) != 4 {
		t.Errorf("without a confirmed release: %+v, open %+v", p.NoPlan, b.PinsOpen)
	}
	// A plan of the evaluation, and a project without a search, say nothing of a set.
	if _, b := besideIn(t, pinned()); b.Set != nil {
		t.Errorf("no search: %+v", b.Set)
	}
}

// The language decides nothing: another name of it gives the same plan.
func TestASetAsksForNoLanguage(t *testing.T) {
	one, two := withSet(nil), withSet(func(s *Source) { s.Ecosystem = "python" })
	a, x := besideIn(t, one)
	b, y := besideIn(t, two)
	same(t, "the units", a.Units, b.Units)
	same(t, "the ends", a.Ends, b.Ends)
	same(t, "the set", x.Set, y.Set)
	same(t, "what stays open", x.StaysOpen, y.StaysOpen)
}

// The minimum age is the one of the run, which the search used. The evaluation has none for such a project.
func TestTheMinimumAgeOfASet(t *testing.T) {
	for name, tc := range map[string]struct {
		saved  string
		change func(*model.PinSet)
		want   string
	}{
		"a day":                     {"24h0m0s", nil, "applied 1440 true"},
		"turned off":                {"0s", nil, "not_applied 0 false"},
		"nothing saved":             {"", nil, "not_known 0 false"},
		"no set, after a search":    {"24h0m0s", func(s *model.PinSet) { s.Status, s.Reason, s.Changes = model.PinSetNone, "no_fix_fits", nil }, "applied 1440 true"},
		"no answer, after a search": {"24h0m0s", func(s *model.PinSet) { s.Status, s.Reason, s.Changes = model.PinSetNotKnown, "set_tries", nil }, "applied 1440 true"},
		"no search": {"24h0m0s", func(s *model.PinSet) {
			s.Status, s.Reason, s.Changes, s.LeftOut = model.PinSetNotKnown, "python_unknown", nil, nil
		}, "not_applied 0 false"},
	} {
		_, b := besideIn(t, withSet(func(s *Source) {
			if tc.change != nil {
				tc.change(s.PinSet)
			}
			run := &model.RunRecord{Options: &model.RunOptions{AdvisoryOptions: model.AdvisoryOptions{MinReleaseAge: tc.saved}}}
			s.SetMinAge = FoundIn(model.Findings{Scope: "all", Run: run}, model.Project{PinSet: s.PinSet}).SetMinAge
		}))
		minutes := 0
		if b.ReleaseAge.Minutes != nil {
			minutes = *b.ReleaseAge.Minutes
		}
		if got := fmt.Sprint(b.ReleaseAge.State, " ", minutes, " ", b.ReleaseAge.NewUnchecked); got != tc.want {
			t.Errorf("%s: %s, want %s", name, got, tc.want)
		}
	}
	if FoundIn(model.Findings{Scope: "all"}, model.Project{}).SetMinAge != nil {
		t.Error("a project without a search has a minimum age")
	}
}
