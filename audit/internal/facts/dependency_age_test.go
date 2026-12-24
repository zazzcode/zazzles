package facts

import (
	"maps"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

const (
	oldDay   = "2026-06-01T00:00:00Z"
	youngDay = "2026-06-10T08:00:00Z"
)

// withAges puts a one-day minimum release age on every package and gives each release a publish
// time: old, unless ages names another for "name version" ("" for none).
func withAges(graph Graph, e *projectionEvidence, ages map[string]string) {
	for location, node := range graph.Nodes {
		node.ReleaseAge = &ReleaseAgePolicy{Minutes: 1440, AssessedAt: ageNow}
		graph.Nodes[location] = node
	}
	for name, snapshot := range e.packages {
		releases := maps.Clone(snapshot.Releases)
		for version, release := range releases {
			release.Published = oldDay
			if published, ok := ages[name+" "+version]; ok {
				release.Published = published
			}
			releases[version] = release
		}
		snapshot.Releases = releases
		e.packages[name] = snapshot
	}
}

// TestDependencyTooNew: a release whose new dependency has only too young releases is held like
// one that is itself too young, at any depth, and the search takes an older one when it can.
func TestDependencyTooNew(t *testing.T) {
	young := func(names ...string) map[string]string {
		ages := map[string]string{}
		for _, name := range names {
			ages[name] = youngDay
		}
		return ages
	}
	for name, test := range map[string]struct {
		ages    map[string]string
		edit    func(*projectionEvidence)
		target  string
		held    string
		undated []string
	}{
		"every release old enough":        {target: "2.0.0"},
		"an older fitting release exists": {ages: young("newhttp 1.2.0"), target: "2.0.0"},
		"every fitting release too young": {ages: young("newhttp 1.0.0", "newhttp 1.2.0"), held: "2.0.0"},
		"a dependency of a dependency":    {ages: young("tinyutil 2.0.0", "tinyutil 2.1.0"), held: "2.0.0"},
		"an older target": {ages: young("tinyutil 3.0.0"), target: "2.0.0", held: "2.1.0", edit: func(e *projectionEvidence) {
			setRelease(e, "runner", "2.1.0", deps("tinyutil", "^3.0.0", "helper", "^1.1.0"))
			setRelease(e, "tinyutil", "3.0.0", deps())
		}},
		"an older target, found in the projected tree": {ages: young("deep 1.0.0"), target: "2.0.0", held: "2.1.0", edit: func(e *projectionEvidence) {
			setRelease(e, "runner", "2.1.0", deps("middle", "^1.0.0", "helper", "^1.1.0"))
			setRelease(e, "middle", "1.0.0", deps("deep", "^1.0.0"))
			setRelease(e, "deep", "1.0.0", deps())
		}},
		"publish time unknown": {ages: map[string]string{"newhttp 1.2.0": ""}, target: "2.0.0", undated: []string{"newhttp 1.2.0"}},
		"only one of them undated": {ages: map[string]string{"newhttp 1.2.0": youngDay, "newhttp 1.0.0": ""}, target: "2.0.0",
			undated: []string{"newhttp 1.0.0"}},
	} {
		t.Run(name, func(t *testing.T) {
			graph, project, evidence := loadProjection(t, "drops-child")
			if test.edit != nil {
				test.edit(evidence)
			}
			withAges(graph, evidence, test.ages)
			result := evaluateProjection(graph, project, evidence, projectionPolicy())
			checkCompanionSchema(t, result)
			rec := recommendationFor(t, result, runnerLoc)
			target := ""
			if rec.Status == candidateFound {
				target = rec.Actions[0].Target
			}
			if target != test.target {
				t.Fatalf("target %q, want %q: %+v", target, test.target, rec)
			}
			if test.held != "" {
				if trial, _ := trialFor(rec, test.held); trial.Eligibility != "ineligible" || !slices.Contains(trial.Held, "dependency_too_new") {
					t.Fatalf("trial of %s: %+v", test.held, trial)
				}
			}
			if target != "" && !slices.Equal(rec.Actions[0].UndatedDependencies, test.undated) {
				t.Fatalf("undated %q, want %q", rec.Actions[0].UndatedDependencies, test.undated)
			}
		})
	}
}

// TestDependencyTooNewOptional: a package manager leaves out an optional dependency it cannot
// install, so its age holds nothing.
func TestDependencyTooNewOptional(t *testing.T) {
	graph, project, evidence := loadProjection(t, "drops-child")
	release := deps("helper", "^1.1.0")
	release.OptionalDependencies = map[string]string{"newhttp": "^1.0.0"}
	setRelease(evidence, "runner", "2.0.0", release)
	withAges(graph, evidence, map[string]string{"tinyutil 2.0.0": youngDay, "tinyutil 2.1.0": youngDay})
	rec := recommendationFor(t, evaluateProjection(graph, project, evidence, projectionPolicy()), runnerLoc)
	if trial, _ := trialFor(rec, "2.0.0"); slices.Contains(trial.Held, "dependency_too_new") {
		t.Fatalf("an optional dependency held the release: %+v", trial)
	}
}

// TestDependencyTooNewStep: when the only fix needs a too young dependency, the next step is
// blocked and names the dependency and its publish time.
func TestDependencyTooNewStep(t *testing.T) {
	for name, fresh := range map[string]string{"too young": youngDay, "old enough": oldDay} {
		t.Run(name, func(t *testing.T) {
			graph, project, evidence := loadProjection(t, "drops-child")
			project.Libraries = []model.Library{{Name: "runner", Version: "1.0.0", Scope: "prod",
				Advisories: []model.Advisory{{IDs: []string{"GHSA-test-runner"}, Affected: "<2.0.0"}}}}
			withAges(graph, evidence, map[string]string{"newhttp 1.0.0": fresh, "newhttp 1.2.0": fresh})
			rec := recommendationFor(t, evaluateProjection(graph, project, evidence, projectionPolicy()), runnerLoc)
			if fresh == oldDay {
				if rec.Status != candidateFound || rec.Actions[0].Target != "2.0.0" {
					t.Fatalf("not selected: %+v", rec)
				}
				return
			}
			entry, _ := copyEntry(rec.Remaining, runnerLoc)
			if rec.Status == candidateFound || len(entry.NextSteps) != 1 || entry.NextSteps[0].Action != "upgrade-blocked" ||
				entry.NextSteps[0].Reason != "dependency_too_new:newhttp 1.0.0 "+youngDay {
				t.Fatalf("steps %+v of %+v", entry.NextSteps, rec)
			}
		})
	}
}

// TestDependencyTooNewChild: an update inside the ranges skips a release whose new dependency is
// too young, and takes one that only names it as optional.
func TestDependencyTooNewChild(t *testing.T) {
	graph, project, evidence := loadProjection(t, "drops-child")
	setRelease(evidence, "runner", "2.0.0", deps("oldhttp", "^1.0.0", "helper", "^1.0.0"))
	setRelease(evidence, "oldhttp", "1.0.1", deps("tinyutil", "^2.0.0"))
	second := deps()
	second.OptionalDependencies = map[string]string{"tinyutil": "^2.0.0"}
	setRelease(evidence, "oldhttp", "1.0.2", second)
	withAges(graph, evidence, map[string]string{"tinyutil 2.0.0": youngDay, "tinyutil 2.1.0": youngDay})
	rec := recommendationFor(t, evaluateProjection(graph, project, evidence, projectionPolicy()), runnerLoc)
	entry, ok := copyEntry(rec.Covered, "node_modules/oldhttp")
	if !ok || entry.Target != "1.0.2" {
		t.Fatalf("covered %+v, remaining %+v", rec.Covered, rec.Remaining)
	}
}

// TestDependencyTooNewJoint: two controllers that only move together are held by a too young
// dependency of one of them, and name one without a publish time.
func TestDependencyTooNewJoint(t *testing.T) {
	for name, published := range map[string]string{"old enough": oldDay, "too young": youngDay, "unknown": ""} {
		t.Run(name, func(t *testing.T) {
			graph, project, evidence := loadRecommendationFixture(t, "joint", "peer-link")
			release := evidence.packages["lintr-config"].Releases["2.0.0"]
			release.Dependencies = maps.Clone(release.Dependencies)
			release.Dependencies["fresh"] = "^1.0.0"
			setRelease(evidence, "lintr-config", "2.0.0", release)
			setRelease(evidence, "fresh", "1.0.0", deps())
			// The joint pass looks nothing up, so another release must have made the run read it.
			setRelease(evidence, "lintr", "1.1.0", deps("oldglob", "^1.0.0", "fresh", "^1.0.0"))
			withAges(graph, evidence, map[string]string{"fresh 1.0.0": published})
			result := evaluateProjection(graph, project, evidence, projectionPolicy())
			if len(result.Joint) != 1 {
				t.Fatalf("joint entries: %+v", result.Joint)
			}
			joint := result.Joint[0]
			if published == youngDay {
				if joint.Status != noneAvailable || joint.Reason != "dependency_too_new" {
					t.Fatalf("not held: %+v", joint)
				}
				return
			}
			var undated []string
			for _, action := range result.Plan.Actions {
				undated = append(undated, action.UndatedDependencies...)
			}
			if joint.Status != candidateFound || (len(undated) == 1 && undated[0] == "fresh 1.0.0") != (published == "") {
				t.Fatalf("undated %q in %+v", undated, joint)
			}
		})
	}
}
