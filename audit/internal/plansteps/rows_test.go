package plansteps

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

func TestMemberIsSplitBySide(t *testing.T) {
	split := func(change func(*project, *digest.Record)) *project {
		p := &project{}
		m := member("both", "2.3.0", "1.4.0@a", "2.1.0@b", "2.1.0@c")
		p.leave("override", "both", "1.4.0@a", "2.3.0", library("x", "^1.0.0"))
		p.leave("override", "both", "2.1.0@b", "2.3.0", library("y", "2.1.0"))
		p.leave("override", "both", "2.1.0@c", "2.3.0", library("y", "2.1.0"))
		if change != nil {
			change(p, &m)
		}
		p.set(digest.ClassOverride, m)
		return p
	}
	p := planned(t, split(nil).source())
	leaves, inside := stepOf(t, p, "pkg:app:both@1.4.0"), stepOf(t, p, "pkg:app:both@2.1.0")
	if len(p.Steps) != 2 || value(leaves.Clears) != "1" || value(inside.Clears) != "2" {
		t.Errorf("credits %s and %s", value(leaves.Clears), value(inside.Clears))
	}
	if leaves.Line != remediationplan.LineLeaves || inside.Line != remediationplan.LineInside {
		t.Errorf("lines %s and %s", leaves.Line, inside.Line)
	}
	for _, s := range []remediationplan.Step{leaves, inside} {
		if len(s.Commands) != 0 || !says(s, "commands", remediationplan.ReasonCommandCoversMore) || s.Source != "pkg:app:both" || len(s.Edits) != 1 {
			t.Errorf("%+v", s)
		}
	}
	// Only a forced version leaves its line here, so no option is there for it to stand in.
	if leaves.Place != remediationplan.PlaceCommon || p.Shape != remediationplan.ShapeOneStack {
		t.Errorf("%s in %s", leaves.Place, p.Shape)
	}

	// With a migration beside it, the two halves stand on two sides.
	both := split(nil)
	both.add(row("big", digest.ClassMajor, "2.0.0", "major"))
	p = planned(t, both.source())
	if a, b := stepOf(t, p, "pkg:app:both@1.4.0").Place, stepOf(t, p, "pkg:app:both@2.1.0").Place; a != remediationplan.PlaceOptionB || b != remediationplan.PlaceCommon {
		t.Errorf("places %s and %s", a, b)
	}

	// The credits are open when one saved ID does not lead to a version.
	for name, change := range map[string]func(*project, *digest.Record){
		"an ID without a location":          func(_ *project, m *digest.Record) { m.Clears.Refs[0] = "copy of nothing" },
		"an ID at another package's place":  func(p *project, m *digest.Record) { p.plan.Remaining[0].Copy, m.Clears.Refs[0] = "c", copyID("else") },
		"a list of IDs that was cut":        func(_ *project, m *digest.Record) { m.Clears.Refs, m.Clears.More = m.Clears.Refs[:2], 1 },
		"no command that could change more": func(_ *project, m *digest.Record) { m.Action.Commands = nil },
		"the locations as a decoded row has": func(_ *project, m *digest.Record) {
			m.EcosystemDetail["locations"] = []any{"1.4.0@a", "2.1.0@b", "2.1.0@c"}
		},
	} {
		p := planned(t, split(change).source())
		a, b := stepOf(t, p, "pkg:app:both@1.4.0"), stepOf(t, p, "pkg:app:both@2.1.0")
		want := "open open"
		if strings.HasPrefix(name, "no command") || strings.HasPrefix(name, "the locations") {
			want = "1 2"
		}
		if got := value(a.Clears) + " " + value(b.Clears); got != want {
			t.Errorf("%s: credits %s, want %s", name, got, want)
		}
		if strings.HasPrefix(name, "no command") == says(a, "commands", remediationplan.ReasonCommandCoversMore) {
			t.Errorf("%s: %+v", name, a.Open)
		}
	}

	// The order in which the needs were found makes no side.
	ordered := &project{}
	ordered.do(upgrade("a", "1.2.0", "a"), upgrade("b", "1.2.0", "b"), refresh("both", "2.0.0@a", "2.3.0", "a", "b"), refresh("both", "2.1.0@b", "2.3.0", "b", "a"))
	ordered.set(digest.ClassRefresh, member("both", "2.3.0", "2.0.0@a", "2.1.0@b"))
	ordered.add(row("a", digest.ClassBump, "1.2.0", "minor"), row("b", digest.ClassBump, "1.2.0", "minor"))
	if s := stepOf(t, planned(t, ordered.source()), "pkg:app:both"); len(s.Needs) != 2 || len(s.Edits) != 2 {
		t.Errorf("needs %v, edits %+v", s.Needs, s.Edits)
	}

	// Two versions on one side are one step with two edits, and keep the command.
	one := &project{}
	one.leave("override", "both", "2.0.0@a", "2.3.0", library("x", "2.0.0"))
	one.leave("override", "both", "2.1.0@b", "2.3.0", library("y", "2.1.0"))
	one.set(digest.ClassOverride, member("both", "2.3.0", "2.0.0@a", "2.1.0@b"))
	s := stepOf(t, planned(t, one.source()), "pkg:app:both")
	if len(s.Edits) != 2 || len(s.Moves) != 2 || len(s.Commands) != 1 || value(s.Clears) != "2" || s.Edits[0].File != "app/wanted.json" {
		t.Errorf("%+v", s)
	}

	// Only one version waits for the runtime, or needs another step.
	waits := &project{}
	waits.raise("11.0.0", "exact")
	needs := refresh("both", "2.1.0@b", "2.3.0", "r")
	needs.Prerequisite = "runtime-upgrade"
	waits.do(refresh("both", "2.0.0@a", "2.3.0", "r"), needs)
	waits.set(digest.ClassRefresh, member("both", "2.3.0", "2.0.0@a", "2.1.0@b"))
	p = planned(t, waits.source())
	if a, b := stepOf(t, p, "pkg:app:both@2.0.0"), stepOf(t, p, "pkg:app:both@2.1.0"); a.Runtime.State != remediationplan.RuntimeMet || b.Runtime.State != remediationplan.RuntimeNeeded {
		t.Errorf("%+v and %+v", a.Runtime, b.Runtime)
	}
	follows := &project{}
	follows.do(upgrade("big", "2.0.0", "r"), refresh("both", "2.0.0@a", "2.3.0", "r"), refresh("both", "2.1.0@b", "2.3.0", "other"))
	follows.set(digest.ClassRefresh, member("both", "2.3.0", "2.0.0@a", "2.1.0@b"))
	follows.add(row("big", digest.ClassMajor, "2.0.0", "major"))
	p = planned(t, follows.source())
	if a, b := stepOf(t, p, "pkg:app:both@2.0.0"), stepOf(t, p, "pkg:app:both@2.1.0"); a.Place != remediationplan.PlaceOptionB || b.Place != remediationplan.PlaceCommon {
		t.Errorf("%s and %s", a.Place, b.Place)
	}
}

