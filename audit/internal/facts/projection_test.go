package facts

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

const runnerLoc = "node_modules/runner"

// AC1: a controller whose later line drops an affected child and adds a clean replacement.
func TestProjectionDropsChild(t *testing.T) {
	graph, project, evidence := loadProjection(t, "drops-child")
	rec := recommendationFor(t, evaluateProjection(graph, project, evidence, projectionPolicy()), runnerLoc)
	if rec.Status != candidateFound || len(rec.Actions) == 0 || rec.Actions[0].Target != "2.0.0" || !rec.RequiresResolution {
		t.Fatalf("projected target was not selected: %+v", rec)
	}
	entry, ok := copyEntry(rec.Covered, "node_modules/oldhttp")
	if !ok || entry.Reason != "removed_by_target" || entry.Target != "" {
		t.Fatalf("dropped child was not covered removed_by_target: %+v", rec.Covered)
	}
	p := rec.Projection
	if p == nil || p.Target != "2.0.0" || p.Reused != 1 || p.Fetched != 2 || p.Packages != 3 || len(p.Introduces) != 0 {
		t.Fatalf("projection companion: %+v", p)
	}
	trial, ok := trialFor(rec, "2.0.0")
	if !ok || !trial.Projected || trial.Status != candidateFound || trial.Covered != 1 || trial.Remaining == nil || *trial.Remaining != 0 ||
		slices.Contains(trial.Held, "changed_dependency_route") {
		t.Fatalf("projected trial: %+v", trial)
	}
	if rec.AdvisoryScope != "complete-for-snapshot" {
		t.Fatalf("advisory scope: %s", rec.AdvisoryScope)
	}
}

// AC2: the projected tree keeps the child's name at a clean version, reused or new, or at an
// affected version.
func TestProjectionReplacesChild(t *testing.T) {
	nested := "node_modules/runner/node_modules/oldhttp"
	cases := []struct {
		name    string
		setup   func(*Graph, *model.Project, *projectionEvidence)
		at      string
		covered bool
		reason  string
		target  string
		becomes string
	}{
		{name: "clean new version", at: "node_modules/oldhttp", covered: true, reason: replacedByTarget, target: "2.0.0",
			setup: func(_ *Graph, _ *model.Project, e *projectionEvidence) {
				setRelease(e, "oldhttp", "2.0.0", deps())
				setRelease(e, "runner", "2.0.0", deps("oldhttp", "^2.0.0", "helper", "^1.1.0"))
			}},
		{name: "clean reused locked copy", at: nested, covered: true, reason: replacedByTarget, target: "2.0.0", becomes: "node_modules/oldhttp",
			setup: func(g *Graph, _ *model.Project, e *projectionEvidence) {
				nestUnderRunner(g, nested)
				g.Nodes["node_modules/oldhttp"] = Node{Location: "node_modules/oldhttp", Name: "oldhttp", Version: "2.0.0", Public: true}
				g.Edges = append(g.Edges, Edge{Manifest: "package.json", To: "node_modules/oldhttp", Name: "oldhttp", Range: "^2.0.0", Kind: "dev"})
				setRelease(e, "oldhttp", "2.0.0", deps())
				setRelease(e, "oldhttp", "2.1.0", deps())
				setRelease(e, "runner", "2.0.0", deps("oldhttp", "^2.0.0", "helper", "^1.1.0"))
			}},
		// A copy a fresh package reuses stays at its location; the member rule judges it on that
		// package's selector, which admits no clearing release.
		{name: "affected copy reused beneath a new package", at: nested, reason: "no_clearing_child_release",
			setup: func(g *Graph, _ *model.Project, e *projectionEvidence) {
				nestUnderRunner(g, nested)
				setRelease(e, "newhttp", "1.2.0", deps("oldhttp", "1.0.0"))
			}},
		{name: "affected new version", at: "node_modules/oldhttp", reason: projectedAffected, target: "1.5.0",
			setup: func(_ *Graph, p *model.Project, e *projectionEvidence) {
				p.Libraries[0].Advisories[0].Affected = "<=1.5.0"
				setRelease(e, "oldhttp", "1.5.0", deps())
				setRelease(e, "runner", "2.0.0", deps("oldhttp", "^1.1.0", "helper", "^1.1.0"))
			}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			graph, project, evidence := loadProjection(t, "drops-child")
			c.setup(&graph, &project, evidence)
			trial := projectedTrialFor(t, graph, project, evidence, projectionPolicy(), runnerLoc, "2.0.0")
			list := trial.Remaining
			if c.covered {
				list = trial.Covered
			}
			entry, ok := copyEntry(list, c.at)
			if !ok || entry.Reason != c.reason || entry.Target != c.target || entry.Becomes != c.becomes {
				t.Fatalf("entry for %s: %+v (trial %+v)", c.at, entry, trial)
			}
			if c.covered && (trial.AdvisoryScope != "complete-for-snapshot" || trial.Status != candidateFound) {
				t.Fatalf("complete projection: %+v", trial)
			}
			if c.covered && slices.ContainsFunc(trial.Actions, func(a RecommendationAction) bool { return a.Action == "child-refresh" }) {
				t.Fatalf("a replaced copy is not a child refresh: %+v", trial.Actions)
			}
			if c.target == "1.5.0" && (len(trial.projection.Introduces) != 1 || trial.projection.Introduces[0].Version != "1.5.0") {
				t.Fatalf("introduced version: %+v", trial.projection.Introduces)
			}
		})
	}
}

