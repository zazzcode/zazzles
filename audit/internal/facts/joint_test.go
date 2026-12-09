package facts

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

const (
	frameLoc = "node_modules/frame"
	kitLoc   = "node_modules/kit"
)

// AC1: two controllers that each leave a shared affected copy alone; their later releases
// together no longer install it.
func TestJointRemovesSharedCopy(t *testing.T) {
	graph, project, evidence := loadRecommendationFixture(t, "joint", "shared-copy")
	result := evaluateProjection(graph, project, evidence, projectionPolicy())
	if len(result.Joint) != 1 {
		t.Fatalf("joint entries: %+v", result.Joint)
	}
	joint := result.Joint[0]
	if joint.Origin != "shared_residual" || joint.Status != candidateFound || joint.Added != 1 {
		t.Fatalf("joint recommendation: %+v", joint)
	}
	if len(joint.Covered) != 1 || joint.Covered[0].Location != "node_modules/oldcore" || joint.Covered[0].Reason != "removed_by_target" {
		t.Fatalf("joint covered: %+v", joint.Covered)
	}
	targets := map[string]string{}
	for _, c := range joint.Controllers {
		targets[c.Location] = c.Target
	}
	if targets[frameLoc] != "2.0.0" || targets[kitLoc] != "2.0.0" {
		t.Fatalf("joint targets: %+v", joint.Controllers)
	}
	plan := result.Plan
	if plan == nil || !slices.Equal(plan.Joint, []string{joint.ID}) {
		t.Fatalf("plan did not pick the joint recommendation: %+v", plan)
	}
	if !slices.Contains(plan.Covered, "node_modules/oldcore") || slices.ContainsFunc(plan.Remaining, func(c RecommendationCopy) bool {
		return c.Location == "node_modules/oldcore"
	}) {
		t.Fatalf("shared copy not covered by the plan: covered %v remaining %+v", plan.Covered, plan.Remaining)
	}
	// Each member's root action is checked against its own manifest edge: ^1.0.0 excludes 2.0.0.
	for _, location := range []string{frameLoc, kitLoc} {
		i := slices.IndexFunc(plan.Actions, func(a PlanAction) bool { return a.Location == location && a.Target == "2.0.0" })
		if i < 0 {
			t.Fatalf("no plan action moves %s: %+v", location, plan.Actions)
		}
		a := plan.Actions[i]
		if a.Joint != joint.ID || !a.ManifestEdit || len(a.ManifestEdits) != 1 || a.ManifestEdits[0].To != location {
			t.Fatalf("member action %s: %+v", location, a)
		}
	}
	// The copies of both members' subtrees are evaluated: kitdep, under kit only, stays covered.
	if !slices.Contains(plan.Covered, "node_modules/kitdep") {
		t.Fatalf("kit's own copy lost: %v", plan.Covered)
	}
	checkPartition(t, result)
	checkCompanionSchema(t, result)
}

// checkCompanionSchema validates the project's candidates, in a companion of their own, against
// the remediation schema.
func checkCompanionSchema(t *testing.T, result ProjectCandidates) {
	t.Helper()
	doc := map[string]any{"schema": "zazzles.audit.remediation/v1", "projects": []any{}, "candidates": []ProjectCandidates{result}}
	if err := schema.Validate(schema.Remediation, mustJSON(t, doc), schema.Current); err != nil {
		t.Fatalf("companion does not validate: %v", err)
	}
}

// checkPartition asserts that every affected copy is in exactly one of the plan's covered and
// remaining sets.
func checkPartition(t *testing.T, result ProjectCandidates) {
	t.Helper()
	plan := result.Plan
	seen := map[string]int{}
	for _, location := range plan.Covered {
		seen[location]++
	}
	for _, entry := range plan.Remaining {
		seen[entry.Location]++
	}
	for _, rec := range *result.Recommendations {
		for _, list := range [][]RecommendationCopy{rec.Covered, rec.Remaining} {
			for _, c := range list {
				if c.Record != nil && seen[c.Location] != 1 {
					t.Errorf("%s appears %d times in covered and remaining", c.Location, seen[c.Location])
				}
			}
		}
	}
}

