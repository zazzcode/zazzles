package facts

import (
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// ageCase runs the drops-child fixture, with runner 2.x as the only fix of runner itself when
// direct is set, and returns runner's recommendation.
func ageCase(t *testing.T, direct bool, policy VersionPolicy, ages map[string]string, edit func(*projectionEvidence)) Recommendation {
	t.Helper()
	graph, project, evidence := loadProjection(t, "drops-child")
	if direct {
		project.Libraries = append(project.Libraries, model.Library{Name: "runner", Version: "1.0.0", Scope: "prod",
			Advisories: []model.Advisory{{IDs: []string{"GHSA-test-runner"}, Affected: "<2.0.0"}}})
	}
	edit(evidence)
	withAges(graph, evidence, ages)
	return recommendationFor(t, evaluateProjection(graph, project, evidence, policy), runnerLoc)
}

func wantTarget(t *testing.T, rec Recommendation, target, held string) {
	t.Helper()
	got := ""
	if rec.Status == candidateFound {
		got = rec.Actions[0].Target
	}
	if got != target {
		t.Fatalf("target %q, want %q: %+v", got, target, rec)
	}
	if trial, _ := trialFor(rec, held); held != "" && !slices.Contains(trial.Held, "dependency_too_new") {
		t.Fatalf("%s is not held: %+v", held, trial)
	}
}

// An affected child that the new range excludes is a new package too.
func TestDependencyTooNewAffectedChild(t *testing.T) {
	rec := ageCase(t, true, projectionPolicy(), map[string]string{"oldhttp 2.0.0": youngDay}, func(e *projectionEvidence) {
		setRelease(e, "runner", "2.0.0", deps("oldhttp", "^2.0.0", "helper", "^1.0.0"))
		setRelease(e, "oldhttp", "2.0.0", deps())
	})
	wantTarget(t, rec, "", "2.0.0")
}

// A too young optional package is left out; what follows it, or needs it another way, still counts.
func TestDependencyTooNewBesideOptional(t *testing.T) {
	with := func(release Release, optional string) Release {
		release.OptionalDependencies = map[string]string{optional: "^1.0.0"}
		return release
	}
	for name, edit := range map[string]func(*projectionEvidence){
		"too young itself": func(e *projectionEvidence) {
			setRelease(e, "runner", "2.1.0", with(deps("middle", "^1.0.0"), "aopt"))
			setRelease(e, "middle", "1.0.0", deps("deep", "^1.0.0"))
			setRelease(e, "aopt", "1.0.0", deps())
		},
		"reached as optional first": func(e *projectionEvidence) {
			setRelease(e, "runner", "2.1.0", with(deps("first", "^1.0.0"), "shared"))
			setRelease(e, "first", "1.0.0", deps("second", "^1.0.0"))
			setRelease(e, "second", "1.0.0", deps("shared", "^1.0.0"))
			setRelease(e, "shared", "1.0.0", deps("deep", "^1.0.0"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			for _, direct := range []bool{false, true} {
				rec := ageCase(t, direct, projectionPolicy(), map[string]string{"deep 1.0.0": youngDay, "aopt 1.0.0": youngDay}, func(e *projectionEvidence) {
					edit(e)
					setRelease(e, "deep", "1.0.0", deps())
				})
				wantTarget(t, rec, "2.0.0", "2.1.0")
			}
		})
	}
}

// A bundled package comes with the release that bundles it, so its age holds nothing.
func TestDependencyTooNewBundled(t *testing.T) {
	rec := ageCase(t, false, projectionPolicy(), map[string]string{"newhttp 1.0.0": youngDay, "newhttp 1.2.0": youngDay}, func(e *projectionEvidence) {
		release := deps("newhttp", "^1.0.0")
		release.Bundled = []string{"newhttp"}
		setRelease(e, "oldhttp", "1.0.1", release)
		delete(e.packages["runner"].Releases, "2.0.0")
	})
	entry, _ := copyEntry(rec.Remaining, "node_modules/oldhttp")
	if entry.Reason == "dependency_too_new" || len(entry.NextSteps) != 1 || entry.NextSteps[0].Action != "refresh" {
		t.Fatalf("held for a bundled package: %+v", rec)
	}
}

// With every release old enough the check changes nothing, also when the packages it reads have
// advisories the search did not know.
func TestDependencyAgeChangesNoOtherResult(t *testing.T) {
	affected := func(e *projectionEvidence, name string) {
		snapshot := e.packages[name]
		snapshot.Advisories = []PackageAdvisory{{ID: "GHSA-test-" + name, Affected: []model.OSVAffected{{Ecosystem: "npm", Package: name,
			Ranges: []model.OSVRange{{Type: "SEMVER", Events: []model.OSVRangeEvent{{Introduced: "0"}, {Fixed: "2.0.0"}}}}}}}}
		e.packages[name] = snapshot
	}
	for name, edit := range map[string]func(*projectionEvidence){
		"an update inside the ranges": func(e *projectionEvidence) {
			setRelease(e, "oldhttp", "1.0.1", deps("tinyutil", "^2.0.0", "deep", "1.0.0"))
			setRelease(e, "deep", "1.0.0", deps())
			affected(e, "deep")
		},
		"an upgrade": func(e *projectionEvidence) {
			setRelease(e, "runner", "2.0.0", deps("evil", "1.0.0", "helper", "^1.1.0"))
			setRelease(e, "evil", "1.0.0", deps())
			affected(e, "evil")
		},
	} {
		t.Run(name, func(t *testing.T) {
			var results [2]string
			for i, policy := range []bool{false, true} {
				graph, project, evidence := loadProjection(t, "drops-child")
				edit(evidence)
				withAges(graph, evidence, nil)
				if !policy {
					for location, node := range graph.Nodes {
						node.ReleaseAge = nil
						graph.Nodes[location] = node
					}
				}
				results[i] = string(indented(t, evaluateProjection(graph, project, evidence, projectionPolicy())))
			}
			if results[0] != results[1] {
				t.Fatalf("without a policy:\n%s\nwith one:\n%s", results[0], results[1])
			}
		})
	}
}

// An old prerelease that the range names can still be installed, so nothing is held.
func TestDependencyTooNewPrerelease(t *testing.T) {
	policy := projectionPolicy()
	policy.Valid = func(string) bool { return true }
	policy.Stable = func(version string) bool { return version != "1.0.0-rc.1" }
	match := policy.Match
	policy.Match = func(version, selector string) (bool, bool) {
		if selector == "^1.0.0-rc.1" {
			return version == "1.0.0-rc.1" || version == "1.0.0" || version == "1.2.0", true
		}
		return match(version, selector)
	}
	rec := ageCase(t, false, policy, map[string]string{"newhttp 1.0.0": youngDay, "newhttp 1.2.0": youngDay}, func(e *projectionEvidence) {
		setRelease(e, "runner", "2.0.0", deps("newhttp", "^1.0.0-rc.1", "helper", "^1.1.0"))
		setRelease(e, "newhttp", "1.0.0-rc.1", deps())
	})
	if trial, _ := trialFor(rec, "2.0.0"); slices.Contains(trial.Held, "dependency_too_new") {
		t.Fatalf("held although a prerelease fits: %+v", trial)
	}
}

// Many releases of a line can need the same too young package far down; each is passed over.
func TestDependencyTooNewLongLine(t *testing.T) {
	rec := ageCase(t, true, projectionPolicy(), map[string]string{"deep 1.0.0": youngDay}, func(e *projectionEvidence) {
		for i := 1; i <= 20; i++ {
			setRelease(e, "runner", fmt.Sprintf("2.%d.0", i), deps("middle", "^1.0.0"))
		}
		setRelease(e, "middle", "1.0.0", deps("deep", "^1.0.0"))
		setRelease(e, "deep", "1.0.0", deps())
	})
	wantTarget(t, rec, "2.0.0", "2.20.0")
	if trial, _ := trialFor(rec, "2.20.0"); !trial.Projected || trial.Remaining == nil || *trial.Remaining != 2 {
		t.Fatalf("trial: %+v", trial)
	}
}

// A new package whose metadata could not be read has no known publish time either.
func TestDependencyAgeUnread(t *testing.T) {
	rec := ageCase(t, true, projectionPolicy(), nil, func(e *projectionEvidence) { delete(e.packages, "newhttp") })
	wantTarget(t, rec, "2.0.0", "")
	if got := rec.Actions[0].UndatedDependencies; !slices.Equal(got, []string{"newhttp"}) {
		t.Fatalf("undated %q", got)
	}
}

// An update inside the ranges does not name a release whose new dependency is too young, and lists
// the packages of unknown age of the release it names.
func TestDependencyTooNewResolvesTo(t *testing.T) {
	for name, c := range map[string]struct {
		published, resolves string
		undated             []string
	}{
		"old enough": {oldDay, "1.2.0", nil}, "too young": {youngDay, "1.1.0", nil}, "unknown": {"", "1.2.0", []string{"deep 1.0.0"}},
	} {
		t.Run(name, func(t *testing.T) {
			graph, project, evidence := loadProjection(t, "drops-child")
			project.Libraries = []model.Library{{Name: "runner", Version: "1.0.0", Scope: "prod",
				Advisories: []model.Advisory{{IDs: []string{"GHSA-test-runner"}, Affected: "<1.1.0"}}}}
			setRelease(evidence, "runner", "1.1.0", deps())
			setRelease(evidence, "runner", "1.2.0", deps("deep", "^1.0.0"))
			setRelease(evidence, "deep", "1.0.0", deps())
			withAges(graph, evidence, map[string]string{"deep 1.0.0": c.published})
			action := recommendationFor(t, evaluateProjection(graph, project, evidence, projectionPolicy()), runnerLoc).Actions[0]
			if action.Target != "1.1.0" || action.ResolvesTo != c.resolves || !slices.Equal(action.UndatedDependencies, c.undated) {
				t.Fatalf("%+v", action)
			}
		})
	}
}

// A locked copy that fits is kept whatever its age, and in whichever order the copies are listed.
func TestDependencyTooNewLockedCopy(t *testing.T) {
	for _, versions := range [][2]string{{"1.2.0", "0.5.0"}, {"0.5.0", "1.2.0"}} {
		for _, published := range []string{youngDay, ""} {
			graph, project, evidence := loadProjection(t, "drops-child")
			project.Libraries = append(project.Libraries, model.Library{Name: "runner", Version: "1.0.0", Scope: "prod",
				Advisories: []model.Advisory{{IDs: []string{"GHSA-test-runner"}, Affected: "<2.0.0"}}})
			for i, version := range versions {
				parent := "node_modules/" + []string{"a-parent", "b-parent"}[i]
				graph.Nodes[parent] = Node{Location: parent, Name: parent[len("node_modules/"):], Version: "1.0.0", Public: true}
				nested := parent + "/node_modules/newhttp"
				graph.Nodes[nested] = Node{Location: nested, Name: "newhttp", Version: version, Public: true}
				graph.Edges = append(graph.Edges, Edge{Manifest: "package.json", To: parent, Name: graph.Nodes[parent].Name, Range: "^1.0.0", Kind: "prod"},
					Edge{From: parent, To: nested, Name: "newhttp", Range: version, Kind: "prod"})
			}
			withAges(graph, evidence, map[string]string{"newhttp 1.0.0": published, "newhttp 1.2.0": published})
			rec := recommendationFor(t, evaluateProjection(graph, project, evidence, projectionPolicy()), runnerLoc)
			wantTarget(t, rec, "2.0.0", "")
			if len(rec.Actions[0].UndatedDependencies) != 0 {
				t.Fatalf("a locked copy is named as new: %q", rec.Actions[0].UndatedDependencies)
			}
		}
	}
}

// Many low releases of a line can be held as well; a good one above them is still found.
func TestDependencyTooNewLowReleases(t *testing.T) {
	rec := ageCase(t, true, projectionPolicy(), map[string]string{"deep 1.0.0": youngDay}, func(e *projectionEvidence) {
		for i := range 20 {
			setRelease(e, "runner", fmt.Sprintf("2.%d.0", i), deps("middle", "^1.0.0"))
		}
		setRelease(e, "runner", "2.50.0", deps("tinyutil", "^2.0.0"))
		setRelease(e, "middle", "1.0.0", deps("deep", "^1.0.0"))
		setRelease(e, "deep", "1.0.0", deps())
	})
	wantTarget(t, rec, "2.50.0", "2.0.0")
}

// Explaining a release that names a too young package agrees with its trial.
func TestExplainDependencyTooNew(t *testing.T) {
	graph, project, evidence := loadProjection(t, "drops-child")
	withAges(graph, evidence, map[string]string{"newhttp 1.0.0": youngDay, "newhttp 1.2.0": youngDay})
	policy := projectionPolicy()
	trial, _ := trialFor(recommendationFor(t, evaluateProjection(graph, project, evidence, policy), runnerLoc), "2.0.0")
	explained, ok := ExplainControllerTrial(graph, project, Assess(graph, project, "all", nil, policy.Match), "all", evidence, policy,
		runnerLoc, "2.0.0", trial.Projected)
	if !ok || explained.Status != trial.Status || explained.Eligibility != trial.Eligibility || trial.Eligibility != "ineligible" {
		t.Fatalf("explained %+v, trial %+v", explained, trial)
	}
}

// When the combined plan moves a refresh to another release, a too young new package holds that
// release too, and the names of unknown age are those of the release it moves to.
func TestDependencyTooNewRetarget(t *testing.T) {
	const locked = "1.0.0 || 1.1.0 || 1.2.0"
	policy := projectionPolicy()
	match := policy.Match
	policy.Match = func(version, selector string) (bool, bool) {
		if selector == locked {
			return version == "1.0.0" || version == "1.1.0" || version == "1.2.0", true
		}
		return match(version, selector)
	}
	for name, c := range map[string]struct {
		admits, beta, published, target string
		undated                         []string
	}{
		"old enough":           {locked, ">=1.2.0", oldDay, "1.3.0", nil},
		"too young":            {locked, ">=1.2.0", youngDay, "1.2.0", nil},
		"unknown":              {"^1.0.0", ">=1.2.0", "", "1.3.0", []string{"deep 1.0.0"}},
		"unknown, left behind": {"^1.0.0", "1.2.0", "", "1.2.0", nil},
	} {
		t.Run(name, func(t *testing.T) {
			f := residualFixture{alpha: map[string]string{"chip": ">=1.1.0", "echo": "^1.0.0", "extra": "1.0.0"}, kilo: true, echo: "1.0.0",
				beta:  map[string]map[string]string{"1.2.0": {"chip": ">=1.1.0", "dent": ">=1.1.0", "echo": c.beta}},
				echoR: map[string]map[string]string{"1.1.0": {}, "1.2.0": {}, "1.3.0": {"deep": "1.0.0"}}}
			graph, project, evidence := f.build()
			for i, edge := range graph.Edges {
				if edge.From == "beta" && edge.To == "echo" {
					graph.Edges[i].Range = c.admits
				}
			}
			for _, name := range []string{"extra", "deep"} {
				evidence.packages[name] = available(map[string]Release{"1.0.0": release(nil)})
			}
			source := newProjectionEvidence(evidence.packages)
			withAges(graph, source, map[string]string{"deep 1.0.0": c.published})
			_, _, plan := planOf(t, graph, project, source, policy)
			found := false
			for _, action := range plan.Actions {
				if action.Package == "echo" {
					found = true
					if action.Target != c.target || !slices.Equal(action.UndatedDependencies, c.undated) {
						t.Fatalf("echo %+v", action)
					}
				} else if len(action.UndatedDependencies) != 0 {
					t.Fatalf("%s names what it does not install: %+v", action.Package, action)
				}
			}
			if !found {
				t.Fatalf("no action for echo: %+v", plan.Actions)
			}
		})
	}
}

// A step that refreshes the lockfile is blocked by a too young new package of its release, or
// names another release that clears the copy.
func TestDependencyTooNewRefreshStep(t *testing.T) {
	for _, second := range []bool{false, true} {
		graph, project, evidence := loadProjection(t, "drops-child")
		project.Libraries = append(project.Libraries, model.Library{Name: "runner", Version: "1.0.0", Scope: "prod",
			Advisories: []model.Advisory{{IDs: []string{"GHSA-test-runner"}, Affected: "<1.1.0"}}})
		delete(evidence.packages["runner"].Releases, "2.0.0")
		setRelease(evidence, "oldhttp", "1.0.1", deps("tinyutil", "^2.0.0"))
		action, target := "upgrade-blocked", "1.0.1"
		if second {
			release := deps("helper", "^1.0.0")
			release.Bundled = []string{"helper"}
			setRelease(evidence, "oldhttp", "1.0.2", release)
			setRelease(evidence, "oldhttp", "1.0.3", deps("tinyutil", "^2.0.0"))
			action, target = "refresh", "1.0.2"
		}
		withAges(graph, evidence, map[string]string{"tinyutil 2.0.0": youngDay, "tinyutil 2.1.0": youngDay})
		rec := recommendationFor(t, evaluateProjection(graph, project, evidence, projectionPolicy()), runnerLoc)
		entry, _ := copyEntry(rec.Remaining, "node_modules/oldhttp")
		if len(entry.NextSteps) != 1 || entry.NextSteps[0].Action != action || entry.NextSteps[0].Target != target ||
			second && entry.NextSteps[0].ResolvesTo != target {
			t.Fatalf("second %v: %+v", second, entry)
		}
	}
}

// A project with root overrides is not checked: a too young or undated new package holds nothing
// and is not named, for the target, a package below it or a refreshed child.
func TestDependencyAgeNewUnchecked(t *testing.T) {
	for _, published := range []string{youngDay, ""} {
		for _, deep := range []bool{false, true} {
			graph, project, evidence := loadProjection(t, "drops-child")
			project.Libraries = append(project.Libraries, model.Library{Name: "runner", Version: "1.0.0", Scope: "prod",
				Advisories: []model.Advisory{{IDs: []string{"GHSA-test-runner"}, Affected: "<2.0.0"}}})
			setRelease(evidence, "tinyutil", "2.0.0", deps())
			setRelease(evidence, "runner", "2.0.0", deps("tinyutil", "^2.0.0"))
			if deep {
				setRelease(evidence, "newhttp", "1.2.0", deps("tinyutil", "^2.0.0"))
				setRelease(evidence, "runner", "2.0.0", deps("newhttp", "^1.0.0"))
			}
			withAges(graph, evidence, map[string]string{"tinyutil 2.0.0": published, "tinyutil 2.1.0": published})
			for location, node := range graph.Nodes {
				age := *node.ReleaseAge
				age.NewUnchecked = true
				node.ReleaseAge = &age
				graph.Nodes[location] = node
			}
			rec := recommendationFor(t, evaluateProjection(graph, project, evidence, projectionPolicy()), runnerLoc)
			trial, _ := trialFor(rec, "2.0.0")
			if slices.Contains(trial.Held, dependencyTooNew) {
				t.Fatalf("deep %v published %q: %+v", deep, published, trial)
			}
			for _, action := range rec.Actions {
				if len(action.UndatedDependencies) != 0 {
					t.Fatalf("deep %v names %q", deep, action.UndatedDependencies)
				}
			}
		}
	}
}

// A new package of unknown age below a target that the plain search chose is named, also when its
// projection stops at that package.
func TestDependencyAgeUndatedBelow(t *testing.T) {
	policy := projectionPolicy()
	policy.Valid = func(string) bool { return true }
	policy.Stable = func(version string) bool { return version != "1.0.0-rc.1" }
	match := policy.Match
	policy.Match = func(version, selector string) (bool, bool) {
		if selector == "1.0.0-rc.1" {
			return version == selector, true
		}
		return match(version, selector)
	}
	for selector, want := range map[string]string{"^1.0.0": "deep 1.0.0", "1.0.0-rc.1": "deep 1.0.0-rc.1", "^1.0.1": "deep"} {
		rec := ageCase(t, true, policy, map[string]string{"deep 1.0.0": "", "deep 1.0.0-rc.1": ""}, func(e *projectionEvidence) {
			setRelease(e, "runner", "2.0.0", deps("newhttp", "^1.0.0", "helper", "^1.0.0"))
			setRelease(e, "newhttp", "1.2.0", deps("deep", selector))
			if want != "deep" { // Without releases it could not be read.
				e.packages["deep"] = available(map[string]Release{"1.0.0": release(nil), "1.0.0-rc.1": release(nil)})
			}
		})
		wantTarget(t, rec, "2.0.0", "")
		if got := rec.Actions[0].UndatedDependencies; !slices.Equal(got, []string{want}) {
			t.Fatalf("%s: undated %q, want %q", selector, got, want)
		}
	}
}

// A too young or undated prerelease counts when only prereleases fit, and a range that cannot be
// read names the package.
func TestDependencyTooNewOnlyPrerelease(t *testing.T) {
	policy := projectionPolicy()
	policy.Valid = func(string) bool { return true }
	policy.Stable = func(version string) bool { return version != "1.0.0-rc.1" }
	match := policy.Match
	policy.Match = func(version, selector string) (bool, bool) {
		if selector == "1.0.0-rc.1" {
			return version == selector, true
		}
		return match(version, selector)
	}
	for name, c := range map[string]struct {
		published string
		held      bool
		undated   string
	}{"young": {youngDay, true, ""}, "old": {oldDay, false, ""}, "unknown": {"", false, "newhttp 1.0.0-rc.1"}} {
		t.Run(name, func(t *testing.T) {
			graph, project, evidence := loadProjection(t, "drops-child")
			setRelease(evidence, "newhttp", "1.0.0-rc.1", deps())
			withAges(graph, evidence, map[string]string{"newhttp 1.0.0-rc.1": c.published})
			s := ageSearch(graph, project, evidence, policy)
			_, young, undated := s.freshAge(Edge{Name: "newhttp", Range: "1.0.0-rc.1", Kind: "prod"})
			if young != c.held || undated != c.undated {
				t.Fatalf("young %v undated %q", young, undated)
			}
		})
	}
	graph, project, evidence := loadProjection(t, "drops-child")
	withAges(graph, evidence, nil)
	policy.Match = func(version, selector string) (bool, bool) { return false, selector != "latest" }
	s := ageSearch(graph, project, evidence, policy)
	if _, young, undated := s.freshAge(Edge{Name: "newhttp", Range: "latest", Kind: "prod"}); young || undated != "newhttp" {
		t.Fatalf("tag: young %v undated %q", young, undated)
	}
}

func ageSearch(graph Graph, project model.Project, source CandidateSource, policy VersionPolicy) *coordinatedSearch {
	packages, _ := indexFindings(graph, project.Libraries)
	index := indexGraph(graph)
	return &coordinatedSearch{root: Edge{To: runnerLoc}, candidateSearch: &candidateSearch{graph: index, reach: index.reachability(), scope: candidateScope("all"),
		source: source, match: policy.Match, packages: packages, policy: &policy, snapshots: map[string]ReleaseSnapshot{},
		archives: map[archiveKey]ArchiveSnapshot{}, osv: candidateOSV(project), exactFixes: candidateExactFixes(project)}}
}

// When a too young new package blocks every clearing release, the step names the lowest one, and
// a refresh step names a new package without a publish time.
func TestDependencyAgeRefreshStep(t *testing.T) {
	for _, published := range []string{youngDay, ""} {
		graph, project, evidence := loadProjection(t, "drops-child")
		for i, edge := range graph.Edges {
			if edge.To == "node_modules/oldhttp" {
				graph.Edges[i].Range = ">=1.0.0"
			}
		}
		project.Libraries = append(project.Libraries, model.Library{Name: "runner", Version: "1.0.0", Scope: "prod",
			Advisories: []model.Advisory{{IDs: []string{"GHSA-test-runner"}, Affected: "<1.1.0"}}})
		delete(evidence.packages["runner"].Releases, "2.0.0")
		setRelease(evidence, "runner", "1.1.0", deps("oldhttp", ">=1.0.0", "helper", "^1.0.0"))
		setRelease(evidence, "oldhttp", "1.0.1", deps("tinyutil", "^2.0.0"))
		if published != "" {
			setRelease(evidence, "oldhttp", "1.0.2", deps("tinyutil", "^2.0.0"))
			setRelease(evidence, "oldhttp", "2.0.0", deps("newhttp", "^1.0.0"))
		}
		withAges(graph, evidence, map[string]string{"tinyutil 2.0.0": published, "tinyutil 2.1.0": published,
			"newhttp 1.0.0": youngDay, "newhttp 1.2.0": youngDay})
		rec := recommendationFor(t, evaluateProjection(graph, project, evidence, projectionPolicy()), runnerLoc)
		entry, _ := copyEntry(rec.Remaining, "node_modules/oldhttp")
		if len(entry.NextSteps) != 1 {
			t.Fatalf("%+v", entry)
		}
		step := entry.NextSteps[0]
		if step.Target != "1.0.1" || published != "" && step.Action != "upgrade-blocked" ||
			published == "" && (step.Action != "refresh" || len(step.UndatedDependencies) != 1) {
			t.Fatalf("published %q: %+v", published, step)
		}
	}
}

// The installed release has no age, so planning it holds nothing, and planFor ends.
func TestDependencyAgeInstalledRelease(t *testing.T) {
	graph, project, evidence := loadProjection(t, "drops-child")
	needs := deps("newhttp", "^1.0.0")
	withAges(graph, evidence, map[string]string{"newhttp 1.0.0": youngDay, "newhttp 1.2.0": youngDay})
	for version, held := range map[string]bool{"1.0.0": false, "2.0.0": true} {
		s := ageSearch(graph, project, evidence, projectionPolicy())
		if young, _ := s.dependencyAge(runnerLoc, version, needs); young != held {
			t.Fatalf("%s: young %v", version, young)
		}
	}
}

// A refresh step names the undated new package of the release the package manager picks, not
// only of its target.
func TestDependencyAgeRefreshResolvesTo(t *testing.T) {
	graph, project, evidence := loadProjection(t, "drops-child")
	for i, edge := range graph.Edges {
		if edge.To == "node_modules/oldhttp" {
			graph.Edges[i].Range = ">=1.0.0"
		}
	}
	project.Libraries = append(project.Libraries, model.Library{Name: "runner", Version: "1.0.0", Scope: "prod",
		Advisories: []model.Advisory{{IDs: []string{"GHSA-test-runner"}, Affected: "<1.1.0"}}})
	delete(evidence.packages["runner"].Releases, "2.0.0")
	setRelease(evidence, "runner", "1.1.0", deps("oldhttp", ">=1.0.0", "helper", "^1.0.0"))
	setRelease(evidence, "oldhttp", "1.0.1", deps("helper", "^9.0.0"))
	setRelease(evidence, "helper", "9.0.0", deps())
	setRelease(evidence, "oldhttp", "2.0.0", deps("newhttp", "^1.0.0"))
	withAges(graph, evidence, map[string]string{"newhttp 1.2.0": "", "newhttp 1.0.0": ""})
	rec := recommendationFor(t, evaluateProjection(graph, project, evidence, projectionPolicy()), runnerLoc)
	entry, _ := copyEntry(rec.Remaining, "node_modules/oldhttp")
	if len(entry.NextSteps) != 1 || entry.NextSteps[0].Target != "1.0.1" || entry.NextSteps[0].ResolvesTo != "2.0.0" ||
		!slices.Equal(entry.NextSteps[0].UndatedDependencies, []string{"newhttp 1.2.0"}) {
		t.Fatalf("%+v", entry)
	}
}

// A package at which the projection stops because its time is spent is named, not read again.
// Only runner is affected, so nothing but the projection reads the packages that far down.
func TestDependencyAgeProjectionTime(t *testing.T) {
	graph, project, evidence := loadProjection(t, "drops-child")
	project.Libraries = []model.Library{{Name: "runner", Version: "1.0.0", Scope: "prod",
		Advisories: []model.Advisory{{IDs: []string{"GHSA-test-runner"}, Affected: "<2.0.0"}}}}
	setRelease(evidence, "runner", "2.0.0", deps("newhttp", "^1.0.0", "helper", "^1.0.0"))
	setRelease(evidence, "newhttp", "1.2.0", deps("mid", "^1.0.0"))
	setRelease(evidence, "mid", "1.0.0", deps("deep", "^1.0.0"))
	setRelease(evidence, "deep", "1.0.0", deps())
	evidence.stops["deep"] = ProjectionTime
	withAges(graph, evidence, nil)
	rec := recommendationFor(t, evaluateProjection(graph, project, evidence, projectionPolicy()), runnerLoc)
	if wantTarget(t, rec, "2.0.0", ""); !slices.Equal(rec.Actions[0].UndatedDependencies, []string{"deep"}) {
		t.Fatalf("undated %q", rec.Actions[0].UndatedDependencies)
	}
}

// A range refresh names what the release it resolves to brings in, not what its target would.
func TestDependencyAgeRangeRefresh(t *testing.T) {
	graph, project, evidence := loadProjection(t, "drops-child")
	s := ageSearch(graph, project, evidence, projectionPolicy())
	s.projectionMemo = map[string]*Projection{runnerLoc + "\x00" + "1.1.0": {Undated: []string{"deep 1.0.0"}},
		runnerLoc + "\x00" + "3.0.0": {Undated: []string{"other 1.0.0"}}}
	for resolves, want := range map[string]string{"": "deep 1.0.0", "3.0.0": "other 1.0.0"} {
		item := Recommendation{Status: candidateFound, Actions: []RecommendationAction{{Action: rangeRefresh, Target: "1.1.0", ResolvesTo: resolves}}}
		if got := s.selectProjection(item, nil).Actions[0].UndatedDependencies; !slices.Equal(got, []string{want}) {
			t.Fatalf("resolves to %q: %q, want %q", resolves, got, want)
		}
	}
}

// Without the check, a too young version locked elsewhere is passed over as before.
func TestDependencyAgeUncheckedLockedCopy(t *testing.T) {
	for _, unchecked := range []bool{false, true} {
		graph, project, evidence := loadProjection(t, "drops-child")
		withAges(graph, evidence, map[string]string{"newhttp 1.2.0": youngDay})
		s := ageSearch(graph, project, evidence, projectionPolicy())
		s.graph.byName = maps.Clone(s.graph.byName)
		s.graph.nodes = maps.Clone(s.graph.nodes)
		s.graph.nodes["a/newhttp"] = Node{Location: "a/newhttp", Name: "newhttp", Version: "1.2.0", Public: true}
		s.graph.byName["newhttp"] = []string{"a/newhttp"}
		node := Node{Name: "newhttp", Version: "0.5.0", Public: true,
			ReleaseAge: &ReleaseAgePolicy{Minutes: 1440, AssessedAt: ageNow, NewUnchecked: unchecked}}
		want := map[bool]string{false: "1.2.0", true: "1.0.0"}[unchecked]
		if got, _, _ := s.projectionVersion(node, evidence.packages["newhttp"], []string{"^1.0.0"}); got != want {
			t.Fatalf("unchecked %v: %q, want %q", unchecked, got, want)
		}
	}
}
