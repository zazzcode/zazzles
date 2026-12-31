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
	// The sources and the gaps of the lockfiles are in the report. What the recommendations say is not.
	rendered := reportDoc(t, out)
	expectOnlyFindings(t, rendered)
	for _, needle := range []string{"unresolved dependency", "npm audit", "pnpm audit", "osv-scanner", "pip-audit", "composer audit",
		"npm registry", "PyPI", "Packagist", "CISA KEV", "FIRST EPSS", "NVD", "OSV", "unavailable"} {
		if !strings.Contains(strings.ToLower(rendered), strings.ToLower(needle)) {
			t.Errorf("report.html missing %q", needle)
		}
	}
	for _, advice := range []string{"parent-upgrade", "child-refresh", "require a named child resolution", "separate controller"} {
		if strings.Contains(strings.ToLower(rendered), advice) {
			t.Errorf("report.html has %q", advice)
		}
	}
	if !strings.Contains(rendered, `<details id="candidate-edge-details">`) || strings.Contains(rendered, `href="#candidate-gap-`) {
		t.Error("exact edge diagnostics must start collapsed without repeated gap links")
	}
	for _, project := range verified.Candidates {
		for _, gap := range *project.EdgeGaps {
			if count := strings.Count(rendered, `id="candidate-gap-`+gap.ID+`"`); count != 1 {
				t.Errorf("gap %s appears %d times in the HTML; want once", gap.ID, count)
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

// Rule: of the saved recommendations the report has the state of today's runtime, and nothing that a change would do.
func TestReportLeavesOutTheRecommendations(t *testing.T) {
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
	var page bytes.Buffer
	if err := report.WriteHTML(&page, f); err != nil {
		t.Fatal(err)
	}
	expectOnlyFindings(t, page.String())
	doc := html.UnescapeString(page.String())
	for _, fact := range []string{"Runtime baseline", "Current runtime: node 22.0.0", "support ends 2027-04-30", "https://example.test/node-schedule"} {
		if !strings.Contains(doc, fact) {
			t.Errorf("report.html missing %q", fact)
		}
	}
	for _, advice := range []string{"24.x", "oldlib", "serves parent", "Conflict: lodash", "4.17.21", "blocked by", "Next step", "left-pad", "3.0.0", "requires runtime upgrade", "1.5.0"} {
		if strings.Contains(doc, advice) {
			t.Errorf("report.html has %q", advice)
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