// AC2: a host and its configuration package linked by peers: alone each trial is held by the
// peer, together they are candidate-found.
func TestJointPeerLink(t *testing.T) {
	graph, project, evidence := loadRecommendationFixture(t, "joint", "peer-link")
	result := evaluateProjection(graph, project, evidence, projectionPolicy())
	for _, controller := range []string{"node_modules/lintr", "node_modules/lintr-config"} {
		rec := recommendationFor(t, result, controller)
		trial, ok := trialFor(rec, "2.0.0")
		if !ok || trial.Status == candidateFound || !slices.ContainsFunc(trial.Held, func(h string) bool { return strings.HasPrefix(h, "peer_") }) {
			t.Fatalf("%s 2.0.0 alone is not held by its peer: %+v", controller, trial)
		}
	}
	if len(result.Joint) != 1 {
		t.Fatalf("joint entries: %+v", result.Joint)
	}
	joint := result.Joint[0]
	if joint.Origin != "peer_link" || joint.Status != candidateFound || joint.Added != 2 {
		t.Fatalf("joint recommendation: %+v", joint)
	}
	if !slices.Equal(result.Plan.Joint, []string{joint.ID}) || len(result.Plan.Remaining) != 0 {
		t.Fatalf("plan: %+v", result.Plan)
	}
	checkPartition(t, result)
	checkCompanionSchema(t, result)
}

// AC3: a combination must add coverage and introduce no affected version.
func TestJointMustAddCoverage(t *testing.T) {
	for _, tc := range []struct {
		name   string
		edit   func(*projectionEvidence)
		status string
		reason string
	}{
		{name: "clears nothing beyond the singles", status: noneAvailable, reason: reasonNoAddedCoverage,
			edit: func(e *projectionEvidence) { setRelease(e, "frame", "2.0.0", deps("oldcore", "^1.0.0")) }},
		{name: "introduces an affected version", status: noneAvailable, reason: introducesAffected,
			edit: func(e *projectionEvidence) {
				newcore := e.packages["newcore"]
				newcore.Advisories = []PackageAdvisory{{ID: "GHSA-test-newcore", Affected: []model.OSVAffected{{Ecosystem: "npm", Package: "newcore",
					Ranges: []model.OSVRange{{Type: "SEMVER", Events: []model.OSVRangeEvent{{Introduced: "0"}, {Fixed: "2.0.0"}}}}}}}}
				e.packages["newcore"] = newcore
				setRelease(e, "kit", "2.0.0", deps())
			}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			graph, project, evidence := loadRecommendationFixture(t, "joint", "shared-copy")
			tc.edit(evidence)
			result := evaluateProjection(graph, project, evidence, projectionPolicy())
			if len(result.Joint) != 1 {
				t.Fatalf("joint entries: %+v", result.Joint)
			}
			joint := result.Joint[0]
			if joint.Status != tc.status || joint.Reason != tc.reason || len(joint.Covered) != 0 || joint.Added != 0 {
				t.Fatalf("joint recommendation: %+v", joint)
			}
			if len(result.Plan.Joint) != 0 || slices.ContainsFunc(result.Plan.Actions, func(a PlanAction) bool { return a.Joint != "" }) {
				t.Fatalf("a failed joint recommendation was picked: %+v", result.Plan)
			}
			checkPartition(t, result)
		})
	}
}

// AC4: combinations are tried by total breaking distance and the pass stops at the first
// success, so two compatible targets win over the same set with a breaking one.
func TestJointPrefersSmallestDistance(t *testing.T) {
	graph, project, evidence := loadRecommendationFixture(t, "joint", "shared-copy")
	setRelease(evidence, "frame", "1.1.0", deps("newcore", "^1.0.0"))
	setRelease(evidence, "kit", "1.1.0", deps("newcore", "^1.0.0"))
	result := evaluateProjection(graph, project, evidence, projectionPolicy())
	if len(result.Joint) != 1 {
		t.Fatalf("joint entries: %+v", result.Joint)
	}
	joint := result.Joint[0]
	if joint.Status != candidateFound || joint.Trials != 1 {
		t.Fatalf("joint recommendation: %+v", joint)
	}
	for _, c := range joint.Controllers {
		if c.Target != "1.1.0" {
			t.Fatalf("a breaking target was chosen over a compatible one: %+v", joint.Controllers)
		}
	}
	distances := [][]jointMember{{{version: "2.0.0", distance: 1}, {version: "1.1.0", distance: 0}}, {{version: "2.0.0", distance: 1}, {version: "1.1.0", distance: 0}}}
	order := combinations(distances)
	if len(order) != 4 || order[0][0].version != "1.1.0" || order[0][1].version != "1.1.0" || order[3][0].version != "2.0.0" || order[3][1].version != "2.0.0" {
		t.Fatalf("combination order: %+v", order)
	}
}

