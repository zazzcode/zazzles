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
			facts    selectors // what the digest gets, nil when the need was not read
		}{
			{"enough", nil, &freshness.CandidateRelease{Engines: need(registry.enough)}, independent, need(registry.enough)},
			{"newer", nil, &freshness.CandidateRelease{Engines: need(registry.newer)}, needsLine, need(registry.newer)},
			{"asks for nothing", nil, &freshness.CandidateRelease{Engines: selectors{}}, independent, selectors{}},
			{"not read", nil, &freshness.CandidateRelease{}, notKnown, nil},
			{"nothing saved", nil, nil, notKnown, nil},
			{"evidence goes first", &selectors{registry.selector: registry.newer}, &freshness.CandidateRelease{Engines: need(registry.enough)}, needsLine, need(registry.enough)},
			{"evidence asks for nothing", &selectors{}, &freshness.CandidateRelease{Engines: selectors{}}, independent, selectors{}},
			{"evidence of a need that was not read", new(selectors), &freshness.CandidateRelease{}, notKnown, nil},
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
				want := tc.want
				if !registry.linked {
					want = independent
				}
				// A new evaluation and the replay of its saved inputs give the same.
				for _, reevaluate := range []bool{true, false} {
					if got := link(bundle{Manifest: manifest{Projects: make([]projectRun, 1)}, candidates: &candidateEvidence{snapshot: snapshot, reevaluate: reevaluate}}); !sameLink(got, want) {
						t.Errorf("new evaluation %t: %+v, want %+v", reevaluate, got, want)
					}
				}
				// A plan that moves no runtime links nothing.
				still := project()
				still.Runtime.Evaluated = still.Runtime.Current
				bundle{Manifest: manifest{Projects: make([]projectRun, 1)}, candidates: &candidateEvidence{snapshot: snapshot}}.attachRuntime(0, model.Project{Dir: ".", Ecosystem: registry.ecosystem}, still)
				if got := still.Plan.Actions; len(got) != 1 || !sameLink(got[0], independent) {
					t.Errorf("without a move: %+v", got)
				}
			})
		}
	}
}

func sameLink(a, b facts.PlanAction) bool {
	return a.Basis == b.Basis && a.Prerequisite == b.Prerequisite && a.PrerequisiteReason == b.PrerequisiteReason
}

