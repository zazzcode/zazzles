package plansteps

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

func isForced(s remediationplan.Step) bool { return s.Forced == remediationplan.ForcedYes }

// Every forced version of the samples names the libraries that ask for another one. The ranges are read a
// second time from the saved next steps, and each entry must be one of them that keeps the release out.
func TestSamplesNameWhoAsks(t *testing.T) {
	steps, entries, most := 0, 0, 0
	for _, name := range sampleNames {
		for _, s := range sample(t, name) {
			p := recordOf(t, s).Projects[0]
			asked := (&shown{Source: s, plan: p}).askedBy()
			entries += len(asked)
			for _, step := range p.Steps {
				own := slices.DeleteFunc(slices.Clone(asked), func(a remediationplan.AskedBy) bool { return a.Place != step.Place || a.Step != step.ID })
				if most = max(most, len(own)); isForced(step) {
					steps++
				}
				if isForced(step) != (len(own) > 0) {
					t.Errorf("%s, %s: forced %s, asked by %+v", name, step.ID, step.Forced, own)
				}
				for _, a := range own {
					saved := false
					for _, left := range s.Candidates.Plan.Remaining {
						saved = saved || left.Name == step.Name && slices.ContainsFunc(left.Selectors, func(e facts.Edge) bool {
							matches, read := s.Ranges(step.Edits[0].Target, a.Range)
							return e.From != "" && facts.PackageAt(e.From) == a.Library && e.Range == a.Range && read && !matches
						})
					}
					if !saved {
						t.Errorf("%s, %s: no saved range that keeps the release out is %+v", name, step.ID, a)
					}
				}
			}
		}
	}
	if steps != 39 || entries != 59 || most != 5 {
		t.Errorf("%d forced versions with %d entries, at most %d for one; want 39, 59 and 5", steps, entries, most)
	}
}

func TestWhoAsksForAnotherVersion(t *testing.T) {
	type asks struct{ library, wants string }
	for name, tc := range map[string]struct {
		selectors []facts.Edge
		copies    []facts.Copy
		forced    string
		want      []asks
	}{
		"one library": {[]facts.Edge{library("node_modules/old", "^1.0.0")}, nil, remediationplan.ForcedYes, []asks{{"old", "^1.0.0"}}},
		"one of two accepts the release": {[]facts.Edge{library("wide@3.0.0", ">=1.0.0"), library("old@2.0.0", "~1.0.0")}, nil, remediationplan.ForcedYes,
			[]asks{{"old", "~1.0.0"}}},
		"two copies of one library with one range": {[]facts.Edge{library("old@2.0.0", "^1.0.0"), library("old@3.0.0", "^1.0.0")}, nil, remediationplan.ForcedYes,
			[]asks{{"old", "^1.0.0"}}},
		"two copies of one library with two ranges": {[]facts.Edge{library("old@2.0.0", "^1.0.0"), library("old@3.0.0", "1.0.0")}, nil, remediationplan.ForcedYes,
			[]asks{{"old", "^1.0.0"}, {"old", "1.0.0"}}},
		"an alias": {[]facts.Edge{{From: "@scope/old@2.0.0(peer@1.0.0)", Name: "other", Range: "npm:x@^1.0.0"}}, nil, remediationplan.ForcedYes,
			[]asks{{"@scope/old", "^1.0.0"}}},
		"a range that nobody can read beside one": {[]facts.Edge{library("strange", "latest or so"), library("old", "^1.0.0")}, nil, remediationplan.ForcedYes,
			[]asks{{"old", "^1.0.0"}}},
		"only a range that nobody can read":  {[]facts.Edge{library("strange", "latest or so")}, nil, remediationplan.ForcedNotKnown, nil},
		"only the project's own declaration": {[]facts.Edge{{Manifest: "wanted.json", Range: "^1.0.0"}}, nil, remediationplan.ForcedNotKnown, nil},
		"a saved copy says its name": {[]facts.Edge{library("place 7", "^1.0.0")}, []facts.Copy{{Location: "place 8", Name: "wrong"}, {Location: "place 7", Name: "right"}},
			remediationplan.ForcedYes, []asks{{"right", "^1.0.0"}}},
	} {
		p := &project{}
		p.leave("override", "x", "1.0.0@x", "2.0.0", tc.selectors...)
		p.set(digest.ClassOverride, member("x", "2.0.0", "1.0.0@x"))
		p.add(row("plain", digest.ClassBump, "1.0.1", "patch"))
		s := p.source()
		s.Affected = 2
		s.Copies = append([]facts.Copy{installedCopy("x", "1.0.0", "affected", true), installedCopy("plain", "1.0.0", "affected", true)}, tc.copies...)
		// The credits by severity must add up for the values to stand beside the plan.
		s.Packages = []FoundPackage{found("x", "1.0.0", "high", "A-1"), found("plain", "1.0.0", "high", "A-2")}
		for i := range s.Records {
			if r := &s.Records[i]; r.Order != nil {
				r.Clears.ByBand = map[string]int{"high": 1}
			}
		}
		built, b := besideIn(t, s)
		step := stepOf(t, built, "pkg:app:x")
		if step.Forced != tc.forced {
			t.Errorf("%s: forced %s, want %s", name, step.Forced, tc.forced)
		}
		var want []remediationplan.AskedBy
		for _, a := range tc.want {
			want = append(want, remediationplan.AskedBy{Place: step.Place, Step: "pkg:app:x", Library: a.library, Range: a.wants})
		}
		same(t, name, b.AskedBy, want)
	}
}

