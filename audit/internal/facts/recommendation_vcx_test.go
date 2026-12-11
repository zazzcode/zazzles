package facts

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestVCXFastifyRecommendation(t *testing.T) {
	const (
		adapter = "@nestjs/platform-fastify"
		fastify = "fastify"
		trading = "apps/trading/package.json"
	)
	for _, tc := range []struct {
		name, directRange string
		safeUpgrade       bool
		addMiddle         bool
		wantTarget        string
	}{
		{name: "shared pinned copy and affected replacement", directRange: "5.12.1"},
		{name: "affected replacement survives resolution of a new sibling", directRange: "5.12.1", addMiddle: true},
		{name: "safe adapter release remains selectable", directRange: "5.12.1", safeUpgrade: true, wantTarget: "12.6.3"},
		{name: "coordinated refresh clears the shared copy", directRange: ">=5.12.1", safeUpgrade: true, wantTarget: "12.6.3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			graph := Graph{
				Nodes: map[string]Node{
					adapter: {Location: adapter, Name: adapter, Version: "12.0.1", Public: true, Ecosystem: "pnpm"},
					fastify: {Location: fastify, Name: fastify, Version: "5.12.1", Public: true, Ecosystem: "pnpm"},
				},
				Edges: []Edge{
					{Manifest: trading, To: adapter, Name: adapter, Range: "12.0.1", Kind: "prod"},
					{Manifest: trading, To: fastify, Name: fastify, Range: tc.directRange, Kind: "prod"},
					{From: adapter, To: fastify, Name: fastify, Range: "5.12.1", Kind: "prod"},
				},
			}
			project := flaggedProject(adapter, "12.0.1", "<12.0.2")
			project.Ecosystem = "pnpm"
			fastifyProject := flaggedProject(fastify, "5.12.1", "<5.12.5")
			fastifyProject.Libraries[0].Advisories[0].IDs = []string{"GHSA-4mh8-r7rc-xpvc"}
			project.Libraries = append(project.Libraries, fastifyProject.Libraries...)
			adapterReleases := map[string]Release{
				"12.0.1": deps(fastify, "5.12.1"),
				"12.0.2": deps(fastify, "5.12.4"),
			}
			if tc.safeUpgrade {
				adapterReleases["12.6.3"] = deps(fastify, "5.12.8")
			}
			fastifySnapshot := available(map[string]Release{
				"5.12.1": deps(),
				"5.12.4": deps(),
				"5.12.8": deps(),
			})
			fastifySnapshot.Advisories = []PackageAdvisory{{
				ID: "GHSA-389g-gv7q-r4x8",
				Affected: []model.OSVAffected{{
					Ecosystem: "npm", Package: fastify,
					Ranges: []model.OSVRange{{Type: "SEMVER", Events: []model.OSVRangeEvent{
						{Introduced: "5.12.2"}, {Fixed: "5.12.6"},
					}}},
				}},
			}}
			evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{
				adapter: available(adapterReleases),
				fastify: fastifySnapshot,
			}}
			if tc.addMiddle {
				adapterReleases["12.0.2"].Dependencies["@fastify/middie"] = "9.3.4"
				evidence.packages["@fastify/middie"] = available(map[string]Release{"9.3.4": deps()})
			}
			policy := projectionPolicy()
			copies := Assess(graph, project, "all", nil, policy.Match)
			results := EvaluateRecommendations(graph, project, copies, "all", evidence, policy)
			rec := recommendationFor(t, results, adapter)
			trial, ok := trialFor(rec, "12.0.2")
			if !ok || trial.Status == candidateFound || trial.Covered != 0 || !slices.Contains(trial.Held, introducesAffected) {
				t.Fatalf("affected Fastify replacement did not hold adapter 12.0.2: %+v", trial)
			}
			blockers := strings.Join(trial.Blockers, "\n")
			for _, want := range []string{"fastify@5.12.4", "GHSA-4mh8-r7rc-xpvc", "GHSA-389g-gv7q-r4x8"} {
				if !strings.Contains(blockers, want) {
					t.Errorf("trial does not name %q: %+v", want, trial)
				}
			}
			if tc.wantTarget == "" {
				if rec.Status == candidateFound {
					t.Fatalf("unsafe adapter release recommended: %+v", rec.Actions)
				}
				return
			}
			if rec.Status != candidateFound || len(rec.Actions) == 0 || rec.Actions[0].Target != tc.wantTarget {
				t.Fatalf("safe adapter release was not selected: %+v", rec)
			}
			if tc.directRange == "5.12.1" && !slices.ContainsFunc(rec.Remaining, func(copy RecommendationCopy) bool {
				return copy.Name == fastify && copy.Version == "5.12.1"
			}) {
				t.Fatalf("shared pinned Fastify copy disappeared: %+v", rec.Remaining)
			}
		})
	}
}

