package npm

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// memberParentSource answers release lookups from fixed release documents.
type memberParentSource map[string]map[string]map[string]string

func (s memberParentSource) Releases(node facts.Node) facts.ReleaseSnapshot {
	releases := map[string]facts.Release{}
	for version, dependencies := range s[node.Name] {
		releases[version] = facts.Release{Dependencies: dependencies, OptionalDependencies: map[string]string{},
			PeerDependencies: map[string]string{}, Overrides: map[string]string{}, Bundled: []string{}}
	}
	return facts.ReleaseSnapshot{Releases: releases, Complete: true}
}

func (memberParentSource) Inspect(facts.Node, string) facts.ArchiveSnapshot {
	return facts.ArchiveSnapshot{}
}

const memberParentLock = `{"name": "demo-root", "lockfileVersion": 3, "requires": true, "packages": {
  "": {"name": "demo-root", "workspaces": ["packages/*"]},
  "packages/common": {"name": "@demo/common", "version": "1.0.0", "dependencies": {"jar-parser": "1.0.0"}},
  "packages/server": {"name": "@demo/server", "version": "1.0.0", "dependencies": {"@demo/common": "*"EXTRA_SERVER}},
  "packages/web": {"name": "@demo/web", "version": "1.0.0", "dependencies": {"@demo/common": "*"}},
  "node_modules/@demo/common": {"resolved": "packages/common", "link": true},
  "node_modules/@demo/server": {"resolved": "packages/server", "link": true},
  "node_modules/@demo/web": {"resolved": "packages/web", "link": true},EXTRA_PACKAGE
  "node_modules/jar-parser": {"version": "1.0.0", "resolved": "https://registry.npmjs.org/jar-parser/-/jar-parser-1.0.0.tgz", "dependencies": {"jar": "0.1.0"}},
  "node_modules/jar": {"version": "0.1.0", "resolved": "https://registry.npmjs.org/jar/-/jar-0.1.0.tgz"}
}}`

// A workspace member that pins a parent exactly, and that other members link, is one
// declaration: the parent's next release is reached by editing that member's manifest, which
// the linked member's own edge shares. A package that pins the parent on its own still excludes it.
// An advisory on the pinned package itself is cleared by a direct upgrade with that one edit.
func TestNPMLinkedMemberParentUpgrade(t *testing.T) {
	releases := memberParentSource{
		"jar-parser": {"1.0.0": {"jar": "0.1.0"}, "1.0.1": {"jar": "0.2.0"}},
		"jar":        {"0.1.0": {}, "0.2.0": {}},
		"jar-kit":    {"1.0.0": {"jar-parser": "1.0.0"}},
	}
	jar := model.Library{Name: "jar", Version: "0.1.0", Scope: "prod",
		Advisories: []model.Advisory{{IDs: []string{"GHSA-demo"}, Affected: "<0.2.0"}}}
	recommend := func(independent bool, flagged model.Library) facts.Recommendation {
		server, pkg := "", ""
		if independent {
			server = `, "jar-kit": "1.0.0"`
			pkg = `
  "node_modules/jar-kit": {"version": "1.0.0", "resolved": "https://registry.npmjs.org/jar-kit/-/jar-kit-1.0.0.tgz", "dependencies": {"jar-parser": "1.0.0"}},`
		}
		lock := strings.NewReplacer("EXTRA_SERVER", server, "EXTRA_PACKAGE", pkg).Replace(memberParentLock)
		graph, err := CopyGraph([]byte(lock), []string{".", "packages/common", "packages/server", "packages/web"})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(graph.Edges, facts.Edge{From: "packages/common", To: "node_modules/jar-parser", Name: "jar-parser", Range: "1.0.0", Kind: "prod"}) {
			t.Fatalf("the linked member does not declare the parent: %+v", graph.Edges)
		}
		project := model.Project{Dir: ".", Ecosystem: "npm", Status: "audited", Libraries: []model.Library{flagged}}
		policy := facts.VersionPolicy{NPM: true, Match: MatchRange, Valid: model.IsVersion,
			Stable: model.IsStableVersion, Compare: model.CompareVersions, ChangeSize: model.VersionChange}
		result := facts.EvaluateRecommendations(graph, project, facts.Assess(graph, project, "all", nil, MatchRange), "all", releases, policy)
		if result.Recommendations != nil {
			for _, rec := range *result.Recommendations {
				if graph.Nodes[rec.Controller.To].Name == "jar-parser" {
					return rec
				}
			}
		}
		t.Fatalf("no jar-parser recommendation: %s %v", result.Status, result.Reasons)
		return facts.Recommendation{}
	}

	rec := recommend(false, jar)
	action := rec.Actions[0]
	if rec.Eligibility != "eligible" || action.Action != "parent-upgrade" || action.Target != "1.0.1" || !action.ManifestEdit ||
		len(action.ManifestEdits) != 1 || action.ManifestEdits[0].Manifest != "packages/common/package.json" || len(rec.Covered) != 1 {
		t.Fatalf("recommendation %s %s %s, action %+v, covered %+v", rec.Status, rec.Eligibility, rec.Reason, action, rec.Covered)
	}

	// Negative control: a registry package's own exact pin of the parent excludes 1.0.1.
	rec = recommend(true, jar)
	if rec.Status != "none-available" || rec.Reason != "range_excludes" {
		t.Fatalf("independent pin: %s %s %s, actions %+v", rec.Status, rec.Eligibility, rec.Reason, rec.Actions)
	}
	// The linked member's edge is no blocker: only the independent pin is named.
	if i := slices.IndexFunc(rec.Evaluated, func(trial facts.RecommendationTrial) bool { return trial.Target == "1.0.1" }); i < 0 ||
		!slices.Equal(rec.Evaluated[i].Blockers, []string{"jar-kit → jar-parser 1.0.0"}) {
		t.Fatalf("blockers %+v", rec.Evaluated)
	}

	// The advisory on the pinned package itself: a direct upgrade that edits the member's
	// manifest once, which the linked member's edge shares.
	rec = recommend(false, model.Library{Name: "jar-parser", Version: "1.0.0", Scope: "prod",
		Advisories: []model.Advisory{{IDs: []string{"GHSA-demo-parser"}, Affected: "<1.0.1"}}})
	action = rec.Actions[0]
	if rec.Eligibility != "eligible" || action.Action != "direct-upgrade" || action.Target != "1.0.1" || !action.ManifestEdit ||
		len(action.ManifestEdits) != 1 || action.ManifestEdits[0].Manifest != "packages/common/package.json" || len(rec.Covered) != 1 {
		t.Fatalf("direct: recommendation %s %s %s, action %+v, covered %+v", rec.Status, rec.Eligibility, rec.Reason, action, rec.Covered)
	}
}
