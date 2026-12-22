package yarn

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/internal/yarnlock"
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

// The parent pinned by the shared member moves to its next patch release, whose child is fixed.
var memberParentReleases = memberParentSource{
	"jar-parser": {"1.0.0": {"jar": "0.1.0"}, "1.0.1": {"jar": "0.2.0"}},
	"jar":        {"0.1.0": {}, "0.2.0": {}},
	"jar-kit":    {"1.0.0": {"jar-parser": "1.0.0"}},
}

const memberParentBerry = `__metadata:
  version: 8
  cacheKey: 10c0

"@demo/common@workspace:*, @demo/common@workspace:packages/common":
  version: 0.0.0-use.local
  resolution: "@demo/common@workspace:packages/common"
  dependencies:
    jar-parser: "npm:1.0.0"
  languageName: unknown
  linkType: soft

"@demo/server@workspace:packages/server":
  version: 0.0.0-use.local
  resolution: "@demo/server@workspace:packages/server"
  dependencies:
    "@demo/common": "workspace:*"
EXTRA_BERRY_MEMBER
  languageName: unknown
  linkType: soft

"@demo/web@workspace:packages/web":
  version: 0.0.0-use.local
  resolution: "@demo/web@workspace:packages/web"
  dependencies:
    "@demo/common": "workspace:*"
  languageName: unknown
  linkType: soft

"demo-root@workspace:.":
  version: 0.0.0-use.local
  resolution: "demo-root@workspace:."
  languageName: unknown
  linkType: soft

"jar-parser@npm:1.0.0":
  version: 1.0.0
  resolution: "jar-parser@npm:1.0.0"
  dependencies:
    jar: "npm:0.1.0"
  languageName: node
  linkType: hard

"jar@npm:0.1.0":
  version: 0.1.0
  resolution: "jar@npm:0.1.0"
  languageName: node
  linkType: hard
EXTRA_BERRY_ENTRY`

const memberParentV1 = `# yarn lockfile v1


jar-parser@1.0.0:
  version "1.0.0"
  resolved "https://registry.yarnpkg.com/jar-parser/-/jar-parser-1.0.0.tgz"
  dependencies:
    jar "0.1.0"

jar@0.1.0:
  version "0.1.0"
  resolved "https://registry.yarnpkg.com/jar/-/jar-0.1.0.tgz"
EXTRA_V1_ENTRY`

// memberParentGraph builds a workspace whose member packages/common pins jar-parser exactly and
// whose members server and web link common (workspace:* in Berry, a version range in Yarn 1).
// independent adds a registry package, declared by server, that pins jar-parser on its own.
func memberParentGraph(t *testing.T, berry, independent bool) facts.Graph {
	t.Helper()
	link := `"*"`
	if berry {
		link = `"workspace:*"`
	}
	manifests := map[string]string{
		".":               `{"name": "demo-root", "private": true, "workspaces": ["packages/*"]}`,
		"packages/common": `{"name": "@demo/common", "version": "1.0.0", "dependencies": {"jar-parser": "1.0.0"}}`,
		"packages/server": `{"name": "@demo/server", "version": "1.0.0", "dependencies": {"@demo/common": ` + link + `}}`,
		"packages/web":    `{"name": "@demo/web", "version": "1.0.0", "dependencies": {"@demo/common": ` + link + `}}`,
	}
	lock := memberParentV1
	if berry {
		lock = memberParentBerry
	}
	extraMember, extraBerry, extraV1 := "", "", ""
	if independent {
		manifests["packages/server"] = `{"name": "@demo/server", "version": "1.0.0", "dependencies": {"@demo/common": ` + link + `, "jar-kit": "1.0.0"}}`
		extraMember = `    jar-kit: "npm:1.0.0"`
		extraBerry = `
"jar-kit@npm:1.0.0":
  version: 1.0.0
  resolution: "jar-kit@npm:1.0.0"
  dependencies:
    jar-parser: "npm:1.0.0"
  languageName: node
  linkType: hard
`
		extraV1 = `
jar-kit@1.0.0:
  version "1.0.0"
  resolved "https://registry.yarnpkg.com/jar-kit/-/jar-kit-1.0.0.tgz"
  dependencies:
    jar-parser "1.0.0"
`
	}
	lock = strings.NewReplacer("\nEXTRA_BERRY_MEMBER", "\n"+extraMember, "EXTRA_BERRY_ENTRY", extraBerry, "EXTRA_V1_ENTRY", extraV1).Replace(lock)
	lock = strings.ReplaceAll(lock, "\n\n  languageName", "\n  languageName")
	var d yarnlock.Declarations
	for _, dir := range []string{".", "packages/common", "packages/server", "packages/web"} {
		m, err := yarnlock.ReadMember(dir, []byte(manifests[dir]), keep)
		if err != nil {
			t.Fatal(err)
		}
		d.Members = append(d.Members, m)
	}
	d.RegistryPublic = true
	data, err := d.Encode()
	if err != nil {
		t.Fatal(err)
	}
	graph, err := CopyGraph([]byte(lock), data)
	if err != nil {
		t.Fatal(err)
	}
	return graph
}

