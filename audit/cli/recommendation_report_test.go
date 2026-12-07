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
	"testing"
)

func TestRecommendationReportParity(t *testing.T) {
	fakeTools(t)
	dir := t.TempDir()
	target, out := filepath.Join(dir, "fixture"), filepath.Join(dir, "out")
	write := func(name, body string) string {
		file := filepath.Join(target, name)
		put(t, file, []byte(body))
		return file
	}
	args := []string{"ingest", "--target", target, "--out", out, "--sources", "osv,nvd,kev,epss", "--remediation-facts"}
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
	env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		calls++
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
	for _, name := range []string{"report.html", "summary.md"} {
		rendered := get(t, filepath.Join(out, name))
		for _, needle := range []string{"parent-upgrade", "1.0.2", "child-refresh", "1.2.0", "2 covered", "2 require a named child resolution",
			"separate controller", "unresolved dependency", "npm audit", "pnpm audit", "osv-scanner", "pip-audit", "composer audit",
			"npm registry", "PyPI", "Packagist", "CISA KEV", "FIRST EPSS", "NVD", "OSV", "unavailable"} {
			if !bytes.Contains(bytes.ToLower(rendered), []byte(strings.ToLower(needle))) {
				t.Errorf("%s missing %q", name, needle)
			}
		}
		if name == "report.html" {
			if findings, guidance := bytes.Index(rendered, []byte("<h2>Scope and limits</h2>")), bytes.Index(rendered, []byte(`id="remediation-candidates"`)); findings < 0 || guidance < findings {
				t.Error("remediation guidance must follow the findings and scope")
			}
			for _, column := range []string{"Declaration and scope", "Action or blocker", "Copies to verify"} {
				if !bytes.Contains(rendered, []byte(`<th scope="col">`+column+`</th>`)) {
					t.Errorf("remediation table missing %q column", column)
				}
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
		} else if findings, guidance := bytes.Index(rendered, []byte("## Project status")), bytes.Index(rendered, []byte("## Remediation candidates")); findings < 0 || guidance < findings {
			t.Error("summary remediation guidance must follow the findings")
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
	for name, doc := range map[string]string{"summary.md": md.String(), "report.html": page.String()} {
		prev, prevNeedle := -1, ""
		for _, needle := range []string{"Runtime baseline", "support ends 2027-04-30", "Recommendations evaluated on node 24.x (its newest release)", "oldlib 1.2.3",
			"Consolidated plan", "Upgrade node 22.0.0 → 24.x (22.0.0 ending, support ends 2027-04-30; 24.x supported until 2028-04-30)", "serves rec-1", "Conflict: lodash",
			"Next step: override lodash", "blocked by node_modules/x", "Next step: upgrade parent x", "(admits 4.17.21)",
			"Next step: replace left-pad: no clearing release", "Clears on 3.0.0 with engines node", "requires runtime upgrade",
			"Minimum clearing release: 1.5.0 (covers 2, change size minor)"} {
			i := strings.Index(html.UnescapeString(doc), needle)
			if i < 0 {
				t.Errorf("%s missing %q", name, needle)
				continue
			}
			if needle == "Runtime baseline" || needle == "Consolidated plan" || needle == "Clears on 3.0.0 with engines node" {
				if i < prev {
					t.Errorf("%s: %q appears before %q", name, needle, prevNeedle)
				}
				prev, prevNeedle = i, needle
			}
		}
	}
}
