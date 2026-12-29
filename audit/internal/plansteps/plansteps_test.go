package plansteps

import (
	"cmp"
	"fmt"
	"maps"
	"path/filepath"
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

// library is a range that a library asks for. It gets the name of the package where it is used.
func library(from, rng string) facts.Edge { return facts.Edge{From: from, Range: rng} }

func named(name string, selectors []facts.Edge) []facts.Edge {
	out := slices.Clone(selectors)
	for i := range out {
		out[i].Name = cmp.Or(out[i].Name, name)
	}
	return out
}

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
		a.Selectors = named(a.Package, a.Selectors)
		p.plan.Actions = append(p.plan.Actions, a)
		if !slices.Contains(p.plan.Covered, a.Location) {
			p.plan.Covered = append(p.plan.Covered, a.Location)
			p.plan.CoveredCopies = append(p.plan.CoveredCopies, copyID(a.Location))
		}
	}
}

// leave adds a copy that the plan leaves open, with a next step.
func (p *project) leave(action, name, location, to string, selectors ...facts.Edge) {
	selectors = named(name, selectors)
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
	// There are steps, and an action has no row. The saved reasons and the single pins do not hide that.
	s.Limit = ""
	want(remediationplan.NoPlanNotPlaced, "plan.actions[0]")
	s.Records, s.Candidates.Plan = nil, nil
	want(remediationplan.NoPlanPinsWithoutOrder, "groups")
	// Without a saved reason too, the pins are said before "nothing to do".
	reasons := s.Candidates.Reasons
	s.Candidates.Reasons = nil
	want(remediationplan.NoPlanPinsWithoutOrder, "groups")
	s.Candidates.Reasons, s.Candidates.Groups = reasons, nil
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
		"an action of nobody":     {func(p *project) { p.do(refresh("lost", "1.0.0@lost", "1.2.0", "t")) }, "plan.actions[4]"},
		"an edit that no row has": {func(p *project) { p.do(upgrade("lost", "2.0.0", "r")) }, "plan.actions[4]"},
		// An action that edits a manifest stays lost, also when a removal replaced what shares its recommendation.
		"an edit beside a removal": {func(p *project) {
			p.do(upgrade("gone", "2.0.0", "u"), upgrade("lost", "2.0.0", "u"))
			p.add(row("gone", digest.ClassRemove, "", ""))
		}, "plan.actions[5]"},
		"a move that a recommendation without a step asks for too": {func(p *project) {
			p.do(upgrade("gone", "2.0.0", "u"), refresh("lost", "1.0.0@lost", "1.2.0", "u", "t"))
			p.add(row("gone", digest.ClassRemove, "", ""))
		}, "plan.actions[5]"},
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
	// Another recommendation of the plan still asks for the move, so its step carries it.
	p = good()
	p.do(upgrade("gone", "2.0.0", "u"), refresh("both", "1.0.0@both", "1.2.0", "u", "s"))
	p.add(row("gone", digest.ClassRemove, "", ""))
	if s := stepOf(t, planned(t, p.source()), "pkg:app:child"); len(s.Moves) != 2 || s.Moves[1].Name != "both" {
		t.Errorf("moves %+v", s.Moves)
	}
	// It goes to that step also where a refresh of the replaced recommendation stands above it.
	p = good()
	p.do(upgrade("gone", "2.0.0", "u"), refresh("kept", "1.0.0@kept", "1.2.0", "u"), refresh("both", "1.0.0@both", "1.2.0", "u", "s"))
	p.records = append(func() []digest.Record {
		kept := &project{}
		kept.set("kept", member("kept", "1.2.0", "1.0.0@kept"))
		return kept.records
	}(), p.records...)
	p.add(row("gone", digest.ClassRemove, "", ""))
	plan = planned(t, p.source())
	if kept, child := stepOf(t, plan, "pkg:app:kept"), stepOf(t, plan, "pkg:app:child"); len(kept.Moves) != 1 || len(child.Moves) != 2 {
		t.Errorf("moves %+v and %+v", kept.Moves, child.Moves)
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
	// An ordinary changed step carries the move before a forced one that stands above it.
	p = &project{}
	forced := refresh("pressed", "1.0.0@pressed", "2.0.0", "r")
	forced.Selectors = []facts.Edge{library("y", "^1.0.0")}
	p.do(forced, upgrade("x", "1.2.0", "r"), refresh("side", "1.0.0@side", "1.2.0", "r"))
	p.set(digest.ClassOverride, member("pressed", "2.0.0", "1.0.0@pressed"))
	p.add(row("x", digest.ClassBump, "1.2.0", "minor"))
	plan = planned(t, p.source())
	if pressed, x := stepOf(t, plan, "pkg:app:pressed"), stepOf(t, plan, "dep:app/wanted.json:x"); len(pressed.Moves) != 1 || len(x.Moves) != 2 {
		t.Errorf("moves %+v and %+v", pressed.Moves, x.Moves)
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

// Without rows an action that has no target makes no step. It is a move of a step that shares its
// recommendation, first of the one that moves what the recommendation is about.
func TestActionWithoutATargetIsAMove(t *testing.T) {
	again := func(name string, recommendations ...string) facts.PlanAction {
		return facts.PlanAction{Recommendations: recommendations, RecommendationAction: facts.RecommendationAction{Action: "dependency-resolution",
			Package: name, Location: "1.0.0@big", Declaration: "^3"}}
	}
	p := &project{}
	// Of the last recommendation nothing is known to move what it is about, so its other actions need nothing.
	still := upgrade("still", "", "t")
	still.ManifestEdit, still.ManifestEdits = false, nil
	p.do(refresh("child", "1.0.0@child", "1.2.0", "r", "s"), upgrade("big", "2.0.0", "r"), refresh("late", "1.0.0@late", "1.2.0", "t"),
		again("of big", "r"), again("of child", "s"), still)
	plan := planned(t, p.withoutRows())
	for id, want := range map[string][]string{"child-refresh:1.0.0@child": {"child", "of child"}, "direct-upgrade:1.0.0@big": {"big", "of big"},
		"child-refresh:1.0.0@late": {"late", "still"}} {
		if s := stepOf(t, plan, id); len(plan.Steps) != 3 || !slices.Equal(namesOf(s.Moves), want) || s.Moves[1].To != "" || len(s.Needs) != 0 {
			t.Errorf("%s of %d steps: needs %v, moves %+v", id, len(plan.Steps), s.Needs, s.Moves)
		}
	}
	// With another recommendation nobody carries it.
	p.do(again("lost", "u"))
	lostWith(t, "nobody shares it", p.withoutRows(), "plan.actions[6]: no step has the dependency-resolution of lost")
}

// Two declared dependencies move for one recommendation, which is about one of them. The other row holds
// an action of it: what comes with both needs both, and what nobody is credited for stands with the one.
func TestRowSpeaksForTheRecommendationAboutItsDeclaration(t *testing.T) {
	p := &project{}
	along := upgrade("along", "1.2.0", "r")
	along.Action, along.Declaration, along.ManifestEdit, along.ManifestEdits = "intermediate-refresh", "", false, nil
	p.do(upgrade("own", "1.2.0", "r"), along, refresh("child", "1.0.0@child", "1.2.0", "r"), refresh("side", "1.0.0@side", "1.2.0", "r"))
	p.add(row("along", digest.ClassParent, "1.2.0", "minor"), row("own", digest.ClassBump, "1.2.0", "minor"))
	p.set(digest.ClassRefresh, member("child", "1.2.0", "1.0.0@child"))
	plan := planned(t, p.source())
	for id, want := range map[string][]string{"dep:app/wanted.json:along": {"along"}, "dep:app/wanted.json:own": {"own", "side"}, "pkg:app:child": {"child"}} {
		if s := stepOf(t, plan, id); !slices.Equal(namesOf(s.Moves), want) {
			t.Errorf("%s moves %+v", id, s.Moves)
		}
	}
	if s := stepOf(t, plan, "pkg:app:child"); len(s.Needs) != 2 {
		t.Errorf("child needs %v", s.Needs)
	}
}

// takeOut is the action that removes the project's own override of a package.
func takeOut(name, location string, recommendations ...string) facts.PlanAction {
	held := facts.Edge{Manifest: "wanted.json", Name: name, Range: "~1.0.0", Kind: "override"}
	return facts.PlanAction{Recommendations: recommendations, RecommendationAction: facts.RecommendationAction{Action: "remove-override", Package: name,
		Location: location, Current: "1.0.0", Declaration: held.Range, ManifestEdit: true, ManifestEdits: []facts.Edge{held}, Selectors: []facts.Edge{held}}}
}

func lostWith(t *testing.T, name string, s Source, look string) {
	t.Helper()
	p, source := recordOf(t, s).Projects[0], remediationplan.SourcePlanActions
	if s.CopiesComputed {
		source = remediationplan.SourceRows
	}
	if got := p.NoPlan; p.Source != source || got == nil || got.Reason != remediationplan.NoPlanNotPlaced || got.About != remediationplan.CheckBalance || !strings.Contains(got.Look, look) {
		t.Errorf("%s: %+v, want balance and %s", name, got, look)
	}
}

// The adapter decides by the action words of the published schema. A word that Audit adds has to get
// a line in the table, and until then the project says so.
func TestEveryActionWordHasAnOutcome(t *testing.T) {
	saved := decode[struct {
		Defs map[string]struct {
			Properties struct {
				Action struct {
					Enum []string `json:"enum"`
				} `json:"action"`
			} `json:"properties"`
		} `json:"$defs"`
	}](t, read(t, filepath.Join("..", "..", "schema", "zazzles.audit.remediation.v1.schema.json")))
	for of, table := range map[string]map[string]outcome{"PlanAction": planWords, "RecommendationStep": stepWords} {
		want := slices.Sorted(slices.Values(saved.Defs[of].Properties.Action.Enum))
		if got := slices.Sorted(maps.Keys(table)); len(want) == 0 || !slices.Equal(got, want) {
			t.Errorf("%s: the table has %v, the schema %v", of, got, want)
		}
	}

	// What a next step becomes, word by word.
	for word, want := range map[string]outcome{
		"refresh":         refreshesCopy,
		"override":        forcesCopy,
		"owner-override":  forcesCopy,
		"manifest-edit":   changesRow,
		"parent-upgrade":  changesRow,
		"owner-upgrade":   changesRow,
		"replace":         namesNoStep,
		"upgrade-blocked": namesNoStep,
	} {
		if stepWords[word] != want {
			t.Errorf("the next step %s becomes %d, want %d", word, stepWords[word], want)
		}
	}

	planOf := func(word string) *project {
		p := &project{}
		a := upgrade("x", "1.2.0", "r")
		a.Action = cmp.Or(word, a.Action)
		p.do(a)
		p.add(row("x", digest.ClassBump, "1.2.0", "minor"))
		return p
	}
	// What comes with a recommendation follows the action that is about its declaration.
	for word, becomes := range planWords {
		if becomes != ownMove && becomes != moveAlong {
			continue
		}
		p := planOf(word)
		p.do(refresh("child", "1.0.0@child", "1.2.0", "r"))
		about := slices.Contains([]string{"range-refresh", "direct-upgrade", "parent-upgrade", "bundle-owner-upgrade"}, word)
		if s := stepOf(t, planned(t, p.withoutRows()), "child-refresh:1.0.0@child"); slices.Contains(s.Needs, word+":1.0.0@x") != about {
			t.Errorf("%s: child needs %v", word, s.Needs)
		}
	}

	p := planOf("sidegrade")
	lostWith(t, "an action, with rows", p.source(), `plan.actions[0]: the action "sidegrade" of x`)
	lostWith(t, "an action, without rows", p.withoutRows(), `plan.actions[0]: the action "sidegrade" of x`)
	p = planOf("")
	p.leave("sidestep", "y", "1.0.0@y", "1.2.0")
	lostWith(t, "a next step", p.source(), `remaining entry of y: the next step "sidestep"`)
	planned(t, p.withoutRows()) // Where there are no rows, nobody reads a next step.
}

func TestOverrideIsRemovedOnce(t *testing.T) {
	gone := remediationplan.Edit{File: "app/wanted.json", Value: "held", Before: "~1.0.0", Removes: true, Forces: true}
	declaration := gone
	declaration.Forces = false
	// The declaration of the held package has the same name and the same text, and is removed too. The edits differ.
	p := &project{}
	p.do(upgrade("big", "2.0.0", "r"), takeOut("held", "1.0.0@held", "r"), takeOut("held", "1.0.0@held again", "r", "s"))
	p.add(row("held", digest.ClassRemove, "", ""), row("big", digest.ClassMajor, "2.0.0", "major"))
	plan := planned(t, p.source())
	for id, want := range map[string][]remediationplan.Edit{"dep:app/wanted.json:held": {declaration},
		"dep:app/wanted.json:big": {{File: "app/wanted.json", Value: "big", Before: "~1.0.0", Target: "2.0.0"}, gone}} {
		if s := stepOf(t, plan, id); len(plan.Steps) != 2 || !slices.Equal(s.Edits, want) {
			t.Errorf("%s of %d steps: %+v", id, len(plan.Steps), s.Edits)
		}
	}
	// A refresh that gets the removal is a change, and still carries what comes with it.
	p = &project{}
	p.do(refresh("first", "1.0.0@first", "1.2.0", "s"), takeOut("held", "1.0.0@held", "s"), refresh("side", "1.0.0@side", "1.2.0", "s"))
	p.set(digest.ClassRefresh, member("first", "1.2.0", "1.0.0@first"))
	if s := stepOf(t, planned(t, p.source()), "pkg:app:first"); s.Kind != remediationplan.KindChange || len(s.Moves) != 2 || s.Edits[1] != gone {
		t.Errorf("%+v", s)
	}
	// Without rows no step has a count, and one of its own has none either.
	p = &project{}
	p.do(takeOut("held", "1.0.0@held", "r"))
	if s := stepOf(t, planned(t, p.withoutRows()), "remove-override:1.0.0@held"); s.Kind != remediationplan.KindRemove || value(s.Clears) != "open" {
		t.Errorf("%+v", s)
	}
	// The value is the name that is saved for the override. A resolution of Yarn has the declared name, which can be an
	// alias of the package.
	p = &project{}
	alias := takeOut("held", "1.0.0@held", "r")
	alias.ManifestEdits[0].Name = "held-alias"
	p.do(upgrade("big", "2.0.0", "r"), alias)
	if s := stepOf(t, planned(t, p.withoutRows()), "direct-upgrade:1.0.0@big"); len(s.Edits) != 2 || s.Edits[1].Value != "held-alias" {
		t.Errorf("%+v", s.Edits)
	}
	// An action that does not say what it removes is lost.
	p = &project{}
	empty := takeOut("held", "1.0.0@held", "r")
	empty.ManifestEdits = nil
	p.do(upgrade("big", "2.0.0", "r"), empty)
	lostWith(t, "no value", p.withoutRows(), "plan.actions[1]: no step has the remove-override of held")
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