func TestCutListsAreSaid(t *testing.T) {
	// The row names one of two locations.
	cutTo := func(inPlan bool) remediationplan.Step {
		p := &project{}
		p.do(upgrade("big", "2.0.0", "r"), refresh("child", "1.0.0@a", "1.2.0", "r"))
		if inPlan {
			p.do(refresh("child", "1.1.0@b", "1.2.0", "r"))
		}
		m := member("child", "1.2.0", "1.0.0@a", "1.1.0@b")
		m.EcosystemDetail = map[string]any{"locations": []string{"1.0.0@a"}, "locations_more": 1}
		p.set(digest.ClassRefresh, m)
		p.add(row("big", digest.ClassMajor, "2.0.0", "major"))
		return stepOf(t, planned(t, p.source()), "pkg:app:child")
	}
	for _, inPlan := range []bool{true, false} {
		s := cutTo(inPlan)
		if len(s.Edits) != 2 || !slices.Equal(s.Needs, []string{"dep:app/wanted.json:big"}) || says(s, "edits", remediationplan.ReasonListCut) == inPlan {
			t.Errorf("in the plan %v: needs %v, open %+v", inPlan, s.Needs, s.Open)
		}
	}

	// A refresh with an unknown location needs what a known one names, also when a known one alone needs nothing.
	p := &project{}
	p.raise("11.0.0", "exact")
	p.do(upgrade("big", "2.0.0", "r"), refresh("child", "1.0.0@a", "1.2.0", "r", "other"))
	m := member("child", "1.2.0", "1.0.0@a", "1.0.0@b")
	m.EcosystemDetail = map[string]any{"locations": []string{"1.0.0@a"}}
	p.set(digest.ClassRefresh, m)
	p.add(row("big", digest.ClassMajor, "2.0.0", "major"))
	s := stepOf(t, planned(t, p.source()), "pkg:app:child")
	if !slices.Equal(s.Needs, []string{"dep:app/wanted.json:big"}) || s.Runtime.State != remediationplan.RuntimeNotVerified || !says(s, "runtime", remediationplan.ReasonListCut) {
		t.Errorf("needs %v, runtime %+v, open %+v", s.Needs, s.Runtime, s.Open)
	}

	// What moves something else is no candidate for the cut entry: a copy that has a step of its own, or that has
	// another version than the member moves.
	p = &project{}
	own := upgrade("child", "1.2.0", "r")
	p.do(own, refresh("child", "1.0.0@a", "1.2.0", "r"), refresh("child", "1.0.0@b", "1.2.0", "r"), refresh("child", "3.0.0@c", "3.2.0", "r"))
	p.add(row("child", digest.ClassBump, "1.2.0", "minor"))
	p.set(digest.ClassRefresh, m)
	if s := stepOf(t, planned(t, p.source()), "pkg:app:child"); says(s, "edits", remediationplan.ReasonListCut) {
		t.Errorf("%+v", s.Open)
	}
	// A named location whose copy has another version in the plan is not known either.
	p = &project{}
	other := member("child", "1.2.0", "1.0.0@a", "1.1.0@b")
	p.do(refresh("child", "1.0.0@a", "1.2.0", "r"), refresh("child", "3.0.0@b", "3.2.0", "r"))
	other.EcosystemDetail = map[string]any{"locations": []string{"1.0.0@a", "3.0.0@b"}}
	p.set(digest.ClassRefresh, other)
	if s := stepOf(t, planned(t, p.source()), "pkg:app:child"); !says(s, "edits", remediationplan.ReasonListCut) {
		t.Errorf("%+v", s.Open)
	}

	// More candidates than cut entries: the plan does not say which they are.
	p = &project{}
	p.do(refresh("child", "1.0.0@a", "1.2.0", "r"), refresh("child", "1.0.0@b", "1.2.0", "r"), refresh("child", "1.0.0@c", "1.2.0", "r"))
	p.set(digest.ClassRefresh, m)
	if s := stepOf(t, planned(t, p.source()), "pkg:app:child"); !says(s, "edits", remediationplan.ReasonListCut) {
		t.Errorf("%+v", s.Open)
	}

	// A list of moves that was cut is completed from the plan too.
	for _, inPlan := range []bool{true, false} {
		p = &project{}
		p.do(refresh("child", "1.0.0@a", "1.2.0", "r"))
		if inPlan {
			p.do(refresh("child", "2.0.0@b", "2.2.0", "r"))
		}
		m = member("child", "", "1.0.0@a", "2.0.0@b")
		m.Package.Moves, m.Package.MovesMore = []digest.Move{{From: "1.0.0", To: "1.2.0", Locations: 1}}, 1
		p.set(digest.ClassRefresh, m)
		s = stepOf(t, planned(t, p.source()), "pkg:app:child")
		if len(s.Edits) != 2 || (s.Edits[1].Target == "2.2.0") != inPlan || says(s, "edits.target", remediationplan.ReasonListCut) == inPlan {
			t.Errorf("in the plan %v: %+v, open %+v", inPlan, s.Edits, s.Open)
		}
	}

	// The completed release is the one that a row shows: what the package manager selects.
	p = &project{}
	selected := refresh("child", "2.0.0@b", "2.2.0", "r")
	selected.ResolvesTo = "2.2.5"
	p.do(refresh("child", "1.0.0@a", "1.2.0", "r"), selected)
	m = member("child", "", "1.0.0@a", "2.0.0@b")
	m.Package.Moves, m.Package.MovesMore = []digest.Move{{From: "1.0.0", To: "1.2.0", Locations: 1}}, 1
	p.set(digest.ClassRefresh, m)
	if s = stepOf(t, planned(t, p.source()), "pkg:app:child"); s.Edits[1].Target != "2.2.5" {
		t.Errorf("%+v", s.Edits)
	}

	// The other declarations that a row edits.
	more := func(edges ...string) remediationplan.Step {
		p := &project{}
		a := upgrade("wide", "1.2.0", "r")
		for _, manifest := range edges {
			a.ManifestEdits = append(a.ManifestEdits, facts.Edge{To: a.Location, Manifest: manifest, Name: "wide", Range: "1.0.0"})
		}
		p.do(a)
		p.add(row("wide", digest.ClassBump, "1.2.0", "minor", func(r *digest.Record) {
			r.Action.Edits, r.Action.EditsMore = []string{"dep:app/one/wanted.json:wide"}, 1
		}))
		return stepOf(t, planned(t, p.source()), "dep:app/wanted.json:wide")
	}
	s = more("one/wanted.json", "two/wanted.json")
	if len(s.Edits) != 3 || s.Edits[2] != (remediationplan.Edit{File: "app/two/wanted.json", Value: "wide", Before: "1.0.0", Target: "1.2.0"}) || says(s, "edits", remediationplan.ReasonListCut) {
		t.Errorf("%+v, open %+v", s.Edits, s.Open)
	}
	// The declaration that the row names and that has no row of its own has no text.
	if s.Edits[1].Before != "" || !says(s, "edits.before", remediationplan.ReasonValueNotRead) {
		t.Errorf("%+v, open %+v", s.Edits[1], s.Open)
	}
	// A name can hold the sign that separates the parts of a row's ID. The edited row says its file and name itself.
	p = &project{}
	p.add(row("wide", digest.ClassBump, "1.2.0", "minor", func(r *digest.Record) { r.Action.Edits = []string{"dep:app/one/wanted.json:group:wide"} }),
		row("group:wide", digest.ClassNone, "", "", func(r *digest.Record) {
			r.ID, r.Project.Manifest, r.Clears = "dep:app/one/wanted.json:group:wide", "app/one/wanted.json", nil
		}))
	s = stepOf(t, planned(t, p.source()), "dep:app/wanted.json:wide")
	if len(s.Edits) != 2 || s.Edits[1] != (remediationplan.Edit{File: "app/one/wanted.json", Value: "group:wide", Before: "~1.0.0", Target: "1.2.0"}) {
		t.Errorf("%+v", s.Edits)
	}
	if s = more("one/wanted.json"); len(s.Edits) != 2 || !says(s, "edits", remediationplan.ReasonListCut) {
		t.Errorf("%+v, open %+v", s.Edits, s.Open)
	}

	// A row from a next step takes them from the step: of its own copy those whose range excludes the release.
	p = &project{}
	selectors := []facts.Edge{root("wide"), library("somebody", "*"), {To: "1.0.0@wide", Manifest: "admits/wanted.json", Name: "wide", Range: "^1.0.0"},
		{To: "1.0.0@parent", Manifest: "wanted.json", Name: "parent", Range: "^1.0.0"}}
	p.leave("manifest-edit", "wide", "1.0.0@wide", "1.1.0", root("wide"), facts.Edge{To: "1.0.0@lower", Manifest: "wanted.json", Name: "lower", Range: "^1.0.0"})
	p.leave("manifest-edit", "wide", "1.0.0@wide", "1.2.0", selectors...)
	p.add(row("wide", digest.ClassBump, "1.2.0", "minor", func(r *digest.Record) { r.Basis, r.Action.EditsMore = "step", 1 }))
	s = stepOf(t, planned(t, p.source()), "dep:app/wanted.json:wide")
	if len(s.Edits) != 2 || s.Edits[1].Value != "parent" || says(s, "edits", remediationplan.ReasonListCut) {
		t.Errorf("%+v, open %+v", s.Edits, s.Open)
	}
	// A row of the plan takes them from its own action, and neither from one to another release nor from a next step.
	lower, chosen := upgrade("wide", "1.1.0", "r"), upgrade("wide", "1.2.0", "r")
	lower.ManifestEdits = append(lower.ManifestEdits, facts.Edge{To: "1.0.0@lower", Manifest: "wanted.json", Name: "lower", Range: "^1.0.0"})
	p.do(lower, chosen)
	p.records[0].Basis = "plan"
	s = stepOf(t, planned(t, p.source()), "dep:app/wanted.json:wide")
	if len(s.Edits) != 1 || !says(s, "edits", remediationplan.ReasonListCut) {
		t.Errorf("%+v, open %+v", s.Edits, s.Open)
	}
}