// jointGraph builds an npm project whose declared controllers each pin the shared copies named
// for them; a shared copy has no fixed release. Each controller has the releases given, keyed
// by version, besides its installed 1.0.0.
func jointGraph(shares map[string][]string, releases map[string]map[string]Release) (Graph, model.Project, *projectionEvidence) {
	graph := Graph{Nodes: map[string]Node{}}
	project := model.Project{Dir: ".", Ecosystem: "npm", Status: "audited"}
	packages := map[string]ReleaseSnapshot{}
	pinned := map[string]map[string]string{}
	for _, share := range slices.Sorted(maps.Keys(shares)) {
		location := "node_modules/" + share
		graph.Nodes[location] = Node{Location: location, Name: share, Version: "1.0.0", Public: true}
		project.Libraries = append(project.Libraries, flaggedProject(share, "1.0.0", "<=1.0.0").Libraries...)
		packages[share] = ReleaseSnapshot{Releases: map[string]Release{"1.0.0": knownEmpty(Release{})}, Complete: true, AdvisoriesComplete: true}
		for _, owner := range shares[share] {
			if pinned[owner] == nil {
				pinned[owner] = map[string]string{}
			}
			pinned[owner][share] = "1.0.0"
			graph.Edges = append(graph.Edges, Edge{From: "node_modules/" + owner, To: location, Name: share, Range: "1.0.0", Kind: "prod"})
		}
	}
	for _, owner := range slices.Sorted(maps.Keys(pinned)) {
		location := "node_modules/" + owner
		graph.Nodes[location] = Node{Location: location, Name: owner, Version: "1.0.0", Public: true}
		graph.Edges = append(graph.Edges, Edge{Manifest: "package.json", To: location, Name: owner, Range: "^1.0.0", Kind: "prod"})
		own := map[string]Release{"1.0.0": knownEmpty(Release{Dependencies: pinned[owner]})}
		for version, rel := range releases[owner] {
			own[version] = knownEmpty(rel)
		}
		packages[owner] = ReleaseSnapshot{Releases: own, Complete: true, AdvisoriesComplete: true}
	}
	return graph, project, newProjectionEvidence(packages)
}

// countingSource records every lookup the evaluator makes.
type countingSource struct {
	*projectionEvidence
	calls []string
}

func (c *countingSource) Releases(node Node) ReleaseSnapshot {
	c.calls = append(c.calls, "releases "+node.Location)
	return c.projectionEvidence.Releases(node)
}

func (c *countingSource) ProjectionReleases(node Node) ReleaseSnapshot {
	c.calls = append(c.calls, "projection "+node.Location)
	return c.projectionEvidence.ProjectionReleases(node)
}

func (c *countingSource) Inspect(node Node, version string) ArchiveSnapshot {
	c.calls = append(c.calls, "inspect "+node.Location+"@"+version)
	return c.projectionEvidence.Inspect(node, version)
}

