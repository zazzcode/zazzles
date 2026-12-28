package plansteps

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// audited is an evaluated project whose rows digest.Build makes. The tests here are about what the
// rows say of a declared copy that the plan and a next step both move, and the digest decides that.
// A row written by hand could say what it never saves.
type audited struct {
	graph  facts.Graph
	copies []facts.Copy
	recs   []facts.Recommendation
	plan   facts.ConsolidatedPlan
}

func newAudited() *audited { return &audited{graph: facts.Graph{Nodes: map[string]facts.Node{}}} }

// at is the location of a package, below that of the packages that hold it.
func at(names ...string) string {
	location := ""
	for i, name := range names {
		if i > 0 {
			location += "/"
		}
		location += "node_modules/" + name
	}
	return location
}

// declare adds a declaration ^1.0.0 whose copy is installed at a location in 1.0.0.
func (a *audited) declare(manifest, name, location string) {
	a.graph.Nodes[location] = facts.Node{Location: location, Name: name, Version: "1.0.0"}
	a.graph.Edges = append(a.graph.Edges, facts.Edge{To: location, Manifest: manifest, Name: name, Range: "^1.0.0", Kind: "prod"})
}

// child adds an affected copy of a package that the package at another location asks for.
func (a *audited) child(parent, name, location string) {
	a.graph.Nodes[location] = facts.Node{Location: location, Name: name, Version: "1.0.0"}
	a.graph.Edges = append(a.graph.Edges, facts.Edge{From: parent, To: location, Name: name, Range: "^1.0.0", Kind: "prod"})
	a.affect(location, parent)
}

// affect makes a copy an affected one that is reached through the declaration of another.
func (a *audited) affect(location, through string) {
	root := a.selecting(through)[0]
	route := facts.Route{Manifest: root.Manifest, Name: root.Name, Range: root.Range, Kind: root.Kind, Scope: "prod", Locations: []string{through}}
	if location != through {
		route.Locations = append(route.Locations, location)
	}
	name := a.graph.Nodes[location].Name
	a.copies = append(a.copies, facts.Copy{ID: copyID(location), Location: location, Name: name, Version: "1.0.0", Scope: "prod",
		Status: "affected", AdvisoryIDs: []string{"GHSA-zzzz-zzzz-" + name}, Record: &facts.RecordKey{Name: name, Version: "1.0.0"}, Paths: []facts.Route{route}})
}

func (a *audited) selecting(location string) []facts.Edge {
	var out []facts.Edge
	for _, e := range a.graph.Edges {
		if e.To == location {
			out = append(out, e)
		}
	}
	return out
}

// recommend adds a recommendation about a declaration.
func (a *audited) recommend(id string, controller facts.Edge) *facts.Recommendation {
	a.recs = append(a.recs, facts.Recommendation{ID: id, Controller: controller, Status: "candidate-found", Coverage: "complete", Eligibility: "eligible"})
	a.plan.Recommendations = append(a.plan.Recommendations, id)
	return &a.recs[len(a.recs)-1]
}

// do adds an action of the plan from 1.0.0. The selectors are all edges to the copy, as the
// evaluator saves them, and the declarations among them are edited or not.
func (a *audited) do(kind, location, to, size string, edits bool, recommendations ...string) {
	action := facts.RecommendationAction{Action: kind, Package: a.graph.Nodes[location].Name, Location: location, Current: "1.0.0",
		Target: to, ChangeSize: size, Selectors: a.selecting(location), ManifestEdit: edits}
	if edits {
		action.ManifestEdits = slices.DeleteFunc(slices.Clone(action.Selectors), func(e facts.Edge) bool { return !declares(e) })
	}
	a.plan.Actions = append(a.plan.Actions, facts.PlanAction{RecommendationAction: action, Recommendations: recommendations})
	if slices.ContainsFunc(a.copies, func(c facts.Copy) bool { return c.Location == location }) {
		a.plan.Covered = append(a.plan.Covered, location)
		a.plan.CoveredCopies = append(a.plan.CoveredCopies, copyID(location))
	}
}