func TestRefreshNeedsItsUpgrade(t *testing.T) {
	const big = "dep:app/wanted.json:big"
	with := func(change string, recommendations ...string) *project {
		p := &project{}
		p.do(upgrade("big", "2.0.0", "of big"), refresh("child", "1.0.0@child", "1.2.0", recommendations...))
		p.set(digest.ClassRefresh, member("child", "1.2.0", "1.0.0@child"))
		p.add(row("big", digest.ClassMajor, "2.0.0", change), row("small", digest.ClassBump, "1.0.1", "patch"))
		return p
	}
	for _, tc := range []struct {
		name            string
		recommendations []string
		needs           []string
		place           string
	}{
		{"one recommendation has no declared step", []string{"of big", "of nobody"}, nil, remediationplan.PlaceCommon},
		{"the other one first", []string{"of nobody", "of big"}, nil, remediationplan.PlaceCommon},
		{"its one recommendation has a declared step", []string{"of big"}, []string{big}, remediationplan.PlaceOptionB},
	} {
		p := planned(t, with("major", tc.recommendations...).source())
		if s := stepOf(t, p, "pkg:app:child"); !slices.Equal(s.Needs, tc.needs) && len(s.Needs)+len(tc.needs) > 0 || s.Place != tc.place {
			t.Errorf("%s: needs %v, stands in %s", tc.name, s.Needs, s.Place)
		}
	}
	// The upgrade stands before the refresh, although Audit names the refresh first.
	p := planned(t, with("major", "of big").source())
	if u := unitOf(t, p, "pkg:app:child"); !slices.Equal(u.Steps, []string{big, "pkg:app:child"}) {
		t.Errorf("steps %v", u.Steps)
	}
	// With several upgrades it needs all of them.
	two := with("major", "of big", "of other")
	two.do(upgrade("other", "2.0.0", "of other"))
	two.add(row("other", digest.ClassMajor, "2.0.0", "major"))
	if s := stepOf(t, planned(t, two.source()), "pkg:app:child"); !slices.Equal(s.Needs, []string{big, "dep:app/wanted.json:other"}) {
		t.Errorf("needs %v", s.Needs)
	}
	// The plan's actions are linked in the same way.
	s := stepOf(t, planned(t, with("major", "of big").withoutRows()), "child-refresh:1.0.0@child")
	if !slices.Equal(s.Needs, []string{"direct-upgrade:1.0.0@big"}) {
		t.Errorf("needs %v", s.Needs)
	}
	if s := stepOf(t, planned(t, with("major", "of big", "of nobody").withoutRows()), "child-refresh:1.0.0@child"); len(s.Needs) != 0 {
		t.Errorf("needs %v", s.Needs)
	}
	// Packages that move together need each other.
	joint := &project{}
	joint.add(row("a", digest.ClassBump, "1.0.1", "patch", func(r *digest.Record) { r.Action.With = []string{"dep:app/wanted.json:b"} }),
		row("b", digest.ClassMajor, "2.0.0", "major", func(r *digest.Record) { r.Action.With = []string{"dep:app/wanted.json:a"} }))
	p = planned(t, joint.source())
	if s := stepOf(t, p, "dep:app/wanted.json:a"); s.Place != remediationplan.PlaceOptionB || len(unitOf(t, p, s.ID).Steps) != 2 {
		t.Errorf("%s with %v", s.Place, unitOf(t, p, s.ID).Steps)
	}

	// Three kinds of next steps were judged with the plan in place, and say so when it leaves a line,
	// or when nobody knows whether it does: that step stands in no derived Option A either.
	for change, want := range map[string]bool{"major": true, "unknown": true, "minor": false} {
		p := with(change, "of nobody")
		p.leave("refresh", "later", "1.0.0@later", "1.1.0", library("x", "*"))
		p.leave("override", "pressed", "1.0.0@pressed", "2.0.0", library("x", "^1.0.0"))
		p.set("later-"+digest.ClassRefresh, member("later", "1.1.0", "1.0.0@later"))
		p.set(digest.ClassOverride, member("pressed", "2.0.0", "1.0.0@pressed"))
		p.add(row("declared", digest.ClassBump, "1.1.0", "minor", func(r *digest.Record) { r.Basis = "step" }))
		plan := planned(t, p.source())
		for _, id := range []string{"pkg:app:later", "pkg:app:pressed", "dep:app/wanted.json:declared"} {
			s := stepOf(t, plan, id)
			if len(s.Needs) != 0 || says(s, "clears", remediationplan.ReasonJudgedWithWholePlan) != want {
				t.Errorf("plan with a %s step: %s needs %v and says %+v", change, id, s.Needs, s.Open)
			}
		}
		for _, id := range []string{big, "pkg:app:child", "dep:app/wanted.json:small"} {
			if s := stepOf(t, plan, id); says(s, "", remediationplan.ReasonJudgedWithWholePlan) {
				t.Errorf("%s is of the plan and says %+v", id, s.Open)
			}
		}
	}
}