// Synthetic releases exercise the real Python and Composer version policies.
func TestSingleVersionRecommendationChecksRetargetedChild(t *testing.T) {
	for _, stack := range []struct {
		name, manifest, exact string
		policy                VersionPolicy
	}{
		{"python", "pyproject.toml", "==", VersionPolicy{
			Match: model.MatchPythonSpecifier, Valid: model.IsPythonVersion, Stable: model.StablePythonVersion,
			ChangeSize: model.PythonChangeSize,
			Compare:    func(a, b string) int { order, _ := model.ComparePythonVersions(a, b); return order },
		}},
		{"php", "composer.json", "", VersionPolicy{
			Match: model.MatchComposerConstraint, Valid: model.IsComposerStable, Stable: model.IsComposerStable,
			Compare: model.CompareComposerVersions, ChangeSize: model.ComposerChangeSize,
		}},
	} {
		for _, tc := range []struct {
			name, directSelector, candidateSelector, hold string
		}{
			{"affected replacement", ">=1.0.0", stack.exact + "1.0.1", introducesAffected},
			{"conflicting exact pins", stack.exact + "1.0.0", stack.exact + "1.0.1", projectionConflict},
			{"shared range forces an affected replacement", "<1.0.2", ">=1.0.1", introducesAffected},
			{"compatible shared range can clear the child", ">=1.0.0", ">=1.0.1", ""},
		} {
			t.Run(stack.name+"/"+tc.name, func(t *testing.T) {
				parent, child := "example-parent", "example-child"
				if stack.name == "php" {
					parent, child = "example/parent", "example/child"
				}
				graph := Graph{
					Nodes: map[string]Node{
						parent: {Location: parent, Name: parent, Version: "1.0.0", Public: true, Ecosystem: stack.name},
						child:  {Location: child, Name: child, Version: "1.0.0", Public: true, Ecosystem: stack.name},
					},
					Edges: []Edge{
						{Manifest: stack.manifest, To: parent, Name: parent, Range: stack.exact + "1.0.0", Kind: "prod"},
						{Manifest: stack.manifest, To: child, Name: child, Range: tc.directSelector, Kind: "prod"},
						{From: parent, To: child, Name: child, Range: stack.exact + "1.0.0", Kind: "prod"},
					},
				}
				project := flaggedProject(parent, "1.0.0", "<1.0.1")
				project.Ecosystem = stack.name
				project.Libraries = append(project.Libraries, flaggedProject(child, "1.0.0", "<1.0.2").Libraries...)
				source := &candidateEvidence{packages: map[string]ReleaseSnapshot{
					parent: available(map[string]Release{
						"1.0.0": deps(child, stack.exact+"1.0.0"),
						"1.0.1": deps(child, tc.candidateSelector),
					}),
					child: available(map[string]Release{"1.0.0": deps(), "1.0.1": deps(), "1.0.2": deps()}),
				}}
				rec := recommendationFor(t, evaluateProjection(graph, project, source, stack.policy), parent)
				trial, ok := trialFor(rec, "1.0.1")
				if tc.hold == "" {
					if !ok || trial.Status != candidateFound || trial.Covered != 2 || rec.Status != candidateFound {
						t.Fatalf("compatible refresh was suppressed: trial %+v, chosen %+v", trial, rec.Actions)
					}
					return
				}
				if !ok || trial.Status == candidateFound || !slices.Contains(trial.Held, tc.hold) ||
					rec.Status == candidateFound {
					t.Fatalf("unsafe parent recommendation: trial %+v, chosen %+v", trial, rec.Actions)
				}
			})
		}
	}
}
