package plansteps

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

func shownID(id string) remediationplan.Advisory {
	return remediationplan.Advisory{ID: id, URL: orNull("https://advisories.example/" + id)}
}

// pinned is a project whose packages are pinned one by one. Audit found releases for a and b.
func pinned(libraries ...model.Library) Source {
	in := []model.Library{affected("a", "1.0.0", model.Fix{Target: "1.1.0"}, "A-1"), affected("b", "2.0.0", model.Fix{Target: "2.2.0"}, "A-2")}
	in = append(in, libraries...)
	return Source{Dir: "app", Ecosystem: "made-up", Audited: true, Affected: len(in),
		Candidates: &facts.ProjectCandidates{Status: "partial", Reasons: []string{"flat"}, Groups: []facts.CandidateGroup{
			{Package: "a", Current: "1.0.0", Target: "1.1.0"}, {Package: "b", Current: "2.0.0", Target: "2.2.0"}}},
		Found: FoundIn(model.Findings{Scope: "all"}, model.Project{Dir: "app", Ecosystem: "made-up", Libraries: in})}
}

func affected(name, version string, fix model.Fix, ids ...string) model.Library {
	l := model.Library{Name: name, Version: version, Fix: fix}
	for _, id := range ids {
		l.Advisories = append(l.Advisories, model.Advisory{IDs: []string{id, "ALSO-" + id}, URL: "https://advisories.example/" + id, Severity: "high"})
	}
	return l
}

// An affected package without an entry in pins stands in pins_open with the first reason that fits.
func TestPinsWithoutACompleteFix(t *testing.T) {
	young := []model.TooNew{{}}
	for name, tc := range map[string]struct {
		fix        model.Fix
		release    string
		advisories []remediationplan.Advisory
		reason     string
	}{
		"nothing was found":                    {model.Fix{Unresolved: []string{"A-8", "A-9"}}, "", []remediationplan.Advisory{shownID("A-8"), shownID("A-9")}, "no_fix_found"},
		"a release of another package":         {model.Fix{Package: "parent", Target: "7.0.0"}, "", []remediationplan.Advisory{shownID("A-8"), shownID("A-9")}, "no_fix_found"},
		"one advisory stays":                   {model.Fix{Package: "c", Target: "3.1.0", Unresolved: []string{"A-9"}}, "3.1.0", []remediationplan.Advisory{shownID("A-9")}, "fix_incomplete"},
		"it is named by its other ID":          {model.Fix{Target: "3.1.0", Unresolved: []string{"ALSO-A-9", "A-9"}}, "3.1.0", []remediationplan.Advisory{shownID("A-9")}, "fix_incomplete"},
		"an advisory that the finding lacks":   {model.Fix{Target: "3.1.0", Unresolved: []string{"A-7"}}, "3.1.0", []remediationplan.Advisory{{ID: "A-7"}}, "fix_incomplete"},
		"nobody confirmed the fix":             {model.Fix{Target: "3.1.0"}, "3.1.0", []remediationplan.Advisory{}, "fix_not_confirmed"},
		"too young, and nothing else":          {model.Fix{TooNew: young}, "", []remediationplan.Advisory{shownID("A-8"), shownID("A-9")}, "fix_too_young"},
		"too young, beside one that fixes one": {model.Fix{Target: "3.1.0", Unresolved: []string{"A-9"}, TooNew: young}, "3.1.0", []remediationplan.Advisory{shownID("A-9")}, "fix_too_young"},
	} {
		p, b := besideIn(t, pinned(affected("c", "3.0.0", tc.fix, "A-8", "A-9")))
		if p.NoPlan == nil || p.NoPlan.Reason != remediationplan.NoPlanPinsWithoutOrder {
			t.Fatalf("%s: no plan %+v", name, p.NoPlan)
		}
		same(t, name+", pins", b.Pins, []remediationplan.Pin{{Package: "a", Today: "1.0.0", Fixed: "1.1.0"}, {Package: "b", Today: "2.0.0", Fixed: "2.2.0"}})
		same(t, name, b.PinsOpen, []remediationplan.PinOpen{{Package: "c", Today: "3.0.0", Release: orNull(tc.release), Advisories: tc.advisories,
			Reason: remediationplan.Note{Code: tc.reason, Text: pinTexts[tc.reason]}}})
	}
	// Another version of a package that has a pin is a package of its own.
	_, b := besideIn(t, pinned(affected("a", "0.9.0", model.Fix{}, "A-1")))
	if len(b.PinsOpen) != 1 || b.PinsOpen[0].Today != "0.9.0" {
		t.Errorf("another version: %+v", b.PinsOpen)
	}
	if _, b = besideIn(t, pinned()); b.PinsOpen != nil || b.PinNeeds != nil {
		t.Errorf("every package has a release: %+v", b)
	}
	// A project with another reason, or with a plan, has neither.
	none := pinned(affected("c", "3.0.0", model.Fix{}, "A-9"))
	none.Candidates.Groups = nil
	none.RequiresMoves = []model.TargetNeeds{{Package: "a", Version: "1.0.0", Target: "1.1.0", Status: "known"}}
	if _, b = besideIn(t, none); b.PinsOpen != nil || b.PinNeeds != nil {
		t.Errorf("without single pins: %+v", b)
	}
	if _, b = besideIn(t, rowsProject()); b.PinsOpen != nil || b.PinNeeds != nil {
		t.Errorf("with a plan: %+v", b)
	}
}