// memberParentRecommendation evaluates the graph and returns the recommendation whose controller
// is the parent.
func memberParentRecommendation(t *testing.T, graph facts.Graph, ecosystem string) facts.Recommendation {
	t.Helper()
	libraries := []model.Library{{Name: "jar", Version: "0.1.0", Scope: "prod",
		Advisories: []model.Advisory{{IDs: []string{"GHSA-demo"}, Affected: "<0.2.0"}}}}
	project := model.Project{Dir: ".", Ecosystem: ecosystem, Status: "audited", Libraries: libraries}
	copies := facts.Assess(graph, project, "all", nil, npm.MatchRange)
	policy := facts.VersionPolicy{NPM: true, Match: npm.MatchRange, Valid: model.IsVersion,
		Stable: model.IsStableVersion, Compare: model.CompareVersions, ChangeSize: model.VersionChange}
	result := facts.EvaluateRecommendations(graph, project, copies, "all", memberParentReleases, policy)
	if result.Recommendations == nil {
		t.Fatalf("no recommendations: %s %v", result.Status, result.Reasons)
	}
	for _, rec := range *result.Recommendations {
		if graph.Nodes[rec.Controller.To].Name == "jar-parser" {
			return rec
		}
	}
	t.Fatalf("no jar-parser recommendation: %+v", *result.Recommendations)
	return facts.Recommendation{}
}

// A member that pins a parent exactly, and that other members link, is one declaration: the
// parent's next release is reached by editing that member's manifest, which the edge of the
// linked member node shares. A package that pins the parent on its own still excludes it.
func TestYarnLinkedMemberParentUpgrade(t *testing.T) {
	for _, berry := range []bool{true, false} {
		name := "v1"
		if berry {
			name = "berry"
		}
		t.Run(name, func(t *testing.T) {
			graph := memberParentGraph(t, berry, false)
			if !slices.Contains(edgeLines(graph), memberPrefix+"packages/common|jar-parser|1.0.0|prod|jar-parser@1.0.0|") {
				t.Fatalf("the linked member node does not declare the parent: %q", edgeLines(graph))
			}
			rec := memberParentRecommendation(t, graph, model.EcosystemYarn)
			action := rec.Actions[0]
			if rec.Eligibility != "eligible" || action.Action != "parent-upgrade" || action.Target != "1.0.1" || !action.ManifestEdit ||
				len(action.ManifestEdits) != 1 || action.ManifestEdits[0].Manifest != "packages/common/package.json" || len(rec.Covered) != 1 {
				t.Fatalf("recommendation %s %s %s, action %+v, covered %+v", rec.Status, rec.Eligibility, rec.Reason, action, rec.Covered)
			}

			// Negative control: a registry package's own exact pin of the parent excludes 1.0.1.
			rec = memberParentRecommendation(t, memberParentGraph(t, berry, true), model.EcosystemYarn)
			if rec.Status != "none-available" || rec.Reason != "range_excludes" {
				t.Fatalf("independent pin: %s %s %s, actions %+v", rec.Status, rec.Eligibility, rec.Reason, rec.Actions)
			}
			// The linked member's edge is no blocker: only the independent pin is named.
			if i := slices.IndexFunc(rec.Evaluated, func(trial facts.RecommendationTrial) bool { return trial.Target == "1.0.1" }); i < 0 ||
				!slices.Equal(rec.Evaluated[i].Blockers, []string{"jar-kit → jar-parser 1.0.0"}) {
				t.Fatalf("blockers %+v", rec.Evaluated)
			}
		})
	}
}