// leave leaves an affected copy open with a next step on a package.
func (a *audited) leave(location, kind, moved, from, to, size string) {
	step := facts.RecommendationStep{Action: kind, Package: a.graph.Nodes[moved].Name, Location: moved, Current: from, Target: to,
		ChangeSize: size, RefactorRequired: size == "major", Selectors: a.selecting(moved)}
	if kind == "refresh" {
		step.ResolvesStatus, step.ResolvesTo = "clears", to
	}
	name := a.graph.Nodes[location].Name
	a.plan.Remaining = append(a.plan.Remaining, facts.RecommendationCopy{Location: location, Copy: copyID(location), Name: name,
		Version: "1.0.0", Record: &facts.RecordKey{Name: name, Version: "1.0.0"}, Reason: "range_excludes", NextSteps: []facts.RecommendationStep{step}})
}

// source runs the digest and gives its rows, written and read again, to the adapter.
func (a *audited) source(t *testing.T) Source {
	t.Helper()
	var libraries []model.Library
	for _, c := range a.copies {
		if !slices.ContainsFunc(libraries, func(l model.Library) bool { return l.Name == c.Name }) {
			libraries = append(libraries, model.Library{Name: c.Name, Version: "1.0.0", Scope: "prod",
				Advisories: []model.Advisory{{IDs: c.AdvisoryIDs, Severity: "high", Source: "npm"}}})
		}
	}
	evaluator := 14
	candidates := facts.ProjectCandidates{Dir: ".", Ecosystem: "npm", Status: "computed", Recommendations: &a.recs, Plan: &a.plan}
	result := digest.Build(digest.Input{
		Findings: model.Findings{Schema: model.Schema, Target: "made-up", Scope: "all", Ecosystems: []string{"npm"}, Projects: []model.Project{{
			Dir: ".", Ecosystem: "npm", Tool: model.Tool{Name: "npm", Version: "12.2.0"}, Status: "audited",
			Lockfile: &model.File{Path: "package-lock.json"}, Libraries: libraries}}},
		Copies:     []facts.ProjectCopies{{Dir: ".", Ecosystem: "npm", Status: "computed", Complete: true, Copies: a.copies}},
		Candidates: []facts.ProjectCandidates{candidates},
		Evaluator:  &evaluator,
		Projects: []digest.ProjectInput{{Graph: &a.graph, Policy: facts.VersionPolicy{NPM: true, Match: npm.MatchRange, Valid: model.IsVersion,
			Stable: model.IsStableVersion, Compare: model.CompareVersions, ChangeSize: model.VersionChange}}},
	})
	if result.Unbalanced != "" {
		t.Fatalf("the digest does not balance: %s", result.Unbalanced)
	}
	data, err := digest.Encode(result.Records)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := digest.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	return ofEcosystem(Source{Dir: ".", Ecosystem: "npm", Manifest: "package.json", Lockfile: "package-lock.json", Audited: true,
		CopiesComputed: true, Affected: len(a.copies), Records: rows, Candidates: &candidates}, "npm")
}

