package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// The need of a release is read from the saved inputs of each registry, where the plan has no evidence
// about it. "It asks for nothing" and "it was not read" are two answers.
func TestReleaseNeedFromSavedInputs(t *testing.T) {
	independent := facts.PlanAction{}
	needsLine := facts.PlanAction{Basis: "runtime", Prerequisite: "runtime-upgrade"}
	notKnown := facts.PlanAction{Basis: "runtime", Prerequisite: "runtime-upgrade", PrerequisiteReason: "release_requirement_unknown"}
	type selectors = map[string]string
	for _, registry := range []struct {
		ecosystem, runtime, current, line string
		name, key                         string
		selector, enough, newer           string
		linked                            bool // whether the plan's actions of this runtime wait for it
	}{
		{"npm", "node", "22.0.0", "24.x", "zz-kind", "zz-kind", "node", ">=20", ">=24", true},
		{"pnpm", "node", "22.0.0", "24.x", "@zz/kind", "@zz/kind", "node", ">=20", ">=24", true},
		{"yarn", "node", "22.0.0", "24.x", "zz-kind", "zz-kind", "node", ">=20", ">=24", true},
		{"php", "php", "8.1.0", "8.4.x", "zz/kind", "composer/repo.packagist.org/zz/kind", "php", ">=7.2", "^8.3", true},
		// Python's current actions were judged on the current environment.
		{"python", "python", "3.11.4", "3.13.x", "zz-kind", "python/pypi.org/zz-kind", "python_full_version", ">=3.9", ">=3.12", false},
	} {
		need := func(value string) selectors { return selectors{registry.selector: value} }
		for _, tc := range []struct {
			name     string
			evidence *selectors                  // nil: the plan has no evidence about the release
			saved    *freshness.CandidateRelease // nil: the saved inputs do not have the release
			want     facts.PlanAction
			asked    bool      // whether the answer came from the saved inputs
			facts    selectors // what the digest gets, nil when the need was not read
		}{
			{"enough", nil, &freshness.CandidateRelease{Engines: need(registry.enough)}, independent, true, need(registry.enough)},
			{"newer", nil, &freshness.CandidateRelease{Engines: need(registry.newer)}, needsLine, true, need(registry.newer)},
			{"asks for nothing", nil, &freshness.CandidateRelease{Engines: selectors{}}, independent, true, selectors{}},
			{"not read", nil, &freshness.CandidateRelease{}, notKnown, false, nil},
			{"nothing saved", nil, nil, notKnown, false, nil},
			{"evidence goes first", &selectors{registry.selector: registry.newer}, &freshness.CandidateRelease{Engines: need(registry.enough)}, needsLine, false, need(registry.enough)},
			{"evidence asks for nothing", &selectors{}, &freshness.CandidateRelease{Engines: selectors{}}, independent, false, selectors{}},
			{"evidence of a need that was not read", new(selectors), &freshness.CandidateRelease{}, notKnown, true, nil},
		} {
			t.Run(registry.ecosystem+"/"+tc.name, func(t *testing.T) {
				const target = "1.3.0"
				record := freshness.CandidatePackage{Fetched: fixedTime, Complete: true, Releases: map[string]freshness.CandidateRelease{}}
				if tc.saved != nil {
					record.Releases[target] = *tc.saved
				}
				snapshot := freshness.CandidateSnapshot{Packages: map[string]freshness.CandidatePackage{}, Registries: map[string]freshness.CandidatePackage{}}
				if strings.Count(registry.key, "/") > 1 {
					snapshot.Registries[registry.key] = record
				} else {
					snapshot.Packages[registry.key] = record
				}
				if got := candidateFacts(snapshot)[registry.key].Releases[target].Engines; (got == nil) != (tc.facts == nil) || got[registry.selector] != tc.facts[registry.selector] {
					t.Errorf("the digest gets %#v, want %#v", got, tc.facts)
				}
				project := func() *facts.ProjectCandidates {
					recommendation := facts.Recommendation{}
					if tc.evidence != nil {
						recommendation.ReleaseEvidence = []facts.RecommendationRelease{{Package: registry.name, Version: target, Engines: *tc.evidence}}
					}
					return &facts.ProjectCandidates{Recommendations: &[]facts.Recommendation{recommendation},
						Runtime: &facts.RuntimeBaseline{Runtime: registry.runtime, Current: registry.current, CurrentBasis: "floor", Recommended: registry.line, Evaluated: registry.line},
						Plan:    &facts.ConsolidatedPlan{Actions: []facts.PlanAction{{RecommendationAction: facts.RecommendationAction{Action: "range-refresh", Package: registry.name, Target: target}}}}}
				}
				link := func(b bundle) facts.PlanAction {
					candidates := project()
					b.attachRuntime(0, model.Project{Dir: ".", Ecosystem: registry.ecosystem}, candidates)
					got := candidates.Plan.Actions[1]
					return facts.PlanAction{Basis: got.Basis, Prerequisite: got.Prerequisite, PrerequisiteReason: got.PrerequisiteReason}
				}
				want, field := tc.want, ""
				if !registry.linked {
					want = independent
				} else if tc.asked {
					field = needsFromSavedInputs
				}

				// A new evaluation asks the saved inputs and says so.
				b := bundle{Manifest: manifest{Projects: make([]projectRun, 1)}, candidates: &candidateEvidence{snapshot: snapshot, reevaluate: true}}
				if got := link(b); !sameLink(got, want) || b.Manifest.Projects[0].ReleaseRequirements != field {
					t.Errorf("new run: %+v and %q, want %+v and %q", got, b.Manifest.Projects[0].ReleaseRequirements, want, field)
				}
				// Its replay gives the same, and asks for nothing that is not saved.
				b.candidates = &candidateEvidence{snapshot: snapshot}
				if got := link(b); !sameLink(got, want) || b.Manifest.Projects[0].ReleaseRequirements != field {
					t.Errorf("replay: %+v and %q, want %+v and %q", got, b.Manifest.Projects[0].ReleaseRequirements, want, field)
				}
				// A plan that moves no runtime links nothing, so the field goes.
				b.Manifest.Projects[0].ReleaseRequirements = needsFromSavedInputs
				still := project()
				still.Runtime.Evaluated = still.Runtime.Current
				b.attachRuntime(0, model.Project{Dir: ".", Ecosystem: registry.ecosystem}, still)
				if got := b.Manifest.Projects[0].ReleaseRequirements; got != "" || len(still.Plan.Actions) != 1 {
					t.Errorf("without a move: %q, %+v", got, still.Plan.Actions)
				}
				// An old run has no field, and keeps what it said.
				b.Manifest.Projects[0].ReleaseRequirements = ""
				old := independent
				switch {
				case !registry.linked:
				case tc.evidence == nil:
					old = notKnown
				case len(*tc.evidence) > 0:
					old = needsLine
				}
				if got := link(b); !sameLink(got, old) || b.Manifest.Projects[0].ReleaseRequirements != "" {
					t.Errorf("old run: %+v and %q, want %+v", got, b.Manifest.Projects[0].ReleaseRequirements, old)
				}
			})
		}
	}
}

