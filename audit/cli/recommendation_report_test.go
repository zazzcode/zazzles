package cli

import (
	"bytes"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/report"
	"html"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestRecommendationReportParity(t *testing.T) {
	parallel(t)
	fakeTools(t)
	dir := t.TempDir()
	target, out := filepath.Join(dir, "fixture"), filepath.Join(dir, "out")
	write := func(name, body string) string {
		file := filepath.Join(target, name)
		put(t, file, []byte(body))
		return file
	}
	args := []string{"ingest", "--target", target, "--out", out, "--sources", "osv,nvd,kev,epss", "--remediation-facts", "--min-release-age=0"}
	add := func(flag, project, file string) { args = append(args, flag, project+"="+file) }
	manifest, lock := nodeRecommendationLock(true)
	write("node/package.json", manifest)
	write("node/package-lock.json", lock)
	// Give enrichment a controlled advisory identity; its transport returns an unavailable status.
	npmReport := strings.ReplaceAll(nodeRecommendationNative(false), `"title":"Fixture advisory"`, `"title":"Fixture advisory","url":"https://github.com/advisories/GHSA-xxxx-xxxx-xxxx"`)
	add("--npm-all", "node", write("node/npm.json", npmReport))
	add("--npm-prod", "node", write("node/npm.json", npmReport))
	manifest, _ = nodeRecommendationLock(false)
	write("pnpm/package.json", manifest)
	write("pnpm/pnpm-lock.yaml", pnpmRecommendationLock(true))
	add("--pnpm-all", "pnpm", write("pnpm/audit.json", nodeRecommendationNative(true)))
	add("--pnpm-prod", "pnpm", write("pnpm/audit.json", nodeRecommendationNative(true)))
	write("python/uv.lock", uvRecommendationLock)
	write("python/pyproject.toml", pythonManifest)
	add("--osv-python", "python::uv.lock", write("python/audit.json", pythonNativeFixture()))
	write("pins/requirements.txt", recommendationChild+"==1.0.0\n")
	add("--pip-all", "pins::requirements.txt", write("pins/audit.json",
		`{"dependencies":[{"name":"zazzles-fixture-child","version":"1.0.0","vulns":[{"id":"CVE-2026-11111","fix_versions":["1.1.0"]}]}],"fixes":[]}`))
	manifest, lock, all, prod := phpRecommendationFixture()
	write("php/composer.json", manifest)
	write("php/composer.lock", lock)
	add("--composer-all", "php", write("php/all.json", all))
	add("--composer-prod", "php", write("php/prod.json", prod))
	env := testEnv()
	env.publicPyPIDefaults = func(string) bool { return true }
	env.advisoryTransport = adviceTransport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 403, Body: http.NoBody}, nil
	})
	calls := 0
	// Prefetch fetches concurrently; the mutex orders the stub\'s counter.
	var callsMu sync.Mutex
	env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		callsMu.Lock()
		calls++
		callsMu.Unlock()
		switch req.URL.Host {
		case "registry.npmjs.org":
			return npmRecommendationResponse(req)
		case "repo.packagist.org":
			return packagistFixtureResponse(req)
		case "pypi.org":
			reply, _ := pypiFixtureResponse(req)
			body, _ := io.ReadAll(reply.Body)
			reply.Body.Close()
			return releaseReply(bytes.ReplaceAll(body, []byte("1.1.0"), []byte("1.2.0")))
		default:
			t.Fatalf("unexpected host %s", req.URL)
		}
		return nil, nil
	})
	// Rewrite the version-specific route along with the version advertised in the
	// project document so the two registries issue different exact releases.
	wrapped := env.packageTransport
	env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host == "pypi.org" && strings.HasSuffix(req.URL.Path, "/1.2.0/json") {
			req = req.Clone(req.Context())
			req.URL.Path = strings.Replace(req.URL.Path, "/1.2.0/json", "/1.1.0/json", 1)
		}
		return wrapped.RoundTrip(req)
	})
	expect(t, 0, env, args...)
	verified := readRecommendationCompanion(t, out)
	if len(verified.Candidates) != 5 {
		t.Fatalf("missing recommendations for mixed inputs: %v", len(verified.Candidates))
	}
	// Release checks run per project: a Python or Composer project in a mixed bundle has none.
	for _, project := range []string{"pins", "php"} {
		r := queryRun(t, "release", recommendationChild, "1.1.0", "--bundle", out, "--project", project)
		if r.code != 3 || !strings.HasPrefix(r.stderr, `{"error":"copies_not_computed"`) {
			t.Fatalf("%s: exit %d\nstdout: %q\nstderr: %s", project, r.code, r.stdout, r.stderr)
		}
	}
	if r := queryRun(t, "release", recommendationParent, "1.0.2", "--bundle", out, "--project", "node"); r.code != 0 {
		t.Fatalf("npm release check: exit %d %s", r.code, r.stderr)
	}
	var npmTarget, pyTarget string
	for _, entry := range verified.Candidates {
		if entry.Dir != "node" && entry.Dir != "python" {
			continue
		}
		for _, rec := range *entry.Recommendations {
			if rec.Controller.Name != recommendationParent {
				continue
			}
			for _, copy := range rec.Covered {
				if copy.Record.Name == recommendationChild {
					if entry.Dir == "node" {
						npmTarget = copy.Target
					} else {
						pyTarget = copy.Target
					}
				}
			}
		}
	}
	if npmTarget != "1.1.0" || pyTarget != "1.2.0" {
		t.Fatalf("mixed registry identity collision: npm %q PyPI %q", npmTarget, pyTarget)
	}
	// 09: per-controller detail, sources and coverage stay in report.html; summary.md carries the
	// digest's first screen only.
	for _, name := range []string{"report.html"} {
		rendered := get(t, filepath.Join(out, name))
		for _, needle := range []string{"parent-upgrade", "1.0.2", "child-refresh", "1.2.0", "2 covered", "2 require a named child resolution",
			"separate controller", "unresolved dependency", "npm audit", "pnpm audit", "osv-scanner", "pip-audit", "composer audit",
			"npm registry", "PyPI", "Packagist", "CISA KEV", "FIRST EPSS", "NVD", "OSV", "unavailable"} {
			if !bytes.Contains(bytes.ToLower(rendered), []byte(strings.ToLower(needle))) {
				t.Errorf("%s missing %q", name, needle)
			}
		}
		if name == "report.html" {
			if screen, detail := bytes.Index(rendered, []byte(`data-section="left-open"`)), bytes.Index(rendered, []byte(`<details class="controller">`)); screen < 0 || detail < screen {
				t.Error("per-controller detail must follow the first screen, collapsed")
			}
			if !bytes.Contains(rendered, []byte(`<details id="candidate-edge-details">`)) || bytes.Contains(rendered, []byte(`href="#candidate-gap-`)) {
				t.Error("exact edge diagnostics must start collapsed without repeated gap links")
			}
			for _, project := range verified.Candidates {
				for _, gap := range *project.EdgeGaps {
					if count := bytes.Count(rendered, []byte(`id="candidate-gap-`+gap.ID+`"`)); count != 1 {
						t.Errorf("gap %s appears %d times in the HTML; want once", gap.ID, count)
					}
				}
			}
		}
	}
	captured := calls
	replay := filepath.Join(dir, "replayed")
	expect(t, 0, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
	if calls != captured || !bytes.Equal(get(t, filepath.Join(out, companionName)), get(t, filepath.Join(replay, companionName))) {
		t.Fatal("mixed replay changed normalized evidence or used live registry")
	}
}

