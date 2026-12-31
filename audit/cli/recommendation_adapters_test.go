package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

const recommendationParent = "zazzles-fixture-parent"
const recommendationChild = "zazzles-fixture-child"

const pythonManifest = `
[project]
name = "zazzles-fixture-project"
requires-python = "==3.12.2"
dependencies = ["zazzles-fixture-parent==1.0.0"]
`
const uvRecommendationLock = `
version = 1
revision = 3
requires-python = "==3.12.2"
[[package]]
name = "zazzles-fixture-parent"
version = "1.0.0"
source = { registry = "https://pypi.org/simple" }
dependencies = [{name = "zazzles-fixture-child", version = "1.0.0", marker = "python_full_version >= '3.12.0'"}]
[package.metadata]
requires-dist = [{name = "zazzles-fixture-child", specifier = "==1.0.0", marker = "python_full_version >= '3.12.0'"}]
[[package]]
name = "zazzles-fixture-child"
version = "1.0.0"
source = { registry = "https://pypi.org/simple" }
resolution-markers = ["python_full_version >= '3.12.0'"]
[[package]]
name = "zazzles-fixture-child"
version = "1.0.3"
source = { registry = "https://pypi.org/simple" }
resolution-markers = ["python_full_version < '3.12.0'"]
`

const poetryRecommendationLock = `
[[package]]
name = "zazzles-fixture-parent"
version = "1.0.0"
groups = ["main"]
[package.dependencies]
zazzles-fixture-child = { version = "1.0.0", markers = "python_full_version >= '3.12.0'" }
[[package]]
name = "zazzles-fixture-child"
version = "1.0.0"
groups = ["main"]
[metadata]
lock-version = "2.1"
python-versions = "==3.12.2"
`

const pdmRecommendationLock = `
[metadata]
lock_version = "4.6.0"
groups = ["default"]
targets = [{requires_python = "==3.12.2", platform = "linux", implementation = "cpython"}]
[[package]]
name = "zazzles-fixture-parent"
version = "1.0.0"
groups = ["default"]
dependencies = ["zazzles-fixture-child==1.0.0; sys_platform == 'linux'"]
files = [{url = "https://files.pythonhosted.org/packages/fixture/parent.whl"}]
[[package]]
name = "zazzles-fixture-child"
version = "1.0.0"
groups = ["default"]
files = [{url = "https://files.pythonhosted.org/packages/fixture/child.whl"}]
`

const pylockRecommendationLock = `
lock-version = "1.0"
requires-python = "==3.12.2"
default-groups = ["default"]
[[packages]]
name = "zazzles-fixture-parent"
version = "1.0.0"
dependencies = [{name = "zazzles-fixture-child", version = "1.0.0"}]
wheels = [{url = "https://files.pythonhosted.org/packages/fixture/parent.whl"}]
[[packages]]
name = "zazzles-fixture-child"
version = "1.0.0"
marker = "python_version == '3.12'"
wheels = [{url = "https://files.pythonhosted.org/packages/fixture/child.whl"}]
`

const pipenvRecommendationLock = `{
 "_meta":{"pipfile-spec":6,"requires":{"python_full_version":"3.12.2"},
   "sources":[{"name":"pypi","url":"https://pypi.org/simple","verify_ssl":true}]},
 "default":{"zazzles-fixture-parent":{"version":"==1.0.0","index":"pypi"}},
 "develop":{"zazzles-fixture-child":{"version":"==1.0.0","index":"pypi","markers":"python_version == '3.12'"}}
}`

func pythonNativeFixture() string {
	return fmt.Sprintf(`{"results":[{"source":{"type":"lockfile"},"packages":[{
	 "package":{"name":%q,"version":"1.0.0","ecosystem":"PyPI"},
	 "vulnerabilities":[{"id":"FIXTURE-2026-1","affected":[{"package":{"name":%q,"ecosystem":"PyPI"},
	 "ranges":[{"type":"ECOSYSTEM","events":[{"introduced":"0"},{"fixed":"1.1.0"}]}]}]}]}]}]}`,
		recommendationChild, recommendationChild)
}

func noAdvisoryLookup(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: 404, Body: http.NoBody}, nil
}

func releaseReply(body []byte) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(body)))}, nil
}