func sameLink(a, b facts.PlanAction) bool {
	return a.Basis == b.Basis && a.Prerequisite == b.Prerequisite && a.PrerequisiteReason == b.PrerequisiteReason
}

// A registry's answer that Audit could not use keeps an empty list of needs. That is no "asks for nothing".
func TestUnusableReleaseHasNoNeed(t *testing.T) {
	stated := map[string]string{"php": ">=8.1"}
	for _, tc := range []struct {
		name    string
		release freshness.CandidateRelease
		read    bool
	}{
		{"used", freshness.CandidateRelease{Engines: map[string]string{}}, true},
		{"dependencies ambiguous", freshness.CandidateRelease{Engines: map[string]string{}, DependencyReason: "artifact_dependencies_ambiguous"}, true},
		{"the artifacts name two runtimes", freshness.CandidateRelease{Engines: map[string]string{}, EligibilityUnknown: "artifact_runtime_ambiguous"}, false},
		{"no artifact", freshness.CandidateRelease{Engines: map[string]string{}, Ineligible: "artifact_unavailable"}, false},
		{"requirements not read", freshness.CandidateRelease{Engines: map[string]string{}, DependencyReason: "release_dependencies_unknown"}, false},
		{"a requirement not read", freshness.CandidateRelease{Engines: map[string]string{}, DependencyReason: "dependency_selector_unknown"}, false},
		{"a platform not known", freshness.CandidateRelease{Engines: map[string]string{}, DependencyReason: "platform_selector_unknown"}, false},
		{"another requirement not read", freshness.CandidateRelease{Engines: stated, DependencyReason: "dependency_selector_unknown"}, true},
	} {
		snapshot := freshness.CandidateSnapshot{Registries: map[string]freshness.CandidatePackage{
			"composer/repo.packagist.org/zz/kind": {Releases: map[string]freshness.CandidateRelease{"1.3.0": tc.release}}}}
		if got := candidateFacts(snapshot)["composer/repo.packagist.org/zz/kind"].Releases["1.3.0"].Engines; (got != nil) != tc.read || len(got) != len(tc.release.Engines) {
			t.Errorf("%s: the digest gets %#v", tc.name, got)
		}
		s := &candidateEvidence{snapshot: snapshot}
		if got, held := s.savedNeed(facts.Node{Ecosystem: "composer", Name: "zz/kind", Public: true}, "1.3.0"); !held || (got != nil) != tc.read {
			t.Errorf("%s: the plan gets %#v, %t", tc.name, got, held)
		}
	}
}

