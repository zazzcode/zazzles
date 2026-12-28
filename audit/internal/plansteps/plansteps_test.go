package plansteps

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// project makes the rows, the plan and the next steps of a made-up project, so that a test says
// only what it is about. The credits of the sets and the copy IDs follow from the members.
type project struct {
	records   []digest.Record
	plan      facts.ConsolidatedPlan
	runtime   *facts.RuntimeBaseline
	locations int
}

func copyID(location string) string { return "copy of " + location }

func ids(locations ...string) []string {
	var out []string
	for _, l := range locations {
		out = append(out, copyID(l))
	}
	return out
}

// row is a declared dependency that moves from 1.0.0. What it clears is one copy.
func row(name, class, target, change string, edit ...func(*digest.Record)) digest.Record {
	r := digest.Record{Kind: digest.KindDependency, ID: "dep:app/wanted.json:" + name, Name: name, Declared: "~1.0.0", Installed: "1.0.0",
		Project: digest.ProjectRef{Dir: "app", Manifest: "app/wanted.json"}, Basis: "plan",
		Action: &digest.Action{Class: class, Target: target, Change: change, Commands: []string{"get " + name}},
		Clears: &digest.Cleared{Copies: 1, Refs: ids(name)}}
	if target != "" {
		r.Target = &digest.Target{Version: target, RuntimeStatus: "met_by_current"}
	}
	for _, e := range edit {
		e(&r)
	}
	return r
}

// member moves the versions that stand before the @ of each location, such as 1.0.0@a, to one release.
func member(name, to string, locations ...string) digest.Record {
	r := digest.Record{Kind: digest.KindPackage, ID: "pkg:app:" + name, Basis: "plan",
		Action:  &digest.Action{Target: to, Change: "minor", Commands: []string{"refresh " + name}},
		Clears:  &digest.Cleared{Copies: len(locations), Refs: ids(locations...)},
		Package: &digest.PackageMove{Name: name, To: to, Locations: len(locations)}}
	for _, l := range locations {
		if from := versionAt(l); !slices.Contains(r.Package.From, from) {
			r.Package.From = append(r.Package.From, from)
		}
	}
	r.EcosystemDetail = map[string]any{"locations": locations}
	return r
}

func versionAt(location string) string {
	version, _, _ := strings.Cut(location, "@")
	return version
}

func (p *project) add(records ...digest.Record) {
	for _, r := range records {
		if r.Kind == digest.KindDependency {
			r.Order = new(int)
			*r.Order = len(p.records) + 1
		}
		p.records = append(p.records, r)
	}
}

// set adds a set with its members.
func (p *project) set(class string, members ...digest.Record) {
	id := "set:app:" + class
	total := digest.Cleared{}
	for i := range members {
		members[i].Package.SetID = id
		members[i].Action.Class = class
		total.Copies += members[i].Clears.Copies
	}
	total.More = total.Copies
	order := len(p.records) + 1
	p.records = append(p.records, digest.Record{Kind: digest.KindSet, ID: id, Order: &order, Clears: &total,
		Action: &digest.Action{Class: class}, Set: &digest.SetInfo{Packages: len(members)}})
	p.records = append(p.records, members...)
}

func root(name string) facts.Edge {
	return facts.Edge{To: "1.0.0@" + name, Manifest: "wanted.json", Name: name, Range: "~1.0.0"}
}

func library(from, rng string) facts.Edge { return facts.Edge{From: from, Range: rng} }

// upgrade is the plan action of a row, and refresh that of a member's location.
func upgrade(name, to string, recommendations ...string) facts.PlanAction {
	return facts.PlanAction{Recommendations: recommendations, RecommendationAction: facts.RecommendationAction{Action: "direct-upgrade",
		Package: name, Location: "1.0.0@" + name, Current: "1.0.0", Target: to, Declaration: "~1.0.0", ManifestEdit: true,
		Selectors: []facts.Edge{root(name)}, ManifestEdits: []facts.Edge{root(name)}}}
}

func refresh(name, location, to string, recommendations ...string) facts.PlanAction {
	return facts.PlanAction{Recommendations: recommendations, RecommendationAction: facts.RecommendationAction{Action: "child-refresh",
		Package: name, Location: location, Current: versionAt(location), Target: to, ChangeSize: "minor",
		Selectors: []facts.Edge{library("somebody", "*")}}}
}