func pypiFixtureResponse(req *http.Request) (*http.Response, error) {
	parts := strings.Split(strings.Trim(req.URL.Path, "/"), "/")
	name := parts[1]
	file := func(version, python string, yanked bool) map[string]any {
		return map[string]any{"filename": strings.ReplaceAll(name, "-", "_") + "-" + version + "-py3-none-any.whl",
			"requires_python": python, "yanked": yanked, "digests": map[string]string{"sha256": strings.Repeat("a", 64)}}
	}
	files := map[string][]map[string]any{
		"1.0.0": {file("1.0.0", "", false)},
	}
	if name == recommendationParent {
		files["1.0.1"] = []map[string]any{file("1.0.1", ">=3.13", false)}
		files["1.0.2"] = []map[string]any{file("1.0.2", ">=3.12", false)}
	} else {
		files["1.0.2"] = []map[string]any{file("1.0.2", "", true)}
		files["1.1.0"] = []map[string]any{file("1.1.0", "", false)}
	}
	document := map[string]any{}
	info := map[string]any{"name": name}
	if len(parts) == 3 {
		document["releases"] = files
	} else {
		version := parts[2]
		info["version"] = version
		values := []string{}
		if name == recommendationParent {
			constraint := "==1.1.0"
			if version == "1.0.0" {
				constraint = "==1.0.0"
			}
			values = append(values, recommendationChild+constraint+"; python_full_version >= '3.12.0'")
		}
		info["requires_dist"] = values
		document["urls"] = files[version]
	}
	document["info"] = info
	data, _ := json.Marshal(document)
	return releaseReply(data)
}

func readRecommendationCompanion(t *testing.T, out string) copyCompanion {
	t.Helper()
	var data copyCompanion
	if err := json.Unmarshal(get(t, filepath.Join(out, companionName)), &data); err != nil {
		t.Fatal(err)
	}
	return data
}