// The plan refreshes a declared dependency's own copy, and a next step moves the declaration to a
// higher release. The digest saves one row for the copy, that of the next step, and no member.
func TestRowOfANextStepStandsForWhatThePlanDoesToItsCopy(t *testing.T) {
	const x = "dep:package.json:x"
	only := func(kind, to, size string) *audited {
		a := newAudited()
		a.declare("package.json", "x", at("x"))
		a.affect(at("x"), at("x"))
		a.child(at("x"), "kid", at("x", "kid"))
		a.recommend("of x", a.selecting(at("x"))[0])
		a.do(kind, at("x"), to, size, false, "of x")
		a.leave(at("x", "kid"), "parent-upgrade", at("x"), to, "3.0.0", "major")
		return a
	}
	// deep is another copy of x, and other a copy of another package, that the plan refreshes too.
	deep := func(a *audited, recommendations ...string) {
		a.declare("package.json", "y", at("y"))
		a.child(at("y"), "x", at("y", "x"))
		if slices.Contains(recommendations, "of y") {
			a.recommend("of y", a.selecting(at("y"))[0])
		}
		a.do("child-refresh", at("y", "x"), "1.0.5", "patch", false, recommendations...)
	}
	other := func(a *audited) {
		a.child(at("x"), "other", at("x", "other"))
		a.do("child-refresh", at("x", "other"), "1.0.5", "patch", false, "of x")
	}
	later := func(a *audited) {
		a.declare("package.json", "z", at("z"))
		a.child(at("z"), "late", at("z", "late"))
		a.leave(at("z", "late"), "refresh", at("z", "late"), "1.0.0", "1.0.5", "patch")
	}
	for _, tc := range []struct {
		name   string
		in     *audited
		change func(*audited)
		steps  []string // the other steps, which all stand in common
		clears string   // what the row of x clears
		judged bool     // the plan has a step that leaves its line
	}{
		{name: "a direct move that needs no edit", in: only("direct-upgrade", "1.0.5", "patch"), clears: "2"},
		{name: "a refresh of the range", in: only("range-refresh", "1.0.5", "patch"), clears: "2"},
		{name: "another copy of the package", in: only("direct-upgrade", "1.0.5", "patch"), change: func(a *audited) { deep(a, "of y") },
			steps: []string{"pkg:.:refresh:x"}, clears: "2"},
		{name: "another copy that shares the recommendation", in: only("direct-upgrade", "1.0.5", "patch"), change: func(a *audited) { deep(a, "of x") },
			steps: []string{"pkg:.:refresh:x"}, clears: "2"},
		{name: "another package that shares the recommendation", in: only("direct-upgrade", "1.0.5", "patch"), change: other,
			steps: []string{"pkg:.:refresh:other"}, clears: "2"},
		{name: "a next step beside it", in: only("direct-upgrade", "1.0.5", "patch"), change: later,
			steps: []string{"pkg:.:refresh:late"}, clears: "2"},
		// The plan's own release leaves the line already. A derived Option A lacks it, also where the row says 3.0.0.
		{name: "the plan leaves the line", in: only("direct-upgrade", "2.0.0", "major"), change: later,
			steps: []string{"pkg:.:refresh:late"}, clears: "2", judged: true},
	} {
		if tc.change != nil {
			tc.change(tc.in)
		}
		s := tc.in.source(t)
		for _, r := range s.Records {
			if r.Kind == digest.KindPackage && slices.Contains(locationsOf(r), at("x")) || r.ID == x && (r.Basis != "step" || r.Action.Target != "3.0.0") {
				t.Errorf("%s: the digest saves %s with basis %s, %+v, locations %v", tc.name, r.ID, r.Basis, r.Action, locationsOf(r))
			}
		}
		p := recordOf(t, s).Projects[0]
		if p.NoPlan != nil {
			t.Errorf("%s: no plan: %+v", tc.name, *p.NoPlan)
			continue
		}
		got := stepOf(t, p, x)
		if got.Place != remediationplan.PlaceOptionB || len(got.Needs) != 0 || value(got.Clears) != tc.clears || len(p.Steps) != len(tc.steps)+1 ||
			!slices.Equal(got.Moves, []remediationplan.Move{{Name: "x", From: "1.0.0", To: "3.0.0", Line: remediationplan.LineLeaves}}) {
			t.Errorf("%s: %d steps; x in %s needs %v, clears %s, moves %+v", tc.name, len(p.Steps), got.Place, got.Needs, value(got.Clears), got.Moves)
		}
		if says(got, "clears", remediationplan.ReasonJudgedWithWholePlan) != tc.judged {
			t.Errorf("%s: x says %+v", tc.name, got.Open)
		}
		for _, id := range tc.steps {
			o := stepOf(t, p, id)
			if o.Place != remediationplan.PlaceCommon || len(o.Needs) != 0 || len(o.Moves) != 1 || o.Moves[0].To != "1.0.5" || value(o.Clears) != "1" ||
				says(o, "clears", remediationplan.ReasonJudgedWithWholePlan) != tc.judged {
				t.Errorf("%s: %s in %s needs %v, moves %+v, says %+v", tc.name, id, o.Place, o.Needs, o.Moves, o.Open)
			}
		}
	}
}