// A member that is split into two steps gives each of them the libraries of its own copies.
func TestWhoAsksIsThatOfTheStep(t *testing.T) {
	p := &project{}
	p.leave("override", "x", "1.0.0@x", "3.0.0", library("one", "^1.0.0"))
	p.leave("override", "x", "2.9.0@x", "3.0.0", library("two", "^2.0.0"))
	p.set(digest.ClassOverride, func() digest.Record {
		m := member("x", "", "1.0.0@x", "2.9.0@x")
		m.Package.Moves = []digest.Move{{From: "1.0.0", To: "3.0.0"}, {From: "2.9.0", To: "2.9.1"}}
		return m
	}())
	p.plan.Remaining[1].NextSteps[0].Target = "2.9.1"
	p.plan.Remaining[1].NextSteps[0].Selectors[0].Range = "2.9.0"
	s := p.source()
	built := planned(t, s)
	got := (&shown{Source: s, plan: built}).askedBy()
	var want []remediationplan.AskedBy
	for _, step := range built.Steps {
		library, wants := "one", "^1.0.0"
		if step.Moves[0].From == "2.9.0" {
			library, wants = "two", "2.9.0"
		}
		want = append(want, remediationplan.AskedBy{Place: step.Place, Step: step.ID, Library: library, Range: wants})
	}
	if len(want) != 2 {
		t.Fatalf("%d steps", len(want))
	}
	same(t, "of each step", got, want)
}

// What a member of the workspace asks for is a declaration of the project. The saved copies name the members, and
// a location can say it itself. The step stays a forced one.
func TestMemberIsNoLibraryThatAsks(t *testing.T) {
	reached := []facts.Copy{{Location: "1.0.0@x", Name: "x", Members: []facts.MemberReach{{Dir: "."}, {Dir: "packages/app"}}}}
	for name, tc := range map[string]struct {
		from   string
		copies []facts.Copy
		want   []string
	}{
		"a folder that is a member":        {"packages/app", reached, []string{"old"}},
		"a location that says it":          {"importer:packages/app", nil, []string{"old"}},
		"another folder":                   {"packages/apple", reached, []string{"old", "packages/apple"}},
		"nothing saved says what it is":    {"packages/app", nil, []string{"old", "packages/app"}},
		"an installed package of the name": {"node_modules/packages/app", reached, []string{"old", "packages/app"}},
	} {
		p := &project{}
		p.leave("override", "x", "1.0.0@x", "2.0.0", library("old@1.0.0", "1.0.0"), library(tc.from, "^1.0.0"))
		p.set(digest.ClassOverride, member("x", "2.0.0", "1.0.0@x"))
		s := p.source()
		s.Copies = tc.copies
		built := planned(t, s)
		var got []string
		for _, a := range (&shown{Source: s, plan: built}).askedBy() {
			got = append(got, a.Library)
		}
		same(t, name, got, tc.want)
		if !isForced(stepOf(t, built, "pkg:app:x")) {
			t.Errorf("%s: the step is no longer a forced one", name)
		}
	}
}

// Two copies of one version go to two releases. A library that accepts the release of its own copy is not named,
// and the step is a forced one with or without a name.
func TestLibraryThatAcceptsItsOwnReleaseIsNotNamed(t *testing.T) {
	const other = "1.0.0@x(peer@2.0.0)"
	for name, tc := range map[string]struct {
		second []facts.Edge
		want   []string
	}{
		"beside one that refuses": {[]facts.Edge{library("refuses", "~1.0.0")}, []string{"refuses"}},
		"no name is left":         {nil, nil},
	} {
		p := &project{}
		p.leave("override", "x", "1.0.0@x", "1.5.0", library("accepts", "^1.0.0"))
		p.leave("override", "x", other, "3.0.0", tc.second...)
		m := member("x", "", "1.0.0@x", other)
		m.Package.From, m.Package.Moves = []string{"1.0.0"}, []digest.Move{{From: "1.0.0", To: "1.5.0"}, {From: "1.0.0", To: "3.0.0"}}
		p.set(digest.ClassOverride, m)
		s := p.source()
		built := planned(t, s)
		var got []string
		for _, a := range (&shown{Source: s, plan: built}).askedBy() {
			got = append(got, a.Library)
		}
		same(t, name, got, tc.want)
		doubted := func(o remediationplan.Open) bool { return o.About == aboutForced }
		if step := stepOf(t, built, "pkg:app:x"); !isForced(step) || len(step.Edits) != 2 || len(step.Moves) != 2 || slices.ContainsFunc(step.Open, doubted) {
			t.Errorf("%s: the step is %+v", name, step)
		}
	}
}