func TestPythonRecommendationInputs(t *testing.T) {
	parallel(t)
	fakeTools(t)
	// A configured host index search path makes default provenance unverified.
	// Supply the fixtures' public provenance independently of the test host.
	setenv(t, "XDG_CONFIG_DIRS", t.TempDir())
	for _, tc := range []struct {
		file, contents, manifest, reason string
		rooted                           bool
	}{
		{"uv.lock", uvRecommendationLock, pythonManifest, "", true},
		{"poetry.lock", poetryRecommendationLock, pythonManifest, "", true},
		{"pdm.lock", pdmRecommendationLock, pythonManifest, "", true},
		{"pylock.toml", pylockRecommendationLock, pythonManifest, "", true},
		{"pylock.toml", strings.Replace(pylockRecommendationLock, `dependencies = [{name = "zazzles-fixture-child", version = "1.0.0"}]`, "", 1), pythonManifest, "dependency_references_missing", false},
		{"poetry.lock", poetryRecommendationLock, "", "manifest_missing", false},
		{"pdm.lock", strings.Replace(pdmRecommendationLock, `targets = [{requires_python = "==3.12.2", platform = "linux", implementation = "cpython"}]`, "", 1), pythonManifest, "target_unbound", false},
		{"Pipfile.lock", pipenvRecommendationLock, "", "flat_directness_unknown", false},
		{"requirements.txt", recommendationChild + "==1.0.0\n", "", "flat_directness_unknown", false},
	} {
		t.Run(tc.file+"-"+tc.reason, func(t *testing.T) {
			dir := t.TempDir()
			target, out, raw := filepath.Join(dir, "target"), filepath.Join(dir, "out"), filepath.Join(dir, "python.json")
			put(t, filepath.Join(target, tc.file), []byte(tc.contents))
			if tc.manifest != "" {
				put(t, filepath.Join(target, "pyproject.toml"), []byte(tc.manifest))
			}
			flag, body := "--osv-python", pythonNativeFixture()
			if tc.file == "requirements.txt" {
				flag, body = "--pip-all", fmt.Sprintf(`{"dependencies":[{"name":%q,"version":"1.0.0","vulns":[{"id":"FIXTURE-2026-1","fix_versions":["1.1.0"]}]}],"fixes":[]}`, recommendationChild)
			}
			put(t, raw, []byte(body))
			calls := 0
			// Prefetch fetches concurrently; the mutex orders the stub\'s counter.
			var callsMu sync.Mutex
			env := testEnv()
			env.publicPyPIDefaults = func(string) bool { return true }
			env.advisoryTransport = adviceTransport(noAdvisoryLookup)
			env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
				callsMu.Lock()
				calls++
				callsMu.Unlock()
				if req.URL.Host != "pypi.org" {
					t.Fatalf("unexpected request: %s", req.URL)
				}
				return pypiFixtureResponse(req)
			})
			args := []string{"ingest", "--target", target, "--sources", "osv", "--remediation-facts", flag, ".::" + tc.file + "=" + raw}
			expect(t, 0, env, append(slices.Clone(args), "--out", out)...)
			data := readRecommendationCompanion(t, out)
			entry := data.Candidates[0]
			if tc.rooted {
				if len(*entry.Recommendations) != 1 {
					t.Fatalf("expected rooted recommendation: %+v gaps %+v", entry, *entry.EdgeGaps)
				}
				rec := (*entry.Recommendations)[0]
				if rec.Status != "candidate-found" || rec.Coverage != "complete" || rec.MinimumKnown == (tc.file == "pylock.toml") ||
					len(rec.Covered) != 1 || rec.Covered[0].Target != "1.1.0" || rec.Actions[0].Target != "1.0.2" {
					t.Fatalf("recommendation %+v, coverage %+v", rec, *entry.EdgeGaps)
				}
			} else {
				if len(*entry.Recommendations) != 0 || !slices.ContainsFunc(*entry.EdgeGaps, func(g facts.EdgeGap) bool { return g.Reason == tc.reason }) {
					t.Fatalf("missing typed fallback: %+v %+v", entry, *entry.EdgeGaps)
				}
				if tc.file == "Pipfile.lock" || tc.file == "requirements.txt" {
					if len(entry.Assessments) != 1 || !slices.ContainsFunc(entry.Assessments[0].Results, func(r facts.CandidateResult) bool {
						return r.Action == "published-fix" && r.Target == "1.1.0" && !r.Declared
					}) {
						t.Fatalf("missing flat candidate: %+v", entry.Assessments)
					}
				}
			}
			captured := calls
			if tc.file == "requirements.txt" {
				host := env
				host.publicPyPIDefaults = nil
				held := filepath.Join(dir, "held")
				expect(t, 0, host, append(slices.Clone(args), "--out", held)...)
				result := readRecommendationCompanion(t, held).Candidates[0].Assessments[0].Results[0]
				if result.Status != "unknown" || result.Reason != "registry_ineligible" || calls != captured {
					t.Fatalf("unverified host configuration accessed PyPI or produced a candidate: %+v", result)
				}
			}
			if tc.file == "requirements.txt" {
				// The index of a private package can stand in pyproject.toml only.
				for i, settings := range []string{"[tool.uv.pip]\nindex-url", "[tool.pip-tools]\nindex-url", "[[tool.uv.index]]\nurl"} {
					put(t, filepath.Join(target, "pyproject.toml"), []byte(settings+" = \"https://python.example.com/simple\"\n"))
					held := filepath.Join(dir, fmt.Sprint("private", i))
					expect(t, 0, env, append(slices.Clone(args), "--out", held)...)
					result := readRecommendationCompanion(t, held).Candidates[0].Assessments[0].Results[0]
					if result.Status != "unknown" || result.Reason != "registry_ineligible" || calls != captured {
						t.Fatalf("%s: the name of a private package went to PyPI: %+v", settings, result)
					}
				}
			}
			env.publicPyPIDefaults = func(string) bool {
				t.Fatal("raw replay consulted host registry configuration")
				return false
			}
			expect(t, 0, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", filepath.Join(dir, "replay"))
			if calls != captured {
				t.Fatal("replay reached PyPI")
			}
			if reread := get(t, filepath.Join(target, tc.file)); string(reread) != tc.contents {
				t.Fatal("lock input changed")
			}
		})
	}
}