// What moves only because x does has no member. The digest gives its credit to the row of x, and
// that row has its move, also when it is the row of a next step.
func TestRowOfANextStepCarriesWhatComesWithItsCopy(t *testing.T) {
	carried := func(manifests ...string) *audited {
		a := newAudited()
		for _, manifest := range manifests {
			a.declare(manifest, "x", at("x"))
		}
		a.affect(at("x"), at("x"))
		a.child(at("x"), "kid", at("x", "kid"))
		a.child(at("x"), "with", at("x", "with"))
		edges := a.selecting(at("x"))
		a.recommend("of x", edges[len(edges)-1])
		return a
	}
	with := func(a *audited) {
		a.do("child-refresh", at("x", "with"), "1.0.5", "patch", false, "of x")
		a.plan.Reconciled = append(a.plan.Reconciled, facts.PlanReconciliation{Location: at("x", "with"), Change: "covered", MovedBy: "of x",
			Recommendations: []string{"of x"}})
		a.leave(at("x", "kid"), "parent-upgrade", at("x"), "1.0.5", "3.0.0", "major")
	}
	// A refresh of the same recommendation stands above that row, and does not get the move.
	a := carried("package.json")
	a.child(at("x"), "other", at("x", "other"))
	a.do("direct-upgrade", at("x"), "1.0.5", "patch", false, "of x")
	a.do("child-refresh", at("x", "other"), "1.0.5", "patch", false, "of x")
	// A copy that is not affected has no credit. It stands with the declaration that its recommendation is about.
	quiet := func(a *audited) {
		a.graph.Nodes[at("x", "quiet")] = facts.Node{Location: at("x", "quiet"), Name: "quiet", Version: "1.0.0"}
		a.graph.Edges = append(a.graph.Edges, facts.Edge{From: at("x"), To: at("x", "quiet"), Name: "quiet", Range: "^1.0.0", Kind: "prod"})
		a.do("dependency-resolution", at("x", "quiet"), "", "", false, "of x")
	}
	with(a)
	quiet(a)
	p := planned(t, a.source(t))
	s, other := stepOf(t, p, "dep:package.json:x"), stepOf(t, p, "pkg:.:refresh:other")
	if value(s.Clears) != "3" || len(s.Moves) != 3 || s.Moves[2].Name != "quiet" || s.Moves[1].Name != "with" || value(other.Clears) != "1" || len(other.Moves) != 1 {
		t.Errorf("x clears %s and moves %+v, other %s and %+v", value(s.Clears), s.Moves, value(other.Clears), other.Moves)
	}

	// Two manifests declare the copy. The plan edits the declaration of one, and the next step names the other.
	// What comes with the plan's own row stands there, whichever row is first.
	a = carried("package.json", "web/package.json")
	a.do("direct-upgrade", at("x"), "2.0.0", "major", true, "of x")
	with(a)
	quiet(a)
	for _, more := range []string{"kid2", "kid3"} { // The next step clears more, so its row is the first.
		a.child(at("x"), more, at("x", more))
		a.leave(at("x", more), "parent-upgrade", at("x"), "2.0.0", "3.0.0", "major")
	}
	a.plan.Remaining[0].NextSteps[0].Current = "2.0.0"
	p = planned(t, a.source(t))
	if first := p.Steps[0].ID; first != "dep:package.json:x" {
		t.Errorf("the first step is %s", first)
	}
	next, own := stepOf(t, p, "dep:package.json:x"), stepOf(t, p, "dep:web/package.json:x")
	if value(next.Clears) != "3" || len(next.Moves) != 1 || value(own.Clears) != "2" || len(own.Moves) != 3 || own.Moves[1].Name != "with" || own.Moves[2].Name != "quiet" {
		t.Errorf("the next step clears %s and moves %+v, the plan %s and %+v", value(next.Clears), next.Moves, value(own.Clears), own.Moves)
	}
}