// AC5: the pass is bounded and makes no lookup the search did not.
func TestJointBounds(t *testing.T) {
	t.Run("a copy reached by four controllers creates no set", func(t *testing.T) {
		graph, project, evidence := jointGraph(map[string][]string{"fan": {"c0", "c1", "c2", "c3"}}, nil)
		result := evaluateProjection(graph, project, evidence, projectionPolicy())
		if len(result.Joint) != 0 {
			t.Fatalf("joint entries: %+v", result.Joint)
		}
		graph, project, evidence = jointGraph(map[string][]string{"fan": {"c0", "c1", "c2"}}, nil)
		if result := evaluateProjection(graph, project, evidence, projectionPolicy()); len(result.Joint) != 1 || len(result.Joint[0].Controllers) != 3 {
			t.Fatalf("three controllers sharing a copy: %+v", result.Joint)
		}
	})
	t.Run("more than 32 sets", func(t *testing.T) {
		shares := map[string][]string{}
		for i := range 9 {
			for j := i + 1; j < 9; j++ {
				shares[fmt.Sprintf("s%d%d", i, j)] = []string{fmt.Sprintf("c%d", i), fmt.Sprintf("c%d", j)}
			}
		}
		graph, project, evidence := jointGraph(shares, nil)
		result := evaluateProjection(graph, project, evidence, projectionPolicy())
		if len(result.Joint) != jointSetLimit || !slices.Contains(result.Reasons, reasonJointLimit) {
			t.Fatalf("%d joint entries, reasons %v", len(result.Joint), result.Reasons)
		}
	})
	t.Run("at most nine combinations", func(t *testing.T) {
		three := []jointMember{{version: "3", distance: 2}, {version: "2", distance: 1}, {version: "1", distance: 0}}
		combos := combinations([][]jointMember{three, three, three})
		if len(combos) != jointCombinationLimit {
			t.Fatalf("%d combinations", len(combos))
		}
		for i := 1; i < len(combos); i++ {
			sum := func(c []jointMember) int { return c[0].distance + c[1].distance + c[2].distance }
			if sum(combos[i-1]) > sum(combos[i]) {
				t.Fatalf("combinations out of distance order: %+v", combos)
			}
		}
	})
	t.Run("no lookup beyond the search and identical runs", func(t *testing.T) {
		run := func(enabled bool) ([]string, []byte) {
			jointEnabled = enabled
			defer func() { jointEnabled = true }()
			graph, project, evidence := loadRecommendationFixture(t, "joint", "shared-copy")
			source := &countingSource{projectionEvidence: evidence}
			result := evaluateProjection(graph, project, source, projectionPolicy())
			if enabled && len(result.Plan.Joint) != 1 {
				t.Fatalf("fixture lost its joint pick: %+v", result.Plan)
			}
			return source.calls, mustJSON(t, result)
		}
		without, _ := run(false)
		with, first := run(true)
		_, second := run(true)
		if !slices.Equal(with, without) {
			t.Fatalf("the joint pass made lookups:\n%v\nwithout it:\n%v", with, without)
		}
		if string(first) != string(second) {
			t.Fatal("two runs differ")
		}
		// The pass needed nothing the search had not read: no lookup reached its source.
		graph, project, evidence := loadRecommendationFixture(t, "joint", "shared-copy")
		plans, _, plan := planOf(t, graph, project, evidence, projectionPolicy())
		if len(plan.Joint) != 1 || plans.jointMisses != 0 {
			t.Fatalf("plan.joint %v, %d lookups the run had not made", plan.Joint, plans.jointMisses)
		}
	})
}

// planOf evaluates a fixture the way evaluateCandidates does and returns the plan search, the
// recommendations and the plan.
func planOf(t *testing.T, graph Graph, project model.Project, source CandidateSource, policy VersionPolicy) (*planSearch, []Recommendation, *ConsolidatedPlan) {
	t.Helper()
	copies := Assess(graph, project, "all", nil, policy.Match)
	index := indexGraph(graph)
	packages, _ := indexFindings(graph, project.Libraries)
	search := &candidateSearch{graph: index, reach: index.reachability(), scope: candidateScope("all"), source: source,
		match: policy.Match, packages: packages, policy: &policy, snapshots: map[string]ReleaseSnapshot{},
		archives: map[archiveKey]ArchiveSnapshot{}, osv: candidateOSV(project), exactFixes: candidateExactFixes(project)}
	gaps := search.edgeGaps(project)
	locked := slices.Clone(copies.Copies)
	slices.SortFunc(locked, func(a, b Copy) int { return compareStrings(a.Location, b.Location) })
	recs := search.recommendations(project, locked, gaps)
	affected, uncertain := splitCopies(locked)
	plans := &planSearch{search: search, affected: affected, uncertain: uncertain, gaps: gaps, severity: severities(project)}
	return plans, recs, consolidatePlan(recs, plans)
}

// workBeyond lists the visit counts of the joint pass above the allowance: perBuild visits for
// one graph build, maxGraphPasses builds for one consolidated evaluation, and one evaluation
// plus one per member alone for a combination of at most jointMaxMembers.
func workBeyond(w jointWork, perBuild int) []string {
	var out []string
	if w.maxBuild > perBuild {
		out = append(out, fmt.Sprintf("build %d > %d", w.maxBuild, perBuild))
	}
	if w.maxEvaluation > maxGraphPasses*perBuild {
		out = append(out, fmt.Sprintf("evaluation %d > %d", w.maxEvaluation, maxGraphPasses*perBuild))
	}
	if w.maxCombination > (1+jointMaxMembers)*maxGraphPasses*perBuild {
		out = append(out, fmt.Sprintf("combination %d > %d", w.maxCombination, (1+jointMaxMembers)*maxGraphPasses*perBuild))
	}
	return out
}

