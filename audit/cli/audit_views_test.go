package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/report"
)

// savedViews holds the saved results of four samples from 2026-12-22. The tests of the views read them, so a new
// audit of the published samples changes no expectation here. TestAuditPlanningGallery checks the published pages.
const savedViews = "../testdata/views"

func auditSample(t *testing.T) string {
	t.Helper()
	out := t.TempDir()
	for _, name := range []string{"findings.json", companionName} {
		data := get(t, filepath.Join(savedViews, "juice-shop", name))
		if err := os.WriteFile(filepath.Join(out, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	return out
}

func TestAuditReportCountingUnits(t *testing.T) {
	parallel(t)
	out := auditSample(t)
	f := findings(t, out)
	companion := reportCompanion(out, f)
	if companion == nil {
		t.Fatal("unverified fixture")
	}
	result := depdigest.Build(bundle{}.digestInputWithoutTrials(f, companion))
	var rows, changes, clears int
	for _, r := range result.Records {
		if r.Order != nil {
			rows++
			if r.Clears.Copies > 0 {
				changes++
				clears += r.Clears.Copies
			}
		}
	}
	t.Logf("rows %d changes %d clears %d copies %d %s", rows, changes, clears, len(result.Copies), result.Unbalanced)
	if len(result.Copies) != 69 || rows != 62 || changes != 12 || clears != 62 {
		t.Error("saved totals differ")
	}
	doc := fixtureHTML(t)
	for _, test := range []struct {
		key string
		n   int
	}{
		{`data-record="instance"`, 69}, {`data-record="package"`, 59}, {`data-record="advisory"`, 151},
	} {
		if n := strings.Count(doc, test.key); n != test.n {
			t.Errorf("%s got %d want %d", test.key, n, test.n)
		}
	}
}

func renderSample(t *testing.T, out string, args ...string) string {
	t.Helper()
	var stdout, stderr strings.Builder
	if code := reportCommand(append([]string{"--out", out}, args...), &stdout, &stderr); code != 0 {
		t.Fatalf("report %d %s", code, stderr.String())
	}
	return string(get(t, filepath.Join(out, "report.html")))
}

// The published sample omits raw/. Exercise the renderer on the original pinned
// records without relaxing the CLI's bundle replay checks.
func fixtureHTML(t *testing.T) string {
	t.Helper()
	out := auditSample(t)
	f := findings(t, out)
	companion := reportCompanion(out, f)
	if digest(companion) != "28ee217e51f4aa5360c406f63d12387be2418041d3cf76666e39684cef0e9c6c" {
		t.Fatal("unexpected companion")
	}
	in := bundle{}.digestInputWithoutTrials(f, companion)
	result := depdigest.Build(in)
	completeSampleVersions(t, in, result.Records)
	displayCandidates(&f, in.Candidates)
	var page strings.Builder
	if err := report.WriteHTMLEvidence(&page, f, "", &report.Digest{Header: result.Header, Records: result.Records, Copies: result.Copies}, nil); err != nil {
		t.Fatal(err)
	}
	doc := page.String()
	s := screenOffsets(t, doc)
	t.Logf("published fixture %d bytes, first screen %d / %d", len(doc), s.end, s.budgetFor())
	if s.end > s.budgetFor() {
		t.Error("first screen over budget")
	}
	return doc
}

func TestAuditReportViewParity(t *testing.T) {
	out := queryTwoControllers(t)
	project := t.TempDir()
	cwd := t.TempDir()
	put(t, filepath.Join(cwd, ".zazzles/settings.yaml"), []byte("version: 1\nreports: {default_view: split}\n"))
	serial(t)
	t.Chdir(cwd)
	saved := map[string]string{}
	for _, file := range []string{"findings.json", companionName, "raw/run.json", digestName, dependenciesName, "summary.md", evidenceName} {
		saved[file] = digest(get(t, filepath.Join(out, file)))
	}
	var first string
	for _, v := range []string{"", "cards", "rows", "split", "cards"} {
		args := []string{}
		if v != "" {
			put(t, filepath.Join(project, ".zazzles/settings.yaml"), []byte("version: 1\nreports: {default_view: "+v+"}\n"))
			args = []string{"--report-project", project}
		} else {
			v = "rows"
		}
		doc := renderSample(t, out, args...)
		if strings.Count(doc, `data-default-view="`+v+`"`) != 1 || strings.Count(doc, `role="group" aria-label="View"`) != 1 {
			t.Error("missing default or selector", v)
		}
		normalized := strings.Replace(doc, `data-default-view="`+v+`"`, `data-default-view="cards"`, 1)
		if first == "" {
			first = normalized
		} else if normalized != first {
			t.Error("view changed evidence")
		}
		for file, want := range saved {
			if digest(get(t, filepath.Join(out, file))) != want {
				t.Errorf("%s changed %s", v, file)
			}
		}
		t.Log(v, len(doc))
	}
	put(t, filepath.Join(project, ".zazzles/settings.yaml"), []byte("version: 1\nreports: {default_view: sensitive-example}\n"))
	for _, bad := range []string{project, filepath.Join(project, "missing"), ""} {
		var diag strings.Builder
		if reportCommand([]string{"--out", out, "--report-project", bad}, &diag, &diag) == 0 || strings.Contains(diag.String(), "sensitive-example") || string(get(t, filepath.Join(out, "report.html"))) != first {
			t.Errorf("invalid project published or leaked %s", diag.String())
		}
	}
}

func TestAuditInstanceDetails(t *testing.T) {
	parallel(t)
	doc := fixtureHTML(t)
	for _, word := range []string{`id="instance-c-4715cbcb8f"`, `href="#instance-c-f7142a889f"`, `href="#instance-c-5e0a761c3b"`, "Recorded package checks"} {
		if !strings.Contains(doc, word) {
			t.Error("missing", word)
		}
	}
	for key, n := range map[string]int{`data-deprecated`: 4, `Support ending`: 15, `Verification required`: 18, `id="coverage"`: 1, `id="run-settings"`: 1} {
		if got := strings.Count(doc, key); got != n {
			t.Errorf("%s %d want %d", key, got, n)
		}
	}
}

func TestAuditFreshReportViews(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	for _, v := range []string{"", "cards", "rows", "split"} {
		out := filepath.Join(t.TempDir(), "out")
		if v != "" {
			put(t, filepath.Join(target, ".zazzles/settings.yaml"), []byte("version: 1\nreports: {default_view: "+v+"}\n"))
		} else {
			v = "rows"
		}
		expect(t, 0, testEnv(), "run", "--target", target, "--out", out)
		doc := reportDoc(t, out)
		if !strings.Contains(doc, `data-default-view="`+v+`"`) || !strings.Contains(doc, `Why there are no steps: <a href="`+planPageName+`">remediation plan</a>.`) {
			t.Errorf("wrong fresh report for %s", v)
		}
	}
}

func TestAuditImportAndDetachedReplayViews(t *testing.T) {
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	settings := filepath.Join(target, ".zazzles/settings.yaml")
	put(t, settings, []byte("version: 1\nreports: {default_view: cards}\n"))
	out := filepath.Join(dir, "external")
	expect(t, 0, testEnv(), "ingest", "--target", target, "--out", out,
		"--npm-all", filepath.Join(target, "all.json"), "--npm-prod", filepath.Join(target, "prod.json"))
	if !strings.Contains(reportDoc(t, out), `data-default-view="cards"`) {
		t.Fatal("external import ignored the target")
	}
	serial(t)
	t.Chdir(target)
	put(t, settings, []byte("version: 1\nreports: {default_view: invalid}\n"))
	replay := filepath.Join(dir, "replay")
	expect(t, 0, testEnv(), "ingest", "--raw", out, "--out", replay)
	if !strings.Contains(reportDoc(t, replay), `data-default-view="rows"`) {
		t.Fatal("raw replay inherited the working directory")
	}
	before := reportDoc(t, out)
	expect(t, 3, testEnv(), "run", "--target", target, "--out", out, "--replace")
	if reportDoc(t, out) != before {
		t.Fatal("invalid application settings replaced a saved report")
	}
}

func TestAuditSamplesWithoutInstallationCounts(t *testing.T) {
	parallel(t)
	for _, tc := range []struct{ name, example string }{
		{"vuln-symfony", "symfony/doctrine-bridge v6.4.22"},
		{"ThreatByte", "flask 2.2.5"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, page := samplePage(t, tc.name)
			// No sample here counts installations, and the page says so.
			if !strings.Contains(page, "Dependency instances (unavailable)") {
				t.Error(`missing "Dependency instances (unavailable)"`)
			}
			// Publication activity follows the run's own freshness option.
			activity := "Publication activity · Not assessed"
			if f.Run.Options.PackageFreshness {
				activity = `Publication activity · <a href="#maintenance">Recorded package checks</a>`
			}
			if section := strings.Contains(page, "<summary>Package maintenance · "); section && !strings.Contains(page, activity) {
				t.Errorf("missing %q", activity)
			} else if !section && tc.name == "vuln-symfony" {
				t.Error("missing package maintenance section")
			}
			if !strings.Contains(page, tc.example) || strings.Contains(page, "0 affected copies in computed projects") {
				t.Fatalf("the page lacks %q, or counts installations that no data gives", tc.example)
			}
		})
	}
}

// capital pairs a Python project whose installations are not counted and a Yarn frontend whose
// installations are, so one page carries both explanations.
func TestAuditPythonBesideYarnSample(t *testing.T) {
	parallel(t)
	_, page := samplePage(t, "capital")
	for _, want := range []string{"fastapi 0.79.0", "Project root", "Coverage gap", "individual installations", "python:3.9.10-slim", "94 affected copies in computed projects", "frontend (yarn)"} {
		if !strings.Contains(page, want) {
			t.Errorf("missing explanation %q", want)
		}
	}
	for _, old := range []string{"limits trust", "Partial candidate coverage", "target unrecorded", "not bound by the project"} {
		if strings.Contains(page, old) {
			t.Errorf("ambiguous condition %q", old)
		}
	}
	// The frontend's installations are counted, so the page does not call them unavailable.
	if strings.Contains(page, "Dependency instances (unavailable)") {
		t.Error("installations of the Yarn frontend reported as unavailable")
	}
	if !strings.Contains(page, "<summary>Package maintenance · ") || !strings.Contains(page, "Publication activity · Not assessed") {
		t.Error("missing package maintenance section or its activity line")
	}
}

// samplePage renders the report of a saved sample as the gallery test does.
func samplePage(t *testing.T, name string) (model.Findings, string) {
	t.Helper()
	dir := filepath.Join(savedViews, name)
	f, err := loadFindings(dir)
	if err != nil {
		t.Fatal(err)
	}
	if f.Run == nil || f.Run.Options == nil || f.Run.Options.RemediationFacts == nil || !*f.Run.Options.RemediationFacts {
		t.Fatal("recommendations were not enabled")
	}
	companion := reportCompanion(dir, f)
	if companion == nil {
		t.Fatal("unverified sample")
	}
	in := bundle{}.digestInputWithoutTrials(f, companion)
	built := depdigest.Build(in)
	displayCandidates(&f, in.Candidates)
	var page strings.Builder
	if err := report.WriteHTMLEvidence(&page, f, "", &report.Digest{Header: built.Header, Records: built.Records, Copies: built.Copies}, nil); err != nil {
		t.Fatal(err)
	}
	return f, page.String()
}

// Exercise the run and replay paths independently of the curated gallery. The
// tool and registry fixtures pin every input, including the package release.
func TestPinnedRecommendationBundleViews(t *testing.T) {
	parallel(t)
	setenv(t, "PATH", t.TempDir())
	setenv(t, "XDG_CONFIG_DIRS", t.TempDir())
	dir := t.TempDir()
	target, out := filepath.Join(dir, "target"), filepath.Join(dir, "out")
	put(t, filepath.Join(target, "requirements.txt"), []byte(recommendationChild+"==1.0.0\n"))
	raw := []byte(`{"dependencies":[{"name":"` + recommendationChild + `","version":"1.0.0","vulns":[{"id":"FIXTURE-2026-1","fix_versions":["1.1.0"]}]}],"fixes":[]}`)
	pythonTool(t, "pip-audit", "2.10.1", "", raw, 1)
	env := testEnv()
	env.publicPyPIDefaults = func(string) bool { return true }
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	env.packageTransport = adviceTransport(pypiFixtureResponse)
	expect(t, 0, env, "run", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts", "--no-input")
	first := reportDoc(t, out)
	if !strings.Contains(first, "<code>"+recommendationChild+" 1.1.0</code>") || strings.Contains(first, "No run evidence was built") {
		t.Fatal("missing the recorded fix or run evidence")
	}
	saved := map[string]string{}
	for _, file := range []string{"raw/run.json", "findings.json", companionName, evidenceName, digestName, dependenciesName, "summary.md"} {
		saved[file] = digest(get(t, filepath.Join(out, file)))
	}
	env.advisoryTransport = failingTransport(t)
	env.packageTransport = failingTransport(t)
	expect(t, 0, env, "report", "--out", out)
	if first != reportDoc(t, out) {
		t.Fatal("saved report differs from the initial run")
	}
	for file, want := range saved {
		if digest(get(t, filepath.Join(out, file))) != want {
			t.Errorf("changed %s", file)
		}
	}
}

// Published pairs lack the raw lock graph. Match only the direct controller’s
// recorded current version to its own project, declaration and exact location.
// This is display evidence for these fixtures, never a change to digest credit.
func completeSampleVersions(t *testing.T, in depdigest.Input, records []depdigest.Record) {
	t.Helper()
	type key struct{ dir, eco, id string }
	versions := map[key]string{}
	for _, p := range in.Candidates {
		if p.Recommendations == nil {
			continue
		}
		for _, r := range *p.Recommendations {
			c := r.Controller
			k := key{p.Dir, p.Ecosystem, depdigest.DependencyID(p.Ecosystem, depdigest.ManifestPath(p.Ecosystem, p.Dir, c.Manifest), c.Name)}
			for _, a := range r.Actions {
				if a.Location != c.To || a.Package != c.Name || a.Current == "" || c.To == "" {
					continue
				}
				if prior := versions[k]; prior != "" && prior != a.Current {
					t.Fatalf("conflicting saved versions for %s", k.id)
				}
				versions[k] = a.Current
			}
		}
	}
	for i := range records {
		r := &records[i]
		if r.Kind == depdigest.KindDependency && r.Installed == "" {
			r.Installed = versions[key{r.Project.Dir, r.Project.Ecosystem, r.ID}]
		}
	}
}

func TestMixedReportPreservesSavedVerdict(t *testing.T) {
	parallel(t)
	out := auditSample(t)
	f := findings(t, out)
	in := bundle{}.digestInputWithoutTrials(f, reportCompanion(out, f))
	result := depdigest.Build(in)
	displayCandidates(&f, in.Candidates)
	f.Projects = append(f.Projects, model.Project{Dir: "service", Ecosystem: "python"})
	f.CandidateReport.Unresolved = append(f.CandidateReport.Unresolved, model.CandidateAssessmentSummary{Project: "service", Ecosystem: "python", Package: "example", Version: "1", Status: "unknown"})
	var page strings.Builder
	if err := report.WriteHTMLEvidence(&page, f, "", &report.Digest{Header: result.Header, Records: result.Records, Copies: result.Copies}, nil); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Affected dependency instances<b>69</b>", "69 affected copies in 2 projects: 43 production, 26 development."} {
		if !strings.Contains(page.String(), want) {
			t.Errorf("missing %s", want)
		}
	}
	if strings.Contains(page.String(), "Installation coverage is unavailable") {
		t.Error("mixed report discarded the saved installation verdict")
	}
}