// nestUnderRunner moves the affected oldhttp copy beneath the runner.
func nestUnderRunner(g *Graph, nested string) {
	node := g.Nodes["node_modules/oldhttp"]
	delete(g.Nodes, "node_modules/oldhttp")
	node.Location = nested
	g.Nodes[nested] = node
	for i, edge := range g.Edges {
		if edge.To == "node_modules/oldhttp" {
			g.Edges[i].To = nested
		}
	}
}

// AC3: a copy another declared dependency reaches stays; a bundled copy keeps today's rule.
func TestProjectionSharedCopyStays(t *testing.T) {
	graph, project, evidence := loadProjection(t, "drops-child")
	graph.Nodes["node_modules/other"] = Node{Location: "node_modules/other", Name: "other", Version: "1.0.0", Public: true}
	graph.Edges = append(graph.Edges,
		Edge{Manifest: "package.json", To: "node_modules/other", Name: "other", Range: "1.0.0", Kind: "prod"},
		Edge{From: "node_modules/other", To: "node_modules/oldhttp", Name: "oldhttp", Range: "^1.0.0", Kind: "prod"})
	vendored := runnerLoc + "/node_modules/vend"
	yes := true
	graph.Nodes[vendored] = Node{Location: vendored, Name: "vend", Version: "1.0.0", Public: true, Bundled: &yes, BundleOwner: runnerLoc}
	graph.Edges = append(graph.Edges, Edge{From: runnerLoc, To: vendored, Name: "vend", Range: "1.0.0", Kind: "prod"})
	vend := flaggedProject("vend", "1.0.0", "1.0.0")
	project.Libraries = append(project.Libraries, vend.Libraries...)
	trial := projectedTrialFor(t, graph, project, evidence, projectionPolicy(), runnerLoc, "2.0.0")
	if entry, ok := copyEntry(trial.Remaining, "node_modules/oldhttp"); !ok || entry.Reason != separateControllerReason {
		t.Fatalf("shared copy: %+v", trial)
	}
	if entry, ok := copyEntry(trial.Remaining, vendored); !ok || entry.Reason != "bundle_unverified" {
		t.Fatalf("bundled copy did not keep today's rule: %+v", trial)
	}
}