// The basis "step" has two origins. A row of the plan has it when its target rests on a projected
// tree with an unmet peer, and a row of a next step always has it.
func TestRowOfThePlanWithTheBasisOfAStep(t *testing.T) {
	asStep := func(r *digest.Record) { r.Basis = "step" }
	judged := func(p remediationplan.Project, id string) bool {
		return says(stepOf(t, p, id), "clears", remediationplan.ReasonJudgedWithWholePlan)
	}
	p := &project{}
	p.do(upgrade("big", "2.0.0", "r"))
	p.leave("refresh", "later", "1.0.0@later", "1.1.0", library("x", "*"))
	p.set(digest.ClassRefresh, member("later", "1.1.0", "1.0.0@later"))
	p.add(row("big", digest.ClassMajor, "2.0.0", "major", asStep))
	if plan := planned(t, p.source()); !judged(plan, "pkg:app:later") || judged(plan, "dep:app/wanted.json:big") {
		t.Errorf("one step of the plan leaves its line: %+v", plan.Steps)
	}
	p.do(upgrade("other", "2.0.0", "o"))
	p.add(row("other", digest.ClassMajor, "2.0.0", "major"))
	if plan := planned(t, p.source()); !judged(plan, "pkg:app:later") || judged(plan, "dep:app/wanted.json:big") || judged(plan, "dep:app/wanted.json:other") {
		t.Errorf("two steps of the plan leave their line: %+v", plan.Steps)
	}

	// The plan refreshes a declared dependency's own copy, and a next step moves the declaration to a higher
	// release. The row is of the next step, and the refresh does not need it.
	own := refresh("x", "1.0.0@x", "1.0.5", "of x")
	own.Selectors = []facts.Edge{root("x")}
	p.do(own)
	p.leave("manifest-edit", "x", "1.0.0@x", "3.0.0", root("x"))
	p.set("own", member("x", "1.0.5", "1.0.0@x"))
	p.add(row("x", digest.ClassMajor, "3.0.0", "major", asStep))
	plan := planned(t, p.source())
	if s := stepOf(t, plan, "pkg:app:x"); len(s.Needs) != 0 || s.Place != remediationplan.PlaceCommon || !judged(plan, "dep:app/wanted.json:x") {
		t.Errorf("needs %v in %s; %+v", s.Needs, s.Place, stepOf(t, plan, "dep:app/wanted.json:x").Open)
	}
}

