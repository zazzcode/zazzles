package cli

import (
	"bytes"
	"encoding/json"
	"flag"
	"html"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

var update = flag.Bool("update", false, "regenerate audit golden outputs")

func TestIngestMatchesRun(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	out := filepath.Join(dir, "out")
	env := testEnv()
	expect(t, 1, env, "run", "--target", target, "--out", out, "--fail-on", "high")
	original := findings(t, out)
	// Replay can only use saved evidence.
	if err := os.RemoveAll(target); err != nil {
		t.Fatal(err)
	}
	fakeTools(t)
	replay := filepath.Join(dir, "replay")
	env.Now = func() time.Time { return fixedTime.Add(time.Minute) }
	expect(t, 1, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
	got := findings(t, replay)
	if got.GeneratedAt == original.GeneratedAt {
		t.Fatal("timestamp did not refresh")
	}
	got.GeneratedAt = original.GeneratedAt
	if !reflect.DeepEqual(got, original) {
		t.Fatal("replayed findings differ")
	}
	expect(t, 2, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay, "--scope", "all", "--replace")
	for _, damage := range []string{"bad digest", "missing file", "escape", "symlink"} {
		t.Run(damage, func(t *testing.T) {
			source := filepath.Join(out, "raw")
			saved := filepath.Join(source, "projects", "1", "npm-prod.json")
			manifestFile := filepath.Join(source, "run.json")
			prior, raw := get(t, manifestFile), get(t, saved)
			switch damage {
			case "bad digest":
				put(t, saved, append(raw, 'x'))
			case "missing file":
				if err := os.Remove(saved); err != nil {
					t.Fatal(err)
				}
			case "escape":
				put(t, manifestFile, []byte(strings.ReplaceAll(string(prior), "raw/projects/1/npm-prod.json", "../npm-prod.json")))
			case "symlink":
				if err := os.Remove(saved); err != nil {
					t.Fatal(err)
				}
				other := filepath.Join(dir, "raw-copy")
				put(t, other, raw)
				if err := os.Symlink(other, saved); err != nil {
					t.Fatal(err)
				}
			}
			bad := filepath.Join(dir, "bad-"+damage)
			expect(t, 3, env, "ingest", "--raw", source, "--out", bad)
			if _, err := os.Stat(bad); !os.IsNotExist(err) {
				t.Fatal("published corrupt evidence")
			}
			if damage == "symlink" {
				if err := os.Remove(saved); err != nil {
					t.Fatal(err)
				}
			}
			put(t, saved, raw)
			put(t, manifestFile, prior)
		})
	}
}

func TestReplayPreservesUncapturedLockfile(t *testing.T) {
	parallel(t)
	fakeTools(t)
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	first, second := filepath.Join(dir, "first"), filepath.Join(dir, "second")
	env := testEnv()
	expect(t, 3, env, "run", "--target", target, "--out", first)
	original := findings(t, first)
	lock := original.Projects[0].Lockfile
	if lock == nil || lock.Path != "package-lock.json" || lock.SHA256 != "" {
		t.Fatalf("uncaptured lockfile metadata: %+v", lock)
	}
	expect(t, 3, env, "ingest", "--raw", filepath.Join(first, "raw"), "--out", second)
	if got := findings(t, second); !reflect.DeepEqual(got, original) {
		t.Fatal("replaying a preflight failure changed findings")
	}
	expect(t, 3, env, "report", "--out", second)
}

func TestIngestExternal(t *testing.T) {
	parallel(t)
	log := fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	out := filepath.Join(dir, "out")
	all, prod := filepath.Join(target, "all.json"), filepath.Join(target, "prod.json")
	options := []string{"ingest", "--target", target, "--out", out, "--npm-all", all, "--npm-prod", prod}
	expect(t, 2, testEnv(), append(append([]string{}, options...), "--npm-all", all)...)
	expect(t, 2, testEnv(), append(append([]string{}, options...), "--pnpm-all", all)...)
	expect(t, 2, testEnv(), append(append([]string{}, options...), "--ecosystems", "pnpm")...)
	expect(t, 0, testEnv(), append(append([]string{}, options...), "--tool-version", "npm=12.2.0")...)
	if f := findings(t, out); f.Projects[0].Tool.Version != "12.2.0" {
		t.Fatal(f.Projects[0].Tool)
	}
	expect(t, 0, testEnv(), append(options, "--replace")...)
	if f := findings(t, out); !strings.Contains(strings.Join(f.Limits, " "), "historical audit tool version is unknown") ||
		!strings.Contains(strings.Join(f.Limits, " "), "target revision is checkout metadata") {
		t.Fatal(f.Limits)
	}
	incomplete := filepath.Join(dir, "incomplete")
	expect(t, 3, testEnv(), "ingest", "--target", target, "--out", incomplete, "--npm-all", all)
	failure := filepath.Join(dir, "replayed")
	expect(t, 3, testEnv(), "ingest", "--raw", filepath.Join(incomplete, "raw"), "--out", failure)
	if !reflect.DeepEqual(findings(t, failure), findings(t, incomplete)) {
		t.Fatal("failed run did not round trip")
	}
	if _, err := os.Stat(log); !os.IsNotExist(err) {
		t.Fatal("external ingest executed a tool")
	}
}

func TestRunFolderLayout(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	for _, name := range []string{"run.json", "npm-all.json"} {
		copied := cloneFixture(t, target, "npm/mixed")
		if err := os.Rename(copied, filepath.Join(target, name)); err != nil {
			t.Fatal(err)
		}
	}
	out := filepath.Join(dir, "out")
	expect(t, 0, testEnv(), "run", "--target", target, "--out", out)
	f := findings(t, out)
	if len(f.Projects) != 2 || f.Projects[0].Dir != "npm-all.json" || f.Projects[1].Dir != "run.json" ||
		f.Projects[0].Inputs[0].Path != "raw/projects/1/npm-all.json" || f.Projects[1].Inputs[0].Path != "raw/projects/2/npm-all.json" {
		t.Fatalf("project evidence paths collided: %+v", f.Projects)
	}
	for _, unsafe := range []string{target, dir, filepath.Join(target, "run.json")} {
		expect(t, 2, testEnv(), "run", "--target", target, "--out", unsafe, "--replace")
	}
}

func TestReplaceClearsRaw(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	out := filepath.Join(dir, "out")
	expect(t, 0, testEnv(), "run", "--target", target, "--out", out)
	sibling := filepath.Join(out, "notes.txt")
	put(t, sibling, []byte("keep"))
	stale := filepath.Join(out, "raw", "stale.json")
	put(t, stale, []byte("old"))
	original := get(t, filepath.Join(out, "findings.json"))
	expect(t, 3, testEnv(), "ingest", "--target", target, "--scope", "prod", "--npm-prod", "does-not-exist", "--out", out, "--replace")
	if !bytes.Equal(get(t, filepath.Join(out, "findings.json")), original) || string(get(t, stale)) != "old" {
		t.Fatal("validation failure changed existing run")
	}
	expect(t, 0, testEnv(), "run", "--target", target, "--scope", "prod", "--out", out, "--replace")
	if _, err := os.Stat(stale); !os.IsNotExist(err) || string(get(t, sibling)) != "keep" {
		t.Fatal("replacement did not own exactly managed files")
	}
	if _, err := os.Stat(filepath.Join(out, "raw", "projects", "1", "npm-all.json")); !os.IsNotExist(err) {
		t.Fatal("stale all pass survived")
	}
}

func TestReportCommand(t *testing.T) {
	parallel(t)
	log := fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	out := filepath.Join(dir, "out")
	expect(t, 1, testEnv(), "run", "--target", target, "--out", out, "--fail-on", "high")
	files := []string{"summary.md", "report.html", "findings.json", "raw/run.json", "raw/projects/1/npm-prod.json"}
	before := map[string][]byte{}
	for _, name := range files {
		before[name] = get(t, filepath.Join(out, name))
	}
	for _, name := range files[:2] {
		if err := os.Remove(filepath.Join(out, name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.RemoveAll(target); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(log); err != nil {
		t.Fatal(err)
	}
	setenv(t, "PATH", t.TempDir())
	expect(t, 1, testEnv(), "report", "--out", out)
	for _, name := range files {
		if !bytes.Equal(before[name], get(t, filepath.Join(out, name))) {
			t.Errorf("changed %s", name)
		}
	}
	const source = "https://github.com/example/public"
	expect(t, 1, testEnv(), "report", "--out", out, "--source-url", source)
	if rendered := string(get(t, filepath.Join(out, "report.html"))); !strings.Contains(rendered, `href="`+source+`">Source repository</a>`) {
		t.Fatal("report omitted its source link")
	}
	expect(t, 2, testEnv(), "report", "--out", out, "--source-url", "https://user:secret@example.org/repo")
	if !bytes.Equal(before["findings.json"], get(t, filepath.Join(out, "findings.json"))) {
		t.Fatal("report attribution changed the findings")
	}
	if _, err := os.Stat(log); !os.IsNotExist(err) {
		t.Fatal("report executed a tool")
	}
	// 09 AC11 on a bundle with a consolidated plan, cleared-copy lines and confirmation lines.
	planned := queryTwoControllers(t)
	rendered := map[string][]byte{}
	for _, name := range []string{"report.html", "summary.md"} {
		rendered[name] = get(t, filepath.Join(planned, name))
		if err := os.Remove(filepath.Join(planned, name)); err != nil {
			t.Fatal(err)
		}
	}
	doc := string(rendered["report.html"])
	if !strings.Contains(doc, "Plan: <code>") || !strings.Contains(doc, "<p>Clears:</p>") || !strings.Contains(doc, "plan installs") {
		t.Fatal("the two-controller fixture lacks a plan note, cleared copies or confirmation lines")
	}
	expect(t, 0, testEnv(), "report", "--out", planned)
	for name, want := range rendered {
		if !bytes.Equal(get(t, filepath.Join(planned, name)), want) {
			t.Errorf("re-rendered %s differs from the run's own", name)
		}
	}
}

func goldenBundle(t *testing.T, fixture string) string {
	t.Helper()
	fakeTools(t, "npm", "pnpm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, fixture)
	out := filepath.Join(dir, "out")
	code := 0
	if fixture == "layouts/monorepo" {
		code = 3
	}
	expect(t, code, testEnv(), "run", "--target", target, "--out", out)
	return out
}

func TestFindingsGolden(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		fixture string
		files   []string
	}{
		{"pnpm/vuln-nextjs", []string{"findings.json", "report.html", "summary.md", "raw/run.json"}},
		{"layouts/monorepo", []string{"findings.json", "summary.md"}},
		{"npm/mixed", []string{"findings.json"}},
	} {
		t.Run(tc.fixture, func(t *testing.T) {
			out := goldenBundle(t, tc.fixture)
			for _, file := range tc.files {
				checkGolden(t, filepath.Base(tc.fixture), file, out)
			}
		})
	}
}

func TestSummaryGolden(t *testing.T) {
	parallel(t)
	out := goldenBundle(t, "pnpm/vuln-nextjs")
	checkGolden(t, "vuln-nextjs", "summary.md", out)
}

func checkGolden(t *testing.T, key, file, out string) {
	t.Helper()
	actual := get(t, filepath.Join(out, file))
	if file == "raw/run.json" {
		actual = withoutRunRecord(t, actual)
	}
	golden := filepath.Join("../testdata/golden", key+"."+filepath.Base(file))
	if *update {
		put(t, golden, actual)
	}
	if !bytes.Equal(actual, get(t, golden)) {
		t.Fatalf("%s differs from %s", file, golden)
	}
}

func TestDeterministic(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm", "pnpm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "pnpm/vuln-nextjs")
	out1, out2 := filepath.Join(dir, "one"), filepath.Join(dir, "two")
	for _, out := range []string{out1, out2} {
		expect(t, 0, testEnv(), "run", "--target", target, "--out", out)
	}
	for _, file := range []string{"findings.json", "report.html", "summary.md", "raw/run.json"} {
		if !bytes.Equal(get(t, filepath.Join(out1, file)), get(t, filepath.Join(out2, file))) {
			t.Errorf("nondeterministic %s", file)
		}
	}
}

func TestRepositoryLayout(t *testing.T) {
	parallel(t)
	out := goldenBundle(t, "layouts/monorepo")
	f := findings(t, out)
	if f.Layout != "monorepo" || strings.Join(f.Ecosystems, ",") != "go,npm,pnpm,python" || len(f.Projects) != 4 {
		t.Fatalf("inventory: %+v", f)
	}
	var labels []string
	for _, p := range f.Projects {
		labels = append(labels, p.Dir+":"+p.Language+":"+p.Status)
	}
	if strings.Join(labels, ",") != "clients/web:TypeScript:audited,services/api:JavaScript:audited,services/ml:Python:failed,tools/gen:Go:unsupported" {
		t.Fatalf("labels=%v", labels)
	}
	// 09: the repository overview stays in report.html; summary.md's run conditions name the
	// projects in directory order.
	summary := string(get(t, filepath.Join(out, "summary.md")))
	page := html.UnescapeString(string(get(t, filepath.Join(out, "report.html"))))
	if strings.Index(page, "Repository overview") < 0 || strings.Index(page, `>clients/web<`) > strings.Index(page, `>services/api<`) ||
		strings.Index(summary, "`clients/web`") < 0 || strings.Index(summary, "`clients/web`") > strings.Index(summary, "`services/api`") {
		t.Fatal("overview missing or unsorted")
	}
	for fixture, layout := range map[string]string{"pnpm/vuln-nextjs": "workspace", "npm/mixed": "single"} {
		if f := findings(t, goldenBundle(t, fixture)); f.Layout != layout {
			t.Errorf("%s: %s", fixture, f.Layout)
		}
	}
}

func TestEcosystemsFlag(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm", "pnpm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "layouts/monorepo")
	out := filepath.Join(dir, "out")
	expect(t, 0, testEnv(), "run", "--target", target, "--out", out, "--ecosystems", "npm,pnpm")
	f := findings(t, out)
	for _, p := range f.Projects[2:] {
		if p.Status != "excluded" || p.Reason != "excluded by --ecosystems" {
			t.Fatal(p)
		}
	}
}

func TestFailOn(t *testing.T) {
	parallel(t)
	for _, threshold := range []string{"info", "low", "moderate", "high", "critical"} {
		for _, severity := range []string{"info", "low", "moderate", "high", "critical", "unknown"} {
			project := model.Project{Status: "audited", Libraries: []model.Library{{Advisories: []model.Advisory{{Severity: severity, IDs: []string{"id"}}}}}}
			f := model.Findings{FailOn: threshold, Projects: []model.Project{project}}
			order := "info low moderate high critical unknown"
			if (f.ExitCode() == 1) != (strings.Index(order, severity) >= strings.Index(order, threshold)) {
				t.Errorf("%s threshold vs %s", threshold, severity)
			}
		}
	}
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	for _, tc := range []struct {
		scope, threshold string
		exit             int
	}{
		{"all", "", 0}, {"all", "high", 1}, {"prod", "", 0},
	} {
		args := []string{"run", "--target", target, "--scope", tc.scope, "--out", filepath.Join(dir, tc.scope+tc.threshold)}
		if tc.threshold != "" {
			args = append(args, "--fail-on", tc.threshold)
		}
		expect(t, tc.exit, testEnv(), args...)
	}
	// The mixed fixture also contains a production critical issue. Isolate the dev-only high advisory.
	all := string(get(t, filepath.Join(target, "all.json")))
	start := strings.Index(all, `    "semver": {`)
	end := strings.Index(all[start:], `    "yargs": {`) + start
	single := all[start:end]
	single = strings.TrimSuffix(strings.TrimSpace(single), ",")
	put(t, filepath.Join(target, "all.json"), []byte(`{"auditReportVersion":2,"vulnerabilities":{`+single+`},"metadata":{"vulnerabilities":{"high":1}}}`))
	put(t, filepath.Join(target, "prod.json"), []byte(cleanNPM))
	put(t, filepath.Join(target, "prod.exit"), []byte("0"))
	expect(t, 1, testEnv(), "run", "--target", target, "--out", filepath.Join(dir, "gate-all"), "--fail-on", "high")
	expect(t, 0, testEnv(), "run", "--target", target, "--out", filepath.Join(dir, "gate-prod"), "--fail-on", "high", "--scope", "prod")
	put(t, filepath.Join(target, "python", "requirements.txt"), []byte("example==1.0\n"))
	expect(t, 3, testEnv(), "run", "--target", target, "--out", filepath.Join(dir, "gate-plus-gap"), "--fail-on", "high")
}

func TestBundleHasNoCacheFiles(t *testing.T) {
	parallel(t)
	setenv(t, "NVD_API_KEY", "test-capture-key")
	fakeTools(t, "pnpm")
	dir := t.TempDir()
	full := cloneFixture(t, filepath.Join(dir, "full"), "pnpm/vuln-nextjs")
	stubs := newAuditStubs(t)
	env := stubs.env()
	args := []string{"run", "--remediation-facts", "--package-freshness"}

	// Find an advisory that alone contributes one CVE.
	calibration := filepath.Join(dir, "calibration")
	expect(t, 0, env, append(args, "--target", full, "--out", calibration, "--cache-dir", filepath.Join(dir, "calibration-cache"))...)
	owners := map[string]map[string]bool{}
	byAdvisory := map[string][]string{}
	for _, p := range findings(t, calibration).Projects {
		for _, l := range p.Libraries {
			for _, a := range l.Advisories {
				for _, id := range a.IDs {
					if !strings.HasPrefix(id, "GHSA-") || a.Enrichment == nil {
						continue
					}
					for _, c := range a.Enrichment.CVEStatus {
						if owners[c.CVE] == nil {
							owners[c.CVE] = map[string]bool{}
						}
						owners[c.CVE][id] = true
						if !slices.Contains(byAdvisory[id], c.CVE) {
							byAdvisory[id] = append(byAdvisory[id], c.CVE)
						}
					}
				}
			}
		}
	}
	ghsa, added := "", ""
	for _, id := range slices.Sorted(maps.Keys(byAdvisory)) {
		if cves := byAdvisory[id]; len(cves) == 1 && len(owners[cves[0]]) == 1 {
			ghsa, added = id, cves[0]
			break
		}
	}
	if ghsa == "" {
		t.Fatal("fixture has no advisory with a CVE of its own")
	}

	// The earlier lockfile lacks that advisory.
	earlier := cloneFixture(t, filepath.Join(dir, "earlier"), "pnpm/vuln-nextjs")
	for _, name := range []string{"all.json", "prod.json"} {
		file := filepath.Join(earlier, name)
		var report map[string]any
		if err := json.Unmarshal(get(t, file), &report); err != nil {
			t.Fatal(err)
		}
		advisories := report["advisories"].(map[string]any)
		for key, item := range advisories {
			if item.(map[string]any)["github_advisory_id"] == ghsa {
				delete(advisories, key)
			}
		}
		data, err := json.Marshal(report)
		if err != nil {
			t.Fatal(err)
		}
		put(t, file, data)
	}
	cache := filepath.Join(dir, "cache")
	first := filepath.Join(dir, "first")
	expect(t, 0, env, append(args, "--target", earlier, "--out", first, "--cache-dir", cache)...)
	cves := map[string]bool{}
	for _, p := range findings(t, first).Projects {
		for _, l := range p.Libraries {
			for _, a := range l.Advisories {
				for _, c := range a.Enrichment.CVEStatus {
					cves[c.CVE] = true
				}
			}
		}
	}
	epss := 0
	for name, data := range cacheTree(t, filepath.Join(cache, "v1")) {
		var entry struct {
			Source  string `json:"source"`
			Request string `json:"request"`
			Body    struct {
				Data []struct {
					CVE string `json:"cve"`
				} `json:"data"`
			} `json:"body"`
		}
		if err := json.Unmarshal(data, &entry); err != nil {
			t.Fatal(err)
		}
		switch {
		case strings.HasPrefix(name, "advisories/epss/"):
			epss++
			if entry.Source != "epss" || !cves[entry.Request] || len(entry.Body.Data) > 1 ||
				len(entry.Body.Data) == 1 && entry.Body.Data[0].CVE != entry.Request {
				t.Errorf("%s holds more than its CVE's values: %s", name, data)
			}
		case strings.HasPrefix(name, "advisories/kev"):
			if name != "advisories/kev.json" {
				t.Errorf("unexpected KEV file %s", name)
			}
		}
	}
	if epss != len(cves) || cves[added] {
		t.Fatalf("%d EPSS files for %d CVEs", epss, len(cves))
	}
	if _, err := os.Stat(filepath.Join(cache, "v1", "advisories", "kev.json")); err != nil {
		t.Fatal("KEV catalogue was not cached once")
	}

	stubs.reset()
	second := filepath.Join(dir, "second")
	expect(t, 0, env, append(args, "--target", full, "--out", second, "--cache-dir", cache)...)
	var epssRequests []string
	for _, u := range stubs.urls {
		if strings.Contains(u, "api.first.org") {
			epssRequests = append(epssRequests, u)
		}
	}
	if len(epssRequests) != 1 || !strings.HasSuffix(epssRequests[0], "?cve="+added) {
		t.Fatalf("added CVE %s gave EPSS requests %v", added, epssRequests)
	}
	for _, out := range []string{first, second} {
		for _, name := range []string{"advisories", "candidate-metadata.json", "package-metadata.json"} {
			if _, err := os.Stat(filepath.Join(out, name)); !os.IsNotExist(err) {
				t.Errorf("bundle contains %s", name)
			}
		}
	}
}
