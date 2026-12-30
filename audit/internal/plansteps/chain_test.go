package plansteps

import (
	"fmt"
	"maps"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/audit/internal/usage"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// registry has the dependencies of each release of each package.
type registry map[string]map[string]map[string]string

func (r registry) Releases(n facts.Node) facts.ReleaseSnapshot {
	out := facts.ReleaseSnapshot{Releases: map[string]facts.Release{}, Complete: true, AdvisoriesComplete: true}
	for version, dependencies := range r[n.Name] {
		out.Releases[version] = facts.Release{Dependencies: dependencies, OptionalDependencies: map[string]string{},
			PeerDependencies: map[string]string{}, Overrides: map[string]string{}, Bundled: []string{}, Published: "2020-01-01T00:00:00Z"}
	}
	return out
}

func (r registry) Inspect(facts.Node, string) facts.ArchiveSnapshot { return facts.ArchiveSnapshot{} }

// chained is a project that ran through Audit's own evaluator and digest. No action, row or credit in
// it was written by hand, so it has what Audit saves and nothing else.
type chained struct {
	registry registry
	graph    facts.Graph
	affected map[string]string // the range of the affected releases of a package
	unused   []string          // declarations that the usage scan did not find
	raise    *rand.Rand        // when set, the plan raises the runtime, and some releases ask for it

	copies     facts.ProjectCopies
	candidates facts.ProjectCandidates
	records    []digest.Record
}

func newChained() *chained {
	return &chained{registry: registry{}, graph: facts.Graph{Nodes: map[string]facts.Node{}}, affected: map[string]string{}}
}

// install adds a copy of a package in 1.0.0.
func (c *chained) install(name, location string) {
	c.graph.Nodes[location] = facts.Node{Location: location, Name: name, Version: "1.0.0", Public: true}
}

func (c *chained) edge(from, to, manifest, name, rng string) {
	c.graph.Edges = append(c.graph.Edges, facts.Edge{From: from, To: to, Manifest: manifest, Name: name, Range: rng, Kind: "prod"})
}

// hold adds an override of the project's own to every copy of a package.
func (c *chained) hold(name, rng string) {
	for location, node := range c.graph.Nodes {
		if node.Name == name {
			node.Override = &facts.Override{Source: "package.json", Selector: name, Range: rng, Verified: true}
			c.graph.Nodes[location] = node
		}
	}
}

// run evaluates the project and builds its rows. It returns false when the digest refuses the project.
func (c *chained) run() bool {
	project := model.Project{Dir: ".", Ecosystem: "npm", Tool: model.Tool{Name: "npm", Version: "12.2.0"}, Status: "audited",
		Lockfile: &model.File{Path: "package-lock.json"}}
	for _, name := range slices.Sorted(maps.Keys(c.affected)) {
		project.Libraries = append(project.Libraries, model.Library{Name: name, Version: "1.0.0", Scope: "prod",
			Advisories: []model.Advisory{{IDs: []string{"GHSA-zzzz-zzzz-" + name}, Severity: "high", Source: "npm", Affected: c.affected[name]}}})
	}
	policy := facts.VersionPolicy{NPM: true, Match: npm.MatchRange, Valid: model.IsVersion, Stable: model.IsStableVersion,
		Compare: model.CompareVersions, ChangeSize: model.VersionChange}
	c.copies = facts.Assess(c.graph, project, "all", nil, npm.MatchRange)
	c.copies.Dir, c.copies.Ecosystem = project.Dir, project.Ecosystem
	c.candidates = facts.EvaluateRecommendations(c.graph, project, c.copies, "all", c.registry, policy)
	c.candidates.Dir, c.candidates.Ecosystem = project.Dir, project.Ecosystem
	if c.candidates.Plan != nil {
		c.nameCopies()
		if c.raise != nil {
			c.raiseRuntime()
		}
	}
	input := digest.ProjectInput{Graph: &c.graph, Policy: policy}
	if len(c.unused) > 0 {
		input.Usage = &usage.Result{Schema: usage.Schema, Confidence: usage.Confidence, Complete: true, Files: 3, Categories: usage.Categories,
			Dependencies: map[string]usage.DependencyResult{}}
		for _, name := range c.unused {
			input.Usage.Dependencies[name] = usage.DependencyResult{Status: usage.StatusNotFound}
		}
	}
	evaluator := 14
	result := digest.Build(digest.Input{
		Findings:   model.Findings{Schema: model.Schema, Target: "made-up", Scope: "all", Ecosystems: []string{"npm"}, Projects: []model.Project{project}},
		Copies:     []facts.ProjectCopies{c.copies},
		Candidates: []facts.ProjectCandidates{c.candidates},
		Evaluator:  &evaluator, Projects: []digest.ProjectInput{input}})
	c.records = result.Records
	return result.Unbalanced == ""
}

// nameCopies does what the command does after the evaluation: it saves the ID of each copy.
func (c *chained) nameCopies() {
	ids := map[string]string{}
	for _, copied := range c.copies.Copies {
		ids[copied.Location] = copied.ID
	}
	plan := c.candidates.Plan
	for _, location := range plan.Covered {
		plan.CoveredCopies = append(plan.CoveredCopies, ids[location])
	}
	for i := range plan.Remaining {
		plan.Remaining[i].Copy = ids[plan.Remaining[i].Location]
	}
}

// raiseRuntime does what the command does after the evaluation, for a release that needs a newer
// runtime and for one whose requirement is not known.
func (c *chained) raiseRuntime() {
	c.candidates.Runtime = &facts.RuntimeBaseline{Runtime: "node", Current: "18.0.0", CurrentBasis: "exact", CurrentStatus: "eol", Recommended: "24.x"}
	plan := c.candidates.Plan
	for i := range plan.Actions {
		if a := &plan.Actions[i]; a.Target != "" && c.raise.Intn(3) == 0 {
			a.Basis, a.Prerequisite = "runtime", "runtime-upgrade"
			a.PrerequisiteReason = []string{"", "release_requirement_unknown"}[c.raise.Intn(2)]
		}
	}
	plan.Actions = slices.Insert(plan.Actions, 0, facts.PlanAction{Recommendations: []string{}, RecommendationAction: facts.RecommendationAction{
		Action: "runtime-upgrade", Package: "node", Current: "18.0.0", Target: "24.x"}})
}

func (c *chained) source() Source {
	affected := 0
	for _, copied := range c.copies.Copies {
		if copied.Status == "affected" {
			affected++
		}
	}
	return ofEcosystem(Source{Dir: ".", Ecosystem: "npm", Manifest: "package.json", Lockfile: "package-lock.json", Audited: true,
		CopiesComputed: true, Affected: affected, Records: c.records, Candidates: &c.candidates}, "npm")
}

// randomChained makes three to seven packages that ask for each other. One to three or more of them are
// declared, some in two manifests, and some have a second copy below the package that asks for it.
func randomChained(r *rand.Rand) *chained {
	releases := []string{"1.0.0", "1.0.5", "1.2.0", "2.0.0", "3.0.0"}
	ranges := [][]string{{"1.0.0", "^1.0.0", "~1.0.0", ">=1.0.0"}, {"1.0.5", "^1.0.5"}, {"1.2.0", "^1.2.0", ">=1.2.0"}, {"2.0.0", "^2.0.0"}, {"^3.0.0"}}
	pick := func(from []string) string { return from[r.Intn(len(from))] }
	c := newChained()
	var names []string
	for i := range 3 + r.Intn(5) {
		names = append(names, fmt.Sprint("p", i))
		c.install(names[i], at(names[i]))
	}
	asked := map[string]bool{}
	for i, name := range names {
		children := slices.DeleteFunc(slices.Clone(names[i+1:]), func(string) bool { return r.Intn(3) != 0 })
		c.registry[name] = map[string]map[string]string{}
		for v, version := range releases {
			if v > 0 && r.Intn(5) == 0 {
				continue
			}
			dependencies := map[string]string{}
			for _, child := range children {
				switch {
				case v == 0:
					dependencies[child] = pick(ranges[0])
				case r.Intn(6) > 0:
					dependencies[child] = pick(ranges[r.Intn(len(ranges))])
				}
			}
			c.registry[name][version] = dependencies
		}
	}
	// The packages stand in an order in which each comes before those that it asks for.
	for i, name := range names {
		for _, location := range slices.Sorted(maps.Keys(c.graph.Nodes)) {
			if c.graph.Nodes[location].Name != name {
				continue
			}
			for _, child := range names[i+1:] {
				rng, asks := c.registry[name]["1.0.0"][child]
				if !asks {
					continue
				}
				to := at(child)
				if r.Intn(8) == 0 {
					to = location + "/" + at(child)
					c.install(child, to)
				}
				asked[child] = true
				c.edge(location, to, "", child, rng)
			}
		}
	}
	declared := names[:1]
	most := min(1+r.Intn(3), len(names)-1)
	for _, name := range names[1:] {
		if !asked[name] || len(declared) < most && r.Intn(2) == 0 {
			declared = append(slices.Clip(declared), name)
		}
	}
	for _, name := range declared {
		rng := pick(ranges[0])
		c.edge("", at(name), "package.json", name, rng)
		if r.Intn(5) == 0 {
			c.edge("", at(name), "web/package.json", name, rng)
		}
	}
	for _, name := range names {
		if r.Intn(2) == 0 {
			c.affected[name] = pick([]string{"<1.0.5", "<1.0.5", "<1.2.0", "<2.0.0"})
		}
	}
	if r.Intn(3) == 0 {
		c.hold(pick(names[1:]), pick([]string{"1.0.0", "^1.0.0"}))
	}
	if r.Intn(3) == 0 {
		// Best a declaration that another package asks for too: its copy stays, and that package can move it.
		both := slices.DeleteFunc(slices.Clone(declared), func(name string) bool { return !asked[name] })
		if len(both) == 0 {
			both = declared
		}
		c.unused = append(c.unused, pick(both))
	}
	if r.Intn(4) == 0 {
		c.raise = r
	}
	return c
}

// account compares what Audit saved with the record. It asks those two only, and nothing of the adapter.
// seen counts what each action became.
type account struct {
	*chained
	plan     remediationplan.Project
	seen     map[string]int
	problems []string
}

func (c *account) say(format string, args ...any) {
	c.problems = append(c.problems, fmt.Sprintf(format, args...))
}

func (c *chained) account(p remediationplan.Project, seen map[string]int) []string {
	a := account{chained: c, plan: p, seen: seen}
	switch {
	case p.NoPlan == nil:
		a.rows()
		a.releases()
		for i, action := range c.candidates.Plan.Actions {
			a.action(fmt.Sprintf("actions[%d] %s %s", i, action.Action, action.Package), action)
		}
	case p.NoPlan.Reason == remediationplan.NoPlanNotPlaced:
		a.say("no plan: %+v", *p.NoPlan)
	default:
		seen["no plan"]++
		a.nothing()
	}
	return a.problems
}

// nothing asks that a project without a plan has nothing to do: no row or member with an action, and no
// action but the raise. Where nothing is affected, a removal of the usage scan can still have a row.
func (c *account) nothing() {
	for _, r := range c.records {
		if r.Kind == digest.KindPackage || r.Kind == digest.KindDependency && r.Action != nil && r.Action.Target != "" ||
			removes(r) && c.plan.NoPlan.Reason != remediationplan.NoPlanNothingAffected {
			c.say("%s: it has an action, and there is no plan: %+v", r.ID, *c.plan.NoPlan)
		}
	}
	if c.candidates.Plan == nil {
		return
	}
	for i, a := range c.candidates.Plan.Actions {
		if a.Action != "runtime-upgrade" {
			c.say("actions[%d] %s %s: there is no plan: %+v", i, a.Action, a.Package, *c.plan.NoPlan)
		}
	}
}

func removes(r digest.Record) bool { return r.Action != nil && r.Action.Class == digest.ClassRemove }

// rows asks for a step, or the parts of one, for every row with an action of its own and every member,
// with its credit.
func (c *account) rows() {
	total := 0
	for _, r := range c.records {
		if r.Clears == nil || r.Kind == digest.KindSet || r.Kind == digest.KindRuntime {
			continue
		}
		credit, found := 0, false
		for _, s := range c.plan.Steps {
			if s.Source == r.ID {
				found, credit = true, credit+*s.Clears.Value
			}
		}
		if own := r.Kind == digest.KindPackage || removes(r) || r.Action != nil && r.Action.Target != ""; own != found || credit != r.Clears.Copies {
			c.say("%s: a step %v, clears %d and not %d", r.ID, found, credit, r.Clears.Copies)
		}
		total += r.Clears.Copies
	}
	if last := c.plan.Ends[len(c.plan.Ends)-1].Cleared; *last.Value != total {
		c.say("the plan clears %d and the rows %d", *last.Value, total)
	}
}

// copiesOf counts the installed copies of a package. A move names no location, so what a step says of
// one copy is only known where there is one.
func (c *account) copiesOf(name string) int {
	n := 0
	for _, node := range c.graph.Nodes {
		if node.Name == name {
			n++
		}
	}
	return n
}

// releases asks that no step states two releases for one copy, and that only a forced version and the
// removal of an override touch an entry that forces one. A forced version can raise the project's own declaration too.
func (c *account) releases() {
	for _, s := range c.plan.Steps {
		for _, e := range s.Edits {
			removesDeclaration := s.Kind == remediationplan.KindRemove && strings.HasPrefix(s.Source, "dep:")
			if raises := s.Forced != remediationplan.ForcedNo && !e.Forces && e.Value == s.Name && e.File == c.source().Manifest && e.Before != "" && e.Before != e.After; raises {
				c.seen["a declaration raised for a forced version"]++
				continue
			}
			if e.Forces != (s.Forced != remediationplan.ForcedNo || e.Removes && !removesDeclaration) {
				c.say("%s: forced is %s, edit %+v", s.ID, s.Forced, e)
			}
		}
		to := map[string]string{}
		for _, m := range s.Moves {
			if before, twice := to[m.Name]; twice && before != m.To && c.copiesOf(m.Name) == 1 {
				c.say("%s moves %s to %s and to %s", s.ID, m.Name, before, m.To)
			}
			to[m.Name] = m.To
		}
	}
}

// states says whether a step states the release of an action, or a higher one: a next step can move the
// copy higher, and the record then has that release only.
func states(s remediationplan.Step, a facts.PlanAction) bool {
	return slices.ContainsFunc(s.Moves, func(m remediationplan.Move) bool {
		return m.Name == a.Package && m.From == a.Current && model.CompareVersions(m.To, a.Target) >= 0
	})
}

func (c *account) stating(a facts.PlanAction) int {
	return slices.IndexFunc(c.plan.Steps, func(s remediationplan.Step) bool { return states(s, a) })
}

// clearing finds the row, other than a removal, that clears the copy of an action for a recommendation
// which asks for the action. Another recommendation can clear the copy too, by taking it away.
func (c *account) clearing(a facts.PlanAction) (digest.Record, bool) {
	for _, r := range c.records {
		if r.Clears == nil || r.Action == nil || r.Kind == digest.KindSet || removes(r) || !slices.Contains(a.Recommendations, r.Action.Recommendation) {
			continue
		}
		if slices.ContainsFunc(c.copies.Copies, func(x facts.Copy) bool { return x.Location == a.Location && slices.Contains(r.Clears.Refs, x.ID) }) {
			return r, true
		}
	}
	return digest.Record{}, false
}

func (c *account) action(name string, a facts.PlanAction) {
	switch a.Action {
	case "runtime-upgrade":
		if c.seen["runtime"]++; len(c.plan.Runtimes) != 1 || c.plan.Runtimes[0].TargetLine != a.Target {
			c.say("%s: %+v", name, c.plan.Runtimes)
		}
		return
	case "remove-override":
		want := remediationplan.Edit{File: "package.json", Value: a.Package, Before: a.Declaration, Removes: true, Forces: true}
		var in []string
		for _, s := range c.plan.Steps {
			if slices.Contains(s.Edits, want) {
				in = append(in, s.Kind)
			}
		}
		if len(in) != 1 {
			c.say("%s: removed in %d steps", name, len(in))
			return
		}
		c.seen["override removed in a "+in[0]]++
		return
	}
	switch at := c.stating(a); {
	case a.Target == "":
		c.say("%s: no target", name)
	case at < 0:
		c.seen["replaced by a removal"]++
		c.replaced(name, a)
	case slices.ContainsFunc(c.plan.Steps, func(s remediationplan.Step) bool { return s.Name == a.Package && states(s, a) }):
		c.seen["a step"]++
	default:
		if c.seen["a move"]++; c.movesRemoved(a) {
			c.seen["a move of what a removal leaves"]++
		}
		if r, asked := c.clearing(a); asked && !slices.ContainsFunc(c.plan.Steps, func(s remediationplan.Step) bool { return s.Source == r.ID && states(s, a) }) {
			c.say("%s: %s states it, and %s clears the copy", name, c.plan.Steps[at].ID, r.ID)
		}
	}
}

// movesRemoved says whether an action moves the copy of a declaration that a removal row takes out. When
// another step states it, that is the move of another declaration's recommendation.
func (c *account) movesRemoved(a facts.PlanAction) bool {
	return slices.ContainsFunc(c.records, func(r digest.Record) bool {
		return removes(r) && slices.ContainsFunc(a.Selectors, func(e facts.Edge) bool {
			return e.From == "" && e.Manifest == r.Project.Manifest && e.Name == r.Name
		})
	})
}

// replaced asks whether an action that nobody states is the one exception: an upgrade that a removal
// replaces, with what comes with it alone. No step applies a recommendation of it then, and no step of
// one clears the copy.
func (c *account) replaced(name string, a facts.PlanAction) {
	if !slices.ContainsFunc(c.records, removes) {
		c.say("%s: nobody states it", name)
	}
	// The removed row was the step of the upgrade that is about its declaration. A joint recommendation is about others
	// too, and the row of one of those can have the credit of the copy.
	if r, asked := c.clearing(a); asked && !(a.Declaration != "" && c.movesRemoved(a)) {
		c.say("%s: nobody states it, and %s clears the copy", name, r.ID)
	}
	for _, r := range *c.candidates.Recommendations {
		if !slices.Contains(a.Recommendations, r.ID) || c.copiesOf(r.Controller.Name) > 1 {
			continue
		}
		// Another recommendation can move the same copy. Then its step does not say that this one is applied.
		var own []facts.PlanAction
		for _, other := range c.candidates.Plan.Actions {
			if other.Location == r.Controller.To && other.Target != "" {
				own = append(own, other)
			}
		}
		if len(own) == 1 && c.stating(own[0]) >= 0 {
			c.say("%s: nobody states it, and the upgrade of %s is a step", name, r.Controller.Name)
		}
	}
}

func (c *chained) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "unused %v\n", c.unused)
	for _, e := range c.graph.Edges {
		fmt.Fprintf(&b, "  %s%s asks for %s %s at %s\n", e.From, e.Manifest, e.Name, e.Range, e.To)
	}
	for _, r := range *c.candidates.Recommendations {
		fmt.Fprintf(&b, "  recommendation %.6s about %s in %s\n", r.ID, r.Controller.Name, r.Controller.Manifest)
	}
	for i, a := range c.candidates.Plan.Actions {
		fmt.Fprintf(&b, "  actions[%d] %s %s to %q, edits %v, of %.6s\n", i, a.Action, a.Location, a.Target, a.ManifestEdit, a.Recommendations)
	}
	for _, r := range c.records {
		if r.Action != nil {
			fmt.Fprintf(&b, "  row %s %s %s to %q clears %d\n", r.ID, r.Basis, r.Action.Class, r.Action.Target, cleared(r).Copies)
		}
	}
	return b.String()
}