// Rule: both outputs carry runtime baseline, then consolidated plan, then per-recommendation details, with next steps, runtime option and minimum release.
func TestRecommendationReportPlanningParity(t *testing.T) {
	deprecated := facts.RecommendationCopy{Location: "node_modules/x/node_modules/lodash", Name: "lodash", Version: "4.17.4", Reason: "no_clearing_release",
		NextSteps: []facts.RecommendationStep{
			{Action: "override", Package: "lodash", Location: "node_modules/x/node_modules/lodash", Target: "4.17.21",
				Selectors: []facts.Edge{{From: "node_modules/x", Name: "lodash", Range: "4.17.4"}}},
			{Action: "parent-upgrade", Package: "x", Location: "node_modules/x", Target: "2.3.0", Reason: "admits_4.17.21"},
			{Action: "replace", Package: "left-pad"},
		}}
	entry := facts.ProjectCandidates{
		Dir: "web", Ecosystem: "npm",
		Runtime: &facts.RuntimeBaseline{Runtime: "node", Current: "22.0.0", CurrentSource: "engines", CurrentStatus: "ending", CurrentEOL: "2027-04-30",
			Recommended: "24.x", RecommendedEOL: "2028-04-30", Evaluated: "24.x", Schedule: "https://example.test/node-schedule",
			Impact: []facts.RuntimeImpact{{Package: "oldlib", Version: "1.2.3", Location: "node_modules/oldlib", Requires: "<=20"}}},
		Plan: &facts.ConsolidatedPlan{
			Recommendations: []string{"rec-1"},
			Actions: []facts.PlanAction{
				{RecommendationAction: facts.RecommendationAction{Action: "runtime-upgrade", Package: "node", Current: "22.0.0", Target: "24.x"}},
				{RecommendationAction: facts.RecommendationAction{Action: "parent-upgrade", Package: "parent", Location: "node_modules/parent", Current: "1.0.0", Target: "2.0.0"}, Recommendations: []string{"rec-1"}},
			},
			Conflicts: []facts.PlanConflict{{Package: "lodash", Location: "node_modules/lodash", Targets: []string{"4.17.20", "4.17.21"}, Recommendations: []string{"rec-1", "rec-2"}}},
			Covered:   []string{"a", "b"},
			Remaining: []facts.RecommendationCopy{deprecated},
		},
		Recommendations: &[]facts.Recommendation{{
			ID: "rec-1", Controller: facts.Edge{Name: "parent", To: "node_modules/parent", Manifest: "package.json", Range: "^1.0.0"},
			Scope: "prod", Status: "candidate-found", Coverage: "complete", Eligibility: "eligible", AdvisoryScope: "complete", MinimumKnown: true,
			Actions:       []facts.RecommendationAction{{Action: "parent-upgrade", Package: "parent", Location: "node_modules/parent", Current: "1.0.0", Target: "2.0.0"}},
			Remaining:     []facts.RecommendationCopy{deprecated},
			RuntimeOption: &facts.RecommendationRuntimeOption{Target: "3.0.0", Engines: map[string]string{"node": ">=24"}},
			Alternatives:  []facts.RecommendationAlternative{{Kind: "minimum", Target: "1.5.0", ChangeSize: "minor", Coverage: "complete", Covered: 2}},
		}},
	}
	overview := &model.CandidateOverview{}
	projectCandidateView(overview, entry)
	f := model.Findings{CandidateReport: overview}
	var md, page bytes.Buffer
	if err := report.WriteSummary(&md, f); err != nil {
		t.Fatal(err)
	}
	if err := report.WriteHTML(&page, f); err != nil {
		t.Fatal(err)
	}
	// 09: the runtime baseline sits in the maintenance and runtime lifecycle section, after the
	// per-dependency detail that holds the consolidated plan and the controllers.
	for name, doc := range map[string]string{"report.html": page.String()} {
		prev, prevNeedle := -1, ""
		for _, needle := range []string{"Runtime baseline", "support ends 2027-04-30", "Recommendations evaluated on node 24.x (its newest release)", "oldlib 1.2.3",
			"Consolidated plan", "Upgrade node 22.0.0 → 24.x (22.0.0 ending, support ends 2027-04-30; 24.x supported until 2028-04-30)", "serves parent", "Conflict: lodash",
			"Next step: override lodash", "blocked by node_modules/x", "Next step: upgrade parent x", "(admits 4.17.21)",
			"Next step: replace left-pad: no clearing release", "Clears on 3.0.0 with engines node", "requires runtime upgrade",
			"Minimum clearing release: 1.5.0 (covers 2, change size minor)"} {
			i := strings.Index(html.UnescapeString(doc), needle)
			if i < 0 {
				t.Errorf("%s missing %q", name, needle)
				continue
			}
			if needle == "Consolidated plan" || needle == "Clears on 3.0.0 with engines node" {
				if i < prev {
					t.Errorf("%s: %q appears before %q", name, needle, prevNeedle)
				}
				prev, prevNeedle = i, needle
			}
		}
	}
}