// The plan and the digest both take CandidateRelease.RuntimeNeed, whose cases are tested with the reasons.
func TestUnusableReleaseHasNoNeed(t *testing.T) {
	const key = "composer/repo.packagist.org/zz/kind"
	for reason, read := range map[string]bool{"": true, "platform_selector_unknown": false} {
		snapshot := freshness.CandidateSnapshot{Registries: map[string]freshness.CandidatePackage{
			key: {Releases: map[string]freshness.CandidateRelease{"1.3.0": {Engines: map[string]string{}, DependencyReason: reason}}}}}
		if got := candidateFacts(snapshot)[key].Releases["1.3.0"].Engines; (got != nil) != read {
			t.Errorf("%q: the digest gets %#v", reason, got)
		}
		s := &candidateEvidence{snapshot: snapshot}
		if got, held := s.savedNeed("composer", "zz/kind", "1.3.0"); !held || (got != nil) != read {
			t.Errorf("%q: the plan gets %#v, %t", reason, got, held)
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
		for ecosystem, name := range map[string]string{"npm": "zz-kind", "composer": "zz/kind"} {
			if _, held := s.savedNeed(ecosystem, name, "1.3.0"); held || len(s.snapshot.Packages)+len(s.snapshot.Registries) > 0 {
				t.Errorf("%s: held %t, saved %+v", name, held, s.snapshot)
			}
		}
	}
}

// A run that asked the saved inputs replays to its own bytes. The plan of a build that did not ask them
// differs, so its replay stops and says to run the audit again.
func TestPlanWithoutSavedNeedsIsRefused(t *testing.T) {
	out := queryTwoControllers(t)
	replayExact(t, testEnv(), out, filepath.Join(t.TempDir(), "replay"))
	companion := get(t, filepath.Join(out, companionName))
	var older map[string]any
	if err := json.Unmarshal(companion, &older); err != nil {
		t.Fatal(err)
	}
	linked := 0
	for _, a := range older["candidates"].([]any)[0].(map[string]any)["plan"].(map[string]any)["actions"].([]any) {
		if action := a.(map[string]any); action["action"] != "runtime-upgrade" && action["prerequisite"] == nil {
			action["basis"], action["prerequisite"], action["prerequisite_reason"] = "runtime", "runtime-upgrade", "release_requirement_unknown"
			linked++
		}
	}
	if linked == 0 {
		t.Fatal("no action of the plan is independent")
	}
	data, err := json.Marshal(older)
	if err != nil {
		t.Fatal(err)
	}
	// The findings name the digest of the plan, and the manifest those of both.
	run, found := filepath.Join(out, "raw", "run.json"), filepath.Join(out, "findings.json")
	findings := get(t, found)
	changed := bytes.ReplaceAll(findings, []byte(digest(companion)), []byte(digest(data)))
	manifest := bytes.ReplaceAll(get(t, run), []byte(digest(companion)), []byte(digest(data)))
	put(t, filepath.Join(out, companionName), data)
	put(t, found, changed)
	put(t, run, bytes.ReplaceAll(manifest, []byte(digest(findings)), []byte(digest(changed))))
	got := invoke(testEnv(), "ingest", "--raw", out, "--out", filepath.Join(t.TempDir(), "again"))
	if got.code == 0 || !strings.Contains(got.stderr, "remediation evidence does not match the audit inputs"+otherBuildHelp) {
		t.Errorf("exit %d, %s", got.code, got.stderr)
	}
}

// aliasTarget writes a project whose zq-wrap is an alias of zq-real, which has an advisory. The unrelated
// package zq-wrap is installed below zq-host.
func aliasTarget(t *testing.T, dir string) {
	t.Helper()
	declared := map[string]string{"zq-wrap": "npm:zq-real@1.0.0", "zq-host": "^1.0.0"}
	engines := map[string]string{"node": "18.0.0"}
	entry := func(name string, deps map[string]string) map[string]any {
		return map[string]any{"name": name, "version": "1.0.0", "dependencies": deps, "resolved": "https://registry.npmjs.org/" + name + "/-/" + name + "-1.0.0.tgz"}
	}
	vulnerabilities := map[string]any{}
	for name, location := range map[string]string{"zq-real": "node_modules/zq-wrap", "zq-leaf": "node_modules/zq-leaf"} {
		vulnerabilities[name] = map[string]any{"name": name, "isDirect": name == "zq-real", "severity": "high", "range": "<1.1.0",
			"nodes": []string{location}, "fixAvailable": true, "via": []any{map[string]any{"source": 300 + len(vulnerabilities), "name": name,
				"title": "Fixture advisory " + name, "url": "https://github.com/advisories/GHSA-zq00-0000-" + strings.Replace(name, "zq-", "", 1), "severity": "high", "range": "<1.1.0"}}}
	}
	for file, content := range map[string]any{
		"package.json": map[string]any{"name": "zq-aliased", "version": "1.0.0", "dependencies": declared, "engines": engines},
		"package-lock.json": map[string]any{"name": "zq-aliased", "version": "1.0.0", "lockfileVersion": 3, "packages": map[string]any{
			"":                     map[string]any{"name": "zq-aliased", "version": "1.0.0", "dependencies": declared, "engines": engines},
			"node_modules/zq-wrap": entry("zq-real", nil),
			"node_modules/zq-leaf": entry("zq-leaf", nil),
			"node_modules/zq-host": entry("zq-host", map[string]string{"zq-wrap": "^1.0.0"}),
			"node_modules/zq-host/node_modules/zq-wrap": entry("zq-wrap", map[string]string{"zq-leaf": "1.0.0"}),
		}},
		"all.json": map[string]any{"auditReportVersion": 2, "vulnerabilities": vulnerabilities,
			"metadata": map[string]any{"vulnerabilities": map[string]int{"high": len(vulnerabilities), "total": len(vulnerabilities)}}},
	} {
		data, err := json.Marshal(content)
		if err != nil {
			t.Fatal(err)
		}
		put(t, filepath.Join(dir, file), data)
	}
	put(t, filepath.Join(dir, "prod.json"), get(t, filepath.Join(dir, "all.json")))
}

// aliasRegistry answers for the packages of aliasTarget, and else as queryRegistry does. Only zq-real 1.1.0
// needs a newer Node.js. Each release of zq-wrap and zq-leaf asks for nothing.
func aliasRegistry(req *http.Request) (*http.Response, error) {
	name := strings.TrimPrefix(req.URL.Path, "/")
	if !slices.Contains([]string{"zq-real", "zq-wrap", "zq-leaf", "zq-host"}, name) {
		return queryRegistry(req)
	}
	releases := map[string]any{}
	for _, version := range []string{"1.0.0", "1.1.0"} {
		release := map[string]any{"name": name, "version": version, "dist": map[string]string{"tarball": "https://registry.npmjs.org/" + name + "/-/" + name + "-" + version + ".tgz"}}
		switch {
		case name == "zq-real" && version == "1.1.0":
			release["engines"] = map[string]string{"node": ">=24"}
		case name == "zq-wrap":
			release["dependencies"] = map[string]string{"zq-leaf": map[string]string{"1.0.0": "1.0.0", "1.1.0": "^1.1.0"}[version]}
		case name == "zq-host":
			release["dependencies"] = map[string]string{"zq-wrap": "^1.0.0"}
		}
		releases[version] = release
	}
	data, _ := json.Marshal(map[string]any{"name": name, "versions": releases})
	return releaseReply(data)
}

func aliasRun(t *testing.T, target string) (out string, env Env) {
	t.Helper()
	env = testEnv()
	env.advisoryTransport, env.packageTransport = adviceTransport(noAdvisoryLookup), adviceTransport(aliasRegistry)
	out = filepath.Join(t.TempDir(), "out")
	expect(t, 0, env, "run", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts", "--min-release-age=0", "--no-cache")
	return out, env
}

// The need of an alias is that of the package it installs, not of the package that has its name.
func TestAliasNeedInARun(t *testing.T) {
	fakeTools(t, "npm")
	target := filepath.Join(t.TempDir(), "target")
	aliasTarget(t, target)
	out, _ := aliasRun(t, target)
	seen := map[string]string{}
	for line := range strings.Lines(string(get(t, filepath.Join(out, dependenciesName)))) {
		var record struct {
			ID     string
			Target *struct {
				Status string `json:"runtime_status"`
			}
			Package *struct {
				Releases []struct {
					Status string `json:"runtime_status"`
				}
			}
		}
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			t.Fatal(err)
		}
		if record.Target != nil {
			seen[record.ID] = record.Target.Status
		} else if record.Package != nil && len(record.Package.Releases) == 1 {
			seen[record.ID] = record.Package.Releases[0].Status
		}
	}
	if seen["dep:package.json:zq-wrap"] != "needs_recommended" || seen["pkg:.:parent:zq-wrap"] != "met_by_current" {
		t.Errorf("the needs are %v", seen)
	}
}

// Each project of a run asks for its own registry answers, and the run replays to its own bytes. Enriching
// without remediation facts drops those answers. The run then stays readable, and a later assessment asks again.
func TestSavedNeedsOfTwoProjects(t *testing.T) {
	single := filepath.Join(filepath.Dir(queryTwoControllers(t)), "target")
	target := filepath.Join(t.TempDir(), "target")
	aliasTarget(t, filepath.Join(target, "a"))
	for _, file := range []string{"package.json", "package-lock.json", "index.js", "all.json", "prod.json"} {
		put(t, filepath.Join(target, "b", file), get(t, filepath.Join(single, file)))
	}
	out, env := aliasRun(t, target)
	// links gives the independent and the linked package actions of each project.
	links := func() (counts [][2]int) {
		var companion struct{ Candidates []facts.ProjectCandidates }
		if err := json.Unmarshal(get(t, filepath.Join(out, companionName)), &companion); err != nil {
			t.Fatal(err)
		}
		for _, c := range companion.Candidates {
			var count [2]int
			for _, a := range c.Plan.Actions {
				switch {
				case a.Action == "runtime-upgrade":
				case a.Prerequisite == "":
					count[0]++
				default:
					count[1]++
				}
			}
			counts = append(counts, count)
		}
		return counts
	}
	readable := func(inputs bool) {
		t.Helper()
		if m := runManifest(t, out); (m.CandidateInputs != nil) != inputs {
			t.Errorf("the saved inputs are %+v", m.CandidateInputs)
		}
		if got := invoke(testEnv(), "query", "validate", "--bundle", out); got.code != 0 {
			t.Errorf("validate: exit %d, %s%s", got.code, got.stdout, got.stderr)
		}
		replay := filepath.Join(t.TempDir(), "replay")
		expect(t, 0, testEnv(), "ingest", "--raw", out, "--out", replay)
		if !bytes.Equal(get(t, filepath.Join(replay, companionName)), get(t, filepath.Join(out, companionName))) {
			t.Error("the replay gives another " + companionName)
		}
		if len(get(t, filepath.Join(out, "remediation-plan.json"))) == 0 {
			t.Error("the run has no plan")
		}
	}
	readable(true)
	want := links()
	if len(want) != 2 || want[0][1] != 1 || want[1][0] == 0 || want[1][1] != 0 {
		t.Errorf("independent and linked actions: %v", want)
	}
	env.packageTransport = failingTransport(t)
	for range 2 {
		if got := invoke(env, "enrich", "--out", out, "--offline"); got.code != 0 || strings.Contains(got.stderr, "not written") {
			t.Fatalf("enrich: exit %d, %s", got.code, got.stderr)
		}
		readable(false)
	}
	env.packageTransport = adviceTransport(aliasRegistry)
	expect(t, 0, env, "enrich", "--out", out, "--sources", "osv", "--remediation-facts", "--min-release-age=0", "--no-cache")
	readable(true)
	if got := links(); !slices.Equal(got, want) {
		t.Errorf("assessed again: %v, before %v", got, want)
	}
}
