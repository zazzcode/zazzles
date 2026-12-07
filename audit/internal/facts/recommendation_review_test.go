package facts

import (
	"slices"
	"testing"
	"time"
)

// Rule: an exclusion's `*` matches any characters, a scope's `/` included, as in pnpm.
func TestReleaseAgeExclusionPattern(t *testing.T) {
	for _, tc := range []struct {
		pattern, name string
		want          bool
	}{
		{"*", "@scope/pkg", true},
		{"*-plugin", "@scope/eslint-plugin", true},
		{"@scope/*", "@scope/pkg", true},
		{"@scope/*", "@other/pkg", false},
		{"JSONStream", "JSONStream", true},
		{"pkg", "pkg-extra", false},
		{"p.g", "pkg", false},
	} {
		if got := namePattern(tc.pattern, tc.name); got != tc.want {
			t.Errorf("namePattern(%q, %q) = %v, want %v", tc.pattern, tc.name, got, tc.want)
		}
	}
	policy := ReleaseAgePolicy{Exclude: []string{"@scope/*@1.0.0||1.0.1", "JSONStream"}}
	if !policy.excluded("@scope/pkg", "1.0.1") || policy.excluded("@scope/pkg", "1.0.2") || !policy.excluded("JSONStream", "9.9.9") {
		t.Fatal("scoped version-pinned or uppercase exclusion did not match")
	}
}

// Rule: a minor below 1.0 needs a refactor in every version scheme, as a major does.
func TestRefactorChangeAcrossSchemes(t *testing.T) {
	for _, tc := range []struct {
		size, current string
		want          bool
	}{
		{"major", "1.2.3", true},
		{"minor", "0.3.1", true},
		{"minor", "v0.3.1", true},
		{"minor", "1.2.3", false},
		{"patch", "0.3.1", false},
		{"unknown", "0.3.1", false},
	} {
		if got := refactorChange(tc.size, tc.current); got != tc.want {
			t.Errorf("refactorChange(%q, %q) = %v, want %v", tc.size, tc.current, got, tc.want)
		}
	}
}

// Rule: Composer's abandoned flag (mapped to deprecated) does not hold an upgrade; npm's does.
func TestDeprecatedHoldsOnlyNPM(t *testing.T) {
	graph := directCandidateGraph("1.0.0")
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{"example": available(map[string]Release{
		"1.0.2": round3Deprecated(release(nil)),
	})}}
	composer := fixturePolicy()
	composer.NPM = false
	got := round3Steps(t, graph, flaggedProject("example", "1.0.0", "<1.0.2"), evidence, "affected_release", composer)["example"]
	if slices.ContainsFunc(got, func(s RecommendationStep) bool { return s.Action == "replace" }) {
		t.Fatalf("composer abandoned release gave replace: %+v", got)
	}
	got = round3Steps(t, graph, flaggedProject("example", "1.0.0", "<1.0.2"), evidence, "affected_release", fixturePolicy())["example"]
	if len(got) != 1 || got[0].Action != "replace" || got[0].Reason != "no_clearing_release_deprecated" {
		t.Fatalf("npm deprecated release: %+v", got)
	}
}

// Rule: the installed release is never held by the release-age rule when naming what a refresh
// installs.
func TestResolvesToKeepsYoungInstalledRelease(t *testing.T) {
	assessed := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	policy := &ReleaseAgePolicy{Minutes: 1440, FloorMinutes: 1440, AssessedAt: assessed}
	node := Node{Location: "example", Name: "example", Version: "1.0.2", Public: true, ReleaseAge: policy}
	graph := Graph{Nodes: map[string]Node{"example": node},
		Edges: []Edge{{Manifest: "package.json", To: "example", Name: "example", Range: "^1.0.0", Kind: "prod"}}}
	young := assessed.Add(-time.Hour).Format(time.RFC3339Nano)
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{"example": available(map[string]Release{
		"1.0.1": aged(assessed.Add(-72 * time.Hour).Format(time.RFC3339Nano)), "1.0.2": aged(young),
	})}}
	search := reviewSearch(graph, evidence)
	if version, _ := search.resolvesTo(node, graph.Edges); version != "1.0.2" {
		t.Fatalf("resolvesTo = %q, want the installed 1.0.2", version)
	}
}

func reviewSearch(graph Graph, evidence *candidateEvidence) *coordinatedSearch {
	policy := round3Policy()
	index := indexGraph(graph)
	return &coordinatedSearch{candidateSearch: &candidateSearch{
		graph: index, reach: index.reachability(), scope: candidateScope("all"),
		source: evidence, match: policy.Match, packages: map[string]*packageEvidence{}, policy: &policy,
		snapshots: make(map[string]ReleaseSnapshot), archives: make(map[archiveKey]ArchiveSnapshot),
	}}
}

// Rule: a grandparent step lists a root declaration of the parent that excludes the parent
// release the grandparent installs, so the step can be carried out.
func TestGrandparentStepEditsParentRootDeclaration(t *testing.T) {
	round3TightBudget(t)
	graph, project, evidence := round3GrandFixture(false)
	root := Edge{Manifest: "package.json", To: "parentpkg", Name: "parentpkg", Range: "1.0.0", Kind: "prod"}
	graph.Edges = append(graph.Edges, root)
	result := round3For(t, round3All(graph, project, evidence, round3Policy()), "rootctl")
	i := slices.IndexFunc(result.Remaining, func(c RecommendationCopy) bool { return c.Location == "leaf" })
	if i < 0 {
		t.Fatalf("plan = %+v", result)
	}
	for _, step := range result.Remaining[i].NextSteps {
		if step.Package == "grand" {
			if !slices.Contains(step.Selectors, root) {
				t.Fatalf("grandparent step omits the parent's root declaration: %+v", step)
			}
			return
		}
	}
	t.Fatalf("no grandparent step: %+v", result.Remaining[i].NextSteps)
}