// do adds actions to the plan, which covers the copies at their locations.
func (p *project) do(actions ...facts.PlanAction) {
	for _, a := range actions {
		p.plan.Actions = append(p.plan.Actions, a)
		if !slices.Contains(p.plan.Covered, a.Location) {
			p.plan.Covered = append(p.plan.Covered, a.Location)
			p.plan.CoveredCopies = append(p.plan.CoveredCopies, copyID(a.Location))
		}
	}
}

// leave adds a copy that the plan leaves open, with a next step.
func (p *project) leave(action, name, location, to string, selectors ...facts.Edge) {
	p.plan.Remaining = append(p.plan.Remaining, facts.RecommendationCopy{Location: location, Copy: copyID(location), Name: name,
		Version: versionAt(location), Selectors: selectors, NextSteps: []facts.RecommendationStep{{Action: action, Package: name,
			Location: location, Current: versionAt(location), Target: to, Selectors: selectors}}})
}

// raise adds the change of the runtime to the plan, with its row.
func (p *project) raise(current, basis string) {
	p.runtime = &facts.RuntimeBaseline{Runtime: "engine", Current: current, CurrentBasis: basis, CurrentStatus: "eol", Recommended: "17.x"}
	p.plan.Actions = append(p.plan.Actions, facts.PlanAction{RecommendationAction: facts.RecommendationAction{Action: "runtime-upgrade",
		Package: "engine", Current: current, Target: "17.x"}})
	order := len(p.records) + 1
	p.records = append(p.records, digest.Record{Kind: digest.KindRuntime, ID: "rt:app:engine", Order: &order, Clears: &digest.Cleared{},
		Action: &digest.Action{Target: "17.x"}})
}

// source gives the project with the typed facts of an ecosystem whose versions state lines.
func (p *project) source() Source {
	s := Source{Dir: "app", Ecosystem: "made-up", Manifest: "app/wanted.json", Lockfile: "app/installed.lock", Audited: true,
		CopiesComputed: true, Affected: 40, Records: p.records,
		Candidates: &facts.ProjectCandidates{Status: "computed", Plan: &p.plan, Runtime: p.runtime}}
	return ofEcosystem(s, "npm")
}

// withoutRows gives the project as one whose copies are not known.
func (p *project) withoutRows() Source {
	s := p.source()
	s.CopiesComputed, s.Records = false, nil
	return s
}

func planned(t *testing.T, s Source) remediationplan.Project {
	t.Helper()
	p := recordOf(t, s).Projects[0]
	if p.NoPlan != nil {
		t.Fatalf("no plan: %+v", *p.NoPlan)
	}
	return p
}

func stepOf(t *testing.T, p remediationplan.Project, id string) remediationplan.Step {
	t.Helper()
	var known []string
	for _, s := range p.Steps {
		if s.ID == id {
			return s
		}
		known = append(known, s.ID)
	}
	t.Fatalf("no step %s in %v", id, known)
	return remediationplan.Step{}
}

func unitOf(t *testing.T, p remediationplan.Project, step string) remediationplan.Unit {
	t.Helper()
	for _, u := range p.Units {
		if slices.Contains(u.Steps, step) {
			return u
		}
	}
	t.Fatalf("no unit holds %s", step)
	return remediationplan.Unit{}
}

// says reports whether a step has an open entry with a reason, about a field when one is given.
func says(s remediationplan.Step, about, reason string) bool {
	return slices.ContainsFunc(s.Open, func(o remediationplan.Open) bool { return (about == "" || o.About == about) && o.Reason == reason })
}