// Random projects run through the evaluator, the digest, the adapter and the shared package. Every action,
// row and member is accounted for from the saved data and the record, without the adapter's own balance.
//
// The generator makes npm projects only, with npm's range rules, and every copy is installed in 1.0.0. So no
// member has two versions. No planner gives an Option A here, and every project has rows: the source
// plan_actions is tested with saved samples and with projects made by hand.
func TestNothingIsLostFromTheEvaluatorToTheRecord(t *testing.T) {
	seen := map[string]int{}
	for _, seed := range []int64{11, 12, 13} {
		r := rand.New(rand.NewSource(seed))
		for n := range 500 {
			c := randomChained(r)
			if !c.run() {
				seen["refused by the digest"]++
				continue
			}
			for _, problem := range c.account(recordOf(t, c.source()).Projects[0], seen) {
				t.Errorf("seed %d, project %d: %s\n%s", seed, n, problem, c)
			}
		}
	}
	for _, kind := range []string{"a step", "a move", "runtime", "replaced by a removal", "override removed in a change", "override removed in a remove",
		"a move of what a removal leaves", "a declaration raised for a forced version"} {
		if seen[kind] == 0 {
			t.Errorf("no action became %q: %v", kind, seen)
		}
	}
	t.Log(seen)
}

// chainedOf makes a project of packages that are installed in 1.0.0 at the top. A package is declared
// where declared has its range.
func chainedOf(r registry, declared map[string]string, affected ...string) *chained {
	c := newChained()
	c.registry = r
	for _, name := range slices.Sorted(maps.Keys(r)) {
		c.install(name, at(name))
		for _, child := range slices.Sorted(maps.Keys(r[name]["1.0.0"])) {
			c.edge(at(name), at(child), "", child, r[name]["1.0.0"][child])
		}
		if rng, is := declared[name]; is {
			c.edge("", at(name), "package.json", name, rng)
		}
	}
	for _, name := range affected {
		c.affected[name] = "<1.0.5"
	}
	return c
}