// AC10: on a large synthetic graph with 32 sets the pass runs at most 288 combinations, each
// graph build within one controller's visit allowance, and one combination, solo checks
// included, within its evaluations' allowances.
func TestJointWorkBudget(t *testing.T) {
	shares := map[string][]string{}
	releases := map[string]map[string]Release{}
	for i := range 9 {
		owner := fmt.Sprintf("c%d", i)
		pins := map[string]string{}
		for j := range 9 {
			if j != i {
				share := fmt.Sprintf("s%d%d", min(i, j), max(i, j))
				shares[share] = []string{fmt.Sprintf("c%d", min(i, j)), fmt.Sprintf("c%d", max(i, j))}
				pins[share] = "1.0.0"
			}
		}
		// Later releases keep their shared copies pinned, except that c0 2.0.0 and c1 2.0.0 drop
		// all of theirs, so the first set succeeds (and runs its solo checks) and every other set
		// runs all its combinations.
		later := Release{Dependencies: pins}
		if i < 2 {
			later = Release{}
		}
		releases[owner] = map[string]Release{"1.1.0": {Dependencies: pins}, "2.0.0": later}
	}
	graph, project, evidence := jointGraph(shares, releases)
	started := time.Now()
	plans, _, plan := planOf(t, graph, project, evidence, projectionPolicy())
	trials, found := 0, 0
	for _, j := range plans.joints {
		if j.Trials > jointCombinationLimit {
			t.Errorf("%s ran %d combinations", j.ID, j.Trials)
		}
		trials += j.Trials
		if j.Status == candidateFound {
			found++
		}
	}
	if len(plans.joints) != jointSetLimit || !plans.jointLimit || found == 0 || len(plan.Joint) == 0 || trials > jointSetLimit*jointCombinationLimit {
		t.Fatalf("%d sets, limit %v, %d found, plan.joint %v, %d combinations", len(plans.joints), plans.jointLimit, found, plan.Joint, trials)
	}
	w := plans.jointWork
	if beyond := workBeyond(w, recommendationBudget); len(beyond) > 0 || w.evaluations <= trials {
		t.Fatalf("work %+v over the allowance %v, or no solo evaluations (%d for %d combinations)", w, beyond, w.evaluations, trials)
	}
	// The counters measure: an allowance just below what one build spent is reported.
	if beyond := workBeyond(w, w.maxBuild-1); len(beyond) == 0 {
		t.Fatalf("a lowered allowance is not reported: %+v", w)
	}
	t.Logf("%d sets, %d combinations, %d evaluations, work %+v, %v", len(plans.joints), trials, w.evaluations, w, time.Since(started))
}