// AC4: reuse follows the package manager for npm, pnpm and Composer.
func TestProjectionReusesLockedCopies(t *testing.T) {
	type fixture struct {
		graph   Graph
		project model.Project
		source  *projectionEvidence
		policy  VersionPolicy
		root    string
		helper  string
	}
	npmFixture := func(t *testing.T) fixture {
		graph, project, evidence := loadProjection(t, "drops-child")
		return fixture{graph, project, evidence, projectionPolicy(), runnerLoc, "node_modules/helper"}
	}
	pnpmFixture := func(t *testing.T) fixture {
		f := npmFixture(t)
		renamed := Graph{Nodes: map[string]Node{}}
		rename := map[string]string{runnerLoc: "runner@1.0.0", "node_modules/oldhttp": "oldhttp@1.0.0", "node_modules/helper": "helper@1.2.0"}
		for location, node := range f.graph.Nodes {
			node.Location, node.Ecosystem = rename[location], "pnpm"
			renamed.Nodes[rename[location]] = node
		}
		for _, edge := range f.graph.Edges {
			edge.From, edge.To = rename[edge.From], rename[edge.To]
			renamed.Edges = append(renamed.Edges, edge)
		}
		f.graph, f.root, f.helper = renamed, "runner@1.0.0", "helper@1.2.0"
		return f
	}
	composerFixture := func(t *testing.T) fixture {
		f := npmFixture(t)
		renamed := Graph{Nodes: map[string]Node{}}
		names := map[string]string{"runner": "acme/runner", "oldhttp": "acme/oldhttp", "helper": "acme/helper", "newhttp": "acme/newhttp", "tinyutil": "acme/tinyutil"}
		for _, node := range f.graph.Nodes {
			node.Name, node.Location, node.Ecosystem = names[node.Name], "vendor/"+names[node.Name], "php"
			renamed.Nodes[node.Location] = node
		}
		for _, edge := range f.graph.Edges {
			if edge.From != "" {
				edge.From = "vendor/" + names[f.graph.Nodes[edge.From].Name]
			}
			edge.To, edge.Name = "vendor/"+names[edge.Name], names[edge.Name]
			edge.Manifest = map[bool]string{true: "composer.json", false: ""}[edge.Manifest != ""]
			renamed.Edges = append(renamed.Edges, edge)
		}
		packages := map[string]ReleaseSnapshot{}
		for name, snapshot := range f.source.packages {
			releases := map[string]Release{}
			for version, rel := range snapshot.Releases {
				renamedDeps := map[string]string{}
				for dep, selector := range rel.Dependencies {
					renamedDeps[names[dep]] = selector
				}
				rel.Dependencies = renamedDeps
				releases[version] = rel
			}
			snapshot.Releases = releases
			packages[names[name]] = snapshot
		}
		project := f.project
		project.Ecosystem = "php"
		project.Libraries[0].Name = "acme/oldhttp"
		policy := composerPolicy()
		f.graph, f.project, f.source, f.policy, f.root, f.helper = renamed, project, newProjectionEvidence(packages), policy, "vendor/acme/runner", "vendor/acme/helper"
		return f
	}
	for name, build := range map[string]func(*testing.T) fixture{"npm": npmFixture, "pnpm": pnpmFixture, "composer": composerFixture} {
		t.Run(name, func(t *testing.T) {
			f := build(t)
			helperName := f.graph.Nodes[f.helper].Name
			runner := f.graph.Nodes[f.root].Name
			newhttp := map[bool]string{true: "acme/newhttp", false: "newhttp"}[name == "composer"]
			setRelease(f.source, helperName, "1.3.0", deps())
			trial := projectedTrialFor(t, f.graph, f.project, f.source, f.policy, f.root, "2.0.0")
			if trial.projection.Stop != "" || len(trial.projection.Packages[helperName]) != 1 ||
				!trial.projection.Packages[helperName][0].Reused || trial.projection.Packages[helperName][0].Version != "1.2.0" {
				t.Fatalf("admitted locked copy was not reused: %+v", trial.projection)
			}
			// A selector that excludes the locked copy resolves the highest admitted release.
			setRelease(f.source, helperName, "2.0.0", deps())
			setRelease(f.source, helperName, "2.1.0", deps())
			setRelease(f.source, runner, "2.0.0", Release{Dependencies: map[string]string{newhttp: "^1.0.0", helperName: "^2.0.0"}})
			trial = projectedTrialFor(t, f.graph, f.project, f.source, f.policy, f.root, "2.0.0")
			got := trial.projection.Packages[helperName]
			if trial.projection.Stop != "" || len(got) != 1 || got[0].Reused || got[0].Version != "2.1.0" {
				t.Fatalf("excluded locked copy was not resolved afresh: %+v", trial.projection)
			}
		})
	}
}