// record runs a project and accounts for it.
func (c *chained) record(t *testing.T, name string) remediationplan.Project {
	t.Helper()
	if !c.run() {
		t.Fatalf("%s: the digest does not balance", name)
	}
	p := recordOf(t, c.source()).Projects[0]
	for _, problem := range c.account(p, map[string]int{}) {
		t.Errorf("%s: %s\n%s", name, problem, c)
	}
	if p.NoPlan != nil {
		t.Fatalf("%s: no plan: %+v\n%s", name, *p.NoPlan, c)
	}
	return p
}

// words are the actions of the plan, as "word package".
func (c *chained) words() []string {
	var out []string
	for _, a := range c.candidates.Plan.Actions {
		out = append(out, a.Action+" "+a.Package)
	}
	return out
}

func namesOf(moves []remediationplan.Move) []string {
	var out []string
	for _, m := range moves {
		out = append(out, m.Name)
	}
	return out
}

// The project's own override holds a copy that an upgrade would clear. The evaluator asks for its
// removal, and the record has it as an edit that removes a value.
func TestOverrideIsRemovedByAnEdit(t *testing.T) {
	leaf := func() map[string]map[string]string { return map[string]map[string]string{"1.0.0": {}, "1.0.5": {}} }
	owner := func(next string) registry {
		return registry{"one": leaf(), "two": leaf(), "owner": {"1.0.0": {"one": "1.0.0", "two": "1.0.0"}, next: {"one": "1.0.5", "two": "1.0.5"}}}
	}
	gone := remediationplan.Edit{File: "package.json", Value: "one", Before: "1.0.0", Removes: true, Forces: true}
	const row = "dep:package.json:owner"

	c := chainedOf(owner("1.1.0"), map[string]string{"owner": "1.0.0"}, "one", "two")
	c.hold("one", "1.0.0")
	p := c.record(t, "the upgrade is a row")
	if words := c.words(); !slices.Equal(words, []string{"parent-upgrade owner", "remove-override one", "child-refresh two"}) {
		t.Fatalf("the plan has %v", words)
	}
	s := stepOf(t, p, row)
	if want := []remediationplan.Edit{{File: "package.json", Value: "owner", Before: "1.0.0", Target: "1.1.0"}, gone}; len(p.Steps) != 1 ||
		s.Kind != remediationplan.KindChange || !slices.Equal(s.Edits, want) || !slices.Equal(namesOf(s.Moves), []string{"owner", "two"}) || value(s.Clears) != "1" ||
		says(s, "edits.target", remediationplan.ReasonPackageManagerDecides) {
		t.Errorf("%d steps, %+v", len(p.Steps), s)
	}
	// Without rows the action's own step has the edit.
	saved := c.source()
	saved.CopiesComputed, saved.Records = false, nil
	if s := stepOf(t, planned(t, saved), "parent-upgrade:"+at("owner")); len(s.Edits) != 2 || s.Edits[1] != gone {
		t.Errorf("%+v", s)
	}

	// The upgrade refreshes the owner, and no declaration changes. The step then changes a file that a person keeps.
	c = chainedOf(owner("1.0.5"), map[string]string{"owner": "^1.0.0"}, "one", "two", "owner")
	c.hold("one", "1.0.0")
	s = stepOf(t, c.record(t, "the upgrade is a refresh"), "pkg:.:refresh:owner")
	if s.Kind != remediationplan.KindChange || len(s.Edits) != 2 || s.Edits[0].File != "package-lock.json" || s.Edits[1] != gone {
		t.Errorf("%+v", s)
	}

	// The owner is removed, so no step upgrades it. The override still stands in the file.
	c = chainedOf(owner("1.1.0"), map[string]string{"owner": "1.0.0"}, "one", "two")
	c.hold("one", "1.0.0")
	c.unused = []string{"owner"}
	p = c.record(t, "the owner is removed")
	s = stepOf(t, p, "remove-override:"+at("one"))
	if len(p.Steps) != 2 || s.Kind != remediationplan.KindRemove || s.Source != "plan.actions[1]" || !slices.Equal(s.Edits, []remediationplan.Edit{gone}) ||
		len(s.Needs) != 0 || len(s.Moves) != 0 || value(s.Clears) != "0" || unitOf(t, p, s.ID).Kind != remediationplan.UnitRemovals {
		t.Errorf("%d steps, %+v", len(p.Steps), s)
	}

	// One override holds two copies, so the plan asks twice. It is removed once.
	c = chainedOf(owner("1.1.0"), map[string]string{"owner": "1.0.0"}, "one", "two")
	c.registry["other"] = map[string]map[string]string{"1.0.0": {"one": "1.0.0", "two": "1.0.0"}, "1.1.0": {"one": "1.0.5", "two": "1.0.5"}}
	c.install("other", at("other"))
	c.edge("", at("other"), "package.json", "other", "1.0.0")
	for _, name := range []string{"one", "two"} {
		c.install(name, at("other", name))
		c.edge(at("other"), at("other", name), "", name, "1.0.0")
	}
	c.hold("one", "1.0.0")
	p = c.record(t, "two copies")
	if n := len(slices.DeleteFunc(c.words(), func(w string) bool { return w != "remove-override one" })); n != 2 || len(p.Steps) != 2 {
		t.Errorf("%d steps, the plan has %v", len(p.Steps), c.words())
	}
}