func TestUVOverrideHoldsCoordinatedCoverage(t *testing.T) {
	parallel(t)
	fakeTools(t)
	dir := t.TempDir()
	target, out, raw := filepath.Join(dir, "target"), filepath.Join(dir, "out"), filepath.Join(dir, "python.json")
	put(t, filepath.Join(target, "uv.lock"), []byte(uvRecommendationLock))
	put(t, filepath.Join(target, "pyproject.toml"), []byte(pythonManifest+`
[tool.uv]
override-dependencies = ["zazzles-fixture-child==1.0.0"]
`))
	put(t, raw, []byte(pythonNativeFixture()))
	env := testEnv()
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	env.packageTransport = adviceTransport(pypiFixtureResponse)
	expect(t, 0, env, "ingest", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts", "--osv-python", raw)
	entry := readRecommendationCompanion(t, out).Candidates[0]
	if !slices.ContainsFunc(*entry.Recommendations, func(r facts.Recommendation) bool {
		return r.Controller.Name == recommendationParent && r.Status == "unknown" && len(r.Covered) == 0 &&
			r.Reason == "overrides_incompletely_captured" && len(r.GapIDs) > 0
	}) {
		t.Fatalf("uv override was bypassed: %+v", entry)
	}
}

func phpRecommendationFixture() (manifest, lock, all, prod string) {
	manifest = `{"require":{"fixture/framework":"1.0.0","php":"^8.2","ext-json":"*"},
	 "require-dev":{"fixture/testkit":"^1.0"},"config":{"platform":{"php":"8.4.1","ext-json":"8.4.1"}}}`
	dist := func(pkg string) string {
		ref := strings.Repeat("a", 40)
		return fmt.Sprintf(`"notification-url":"https://packagist.org/downloads/","dist":{
		 "type":"zip","url":"https://api.github.com/repos/%s/zipball/%s","reference":"%s"}`, pkg, ref, ref)
	}
	lock = fmt.Sprintf(`{"packages":[{"name":"fixture/framework","version":"1.0.0","require":{"fixture/cache":"1.0.0","php":"^8.2"},%s},
	 {"name":"fixture/cache","version":"1.0.0",%s}],
	 "packages-dev":[{"name":"fixture/testkit","version":"1.0.0",%s}]}`, dist("fixture/framework"), dist("fixture/cache"), dist("fixture/testkit"))
	advisory := func(name, id string) string {
		return fmt.Sprintf(`%q:[{"advisoryId":%q,"packageName":%q,"affectedVersions":"<1.1.0","severity":"high"}]`, name, id, name)
	}
	one, two := advisory("fixture/cache", "PKSA-test-0001-0000"), advisory("fixture/testkit", "PKSA-test-0002-0000")
	prod = `{"advisories":{` + one + `},"abandoned":[],"filter":[],"cooldown":[]}`
	all = `{"advisories":{` + one + "," + two + `},"abandoned":[],"filter":[],"cooldown":[]}`
	return
}

func packagistFixtureResponse(req *http.Request) (*http.Response, error) {
	name := strings.TrimSuffix(strings.TrimPrefix(req.URL.Path, "/p2/"), ".json")
	versions := []map[string]any{{"name": name, "version": "1.1.0", "require": map[string]string{}}}
	if name == "fixture/framework" {
		versions = []map[string]any{
			{"name": name, "version": "1.0.2", "require": map[string]string{"fixture/cache": "^1.1", "php": "^8.2", "ext-json": "*"}},
			{"version": "1.0.1", "require": map[string]string{"fixture/cache": "^1.1", "php": "^8.5"}},
			{"version": "1.0.0", "require": map[string]string{"fixture/cache": "1.0.0", "php": "^8.2"}},
		}
	}
	data, _ := json.Marshal(map[string]any{"minified": "composer/2.0", "packages": map[string]any{name: versions}})
	return releaseReply(data)
}

func TestComposerRecommendationInputs(t *testing.T) {
	parallel(t)
	fakeTools(t)
	dir := t.TempDir()
	target, out := filepath.Join(dir, "target"), filepath.Join(dir, "out")
	manifest, lock, all, prod := phpRecommendationFixture()
	allFile, prodFile := filepath.Join(dir, "composer-all.json"), filepath.Join(dir, "composer-prod.json")
	put(t, filepath.Join(target, "composer.json"), []byte(manifest))
	put(t, filepath.Join(target, "composer.lock"), []byte(lock))
	put(t, allFile, []byte(all))
	put(t, prodFile, []byte(prod))
	env := testEnv()
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host != "repo.packagist.org" {
			t.Fatalf("unexpected request: %s", req.URL)
		}
		return packagistFixtureResponse(req)
	})
	expect(t, 0, env, "ingest", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts", "--composer-all", allFile, "--composer-prod", prodFile)
	entry := readRecommendationCompanion(t, out).Candidates[0]
	if len(*entry.Recommendations) != 2 {
		t.Fatalf("expected two scopes: %+v", entry)
	}
	for _, rec := range *entry.Recommendations {
		want := "1.0.2"
		if rec.Scope == "dev" {
			want = "1.1.0"
		}
		if rec.Status != "candidate-found" || !rec.MinimumKnown || len(rec.Covered) != 1 ||
			rec.Coverage != "complete" || rec.Actions[0].Target != want {
			t.Fatalf("unexpected %s recommendation: %+v", rec.Scope, rec)
		}
	}
	t.Run("release checks need installed copies", func(t *testing.T) {
		r := queryRun(t, "release", "fixture/framework", "1.0.2", "--bundle", out)
		if r.code != 3 || r.stdout != "" || !strings.HasPrefix(r.stderr, `{"error":"copies_not_computed","message":`) {
			t.Fatalf("exit %d\nstdout: %q\nstderr: %s", r.code, r.stdout, r.stderr)
		}
	})
	t.Run("ambiguous virtual provider", func(t *testing.T) {
		ambiguousManifest := strings.Replace(manifest, `"fixture/framework":"1.0.0"`, `"fixture/framework":"1.0.0","fixture/virtual":"1.0.0"`, 1)
		ambiguousLock := strings.Replace(strings.Replace(lock, `"name":"fixture/framework"`, `"provide":{"fixture/virtual":"1.0.0"},"name":"fixture/framework"`, 1),
			`"name":"fixture/cache"`, `"replace":{"fixture/virtual":"1.0.0"},"name":"fixture/cache"`, 1)
		put(t, filepath.Join(target, "composer.json"), []byte(ambiguousManifest))
		put(t, filepath.Join(target, "composer.lock"), []byte(ambiguousLock))
		partial := filepath.Join(dir, "ambiguous")
		expect(t, 0, env, "ingest", "--target", target, "--out", partial, "--sources", "osv", "--remediation-facts", "--composer-all", allFile, "--composer-prod", prodFile)
		got := readRecommendationCompanion(t, partial).Candidates[0]
		if !slices.ContainsFunc(*got.EdgeGaps, func(g facts.EdgeGap) bool {
			return g.Reason == "virtual_provider_unverified" && g.Edge.Name == "fixture/virtual"
		}) ||
			slices.ContainsFunc(*got.Recommendations, func(r facts.Recommendation) bool { return r.Scope == "prod" && r.Coverage == "complete" }) {
			t.Fatalf("virtual relation was treated as resolved: %+v", got)
		}
	})
	if f := findings(t, out); len(f.Projects[0].Libraries) != 2 || f.Projects[0].Counts.High != 2 {
		t.Fatalf("native counts changed: %+v", f.Projects[0])
	}
}