// A next step that leaves its line was not in place when Audit judged the others.
func TestNextStepsAreJudgedOnThePlanAlone(t *testing.T) {
	p := &project{}
	p.leave("refresh", "later", "1.0.0@later", "1.1.0", library("x", "*"))
	p.set(digest.ClassRefresh, member("later", "1.1.0", "1.0.0@later"))
	p.add(row("declared", digest.ClassMajor, "2.0.0", "major", func(r *digest.Record) { r.Basis = "step" }))
	plan := planned(t, p.source())
	for _, s := range plan.Steps {
		if says(s, "", remediationplan.ReasonJudgedWithWholePlan) {
			t.Errorf("%s says %+v", s.ID, s.Open)
		}
	}
}

// A parent set is on no real plan. Its members are refreshes like the others.
func TestParentSetIsARefresh(t *testing.T) {
	p := &project{}
	p.do(refresh("parent", "1.0.0@parent", "1.4.0", "r"))
	p.set(digest.ClassParent, member("parent", "1.4.0", "1.0.0@parent"))
	s := stepOf(t, planned(t, p.source()), "pkg:app:parent")
	if s.Kind != remediationplan.KindRefresh || s.Forced != remediationplan.ForcedNo || s.Edits[0].File != "app/installed.lock" || value(s.Clears) != "1" {
		t.Errorf("%+v", s)
	}
}