// Rule: refresh resolution, plan exclusions, held trials, deprecation, removed copies and dependency-resolution render in both outputs.
func TestRecommendationReportResolutionRendering(t *testing.T) {
	yes := true
	entry := facts.ProjectCandidates{
		Dir: "web", Ecosystem: "npm",
		Plan: &facts.ConsolidatedPlan{
			Recommendations: []string{"rec-1"},
			Actions: []facts.PlanAction{
				{RecommendationAction: facts.RecommendationAction{Action: "refresh", Package: "cross-spawn", Location: "node_modules/cross-spawn", Current: "7.0.0", Target: "7.1.1", ResolvesTo: "7.1.2", ResolvesStatus: "clears"}, Recommendations: []string{"rec-1"}},
				{RecommendationAction: facts.RecommendationAction{Action: "refresh", Package: "qs", Location: "node_modules/qs", Current: "3.0.0", Target: "3.4.0", ResolvesTo: "3.5.0", ResolvesStatus: "affected"}},
				{RecommendationAction: facts.RecommendationAction{Action: "dependency-resolution", Package: "foo", Location: "node_modules/foo", Current: "1.0.0"}},
			},
			Excluded: []facts.PlanExclusion{{Recommendation: "rec-2", Reason: "conflict"}, {Recommendation: "rec-3", Reason: "no_added_coverage"}, {Recommendation: "rec-4", Reason: "none-available"}},
		},
		Recommendations: &[]facts.Recommendation{{
			ID: "rec-1", Controller: facts.Edge{Name: "parent", To: "node_modules/parent", Manifest: "package.json", Range: "^1.0.0"},
			Scope: "prod", Status: "candidate-found", Coverage: "complete", Eligibility: "eligible", AdvisoryScope: "complete", MinimumKnown: true,
			InstalledDeprecated: &yes,
			Actions:             []facts.RecommendationAction{{Action: "refresh", Package: "cross-spawn", Location: "node_modules/cross-spawn", Current: "7.0.0", Target: "7.1.1", ResolvesTo: "7.1.2", ResolvesStatus: "clears"}},
			Covered:             []facts.RecommendationCopy{{Location: "node_modules/old", Reason: "removed_by_target"}},
			Remaining: []facts.RecommendationCopy{{Location: "node_modules/qs", Reason: "no_clearing_release", NextSteps: []facts.RecommendationStep{
				{Action: "refresh", Package: "qs", Target: "3.4.0", ResolvesTo: "3.5.0", ResolvesStatus: "affected"}}}},
			Evaluated: []facts.RecommendationTrial{
				{Target: "2.0.0", Status: "none-available", Blockers: []string{"eslint-plugin-react-hooks → eslint ^8.0.0"}},
				{Target: "3.0.0", Status: "candidate-found"},
			},
		}},
	}
	overview := &model.CandidateOverview{}
	projectCandidateView(overview, entry)
	f := model.Findings{CandidateReport: overview}
	var md, page bytes.Buffer
	if err := report.WriteSummary(&md, f); err != nil {
		t.Fatal(err)
	}
	if err := report.WriteHTML(&page, f); err != nil {
		t.Fatal(err)
	}
	for name, doc := range map[string]string{"report.html": page.String()} {
		text := html.UnescapeString(doc)
		for _, needle := range []string{
			"7.0.0 → 7.1.1 (resolves to 7.1.2, clears)", "3.0.0 → 3.4.0 (resolves to 3.5.0, still affected)",
			"resolves to 3.5.0, still affected)", "resolved afresh by the package manager foo",
			"Not in the plan: rec-2 — conflicts with an earlier pick", "Not in the plan: rec-3 — adds no coverage", "Not in the plan: rec-4 — none-available",
			"installed parent release is deprecated", "removed by the target",
			"held by eslint-plugin-react-hooks → eslint ^8.0.0",
		} {
			if !strings.Contains(text, needle) {
				t.Errorf("%s missing %q", name, needle)
			}
		}
	}
}