// The answers for the releases are put together, and what was checked follows from them.
func TestWhatMustMoveTogether(t *testing.T) {
	const together, order = "What must move together.", "In which order they can move."
	free := func(name, version, target string) model.TargetNeeds {
		return model.TargetNeeds{Inputs: []string{"requirements.txt"}, Package: name, Version: version, Target: target, Status: model.NeedsKnown}
	}
	note := func(code string) *remediationplan.Note {
		return &remediationplan.Note{Code: code, Text: model.NeedsReasonText(code)}
	}
	entry := func(name, today, release string, moves []remediationplan.PinMove, open ...remediationplan.Note) remediationplan.PinNeeds {
		return remediationplan.PinNeeds{Package: name, Today: today, Release: release, Moves: append([]remediationplan.PinMove{}, moves...), Open: append([]remediationplan.Note{}, open...)}
	}
	a, b2 := free("a", "1.0.0", "1.1.0"), free("b", "2.0.0", "2.2.0")
	moving := a
	moving.Moves = []model.NeedsMove{{Package: "b", Range: ">=2.1", Pinned: "2.0.0"}}
	other := moving
	other.Inputs, other.Status, other.Reason = []string{"dev.txt"}, model.NeedsPartial, model.NeedsInputIncomplete
	other.Moves = append(slices.Clone(moving.Moves), model.NeedsMove{Package: "b", Range: ">=2.1", Pinned: "2.0.0", Marker: "x", Constraint: "c.txt"},
		model.NeedsMove{Package: "d", Range: "<3", Reason: model.MoveNoExactVersion}, model.NeedsMove{Package: "e", Range: "~=1", Pinned: "0.1", Reason: model.MoveConditionUnknown})
	unknown := b2
	unknown.Status, unknown.Reason = model.NeedsUnknown, "metadata_unavailable"
	undecided := a
	undecided.Status, undecided.Moves = model.NeedsPartial, []model.NeedsMove{{Package: "b", Range: ">=2.1", Pinned: "2.0.0", Reason: model.MoveConditionUnknown}}
	must := remediationplan.PinMove{Package: "b", Today: orNull("2.0.0"), Range: ">=2.1"}
	for name, tc := range map[string]struct {
		needs []model.TargetNeeds
		more  []model.Library
		want  []remediationplan.PinNeeds
		known bool
	}{
		"nobody asked":            {nil, nil, nil, false},
		"every answer is whole":   {[]model.TargetNeeds{moving, b2}, nil, []remediationplan.PinNeeds{entry("a", "1.0.0", "1.1.0", []remediationplan.PinMove{must}), entry("b", "2.0.0", "2.2.0", nil)}, true},
		"one pin has no answer":   {[]model.TargetNeeds{moving}, nil, []remediationplan.PinNeeds{entry("a", "1.0.0", "1.1.0", []remediationplan.PinMove{must})}, false},
		"one answer is not known": {[]model.TargetNeeds{a, unknown}, nil, []remediationplan.PinNeeds{entry("a", "1.0.0", "1.1.0", nil), entry("b", "2.0.0", "2.2.0", nil, *note("metadata_unavailable"))}, false},
		"one move is not decided": {[]model.TargetNeeds{undecided, b2}, nil, []remediationplan.PinNeeds{
			entry("a", "1.0.0", "1.1.0", []remediationplan.PinMove{{Package: "b", Today: orNull("2.0.0"), Range: ">=2.1", Open: note(model.MoveConditionUnknown)}}), entry("b", "2.0.0", "2.2.0", nil)}, false},
		"two input files": {[]model.TargetNeeds{moving, b2, other}, nil, []remediationplan.PinNeeds{
			entry("a", "1.0.0", "1.1.0", []remediationplan.PinMove{must, {Package: "d", Range: "<3", Open: note(model.MoveNoExactVersion)},
				{Package: "e", Today: orNull("0.1"), Range: "~=1", Open: note(model.MoveConditionUnknown)}}, *note(model.NeedsInputIncomplete)),
			entry("b", "2.0.0", "2.2.0", nil)}, false},
		"a release that fixes a part has no answer": {[]model.TargetNeeds{a, b2}, []model.Library{affected("c", "3.0.0", model.Fix{Target: "3.1.0", Unresolved: []string{"A-9"}}, "A-9")},
			[]remediationplan.PinNeeds{entry("a", "1.0.0", "1.1.0", nil), entry("b", "2.0.0", "2.2.0", nil)}, false},
		"a package without a release needs no answer": {[]model.TargetNeeds{a, b2}, []model.Library{affected("c", "3.0.0", model.Fix{}, "A-9")},
			[]remediationplan.PinNeeds{entry("a", "1.0.0", "1.1.0", nil), entry("b", "2.0.0", "2.2.0", nil)}, true},
	} {
		s := pinned(tc.more...)
		s.RequiresMoves = tc.needs
		_, b := besideIn(t, s)
		same(t, name, b.PinNeeds, tc.want)
		done, open := slices.Contains(b.Checks.Done, together), slices.Contains(b.Checks.NotDone, together)
		if done != tc.known || open == tc.known || slices.Contains(b.Checks.NotDone, order) != tc.known {
			t.Errorf("%s: checked %q, not checked %q", name, b.Checks.Done, b.Checks.NotDone)
		}
	}
}