// The held package has a declaration of its own, and a next step changes that. Its row stands for what
// moves the copy, and not for the removal of the override, which has the same name and file.
func TestOverrideOfADeclaredPackageIsRemoved(t *testing.T) {
	c := chainedOf(registry{
		"owner": {"1.0.0": {"mid": "^1.0.0"}, "1.0.5": {"mid": "^1.0.5"}},
		"mid":   {"1.0.0": {"held": "^1.0.0"}, "1.0.5": {"held": "^1.0.5"}},
		"held":  {"1.0.0": {"kid": "1.0.0"}, "1.0.5": {"kid": "^1.0.5"}},
		"kid":   {"1.0.0": {}, "1.0.5": {}},
	}, map[string]string{"owner": "1.0.0", "held": ">=1.0.0"}, "owner", "held", "kid")
	c.hold("held", "1.0.0")
	p := c.record(t, "a declared package")
	if words := c.words(); !slices.Equal(words, []string{"direct-upgrade owner", "intermediate-refresh mid", "remove-override held"}) {
		t.Fatalf("the plan has %v", words)
	}
	for name, want := range map[string][]remediationplan.Edit{
		"held": {{File: "package.json", Value: "held", Before: ">=1.0.0", Target: "1.0.5"}},
		"owner": {{File: "package.json", Value: "owner", Before: "1.0.0", Target: "1.0.5"},
			{File: "package.json", Value: "held", Before: "1.0.0", Removes: true, Forces: true}},
	} {
		if s := stepOf(t, p, "dep:package.json:"+name); s.Kind != remediationplan.KindChange || !slices.Equal(s.Edits, want) {
			t.Errorf("%s: %s, %+v", name, s.Kind, s.Edits)
		}
	}
}