// AC6: consolidation of joint targets with the picked actions, and Audit 11's reconciliation
// again on the final actions.
func TestJointConsolidation(t *testing.T) {
	t.Run("equal target merged", func(t *testing.T) {
		graph, project, evidence := loadRecommendationFixture(t, "joint", "shared-copy")
		result := evaluateProjection(graph, project, evidence, projectionPolicy())
		kit := recommendationFor(t, result, kitLoc)
		plan := result.Plan
		var moves []PlanAction
		for _, a := range plan.Actions {
			if a.Location == kitLoc && a.Target != "" {
				moves = append(moves, a)
			}
		}
		if len(plan.Joint) != 1 || len(moves) != 1 || moves[0].Joint != plan.Joint[0] ||
			!slices.Equal(moves[0].Recommendations, []string{kit.ID, plan.Joint[0]}) || !slices.Contains(plan.Recommendations, kit.ID) {
			t.Fatalf("kit's action is not merged: %+v, plan %+v", moves, plan)
		}
		checkNoStaleSteps(t, plan)
		checkPartition(t, result)
	})
	t.Run("lower own target replaced", func(t *testing.T) {
		f := residualFixture{alpha: map[string]string{"chip": ">=1.1.0"}, beta: map[string]map[string]string{
			"1.0.5": {"chip": "1.0.0", "dent": ">=1.1.0"}, "1.1.0": {"chip": ">=1.1.0", "dent": ">=1.1.0"}}}
		graph, project, evidence := f.build()
		result := EvaluateRecommendations(graph, project, Assess(graph, project, "all", nil, caretMatch), "all", evidence, round3Policy())
		beta := round3For(t, *result.Recommendations, "beta")
		plan := result.Plan
		if len(plan.Joint) != 1 || slices.Contains(plan.Recommendations, beta.ID) ||
			!slices.Contains(plan.Excluded, PlanExclusion{Recommendation: beta.ID, Reason: reasonSuperseded}) {
			t.Fatalf("beta's lower single target is not superseded: %+v", plan)
		}
		i := slices.IndexFunc(plan.Actions, func(a PlanAction) bool { return a.Location == "beta" && a.Target != "" })
		if i < 0 || plan.Actions[i].Target != "1.1.0" || plan.Actions[i].Joint != plan.Joint[0] {
			t.Fatalf("beta's action: %+v", plan.Actions)
		}
		if !slices.Contains(plan.Covered, "chip") {
			t.Fatalf("chip not covered after the joint pick: %+v", plan)
		}
		checkNoStaleSteps(t, plan)
		checkPartition(t, result)
	})
	t.Run("member single without a move superseded", func(t *testing.T) {
		graph, project, evidence := loadRecommendationFixture(t, "joint", "refresh-single")
		result := evaluateProjection(graph, project, evidence, projectionPolicy())
		kit := recommendationFor(t, result, kitLoc)
		plan := result.Plan
		if len(result.Joint) != 1 || len(plan.Joint) != 1 || kit.Status != candidateFound {
			t.Fatalf("fixture: joint %+v plan %+v kit %+v", result.Joint, plan, kit)
		}
		if slices.Contains(plan.Recommendations, kit.ID) || !slices.Contains(plan.Excluded, PlanExclusion{Recommendation: kit.ID, Reason: reasonSuperseded}) {
			t.Fatalf("kit's single is not superseded: %+v", plan)
		}
		if slices.ContainsFunc(plan.Actions, func(a PlanAction) bool { return a.Package == "kitdep" }) {
			t.Fatalf("the refresh kit's move removes stays in the plan: %+v", plan.Actions)
		}
		if len(plan.Covered) < len(result.Joint[0].trial.covered) {
			t.Fatalf("plan covers %v, the trial %v", plan.Covered, result.Joint[0].trial.covered)
		}
		checkNoStaleSteps(t, plan)
		checkPartition(t, result)
		checkCompanionSchema(t, result)
	})
	member := func(id, location string) jointMember {
		return jointMember{rec: &Recommendation{ID: id}, location: location}
	}
	joint := &JointRecommendation{ID: "j-000000000001", Actions: []RecommendationAction{
		{Action: parentUpgrade, Package: "frame", Location: frameLoc, Target: "2.0.0"},
		{Action: parentUpgrade, Package: "kit", Location: kitLoc, Target: "2.0.0"}},
		trial: &jointTrial{members: []jointMember{member("rec-frame", frameLoc), member("rec-kit", kitLoc)}}}
	policy := projectionPolicy()
	p := &planSearch{search: &candidateSearch{policy: &policy, match: policy.Match}}
	for _, tc := range []struct {
		name     string
		planned  plannedAction
		replaced []string
		conflict bool
	}{
		{name: "equal", planned: plannedAction{"2.0.0", []string{"rec-kit"}}},
		{name: "own lower", planned: plannedAction{"1.5.0", []string{"rec-kit"}}, replaced: []string{"rec-kit"}},
		{name: "own higher", planned: plannedAction{"3.0.0", []string{"rec-kit"}}, conflict: true},
		{name: "another recommendation", planned: plannedAction{"1.5.0", []string{"rec-other"}}, conflict: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			replaced, conflicts := p.jointConflicts(joint, map[pkgLocation]plannedAction{{"kit", kitLoc}: tc.planned})
			if !slices.Equal(replaced, tc.replaced) || (len(conflicts) > 0) != tc.conflict {
				t.Fatalf("replaced %v, conflicts %+v", replaced, conflicts)
			}
			if tc.conflict && (conflicts[0].Package != "kit" || !slices.Contains(conflicts[0].Recommendations, joint.ID)) {
				t.Fatalf("conflict does not name the joint recommendation: %+v", conflicts)
			}
		})
	}
}