// One version in two spellings is one pin with one answer, when the ecosystem says that they are equal.
func TestEqualVersionsAreOnePin(t *testing.T) {
	needs := func(version, target string) model.TargetNeeds {
		return model.TargetNeeds{Inputs: []string{version}, Package: "a", Version: version, Target: target, Status: model.NeedsKnown}
	}
	for name, tc := range map[string]struct {
		same              func(a, b string) bool
		fixed             string
		pins, open, needs int
		known             bool
	}{
		"equal":                       {func(a, b string) bool { return model.PythonVersionKey(a) == model.PythonVersionKey(b) }, "1.1", 1, 0, 1, true},
		"equal, with another release": {func(a, b string) bool { return model.PythonVersionKey(a) == model.PythonVersionKey(b) }, "1.2", 2, 0, 1, false},
		"not equal":                   {func(a, b string) bool { return false }, "1.1", 2, 1, 2, false},
		"nobody can say it":           {nil, "1.1", 2, 1, 2, false},
	} {
		s := pinned()
		s.SameVersion = tc.same
		s.Affected, s.Packages = 1, s.Packages[:1]
		s.Packages[0].Version = "1.0.0.0"
		s.Candidates.Groups = []facts.CandidateGroup{{Package: "a", Current: "1.0", Target: "1.1.0"}, {Package: "a", Current: "1.0.0", Target: tc.fixed}}
		s.RequiresMoves = []model.TargetNeeds{needs("1.0.0", "1.1"), needs("1.0", "1.1.0")}
		_, b := besideIn(t, s)
		if len(b.Pins) != tc.pins || len(b.PinsOpen) != tc.open || len(b.PinNeeds) != tc.needs || slices.Contains(b.Checks.Done, "What must move together.") != tc.known {
			t.Errorf("%s: pins %+v, open %+v, needs %+v, done %q", name, b.Pins, b.PinsOpen, b.PinNeeds, b.Checks.Done)
		}
	}
}

// A move can be decided for one input file and not for the other. Both answers are kept, and the order of the
// files changes nothing.
func TestOrderOfInputFilesDecidesNothing(t *testing.T) {
	answer := func(file, reason string, moves ...model.NeedsMove) model.TargetNeeds {
		return model.TargetNeeds{Inputs: []string{file}, Package: "a", Version: "1.0.0", Target: "1.1.0", Status: model.NeedsPartial, Reason: reason, Moves: moves}
	}
	decided := model.NeedsMove{Package: "b", Range: ">=2.1", Pinned: "2.0.0"}
	undecided := decided
	undecided.Reason = model.MoveConditionUnknown
	early := model.NeedsMove{Package: "aa", Range: "<3", Reason: model.MoveNoExactVersion}
	one, two := answer("one.txt", model.NeedsInputIncomplete, undecided, early), answer("two.txt", "metadata_unavailable", decided)
	var first []remediationplan.PinNeeds
	for i, order := range [][]model.TargetNeeds{{one, two}, {two, one}} {
		s := pinned()
		s.RequiresMoves = order
		_, b := besideIn(t, s)
		if i == 0 {
			first = b.PinNeeds
		}
		same(t, "the other order", b.PinNeeds, first)
	}
	if len(first) != 1 || len(first[0].Moves) != 3 || len(first[0].Open) != 2 {
		t.Fatalf("the answers are %+v", first)
	}
	if m := first[0].Moves; m[0].Package != "aa" || m[1].Open != nil || m[2].Open == nil {
		t.Errorf("the decided move does not stand before the other one: %+v", m)
	}
}