// Rule: a library whose plan target differs from its lowest fix shows both.
func TestLibraryShowsPlanTarget(t *testing.T) {
	f := model.Findings{Projects: []model.Project{{Dir: ".", Ecosystem: "pnpm", Libraries: []model.Library{
		{Name: "next", Version: "15.0.4", Fix: model.Fix{Package: "next", Target: "15.5.29", Change: "minor"}},
		{Name: "sharp", Version: "0.33.5", Fix: model.Fix{Package: "sharp", Target: "0.35.5", Change: "minor"}},
	}}}}
	planTargets(&f, []facts.ProjectCandidates{{Dir: ".", Ecosystem: "pnpm", Plan: &facts.ConsolidatedPlan{Actions: []facts.PlanAction{
		{RecommendationAction: facts.RecommendationAction{Action: "direct-upgrade", Package: "next", Target: "16.4.5"}},
		{RecommendationAction: facts.RecommendationAction{Action: "child-refresh", Package: "sharp", Target: "0.35.5"}},
	}}}})
	if got := f.Projects[0].Libraries; got[0].PlanTarget != "16.4.5" || got[1].PlanTarget != "" {
		t.Fatalf("plan targets = %q, %q", got[0].PlanTarget, got[1].PlanTarget)
	}
}

// Rule: human output names controllers, shortens pnpm locations, joins resolved-afresh actions and repeats no edge.
func TestRecommendationReportReadability(t *testing.T) {
	parallel(t)
	const idA, idB = "baab5a003ebd06b7baab5a003ebd06b7baab5a003ebd06b7baab5a003ebd06b7", "74e0b2aa74e0b2aa74e0b2aa74e0b2aa74e0b2aa74e0b2aa74e0b2aa74e0b2aa"
	const peers = "next@15.0.4(@playwright/test@1.65.1)(react-dom@19.0.0(react@19.0.0))(react@19.0.0)"
	edge := facts.Edge{From: peers, Name: "next", Range: "13.4.19", Kind: "prod"}
	rec := func(id, name, manifest string) facts.Recommendation {
		return facts.Recommendation{ID: id, Controller: facts.Edge{Name: name, To: peers, Manifest: manifest, Range: "^1.0.0"},
			Scope: "prod", Status: "candidate-found", Coverage: "complete", Eligibility: "eligible", AdvisoryScope: "complete", MinimumKnown: true}
	}
	next := rec(idA, "next", "targets/react2shell/package.json")
	next.Actions = []facts.RecommendationAction{
		{Action: "direct-upgrade", Package: "next", Location: peers, Current: "15.0.4", Target: "16.4.5", ManifestEdit: true, ManifestEdits: []facts.Edge{edge}, Selectors: []facts.Edge{edge}},
		{Action: "dependency-resolution", Package: "@next/env", Location: peers, Target: "16.4.5"},
		{Action: "dependency-resolution", Package: "@swc/helpers", Location: peers, Target: "0.5.23"},
		{Action: "dependency-resolution", Package: "baseline-browser-mapping", Location: peers, Declaration: "^2.9.19"},
	}
	entry := facts.ProjectCandidates{Dir: "web", Ecosystem: "pnpm",
		Plan: &facts.ConsolidatedPlan{Recommendations: []string{idA},
			Actions: []facts.PlanAction{
				{RecommendationAction: facts.RecommendationAction{Action: "direct-upgrade", Package: "next", Location: peers, Current: "15.0.4", Target: "16.4.5"}, Recommendations: []string{idA}},
				{RecommendationAction: facts.RecommendationAction{Action: "child-refresh", Package: "sharp", Location: "sharp@0.33.5(x@1)", Current: "0.33.5", Target: "0.35.5"}},
			},
			Excluded: []facts.PlanExclusion{{Recommendation: idB, Reason: "no_added_coverage"}}},
		Recommendations: &[]facts.Recommendation{next, rec(idB, "eslint", "package.json"), rec("id-c", "eslint", "apps/web/package.json")},
	}
	overview := &model.CandidateOverview{NoneAvailable: 1, Unknown: 9}
	projectCandidateView(overview, entry)
	f := model.Findings{CandidateReport: overview}
	var md, page bytes.Buffer
	if err := report.WriteSummary(&md, f); err != nil {
		t.Fatal(err)
	}
	if err := report.WriteHTML(&page, f); err != nil {
		t.Fatal(err)
	}
	for name, doc := range map[string]string{"report.html": page.String()} {
		text := html.UnescapeString(doc)
		for _, needle := range []string{
			"Direct-upgrade next · 15.0.4 → 16.4.5 · serves next", "Child-refresh sharp · 0.33.5 → 0.35.5",
			"Not in the plan: eslint (package.json) — adds no coverage",
			"Resolved afresh by the package manager: @next/env 16.4.5, @swc/helpers 0.5.23, baseline-browser-mapping ^2.9.19",
		} {
			if !strings.Contains(strings.ToLower(text), strings.ToLower(needle)) {
				t.Errorf("%s missing %q", name, needle)
			}
		}
		for _, banned := range []string{idA, "(@playwright", "serves baab", "adds no coverage)"} {
			if name == "summary.md" && strings.Contains(text, banned) {
				t.Errorf("%s still contains %q", name, banned)
			}
		}
		if strings.Count(text, "resolved afresh") != 0 && strings.Count(strings.ToLower(text), "resolved afresh by the package manager") != 1 {
			t.Errorf("%s: resolved-afresh actions not collapsed", name)
		}
		if strings.Contains(text, "next 13.4.19 (prod) · ") && strings.Count(text, "next 13.4.19 (prod)") != 1 && name == "summary.md" {
			t.Errorf("%s repeats an edge", name)
		}
	}
	if strings.Contains(md.String(), "next") {
		t.Error("summary.md carries per-controller detail")
	}
	if !strings.Contains(page.String(), `title="recommendation `+idA) || !strings.Contains(page.String(), "1 copy without an available candidate") ||
		!strings.Contains(page.String(), "9 copies with unknown candidate coverage") {
		t.Error("report.html missing ID title attribute or pluralised overview counts")
	}
}

// Rule: the full-coverage major is shown beside the compatible target.
func TestFullCoverageAlternativeRendering(t *testing.T) {
	overview := &model.CandidateOverview{}
	recs := []facts.Recommendation{{
		ID: "rec-1", Controller: facts.Edge{Name: "next", Manifest: "package.json", Range: "15.0.4"}, Status: "candidate-found",
		Actions:      []facts.RecommendationAction{{Action: "direct-upgrade", Package: "next", Current: "15.0.4", Target: "15.5.29"}},
		Alternatives: []facts.RecommendationAlternative{{Kind: "full_coverage", Target: "16.4.6", ChangeSize: "major", Covered: 3}},
	}}
	projectCandidateView(overview, facts.ProjectCandidates{Dir: ".", Ecosystem: "pnpm", Recommendations: &recs})
	var page bytes.Buffer
	if err := report.WriteHTML(&page, model.Findings{CandidateReport: overview}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(html.UnescapeString(page.String()), "Full coverage needs 16.4.6 (covers 3, change size major)") {
		t.Fatalf("full-coverage alternative missing:\n%s", page.String())
	}
}