// The saved inputs are asked without a request: a package that the run did not look up stays not known.
func TestSavedNeedAsksNoRegistry(t *testing.T) {
	live := freshness.NewCandidateClient(fixedTime, false, adviceTransport(func(r *http.Request) (*http.Response, error) {
		t.Errorf("a request to %s", r.URL)
		return releaseStatus(500)
	}))
	for _, s := range []*candidateEvidence{
		{live: live, ctx: t.Context()},
		{reevaluate: true, snapshot: freshness.CandidateSnapshot{Packages: map[string]freshness.CandidatePackage{}}},
	} {
		for _, node := range []facts.Node{{Name: "zz-kind", Public: true}, {Ecosystem: "composer", Name: "zz/kind", Public: true}} {
			if _, held := s.savedNeed(node, "1.3.0"); held || len(s.snapshot.Packages)+len(s.snapshot.Registries) > 0 {
				t.Errorf("%s: held %t, saved %+v", node.Name, held, s.snapshot)
			}
		}
	}
}

// A run says that it used the saved inputs. Its replay gives the same bytes. Without the field the replay
// answers as an older build did, so the saved plan does not match, and an unknown word is refused.
func TestReleaseRequirementsReplay(t *testing.T) {
	out := queryTwoControllers(t)
	run := filepath.Join(out, "raw", "run.json")
	saved := get(t, run)
	const field = `"release_requirements": "saved_inputs"`
	if bytes.Count(saved, []byte(field)) != 1 {
		t.Fatalf("run.json does not say where the needs are from")
	}
	replay := filepath.Join(t.TempDir(), "replay")
	replayExact(t, testEnv(), out, replay)
	var before, after manifest
	if json.Unmarshal(saved, &before) != nil || json.Unmarshal(get(t, filepath.Join(replay, "raw", "run.json")), &after) != nil ||
		!slices.EqualFunc(before.Projects, after.Projects, func(a, b projectRun) bool { return a.ReleaseRequirements == b.ReleaseRequirements }) {
		t.Errorf("the replay says %+v", after.Projects)
	}
	for text, message := range map[string]string{
		`"release_requirements": ""`:         "does not match the audit inputs",
		`"release_requirements": "registry"`: "invalid run manifest",
	} {
		put(t, run, bytes.Replace(saved, []byte(field), []byte(text), 1))
		if got := invoke(testEnv(), "ingest", "--raw", out, "--out", filepath.Join(t.TempDir(), "again")); got.code == 0 || !strings.Contains(got.stderr, message) {
			t.Errorf("%s: exit %d, %s", text, got.code, got.stderr)
		}
	}
	// A run without remediation facts has no saved inputs that could have answered.
	var none manifest
	if err := json.Unmarshal(get(t, filepath.Join(queryWorkspace(t), "raw", "run.json")), &none); err != nil || none.CandidateInputs != nil {
		t.Fatalf("%v, inputs %+v", err, none.CandidateInputs)
	}
	if err := (bundle{Manifest: none}).validateManifest(); err != nil {
		t.Fatal(err)
	}
	none.Projects[0].ReleaseRequirements = needsFromSavedInputs
	if (bundle{Manifest: none}).validateManifest() == nil {
		t.Error("a run without saved inputs says that they answered")
	}
}
