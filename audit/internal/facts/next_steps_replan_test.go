package facts

import (
	"reflect"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// A grandparent selector that excludes the parent target makes the parent-upgrade non-executable.
func TestNextStepsSkipParentUpgradeBlockedByGrandparent(t *testing.T) {
	graph := Graph{Nodes: map[string]Node{
		"top":   {Location: "top", Name: "top", Version: "1.0.0", Public: true},
		"owner": {Location: "owner", Name: "owner", Version: "1.0.0", Public: true},
		"one":   {Location: "one", Name: "one", Version: "1.0.0", Public: true},
	}, Edges: []Edge{
		{Manifest: "package.json", To: "top", Name: "top", Range: ">=1.0.0", Kind: "prod"},
		{From: "top", To: "owner", Name: "owner", Range: "1.0.0", Kind: "prod"},
		{From: "owner", To: "one", Name: "one", Range: "1.0.0", Kind: "prod"},
	}}
	_, project, evidence := pinnedChildFixture()
	got := nextSteps(t, graph, project, evidence, "range_excludes")["one"]
	if len(got) != 1 || got[0].Action != "override" || got[0].Target != "1.1.0" {
		t.Fatalf("steps = %+v", got)
	}
	composer := fixturePolicy()
	composer.NPM = false
	got = nextStepsWithPolicy(t, graph, project, evidence, "range_excludes", composer)["one"]
	if len(got) != 1 || got[0].Action != "upgrade-blocked" || got[0].Reason != "parent_selector_excludes:owner 1.0.0" {
		t.Fatalf("composer steps = %+v", got)
	}
}

// A root-declared parent is a manifest edit: the parent-upgrade carries the root edge.
func TestNextStepsParentUpgradeNamesRootEdge(t *testing.T) {
	graph, project, evidence := pinnedChildFixture()
	got := nextSteps(t, graph, project, evidence, "range_excludes")["one"]
	root := Edge{Manifest: "package.json", To: "owner", Name: "owner", Range: "1.0.0", Kind: "prod"}
	if len(got) != 2 || got[0].Action != "parent-upgrade" || !reflect.DeepEqual(got[0].Selectors, []Edge{root}) {
		t.Fatalf("steps = %+v", got)
	}
}

// A refresh step reports the release the manager picks and its status.
func TestNextStepsRefreshResolvesTo(t *testing.T) {
	graph := directCandidateGraph(">=1.0.0")
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{
		"example": available(map[string]Release{"1.0.1": release(nil), "1.0.2": release(nil), "1.0.3": release(nil)}),
	}}
	got := nextSteps(t, graph, flaggedProject("example", "1.0.0", "<1.0.2"), evidence, "range_excludes")["example"]
	if len(got) != 1 || got[0].Target != "1.0.3" || got[0].ResolvesTo != "1.0.3" || got[0].ResolvesStatus != "clears" {
		t.Fatalf("clear case: %+v", got)
	}
	// A second advisory affects the release the manager would pick.
	project := flaggedProject("example", "1.0.0", "<1.0.2")
	project.Libraries[0].Advisories = append(project.Libraries[0].Advisories,
		model.Advisory{IDs: []string{"other-advisory"}, Affected: "=1.0.3"})
	got = nextSteps(t, graph, project, evidence, "range_excludes")["example"]
	if len(got) != 1 || got[0].Target != "1.0.2" || got[0].ResolvesTo != "1.0.3" || got[0].ResolvesStatus != "affected" {
		t.Fatalf("affected case: %+v", got)
	}
}

// A target must also clear a second captured advisory: the lowest fix of the record is skipped when
// another advisory covers it.
func TestNextStepsTargetSkipsOtherAdvisory(t *testing.T) {
	graph := directCandidateGraph("1.0.0")
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{
		"example": available(map[string]Release{"1.0.1": release(nil), "1.0.2": release(nil), "1.0.3": release(nil)}),
	}}
	project := flaggedProject("example", "1.0.0", "<1.0.2")
	project.Libraries[0].Advisories = append(project.Libraries[0].Advisories,
		model.Advisory{IDs: []string{"other-advisory"}, Affected: "=1.0.2"})
	got := nextSteps(t, graph, project, evidence, "range_excludes")["example"]
	if len(got) != 1 || got[0].Action != "manifest-edit" || got[0].Target != "1.0.3" {
		t.Fatalf("steps = %+v", got)
	}
}