// The basis "step" has two origins. A row of the plan has it when its target rests on a projected
// tree with an unmet peer, and a row of a next step always has it.
func TestRowOfThePlanWithTheBasisOfAStep(t *testing.T) {
	a := newAudited()
	up := func(name string) *facts.Recommendation {
		a.declare("package.json", name, at(name))
		a.affect(at(name), at(name))
		r := a.recommend("of "+name, a.selecting(at(name))[0])
		a.do("direct-upgrade", at(name), "2.0.0", "major", true, "of "+name)
		return r
	}
	judged := func(p remediationplan.Project, id string) bool {
		return says(stepOf(t, p, id), "clears", remediationplan.ReasonJudgedWithWholePlan)
	}
	up("big").Projection = &facts.RecommendationProjection{Target: "2.0.0", UnmetPeers: []string{"peer"}}
	a.declare("package.json", "z", at("z"))
	a.child(at("z"), "late", at("z", "late"))
	a.leave(at("z", "late"), "refresh", at("z", "late"), "1.0.0", "1.0.5", "patch")
	const big, late = "dep:package.json:big", "pkg:.:refresh:late"
	s := a.source(t)
	if i := slices.IndexFunc(s.Records, func(r digest.Record) bool { return r.ID == big }); s.Records[i].Basis != "step" {
		t.Errorf("the row has basis %s", s.Records[i].Basis)
	}
	if p := planned(t, s); !judged(p, late) || judged(p, big) {
		t.Errorf("one step of the plan leaves its line: %+v", p.Steps)
	}
	up("other")
	if p := planned(t, a.source(t)); !judged(p, late) || judged(p, big) || judged(p, "dep:package.json:other") {
		t.Errorf("two steps of the plan leave their line: %+v", p.Steps)
	}
}

// One name is declared in two manifests, with a copy each. A row stands for the action on its own copy.
func TestRowIsFoundByItsManifestAndName(t *testing.T) {
	const here, web = "dep:package.json:x", "dep:web/package.json:x"
	two := func() *audited {
		a := newAudited()
		for manifest, location := range map[string]string{"package.json": at("x"), "web/package.json": "web/" + at("x")} {
			a.declare(manifest, "x", location)
			a.affect(location, location)
		}
		return a
	}
	a := two()
	a.child("web/"+at("x"), "child", at("child"))
	a.recommend("here", a.selecting(at("x"))[0])
	a.recommend("web", a.selecting("web/" + at("x"))[0])
	a.do("direct-upgrade", at("x"), "2.0.0", "major", true, "here")
	a.do("direct-upgrade", "web/"+at("x"), "1.0.5", "patch", true, "web")
	a.do("child-refresh", at("child"), "1.0.5", "patch", false, "web")
	p := planned(t, a.source(t))
	child := stepOf(t, p, "pkg:.:refresh:child")
	if !slices.Equal(child.Needs, []string{web}) || child.Place != remediationplan.PlaceCommon || stepOf(t, p, here).Place != remediationplan.PlaceOptionB {
		t.Errorf("child in %s needs %v", child.Place, child.Needs)
	}

	// The plan moves the copy of web, and a next step the other one to the same release.
	a = two()
	a.recommend("web", a.selecting("web/" + at("x"))[0])
	a.do("direct-upgrade", "web/"+at("x"), "3.0.0", "major", true, "web")
	a.leave(at("x"), "manifest-edit", at("x"), "1.0.0", "3.0.0", "major")
	p = planned(t, a.source(t))
	for id, want := range map[string]bool{here: true, web: false} {
		if s := stepOf(t, p, id); says(s, "clears", remediationplan.ReasonJudgedWithWholePlan) != want {
			t.Errorf("%s says %+v", id, s.Open)
		}
	}
}