// A LIMIT, and not what should be. Audit offers and credits an upgrade of held, which the project's own override
// forbids (https://github.com/zazzcode/zazzles/issues/900), and the record states it as saved. Where owner leaves its
// line, held stands below the step that removes the override. When Audit no longer offers it, this test fails, and the
// limit in D-4 can go.
func TestStepOfAHeldPackageCanStandBelowTheRemoval(t *testing.T) {
	c := chainedOf(registry{
		"owner": {"1.0.0": {"mid": "^1.0.0"}, "2.0.0": {"mid": "^1.0.5"}},
		"mid":   {"1.0.0": {"held": "^1.0.0"}, "1.0.5": {"held": "^1.0.5"}},
		"held":  {"1.0.0": {"kid": "1.0.0"}, "1.0.5": {"kid": "^1.0.5"}},
		"kid":   {"1.0.0": {}, "1.0.5": {}},
	}, map[string]string{"owner": "1.0.0", "held": ">=1.0.0"}, "owner", "held", "kid")
	c.affected["owner"] = "<2.0.0"
	c.hold("held", "1.0.0")
	p := c.record(t, "the override goes with a migration")
	held, owner := stepOf(t, p, "dep:package.json:held"), stepOf(t, p, "dep:package.json:owner")
	if held.Place != remediationplan.PlaceCommon || held.Edits[0].Target != "1.0.5" || value(held.Clears) != "1" || len(held.Needs) != 0 ||
		!says(held, "clears", remediationplan.ReasonJudgedWithWholePlan) {
		t.Errorf("held in %s: %+v", held.Place, held)
	}
	if want := (remediationplan.Edit{File: "package.json", Value: "held", Before: "1.0.0", Removes: true, Forces: true}); owner.Place != remediationplan.PlaceOptionB ||
		!slices.Contains(owner.Edits, want) {
		t.Errorf("owner in %s: %+v", owner.Place, owner.Edits)
	}
}