// TestFlatRequirementOSVInterval: a flat requirement with two pip-audit advisories whose fix lists
// differ finds a target only through the captured OSV interval of the advisory whose listed fix
// is lower. Without that interval the release stays undecided.
func TestFlatRequirementOSVInterval(t *testing.T) {
	parallel(t)
	fakeTools(t)
	setenv(t, "XDG_CONFIG_DIRS", t.TempDir())
	const low, high = "GHSA-2222-3333-4444", "GHSA-5555-6666-7777"
	run := func(t *testing.T, osv bool) facts.CandidateResult {
		dir := t.TempDir()
		target, out, raw := filepath.Join(dir, "target"), filepath.Join(dir, "out"), filepath.Join(dir, "pip.json")
		put(t, filepath.Join(target, "requirements.txt"), []byte(recommendationChild+"==1.0.0\n"))
		put(t, raw, []byte(fmt.Sprintf(`{"dependencies":[{"name":%q,"version":"1.0.0","vulns":[{"id":%q,"fix_versions":["1.0.1"]},{"id":%q,"fix_versions":["1.1.0"]}]}],"fixes":[]}`,
			recommendationChild, low, high)))
		env := testEnv()
		env.publicPyPIDefaults = func(string) bool { return true }
		env.advisoryTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
			if !osv || req.URL.Path != "/v1/vulns/"+low {
				return noAdvisoryLookup(req)
			}
			return releaseReply([]byte(fmt.Sprintf(`{"id":%q,"affected":[{"package":{"ecosystem":"PyPI","name":%q},"ranges":[{"type":"ECOSYSTEM","events":[{"introduced":"0"},{"fixed":"1.0.1"}]},{"type":"GIT","repo":"https://example.test/child","events":[{"introduced":"0"},{"fixed":"abc123"}]}]}]}`,
				low, recommendationChild)))
		})
		env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
			if req.URL.Host != "pypi.org" {
				t.Fatalf("unexpected request: %s", req.URL)
			}
			return pypiFixtureResponse(req)
		})
		expect(t, 0, env, "ingest", "--target", target, "--sources", "osv", "--remediation-facts", "--pip-all", ".::requirements.txt="+raw, "--out", out)
		assessments := readRecommendationCompanion(t, out).Candidates[0].Assessments
		if len(assessments) != 1 || len(assessments[0].Results) == 0 {
			t.Fatalf("no flat assessment: %+v", assessments)
		}
		return assessments[0].Results[0]
	}
	if r := run(t, true); r.Status != "candidate-found" || r.Target != "1.1.0" {
		t.Fatalf("captured interval did not decide the release: %+v", r)
	}
	if r := run(t, false); r.Status != "unknown" {
		t.Fatalf("a release past a listed fix cleared without an interval: %+v", r)
	}
}

