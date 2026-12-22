package pnpm

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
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

const memberParentLock = `lockfileVersion: '9.0'
importers:
  .: {}
  packages/common:
    dependencies:
      jar-parser: {specifier: 1.4.6, version: 1.4.6}
  packages/server:
    dependencies:
      '@demo/common': {specifier: 'workspace:*', version: 'link:../common'}
EXTRA_IMPORTER
  packages/web:
    dependencies:
      '@demo/common': {specifier: 'workspace:*', version: 'link:../common'}
packages:
  jar-parser@1.4.6:
    resolution: {integrity: 'sha512-placeholder'}
  jar@0.4.1:
    resolution: {integrity: 'sha512-placeholder'}
EXTRA_PACKAGE
snapshots:
  jar-parser@1.4.6:
    dependencies:
      jar: 0.4.1
  jar@0.4.1: {}
EXTRA_SNAPSHOT`

// A member that pins a parent exactly, and that other members link through workspace:*, is one
// declaration: the parent's next release is reached by editing that member's manifest, which
// the linked importer's edge shares. A package that pins the parent on its own still excludes it.
func TestPNPMLinkedMemberParentUpgrade(t *testing.T) {
	releases := memberParentSource{
		"jar-parser": {"1.4.6": {"jar": "0.4.1"}, "1.4.7": {"jar": "0.7.2"}},
		"jar":        {"0.4.1": {}, "0.7.2": {}},
		"jar-kit":    {"1.0.0": {"jar-parser": "1.4.6"}},
	}
	recommend := func(independent bool) facts.Recommendation {
		importer, pkg, snapshot := "", "", ""
		if independent {
			importer = "      jar-kit: {specifier: 1.0.0, version: 1.0.0}"
			pkg = "  jar-kit@1.0.0:\n    resolution: {integrity: 'sha512-placeholder'}"
			snapshot = "  jar-kit@1.0.0:\n    dependencies:\n      jar-parser: 1.4.6"
		}
		lock := strings.NewReplacer("EXTRA_IMPORTER", importer, "EXTRA_PACKAGE", pkg, "EXTRA_SNAPSHOT", snapshot).Replace(memberParentLock)
		graph, err := CopyGraph([]byte(lock), []string{".", "packages/common", "packages/server", "packages/web"})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(graph.Edges, facts.Edge{From: ImporterPrefix + "packages/common", To: "jar-parser@1.4.6", Name: "jar-parser", Range: "1.4.6", Kind: "prod"}) {
			t.Fatalf("the linked importer does not declare the parent: %+v", graph.Edges)
		}
		// A snapshot keeps no selector; the run recovers it from the installed release.
		for i, edge := range graph.Edges {
			if parent := graph.Nodes[edge.From]; edge.Range == "" && parent.Name != "" {
				graph.Edges[i].Range = releases[parent.Name][parent.Version][edge.Name]
			}
		}
		libraries := []model.Library{{Name: "jar", Version: "0.4.1", Scope: "prod",
			Advisories: []model.Advisory{{IDs: []string{"GHSA-demo"}, Affected: "<0.7.0"}}}}
		project := model.Project{Dir: ".", Ecosystem: "pnpm", Status: "audited", Libraries: libraries}
		policy := facts.VersionPolicy{NPM: true, Match: npm.MatchRange, Valid: model.IsVersion,
			Stable: model.IsStableVersion, Compare: model.CompareVersions, ChangeSize: model.VersionChange}
		result := facts.EvaluateRecommendations(graph, project, facts.Assess(graph, project, "all", nil, npm.MatchRange), "all", releases, policy)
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

	rec := recommend(false)
	action := rec.Actions[0]
	if rec.Eligibility != "eligible" || action.Action != "parent-upgrade" || action.Target != "1.4.7" || !action.ManifestEdit ||
		len(action.ManifestEdits) != 1 || action.ManifestEdits[0].Manifest != "packages/common/package.json" || len(rec.Covered) != 1 {
		t.Fatalf("recommendation %s %s %s, action %+v, covered %+v", rec.Status, rec.Eligibility, rec.Reason, action, rec.Covered)
	}

	// Negative control: a registry package's own exact pin of the parent excludes 1.4.7.
	rec = recommend(true)
	if rec.Status != "none-available" || rec.Reason != "range_excludes" {
		t.Fatalf("independent pin: %s %s %s, actions %+v", rec.Status, rec.Eligibility, rec.Reason, rec.Actions)
	}
	// The linked member's edge is no blocker: only the independent pin is named.
	if i := slices.IndexFunc(rec.Evaluated, func(trial facts.RecommendationTrial) bool { return trial.Target == "1.4.7" }); i < 0 ||
		!slices.Equal(rec.Evaluated[i].Blockers, []string{"jar-kit → jar-parser 1.4.6"}) {
		t.Fatalf("blockers %+v", rec.Evaluated)
	}
}