// A removal takes the place of the upgrade that is about its declaration, and of nothing else.
func TestRemovalTakesTheUpgradeOfItsOwnDeclaration(t *testing.T) {
	// Another package asks for the removed one, whose copy and child move with that package's upgrade.
	c := chainedOf(registry{
		"top":   {"1.0.0": {"mid": ">=1.0.0"}, "1.0.5": {"mid": "^1.0.5"}},
		"mid":   {"1.0.0": {"child": "1.0.0"}, "1.0.5": {"child": "^1.0.5"}},
		"child": {"1.0.0": {}, "1.0.5": {}},
	}, map[string]string{"top": "~1.0.0", "mid": "^1.0.0"}, "top", "child")
	c.unused = []string{"mid"}
	p := c.record(t, "another package asks for it")
	if words := c.words(); !slices.Equal(words, []string{"range-refresh top", "intermediate-refresh mid", "child-refresh child"}) {
		t.Fatalf("the plan has %v", words)
	}
	if s := stepOf(t, p, "pkg:.:refresh:top"); !slices.Equal(namesOf(s.Moves), []string{"top", "mid", "child"}) || value(s.Clears) != "2" {
		t.Errorf("%+v", s)
	}
	if s := stepOf(t, p, "dep:package.json:mid"); len(s.Moves) != 0 || value(s.Clears) != "0" {
		t.Errorf("%+v", s)
	}

	// Another package asks for the removed one, and nothing changes that package. The copy still gets its own refresh,
	// which is a step and carries the child.
	c = chainedOf(registry{
		"top":   {"1.0.0": {"mid": "^1.0.0"}},
		"mid":   {"1.0.0": {"child": "1.0.0"}, "1.0.5": {"child": "^1.0.5"}},
		"child": {"1.0.0": {}, "1.0.5": {}},
	}, map[string]string{"top": "1.0.0", "mid": "^1.0.0"}, "mid", "child")
	c.unused = []string{"mid"}
	if s := stepOf(t, c.record(t, "its copy is refreshed"), "pkg:.:refresh:mid"); !slices.Equal(namesOf(s.Moves), []string{"mid", "child"}) {
		t.Errorf("%+v", s)
	}

	// A step of a replaced recommendation is still in the plan, and Audit credits it with the copy that comes with it.
	credited := &project{}
	beside := upgrade("beside", "1.2.0", "r")
	beside.Action, beside.Declaration, beside.ManifestEdit, beside.ManifestEdits = "intermediate-refresh", "", false, nil
	credited.do(upgrade("gone", "2.0.0", "r"), beside, refresh("child", "1.0.0@child", "1.2.0", "r"), refresh("lost", "1.0.0@lost", "1.2.0", "r"))
	credited.add(row("gone", digest.ClassRemove, "", ""), row("beside", digest.ClassParent, "1.2.0", "minor", func(r *digest.Record) {
		r.Clears = &digest.Cleared{Copies: 1, Refs: ids("1.0.0@child")}
	}))
	if s := stepOf(t, planned(t, credited.source()), "dep:app/wanted.json:beside"); !slices.Equal(namesOf(s.Moves), []string{"beside", "child"}) {
		t.Errorf("moves %+v", s.Moves)
	}

	// The recommendation is about a dependency that nothing moves. Its other actions stay where a step of it is, and
	// without one nothing applies them: the removed row was the step.
	for _, stays := range []bool{true, false} {
		p := &project{}
		along := upgrade("gone", "1.2.0", "r")
		along.Action, along.Declaration, along.ManifestEdit, along.ManifestEdits = "intermediate-refresh", "", false, nil
		p.do(along, refresh("side", "1.0.0@side", "1.2.0", "r"), upgrade("other", "1.2.0", "s"))
		p.add(row("gone", digest.ClassRemove, "", ""), row("other", digest.ClassBump, "1.2.0", "minor"))
		steps, want := 2, []string{"other"}
		id := "dep:app/wanted.json:other"
		if stays {
			p.do(refresh("child", "1.0.0@child", "1.2.0", "r"))
			p.set(digest.ClassRefresh, member("child", "1.2.0", "1.0.0@child"))
			steps, id, want = 3, "pkg:app:child", []string{"child", "gone", "side"}
		}
		plan := planned(t, p.source())
		if s := stepOf(t, plan, id); len(plan.Steps) != steps || !slices.Equal(namesOf(s.Moves), want) {
			t.Errorf("another step %v: %d steps, %s moves %+v", stays, len(plan.Steps), id, s.Moves)
		}
	}
}