// AC5: a projection that introduces an affected version is never selected.
func TestProjectionIntroducesAffected(t *testing.T) {
	graph, project, evidence := loadProjection(t, "drops-child")
	tiny := evidence.packages["tinyutil"]
	tiny.Advisories = []PackageAdvisory{{ID: "GHSA-tiny-0001", Affected: []model.OSVAffected{{Ecosystem: "npm", Package: "tinyutil",
		Ranges: []model.OSVRange{{Type: "SEMVER", Events: []model.OSVRangeEvent{{Introduced: "0"}, {Fixed: "2.2.0"}}}}}}}}
	evidence.packages["tinyutil"] = tiny
	rec := recommendationFor(t, evaluateProjection(graph, project, evidence, projectionPolicy()), runnerLoc)
	if rec.Projection != nil || rec.Status == candidateFound {
		t.Fatalf("a projection that introduces an affected version was selected: %+v", rec)
	}
	i := slices.IndexFunc(rec.Alternatives, func(a RecommendationAlternative) bool { return a.Target == "2.0.0" })
	if i < 0 || rec.Alternatives[i].Reason != introducesAffected || !rec.Alternatives[i].Projected || rec.Alternatives[i].Kind != "full_coverage" {
		t.Fatalf("introducing projection is not an alternative: %+v", rec.Alternatives)
	}
	trial := projectedTrialFor(t, graph, project, evidence, projectionPolicy(), runnerLoc, "2.0.0")
	introduced := trial.projection.Introduces
	if len(introduced) != 1 || introduced[0].Name != "tinyutil" || introduced[0].Version != "2.1.0" ||
		!slices.Equal(introduced[0].AdvisoryIDs, []string{"GHSA-tiny-0001"}) {
		t.Fatalf("introduces: %+v", introduced)
	}
}

// AC5: a projection whose advisory scope is partial clears nothing and is never selected.
func TestProjectionPartialAdvisoryScope(t *testing.T) {
	graph, project, evidence := loadProjection(t, "drops-child")
	newhttp := evidence.packages["newhttp"]
	newhttp.AdvisoriesComplete = false
	evidence.packages["newhttp"] = newhttp
	rec := recommendationFor(t, evaluateProjection(graph, project, evidence, projectionPolicy()), runnerLoc)
	if rec.Projection != nil || rec.Status == candidateFound {
		t.Fatalf("a partial projection was selected: %+v", rec)
	}
	trial, ok := trialFor(rec, "2.0.0")
	if !ok || !trial.Projected || trial.Covered != 0 || !slices.Contains(trial.Held, advisoryScopePartial) {
		t.Fatalf("partial projection counted copies: %+v", trial)
	}
	i := slices.IndexFunc(rec.Alternatives, func(a RecommendationAlternative) bool { return a.Target == "2.0.0" })
	if i < 0 || rec.Alternatives[i].Reason != advisoryScopePartial || rec.Alternatives[i].Covered != 0 {
		t.Fatalf("partial projection is not an alternative: %+v", rec.Alternatives)
	}
}

// AC6: each stop reason comes from its cause and claims no copy clear.
func TestProjectionStops(t *testing.T) {
	cases := map[string]func(*Graph, *model.Project, *projectionEvidence) (VersionPolicy, string){
		projectionLimit: func(_ *Graph, _ *model.Project, e *projectionEvidence) (VersionPolicy, string) {
			chain(e, "newhttp", 2100)
			return projectionPolicy(), runnerLoc
		},
		projectionIncomplete: func(_ *Graph, _ *model.Project, e *projectionEvidence) (VersionPolicy, string) {
			delete(e.packages, "newhttp")
			return projectionPolicy(), runnerLoc
		},
		projectionOpaque: func(_ *Graph, _ *model.Project, e *projectionEvidence) (VersionPolicy, string) {
			setRelease(e, "runner", "2.0.0", deps("newhttp", "git+https://example.invalid/newhttp.git", "helper", "^1.1.0"))
			return projectionPolicy(), runnerLoc
		},
		projectionSelector: func(_ *Graph, _ *model.Project, e *projectionEvidence) (VersionPolicy, string) {
			setRelease(e, "runner", "2.0.0", deps("newhttp", "~>1.0", "helper", "^1.1.0"))
			return projectionPolicy(), runnerLoc
		},
		projectionPeerHold: func(_ *Graph, _ *model.Project, e *projectionEvidence) (VersionPolicy, string) {
			rel := deps("tinyutil", "^2.0.0")
			rel.PeerDependencies = map[string]string{"tinyutil": "^1.0.0"}
			setRelease(e, "newhttp", "1.2.0", rel)
			return projectionPolicy(), runnerLoc
		},
	}
	for reason, setup := range cases {
		t.Run(reason, func(t *testing.T) {
			graph, project, evidence := loadProjection(t, "drops-child")
			policy, root := setup(&graph, &project, evidence)
			assertStopped(t, projectedTrialFor(t, graph, project, evidence, policy, root, "2.0.0"), reason)
		})
	}
	t.Run("a package locked only as a vendored copy is resolved from the registry", func(t *testing.T) {
		graph, project, evidence := loadProjection(t, "drops-child")
		yes := true
		vendored := "node_modules/other/node_modules/tinyutil"
		graph.Nodes[vendored] = Node{Location: vendored, Name: "tinyutil", Version: "2.0.0", Bundled: &yes, BundleOwner: "node_modules/other"}
		trial := projectedTrialFor(t, graph, project, evidence, projectionPolicy(), runnerLoc, "2.0.0")
		if trial.projection.Stop != "" || trial.Status != candidateFound || trial.projection.Fetched != 2 {
			t.Fatalf("vendored-only package held the projection: %+v", trial.projection)
		}
	})
	t.Run(projectionConflict, func(t *testing.T) {
		graph, project, evidence := composerConflictFixture()
		assertStopped(t, projectedTrialFor(t, graph, project, evidence, composerPolicy(), "vendor/acme/runner", "2.0.0"), projectionConflict)
	})
}