// before06 reads a fixture's ProjectCandidates as the 13.06 evaluator (audit-13-06-projection,
// 99afae2b) wrote them, frozen under audit/testdata/recommendations/joint/before.
func before06(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "recommendations", "joint", "before", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func indented(t *testing.T, value any) []byte {
	t.Helper()
	data, err := json.MarshalIndent(value, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	return append(data, '\n')
}

// AC7: a project without joint candidates has no joint keys and is byte-identical to the
// 13.06 output for the same inputs (the facts output carries no evaluator number).
func TestJointAbsentWhenUnneeded(t *testing.T) {
	graph, project, evidence := loadProjection(t, "drops-child")
	data := indented(t, evaluateProjection(graph, project, evidence, projectionPolicy()))
	if strings.Contains(string(data), `"joint"`) || string(data) != string(before06(t, "drops-child")) {
		t.Fatalf("output differs from 13.06:\n%s", data)
	}
}

// 06's outcome table on the combined graph is unchanged for a plan without joint members: a
// projected pick beside another picked change that also reached the copy keeps 13.06's
// separate_controller. With the joint pass the two controllers are then tried together.
func TestJointProjectedBesideUnchanged(t *testing.T) {
	want := before06(t, "projected-beside")
	jointEnabled = false
	graph, project, evidence := loadRecommendationFixture(t, "joint", "projected-beside")
	data := indented(t, evaluateProjection(graph, project, evidence, projectionPolicy()))
	jointEnabled = true
	if string(data) != string(want) {
		t.Fatalf("plan without joint picks differs from 13.06:\n%s", data)
	}
	var old ProjectCandidates
	if err := json.Unmarshal(want, &old); err != nil {
		t.Fatal(err)
	}
	graph, project, evidence = loadRecommendationFixture(t, "joint", "projected-beside")
	plans, recs, _ := planOf(t, graph, project, evidence, projectionPolicy())
	picked, covered, rejected := pickCoverage(recs)
	reconciled := assemblePlan(recs, picked, covered, rejected)
	plans.reconcile(reconciled, recs, picked)
	if string(mustJSON(t, reconciled)) != string(mustJSON(t, old.Plan)) {
		t.Fatalf("Audit 11's reconciliation differs from 13.06:\n%s", mustJSON(t, reconciled))
	}
	result := evaluateProjection(graph, project, evidence, projectionPolicy())
	if len(result.Plan.Joint) != 1 || !slices.Contains(result.Plan.Covered, "node_modules/oldcore") {
		t.Fatalf("frame and kit together: %+v", result.Plan)
	}
	checkPartition(t, result)
	checkCompanionSchema(t, result)
}

// AC9: a Composer project with a shared controller path gets a joint recommendation through
// the same code.
func TestJointComposer(t *testing.T) {
	graph, project, evidence := jointGraph(map[string][]string{"core": {"frame", "kit"}}, map[string]map[string]Release{
		"frame": {"2.0.0": {}}, "kit": {"2.0.0": {}}})
	graph, project, plain := composerNames(graph, project, &evidence.candidateEvidence)
	result := EvaluateRecommendations(graph, project, Assess(graph, project, "all", nil, composerPolicy().Match), "all", plain, composerPolicy())
	if len(result.Joint) != 1 || result.Joint[0].Status != candidateFound || result.Joint[0].Added != 1 ||
		result.Joint[0].Covered[0].Name != "acme/core" || len(result.Plan.Joint) != 1 {
		t.Fatalf("composer joint: %+v plan %+v", result.Joint, result.Plan)
	}
	checkPartition(t, result)
}

// A joint recommendation never claims a copy a declaration outside its set still pins: core is
// reached by a, b and c, and c has no later release; a and b moved together clear only ab.
func TestJointKeepsOutsidePin(t *testing.T) {
	graph, project, evidence := jointGraph(map[string][]string{"core": {"a", "b", "c"}, "ab": {"a", "b"}},
		map[string]map[string]Release{"a": {"2.0.0": {}}, "b": {"2.0.0": {}}})
	result := evaluateProjection(graph, project, evidence, projectionPolicy())
	i := slices.IndexFunc(result.Joint, func(j JointRecommendation) bool { return len(j.Controllers) == 2 })
	if i < 0 || result.Joint[i].Status != candidateFound || len(result.Joint[i].Covered) != 1 || result.Joint[i].Covered[0].Name != "ab" {
		t.Fatalf("joint entries: %+v", result.Joint)
	}
	if _, ok := remainingAt(result.Plan, "node_modules/core"); !ok || slices.Contains(result.Plan.Covered, "node_modules/core") {
		t.Fatalf("core, pinned by c, was claimed: %+v", result.Plan)
	}
	checkPartition(t, result)
}

// AC6 through pickJoints: two joint picks in one project, and a joint recommendation whose
// target differs from an earlier joint pick's is listed under conflicts and not picked.
func TestJointConsolidationPicks(t *testing.T) {
	t.Run("two picks", func(t *testing.T) {
		graph, project, evidence := jointGraph(map[string][]string{"ab": {"a", "b"}, "cd": {"c", "d"}},
			map[string]map[string]Release{"a": {"2.0.0": {}}, "b": {"2.0.0": {}}, "c": {"2.0.0": {}}, "d": {"2.0.0": {}}})
		result := evaluateProjection(graph, project, evidence, projectionPolicy())
		plan := result.Plan
		if len(plan.Joint) != 2 || len(plan.Remaining) != 0 || len(plan.Conflicts) != 0 {
			t.Fatalf("plan: %+v joint %+v", plan, result.Joint)
		}
		for _, j := range result.Joint {
			for _, c := range j.Covered {
				if !slices.Contains(plan.Covered, c.Location) {
					t.Fatalf("%s claims %s, which the plan does not cover", j.ID, c.Location)
				}
			}
			if j.Added != len(j.Covered) {
				t.Fatalf("%s: added %d, covered %d", j.ID, j.Added, len(j.Covered))
			}
		}
		checkNoStaleSteps(t, plan)
		checkPartition(t, result)
		checkCompanionSchema(t, result)
	})
	t.Run("conflict with an earlier joint pick", func(t *testing.T) {
		graph, project, evidence := jointGraph(map[string][]string{"ab": {"a", "b"}, "ac": {"a", "c"}},
			map[string]map[string]Release{"a": {"1.1.0": {Dependencies: map[string]string{"ac": "1.0.0"}}, "2.0.0": {}},
				"b": {"2.0.0": {}}, "c": {"2.0.0": {}}})
		result := evaluateProjection(graph, project, evidence, projectionPolicy())
		plan := result.Plan
		var ab, ac JointRecommendation
		for _, j := range result.Joint {
			switch j.Controllers[1].Name {
			case "b":
				ab = j
			case "c":
				ac = j
			}
		}
		if ab.Status != candidateFound || ac.Status != candidateFound || ab.Controllers[0].Target != "1.1.0" || ac.Controllers[0].Target != "2.0.0" {
			t.Fatalf("fixture: %+v", result.Joint)
		}
		if !slices.Equal(plan.Joint, []string{ab.ID}) {
			t.Fatalf("plan.joint %v", plan.Joint)
		}
		i := slices.IndexFunc(plan.Conflicts, func(c PlanConflict) bool { return c.Package == "a" })
		if i < 0 || !slices.Contains(plan.Conflicts[i].Recommendations, ac.ID) || !slices.Equal(plan.Conflicts[i].Targets, []string{"1.1.0", "2.0.0"}) {
			t.Fatalf("conflicts: %+v", plan.Conflicts)
		}
		if slices.ContainsFunc(plan.Actions, func(a PlanAction) bool { return a.Joint == ac.ID || a.Package == "c" }) {
			t.Fatalf("the conflicting joint's actions are in the plan: %+v", plan.Actions)
		}
		if _, ok := remainingAt(plan, "node_modules/ac"); !ok {
			t.Fatalf("ac covered without its joint: %+v", plan)
		}
		checkPartition(t, result)
		checkCompanionSchema(t, result)
	})
}

// A lookup the joint pass answers from nothing the run read is not kept in the search's memos,
// so a later reader of them never mistakes it for captured evidence.
func TestJointMissNotMemoized(t *testing.T) {
	policy := projectionPolicy()
	source := &cachedSource{}
	s := &candidateSearch{source: source, policy: &policy, match: policy.Match, snapshots: map[string]ReleaseSnapshot{},
		archives: map[archiveKey]ArchiveSnapshot{}}
	node := Node{Location: "node_modules/late", Name: "late", Version: "1.0.0", Public: true}
	if got := s.snapshot(node); got.Complete || got.Reason != projectionIncomplete {
		t.Fatalf("miss answered %+v", got)
	}
	resolved := Node{Location: "resolved:late", Name: "late", Public: true}
	(&coordinatedSearch{candidateSearch: s}).projectionSnapshot(resolved)
	s.checkArchive(Copy{Location: "node_modules/late/node_modules/x", Name: "x"}, node, "2.0.0", bundleUpgrade, map[string]string{})
	if len(s.snapshots) != 0 || len(s.archives) != 0 || source.misses != 3 || s.projectionLookups != 0 {
		t.Fatalf("misses memoized: snapshots %v archives %v misses %d lookups %d", s.snapshots, s.archives, source.misses, s.projectionLookups)
	}
}