func value(c remediationplan.Count) string {
	if c.Value == nil {
		return "open"
	}
	return fmt.Sprint(*c.Value)
}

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
	if s = more("one/wanted.json"); len(s.Edits) != 2 || !says(s, "edits", remediationplan.ReasonListCut) {
		t.Errorf("%+v, open %+v", s.Edits, s.Open)
	}

	// A row from a next step takes them from the step: of its own copy those whose range excludes the release.
	p = &project{}
	selectors := []facts.Edge{root("wide"), {To: "1.0.0@wide", Manifest: "admits/wanted.json", Name: "wide", Range: "^1.0.0"},
		{To: "1.0.0@parent", Manifest: "wanted.json", Name: "parent", Range: "^1.0.0"}}
	p.leave("manifest-edit", "wide", "1.0.0@wide", "1.2.0", selectors...)
	p.add(row("wide", digest.ClassBump, "1.2.0", "minor", func(r *digest.Record) { r.Basis, r.Action.EditsMore = "step", 1 }))
	s = stepOf(t, planned(t, p.source()), "dep:app/wanted.json:wide")
	if len(s.Edits) != 2 || s.Edits[1].Value != "parent" || says(s, "edits", remediationplan.ReasonListCut) {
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

	// Three kinds of next steps were judged with the plan in place, and say so when it leaves a line.
	for change, want := range map[string]bool{"major": true, "minor": false} {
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

func TestLineOfAStep(t *testing.T) {
	const leaves, inside, open, none = remediationplan.LineLeaves, remediationplan.LineInside, remediationplan.LineNotStated, remediationplan.LineNoValue
	declared := func(from, change string) *project {
		p := &project{}
		p.add(row("x", digest.ClassBump, "9.0.0", change, func(r *digest.Record) { r.Installed = from }))
		return p
	}
	// A declared dependency's own copy that a refresh moves, or a child's.
	refreshed := func(own bool, to, change string) *project {
		p := &project{}
		a := refresh("x", "1.0.0@x", to, "r")
		a.ChangeSize = change
		if own {
			a.Selectors = append(a.Selectors, facts.Edge{To: a.Location, Manifest: "wanted.json", Name: "x", Range: ">=1"})
		}
		p.do(a)
		m := member("x", to, "1.0.0@x")
		m.Action.Change = change
		p.set(digest.ClassRefresh, m)
		return p
	}
	pressed := func(to string, locations ...string) *project {
		p := &project{}
		for _, l := range locations {
			p.leave("override", "x", l, to, library("y", versionAt(l)))
		}
		m := member("x", to, locations...)
		m.Action.Change = "major"
		p.set(digest.ClassOverride, m)
		return p
	}
	removed := &project{}
	removed.add(row("x", digest.ClassRemove, "", ""))
	for _, tc := range []struct {
		name      string
		p         *project
		id        string
		line      string
		noLines   string // the line where versions state none
		move      string
		noVersion bool
	}{
		{name: "major", p: declared("1.0.0", "major"), line: leaves, move: leaves},
		{name: "minor", p: declared("1.0.0", "minor"), line: inside, move: inside},
		{name: "minor below 1.0", p: declared("0.79.0", "minor"), line: leaves, move: leaves},
		{name: "minor below 1.0 with a v", p: declared("v0.79.0", "minor"), line: leaves, move: leaves},
		{name: "patch below 1.0", p: declared("0.79.0", "patch"), line: inside, move: inside},
		{name: "a fourth number", p: declared("1.0.0", "revision"), line: inside, move: inside},
		{name: "size not known", p: declared("1.0.0", "unknown"), line: open, move: open},
		{name: "size not saved", p: declared("1.0.0", ""), line: open, move: open},
		{name: "own copy, no manifest changes", p: refreshed(true, "3.0.0", "major"), id: "pkg:app:x", line: leaves, move: leaves},
		{name: "own copy inside", p: refreshed(true, "1.2.0", "minor"), id: "pkg:app:x", line: inside, move: inside},
		{name: "a child", p: refreshed(false, "3.0.0", "major"), id: "pkg:app:x", line: none, noLines: none, move: leaves},
		{name: "a forced version", p: pressed("3.0.0", "1.0.0@x"), id: "pkg:app:x", line: leaves, move: leaves},
		{name: "a forced version, measured for each pair", p: pressed("2.3.0", "2.0.0@x", "2.1.0@y"), id: "pkg:app:x", line: inside, move: inside},
		{name: "no scheme to measure with", p: pressed("2.3.0", "2.0.0@x", "2.1.0@y"), id: "pkg:app:x", line: open, move: open, noVersion: true},
		{name: "a removal", p: removed, line: none, noLines: none},
	} {
		if tc.id == "" {
			tc.id = "dep:app/wanted.json:x"
		}
		source := tc.p.source()
		if tc.noVersion {
			source.Versions = nil
		}
		s := stepOf(t, planned(t, source), tc.id)
		if s.Line != tc.line || says(s, "line", remediationplan.ReasonLineNotStated) != (tc.line == open) {
			t.Errorf("%s: line %s, want %s, open %+v", tc.name, s.Line, tc.line, s.Open)
		}
		if tc.move != "" && s.Moves[0].Line != tc.move {
			t.Errorf("%s: move %+v, want %s", tc.name, s.Moves[0], tc.move)
		}
		source.VersionsStateLines = false
		want := tc.noLines
		if want == "" {
			want = open
		}
		if s := stepOf(t, planned(t, source), tc.id); s.Line != want || says(s, "line", remediationplan.ReasonLineNotStated) {
			t.Errorf("%s, where versions state no line: %s, want %s, open %+v", tc.name, s.Line, want, s.Open)
		}
	}

	// The actions of a plan without rows follow the same table.
	p := &project{}
	own, child := upgrade("own", "2.0.0", "r"), refresh("child", "1.0.0@child", "3.0.0", "r")
	own.ChangeSize, child.ChangeSize = "major", "major"
	own.ManifestEdit, own.ManifestEdits = false, nil
	p.do(own, child)
	plan := planned(t, p.withoutRows())
	if s := stepOf(t, plan, "direct-upgrade:1.0.0@own"); s.Line != leaves || s.Kind != remediationplan.KindRefresh || s.Edits[0].File != "app/installed.lock" {
		t.Errorf("%+v", s)
	}
	if s := stepOf(t, plan, "child-refresh:1.0.0@child"); s.Line != none || s.Moves[0].Line != leaves || s.Place != remediationplan.PlaceOptionB {
		t.Errorf("%+v", s)
	}
}

func TestRuntimeOfAStep(t *testing.T) {
	const met, needed, open = remediationplan.RuntimeMet, remediationplan.RuntimeNeeded, remediationplan.RuntimeNotVerified
	check := func(name string, s remediationplan.Step, state, reason string) {
		t.Helper()
		if s.Runtime.State != state || (s.Runtime.Runtime == "engine") != (state == needed) {
			t.Errorf("%s: %+v, want %s", name, s.Runtime, state)
		}
		for _, r := range []string{remediationplan.ReasonRuntimeNotStated, remediationplan.ReasonRuntimeRequirementUnknown,
			remediationplan.ReasonRuntimeRequirementNotSaved, remediationplan.ReasonRuntimeAboveTarget} {
			if says(s, "runtime", r) != (r == reason) {
				t.Errorf("%s: open %+v, want %q", name, s.Open, reason)
			}
		}
	}
	// A declared row. Its action always says that the release waits, so the row is asked first.
	for _, tc := range []struct{ status, current, basis, state, reason string }{
		{"met_by_current", "11.0.0", "exact", met, ""},
		{"needs_recommended", "11.0.0", "floor", needed, ""},
		{"needs_recommended", "", "", open, remediationplan.ReasonRuntimeNotStated},
		{"needs_recommended", "11.0.0", "unbound", open, remediationplan.ReasonRuntimeNotStated},
		{"exceeds_recommended", "11.0.0", "exact", open, remediationplan.ReasonRuntimeAboveTarget},
		{"unknown", "11.0.0", "exact", open, remediationplan.ReasonRuntimeRequirementUnknown},
	} {
		p := &project{}
		p.raise(tc.current, tc.basis)
		a := upgrade("x", "1.2.0", "r")
		a.Prerequisite = "runtime-upgrade"
		p.do(a)
		p.add(row("x", digest.ClassBump, "1.2.0", "minor", func(r *digest.Record) {
			r.Target.RuntimeStatus, r.Target.Runtime = tc.status, map[string]string{"engine": ">=12", "other": "3"}
		}))
		plan := planned(t, p.source())
		s := stepOf(t, plan, "dep:app/wanted.json:x")
		check("row with "+tc.status+" on "+tc.current+" "+tc.basis, s, tc.state, tc.reason)
		if s.Runtime.Requires != ">=12" || says(s, "runtime.requires", remediationplan.ReasonRuntimeRequirementNotSaved) {
			t.Errorf("requires %q, open %+v", s.Runtime.Requires, s.Open)
		}
		r := plan.Runtimes[0]
		if line := map[string]string{"11.0.0": "11.x"}[tc.current]; r.Line != line || r.TargetLine != "17.x" || r.LineStatus != remediationplan.StatusEOL ||
			r.Change != remediationplan.ChangeRaise || r.Source != "rt:app:engine" || r.PublisherStatus != remediationplan.StatusUnknown {
			t.Errorf("%+v", r)
		}
	}
	// An action, as a member of a set and as a step of its own.
	for _, tc := range []struct {
		name, prerequisite, why string
		raise                   bool
		state, reason           string
	}{
		{"no runtime action", "runtime-upgrade", "", false, met, ""},
		{"no prerequisite", "", "", true, met, ""},
		{"a prerequisite", "runtime-upgrade", "", true, needed, ""},
		{"the runtime is not known", "runtime-upgrade", "current_runtime_unknown", true, open, remediationplan.ReasonRuntimeNotStated},
		{"the requirement is not known", "runtime-upgrade", "release_requirement_unknown", true, open, remediationplan.ReasonRuntimeRequirementUnknown},
	} {
		p := &project{}
		if tc.raise {
			p.raise("11.0.0", "exact")
		}
		a := refresh("x", "1.0.0@x", "1.2.0", "r")
		a.Prerequisite, a.PrerequisiteReason = tc.prerequisite, tc.why
		p.do(a)
		p.set(digest.ClassRefresh, member("x", "1.2.0", "1.0.0@x"))
		for _, s := range []remediationplan.Step{stepOf(t, planned(t, p.source()), "pkg:app:x"),
			stepOf(t, planned(t, p.withoutRows()), "child-refresh:1.0.0@x")} {
			check(tc.name+", "+s.ID, s, tc.state, tc.reason)
			if says(s, "runtime.requires", remediationplan.ReasonRuntimeRequirementNotSaved) != (tc.state == needed) {
				t.Errorf("%s: open %+v", tc.name, s.Open)
			}
		}
	}
	// A next step that is a refresh or a forced version.
	for _, raise := range []bool{true, false} {
		for class, action := range map[string]string{digest.ClassRefresh: "refresh", digest.ClassOverride: "override"} {
			p := &project{}
			state, reason := met, ""
			if raise {
				p.raise("11.0.0", "exact")
				state, reason = open, remediationplan.ReasonRuntimeRequirementNotSaved
			}
			p.leave(action, "x", "1.0.0@x", "1.2.0", library("y", "1.0.0"))
			p.set(class, member("x", "1.2.0", "1.0.0@x"))
			check("next step "+action, stepOf(t, planned(t, p.source()), "pkg:app:x"), state, reason)
		}
	}
	// A package that a step moves on the side can wait for the runtime, and the step then does.
	p := &project{}
	p.raise("11.0.0", "exact")
	side := refresh("side", "1.0.0@side", "1.2.0", "r")
	side.Prerequisite = "runtime-upgrade"
	p.do(upgrade("x", "1.2.0", "r"), side)
	p.add(row("x", digest.ClassBump, "1.2.0", "minor"))
	check("a move that waits", stepOf(t, planned(t, p.source()), "dep:app/wanted.json:x"), needed, "")
}

func TestNoPlanReasons(t *testing.T) {
	// The first project has every reason at once. Each case takes away the reason before it.
	p := &project{}
	p.add(row("gone", digest.ClassRemove, "", ""))
	p.do(upgrade("x", "1.2.0", "r"))
	s := p.source()
	s.Audited, s.Affected, s.Limit = false, 0, "digest_unbalanced"
	s.Candidates.Status, s.Candidates.Reasons = "unsupported", []string{"ecosystem"}
	s.Candidates.Groups = []facts.CandidateGroup{{ID: "g"}}
	candidates := s.Candidates
	want := func(reason, look string) {
		t.Helper()
		got := recordOf(t, s).Projects[0]
		if got.NoPlan == nil || got.NoPlan.Reason != reason || !strings.Contains(got.NoPlan.Look, look) || len(got.Steps) != 0 || got.Shape != remediationplan.ShapeNone {
			t.Errorf("%+v with %d steps, want %s and a look with %q", got.NoPlan, len(got.Steps), reason, look)
		}
	}
	s.Candidates = nil
	want(remediationplan.NoPlanProjectNotAudited, "app")
	s.Audited = true
	want(remediationplan.NoPlanNothingAffected, "app")
	s.Affected = 3
	want(remediationplan.NoPlanRecommendationsNotComputed, "dep:app/wanted.json:gone")
	s.Candidates = candidates
	want(remediationplan.NoPlanEvaluationUnsupported, "candidates of project app: ecosystem")
	s.Candidates.Status = "partial"
	want(remediationplan.NoPlanDigestUnbalanced, "digest_unbalanced")
	// The limit is about the rows. A project that has none keeps its plan.
	other := s
	other.CopiesComputed, other.Records = false, nil
	if plan := planned(t, other); plan.Source != remediationplan.SourcePlanActions {
		t.Errorf("source %s", plan.Source)
	}
	s.Limit, s.Records, s.Candidates.Plan = "", nil, nil
	want(remediationplan.NoPlanPinsWithoutOrder, "groups")
	s.Candidates.Groups = nil
	want(remediationplan.NoPlanEvidenceIncomplete, "reasons of project app: ecosystem")
	s.Candidates.Status, s.Candidates.Reasons = "computed", nil
	want(remediationplan.NoPlanNoStepFound, "app")
}

func TestNothingIsLost(t *testing.T) {
	good := func() *project {
		p := &project{}
		p.raise("11.0.0", "exact")
		p.do(upgrade("big", "2.0.0", "r"), refresh("child", "1.0.0@child", "1.2.0", "s"), refresh("side", "1.0.0@side", "1.2.0", "r"))
		p.set(digest.ClassRefresh, member("child", "1.2.0", "1.0.0@child"))
		p.add(row("big", digest.ClassMajor, "2.0.0", "major"), row("told", digest.ClassNone, "", ""))
		told := &p.records[len(p.records)-1]
		told.Clears = &digest.Cleared{}
		return p
	}
	record := func(p *project, id string) *digest.Record {
		return &p.records[slices.IndexFunc(p.records, func(r digest.Record) bool { return r.ID == id })]
	}
	plan := planned(t, good().source())
	if len(plan.Steps) != 2 || value(plan.Ends[0].Cleared) != "2" {
		t.Errorf("%d steps clear %s", len(plan.Steps), value(plan.Ends[0].Cleared))
	}
	if s := stepOf(t, plan, "dep:app/wanted.json:big"); len(s.Moves) != 2 || s.Moves[1].Name != "side" {
		t.Errorf("moves %+v", s.Moves)
	}
	for name, tc := range map[string]struct {
		change func(*project)
		look   string
	}{
		"the credit of a row":    {func(p *project) { record(p, "dep:app/wanted.json:big").Clears.Copies++ }, "dep:app/wanted.json:big"},
		"the credit of a member": {func(p *project) { record(p, "pkg:app:child").Clears.Copies++ }, "pkg:app:child"},
		"the credit of a set": {func(p *project) {
			c := record(p, "set:app:refresh-in-range").Clears
			c.Copies, c.More = c.Copies+1, c.More+1
		}, "set:app:refresh-in-range"},
		"a row without an action": {func(p *project) { record(p, "dep:app/wanted.json:told").Clears = &digest.Cleared{Copies: 1, More: 1} }, "dep:app/wanted.json:told"},
		"a member that is not there": {func(p *project) {
			p.records = slices.DeleteFunc(p.records, func(r digest.Record) bool { return r.ID == "pkg:app:child" })
		}, "set:app:refresh-in-range"},
		"a member that is not there and clears nothing": {func(p *project) {
			p.set("empty", member("idle", "1.2.0", "1.0.0@idle"))
			last := len(p.records) - 1
			p.records[last-1].Clears = &digest.Cleared{}
			p.records = p.records[:last]
		}, "set:app:empty"},
		"a member without its set": {func(p *project) {
			p.records = slices.DeleteFunc(p.records, func(r digest.Record) bool { return r.Kind == digest.KindSet })
		}, "pkg:app:child"},
		"an action of nobody":        {func(p *project) { p.do(refresh("lost", "1.0.0@lost", "1.2.0", "t")) }, "plan.actions[4]"},
		"an edit that no row has":    {func(p *project) { p.do(upgrade("lost", "2.0.0", "r")) }, "plan.actions[4]"},
		"a runtime that no row has":  {func(p *project) { p.records = p.records[1:] }, "plan.actions[0]"},
		"an action without a target": {func(p *project) { a := refresh("lost", "1.0.0@big", "", "t"); p.do(a) }, "plan.actions[4]"},
	} {
		p := good()
		tc.change(p)
		got := recordOf(t, p.source()).Projects[0]
		if got.NoPlan == nil || got.NoPlan.Reason != remediationplan.NoPlanNotPlaced || got.NoPlan.About != remediationplan.CheckBalance ||
			!strings.Contains(got.NoPlan.Look, tc.look) || len(got.Steps) != 0 {
			t.Errorf("%s: %+v, want balance and %s", name, got.NoPlan, tc.look)
		}
	}

	// An upgrade that a removal replaces is not in the plan, and neither is what came with it alone.
	p := good()
	p.do(upgrade("gone", "2.0.0", "u"), refresh("with it", "1.0.0@w", "1.2.0", "u"))
	p.add(row("gone", digest.ClassRemove, "", ""))
	plan = planned(t, p.source())
	if s := stepOf(t, plan, "dep:app/wanted.json:gone"); s.Kind != remediationplan.KindRemove || len(s.Moves) != 0 || s.Edits[0].Target != "" || s.Line != remediationplan.LineNoValue {
		t.Errorf("%+v", s)
	}
	// A declared step carries a move before a refresh of the same recommendation that stands above it.
	p = good()
	p.do(refresh("above", "1.0.0@above", "1.2.0", "r", "other"))
	p.records = slices.Insert(p.records, 1, func() []digest.Record {
		above := &project{}
		above.set("above", member("above", "1.2.0", "1.0.0@above"))
		return above.records
	}()...)
	plan = planned(t, p.source())
	if above, big := stepOf(t, plan, "pkg:app:above"), stepOf(t, plan, "dep:app/wanted.json:big"); len(above.Moves) != 1 || len(big.Moves) != 2 {
		t.Errorf("moves %+v and %+v", above.Moves, big.Moves)
	}
	// Without a declared step the first refresh of the recommendation carries the move.
	p = good()
	p.do(refresh("beside", "1.0.0@beside", "1.2.0", "s"))
	if s := stepOf(t, planned(t, p.source()), "pkg:app:child"); len(s.Moves) != 2 || s.Moves[1].Name != "beside" {
		t.Errorf("moves %+v", s.Moves)
	}
	// What Audit does not confirm stays said.
	p = good()
	record(p, "dep:app/wanted.json:big").Clears.Unconfirmed = []digest.Doubt{{Package: "deep"}}
	record(p, "dep:app/wanted.json:big").Clears.UnconfirmedMore = 2
	s := stepOf(t, planned(t, p.source()), "dep:app/wanted.json:big")
	if !slices.Contains(s.Open, remediationplan.Open{About: "clears", Reason: remediationplan.ReasonClearsUnconfirmed, Look: "deep in app/installed.lock"}) ||
		!slices.ContainsFunc(s.Open, func(o remediationplan.Open) bool { return strings.Contains(o.Look, "2 packages more") }) {
		t.Errorf("open %+v", s.Open)
	}
}

func TestForcedIsReadOrOpen(t *testing.T) {
	with := func(ranges ...string) Source {
		p := &project{}
		var selectors []facts.Edge
		for i, rng := range ranges {
			selectors = append(selectors, library(fmt.Sprint("library ", i), rng))
		}
		p.leave("override", "x", "1.0.0@x", "2.0.0", selectors...)
		p.set(digest.ClassOverride, member("x", "2.0.0", "1.0.0@x"))
		p.add(row("plain", digest.ClassBump, "1.0.1", "patch"))
		return p.source()
	}
	for _, tc := range []struct {
		name   string
		s      Source
		forced string
	}{
		{"a range that nobody can read", with("latest or so"), remediationplan.ForcedNotKnown},
		{"no range is saved", with(), remediationplan.ForcedNotKnown},
		{"a range that admits the release", with("latest or so", ">=1.0.0"), remediationplan.ForcedNotKnown},
		{"one more range excludes it", with("latest or so", "^1.0.0"), remediationplan.ForcedYes},
		{"an alias that excludes it", with("npm:@scope/other@^1.0.0"), remediationplan.ForcedYes},
		{"an alias that admits it", with("npm:other@>=1.0.0"), remediationplan.ForcedNotKnown},
	} {
		p := planned(t, tc.s)
		s, u := stepOf(t, p, "pkg:app:x"), unitOf(t, p, "pkg:app:x")
		if s.Forced != tc.forced || says(s, "forced", remediationplan.ReasonRangeNotRead) != (tc.forced == remediationplan.ForcedNotKnown) {
			t.Errorf("%s: %s, open %+v", tc.name, s.Forced, s.Open)
		}
		if u.Kind != remediationplan.UnitForced || !slices.Equal(u.NeedsWord, []string{remediationplan.WordForcedVersion}) || p.Shape != remediationplan.ShapeOneStack {
			t.Errorf("%s: unit %+v in %s", tc.name, u, p.Shape)
		}
	}
	s := with("^1.0.0")
	s.Ranges = nil
	if got := stepOf(t, planned(t, s), "pkg:app:x"); got.Forced != remediationplan.ForcedNotKnown {
		t.Errorf("without a matcher: %s", got.Forced)
	}

	// The file is known only where Audit printed the command that writes it.
	for commands, file := range map[int]string{0: "", 1: "app/wanted.json"} {
		s := with("^1.0.0")
		for i := range s.Records {
			if s.Records[i].Kind == digest.KindPackage {
				s.Records[i].Action.Commands = s.Records[i].Action.Commands[:commands]
			}
		}
		if got := stepOf(t, planned(t, s), "pkg:app:x"); got.Edits[0].File != file || says(got, "edits.file", remediationplan.ReasonValueNotRead) != (file == "") {
			t.Errorf("%d commands: %+v, open %+v", commands, got.Edits, got.Open)
		}
	}

	// An action of the plan can be a forced version. Its ranges are those of today.
	p := &project{}
	a := refresh("x", "1.0.0@x", "2.0.0", "r")
	a.Action, a.Selectors = "intermediate-refresh", []facts.Edge{library("y", "^1.0.0")}
	p.do(a)
	p.set(digest.ClassOverride, member("x", "2.0.0", "1.0.0@x"))
	got := stepOf(t, planned(t, p.source()), "pkg:app:x")
	if got.Forced != remediationplan.ForcedYes || !says(got, "forced", remediationplan.ReasonRangeJudgedBeforePlan) || len(got.Needs) != 0 {
		t.Errorf("%s, needs %v, open %+v", got.Forced, got.Needs, got.Open)
	}
	// Where the plan moves the copy first, the next step forces it, and both are steps.
	p = &project{}
	p.do(refresh("x", "1.0.0@x", "1.2.0", "r"))
	p.leave("override", "x", "1.0.0@x", "2.0.0", library("y", "^1.0.0"))
	first, second := member("x", "1.2.0", "1.0.0@x"), member("x", "2.0.0", "1.0.0@x")
	second.ID, second.Clears = "pkg:app:x again", &digest.Cleared{}
	p.set(digest.ClassRefresh, first)
	p.set(digest.ClassOverride, second)
	plan := planned(t, p.source())
	if got := stepOf(t, plan, "pkg:app:x again"); got.Forced != remediationplan.ForcedYes || says(got, "forced", remediationplan.ReasonRangeJudgedBeforePlan) {
		t.Errorf("%s, open %+v", got.Forced, got.Open)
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

// The adapter gets every fact of an ecosystem from its caller. The table says which versions state a line.
func TestVersionLineIsStatedInTheTable(t *testing.T) {
	var with []string
	for _, e := range model.Ecosystems() {
		if e.VersionLine {
			with = append(with, e.Name)
		}
	}
	slices.Sort(with)
	if !slices.Equal(with, []string{"npm", "php", "pnpm", "yarn"}) {
		t.Errorf("versions state a line in %v", with)
	}
}