// TestRecommendationPythonPinSourcesPublicGate checks issue #554 end-to-end: with
// --remediation-facts, recommendations must not query PyPI when a requirements file has a UTF-8
// BOM before a private index, an unknown option, a non-CR/LF pip line break, or an unread include.
func TestRecommendationPythonPinSourcesPublicGate(t *testing.T) {
	parallel(t)
	fakeTools(t)
	for _, tc := range []struct {
		name         string
		requirements string
		exitCode     int
		public       bool
	}{
		{"BOM private index", "\ufeff--index-url https://pypi.internal.example/simple\n" + recommendationChild + "==1.0.0\n", 0, false},
		{"unknown option", "--new-index https://pypi.internal.example/simple\n" + recommendationChild + "==1.0.0\n", 3, false},
		{"form feed private index", "# note\f--index-url https://pypi.internal.example/simple\n" + recommendationChild + "==1.0.0\n", 0, false},
		{"unread include", "-r ../other.txt\n" + recommendationChild + "==1.0.0\n", 3, false},
		{"BOM plain pin", "\ufeff" + recommendationChild + "==1.0.0\n", 0, true},
		{"BOM public index", "\ufeff--index-url https://pypi.org/simple\n" + recommendationChild + "==1.0.0\n", 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			target, out, raw := filepath.Join(dir, "target"), filepath.Join(dir, "out"), filepath.Join(dir, "pip.json")
			put(t, filepath.Join(target, "requirements.txt"), []byte(tc.requirements))
			put(t, raw, []byte(fmt.Sprintf(`{"dependencies":[{"name":%q,"version":"1.0.0","vulns":[{"id":"GHSA-2222-3333-4444","fix_versions":["1.0.1"]}]}],"fixes":[]}`,
				recommendationChild)))
			var asked []string
			env := testEnv()
			env.publicPyPIDefaults = func(string) bool { return true }
			env.advisoryTransport = adviceTransport(noAdvisoryLookup)
			env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
				asked = append(asked, req.URL.String())
				return pypiFixtureResponse(req)
			})
			expect(t, tc.exitCode, env, "ingest", "--target", target, "--sources", "osv", "--remediation-facts", "--pip-all", ".::requirements.txt="+raw, "--out", out)
			got := readRecommendationCompanion(t, out).Candidates[0]
			ineligible := slices.Contains(got.Reasons, "registry_ineligible")
			if tc.public {
				if ineligible || len(asked) == 0 {
					t.Fatalf("public input was held: reasons=%v asked=%v", got.Reasons, asked)
				}
				return
			}
			if !ineligible || len(asked) > 0 {
				t.Fatalf("non-public input queried public registry or missed registry_ineligible: reasons=%v asked=%v", got.Reasons, asked)
			}
		})
	}
}