func assertStopped(t *testing.T, trial Recommendation, reason string) {
	t.Helper()
	held := recommendationTrial("2.0.0", trial).Held
	if trial.projection.Stop != reason || trial.Status != unknown || len(trial.Covered) != 0 || !slices.Contains(held, reason) {
		t.Fatalf("stop %s: %+v held %v", reason, trial, held)
	}
}

// chain makes the named package the head of a chain of n packages outside the lock.
func chain(e *projectionEvidence, head string, n int) {
	name := head
	for i := 0; i < n; i++ {
		next := "chain-" + itoa(i)
		setRelease(e, name, "1.2.0", deps(next, "^1.0.0"))
		name = next
	}
	setRelease(e, name, "1.2.0", deps())
}

func itoa(i int) string {
	digits := []byte{}
	for {
		digits = append([]byte{byte('0' + i%10)}, digits...)
		i /= 10
		if i == 0 {
			return string(digits)
		}
	}
}

// composerConflictFixture: the runner's 2.x line requires acme/helper ^2.0 and a new package
// that requires acme/helper ^1.0, which no single version satisfies.
func composerConflictFixture() (Graph, model.Project, *projectionEvidence) {
	graph := Graph{Nodes: map[string]Node{
		"vendor/acme/runner":  {Location: "vendor/acme/runner", Name: "acme/runner", Version: "1.0.0", Public: true, Ecosystem: "php"},
		"vendor/acme/oldhttp": {Location: "vendor/acme/oldhttp", Name: "acme/oldhttp", Version: "1.0.0", Public: true, Ecosystem: "php"},
		"vendor/acme/helper":  {Location: "vendor/acme/helper", Name: "acme/helper", Version: "1.2.0", Public: true, Ecosystem: "php"},
	}, Edges: []Edge{
		{Manifest: "composer.json", To: "vendor/acme/runner", Name: "acme/runner", Range: "^1.0", Kind: "prod"},
		{From: "vendor/acme/runner", To: "vendor/acme/oldhttp", Name: "acme/oldhttp", Range: "^1.0", Kind: "prod"},
		{From: "vendor/acme/runner", To: "vendor/acme/helper", Name: "acme/helper", Range: "^1.0", Kind: "prod"},
	}}
	project := flaggedProject("acme/oldhttp", "1.0.0", "1.0.0")
	project.Ecosystem = "php"
	evidence := newProjectionEvidence(map[string]ReleaseSnapshot{})
	setRelease(evidence, "acme/runner", "1.0.0", deps("acme/oldhttp", "^1.0", "acme/helper", "^1.0"))
	setRelease(evidence, "acme/runner", "2.0.0", deps("acme/helper", "^2.0", "acme/newx", "^1.0"))
	setRelease(evidence, "acme/oldhttp", "1.0.0", deps())
	setRelease(evidence, "acme/helper", "1.2.0", deps())
	setRelease(evidence, "acme/helper", "2.1.0", deps())
	setRelease(evidence, "acme/newx", "1.0.0", deps("acme/helper", "^1.0"))
	return graph, project, evidence
}
