package cli

import (
	"bytes"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/composer"
)

func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		full := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestReadNodeTargetAncestorBinding(t *testing.T) {
	for _, tc := range []struct {
		name, dir        string
		files            map[string]string
		wantNode, source string
	}{
		// A nested project with no engines inherits the nearest ancestor's engines floor.
		{"ancestor engines", "frontend", map[string]string{"package.json": `{"engines":{"node":"22 - 26"}}`, "frontend/package.json": `{}`}, "22.0.0", "ancestor-engines:."},
		// nvm walks up: an ancestor pin binds before any engines field.
		{"ancestor pin", "apps/web", map[string]string{".nvmrc": "20.11.0\n", "package.json": `{"engines":{"node":">=18"}}`, "apps/web/package.json": `{}`}, "20.11.0", "ancestor-pin:."},
		// The project's own engines floor is never replaced by an ancestor's.
		{"own engines", "frontend", map[string]string{"package.json": `{"engines":{"node":">=18"}}`, "frontend/package.json": `{"engines":{"node":">=20"}}`}, "20.0.0", "engines"},
		// An exact pin in the project directory wins and is recorded as a pin.
		{"own pin", "frontend", map[string]string{".nvmrc": "18.0.0", "frontend/.node-version": "22.1.0", "frontend/package.json": `{}`}, "22.1.0", "pin"},
		// The nearest ancestor that declares engines is the one inherited.
		{"nearest ancestor", "a/b/c", map[string]string{"package.json": `{"engines":{"node":">=18"}}`, "a/package.json": `{"engines":{"node":">=20"}}`, "a/b/c/package.json": `{}`}, "20.0.0", "ancestor-engines:a"},
		{"nothing declared", "frontend", map[string]string{"package.json": `{}`, "frontend/package.json": `{}`}, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeTree(t, dir, tc.files)
			root, err := os.OpenRoot(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			var d copyDeclarations
			d.readNodeTarget(root, tc.dir, true)
			if d.Environment["node"] != tc.wantNode || d.EnvironmentSources["node"] != tc.source {
				t.Fatalf("node %q from %q, want %q from %q", d.Environment["node"], d.EnvironmentSources["node"], tc.wantNode, tc.source)
			}
		})
	}
}

func TestLoadCopyDeclarationsValidatesEnvironmentSources(t *testing.T) {
	for source, valid := range map[string]bool{"pin": true, "engines": true, "ancestor-pin:.": true, "ancestor-engines:apps/web": true,
		"ancestor-pin:../x": false, "guess": false, "ancestor-engines:": false} {
		data := `{"environment":{"node":"22.0.0"},"environment_sources":{"node":"` + source + `"},"public_registry":true}`
		// Each recorded source must name a known form and a directory inside the target.
		if _, ok := loadCopyDeclarations([]byte(data)); ok != valid {
			t.Errorf("source %q accepted = %v, want %v", source, ok, valid)
		}
	}
	// A source for an unbound key is rejected.
	if _, ok := loadCopyDeclarations([]byte(`{"environment_sources":{"node":"pin"},"public_registry":true}`)); ok {
		t.Error("source without a binding accepted")
	}
}

func TestBuildBaselineMovePolicy(t *testing.T) {
	at := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name, runtime, current, evaluated, status string
		compare                                   func(a, b string) int
	}{
		// The legacy snapshot records no Node.js LTS start, so an ending Node line moves to the
		// fallback, the oldest line with a year of support.
		{"node ending", "node", "22.0.0", "24.x", "ending", model.CompareVersions},
		// A supported runtime stays where the project declared it.
		{"node supported", "node", "24.2.0", "24.2.0", "supported", model.CompareVersions},
		// An unbound runtime is evaluated on the recommendation.
		{"node unbound", "node", "", "24.x", "unknown", model.CompareVersions},
		// An end-of-life runtime newer than the recommended line still moves, to the oldest qualifying line at or above it.
		{"node eol newer than recommended", "node", "25.1.0", "26.x", "eol", model.CompareVersions},
		// PHP moves to the newest supported branch.
		{"php eol", "php", "8.1.0", "8.5.x", "eol", model.CompareComposerVersions},
		// Never move to a lower release than the declared one.
		{"php newer than recommended", "php", "8.5.0", "8.5.0", "supported", model.CompareComposerVersions},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base, _ := buildBaseline(freshness.Legacy(), tc.runtime, tc.current, "engines", at, tc.compare, true, nil, false)
			if base.Evaluated != tc.evaluated || base.CurrentStatus != tc.status || base.Schedule == "" || base.Recommended == "" {
				t.Fatalf("unexpected baseline: %+v", base)
			}
		})
	}
	// Python reports status and recommendation but is never rebound.
	py, _ := buildBaseline(freshness.Legacy(), "python", "3.10.0", "requires-python", at, nil, false, nil, false)
	// A recommended line is evaluated as its newest release, so a minimum patch within it is admitted.
	if got := lineCeiling("24.x"); got != "24.99999.0" || lineCeiling("8.3.x") != "8.3.99999" || lineCeiling("8.2.4") != "8.2.4" {
		t.Fatalf("line ceiling: %s", got)
	}
	if py.Evaluated != "3.10.0" || py.CurrentStatus != "eol" || py.Recommended != "3.14.x" || py.Fallback == nil || py.Fallback.Line != "3.12.x" {
		t.Fatalf("python baseline: %+v", py)
	}
	// The legacy snapshot carries its identity and its limit, and no retrieval date.
	if py.ScheduleID != "legacy-2026-12-07" || py.ScheduleSHA256 != freshness.Legacy().SHA256() || py.ScheduleRetrieved != "" ||
		!slices.Equal(py.Limits, []string{"schedule_assumed:legacy-2026-12-07"}) || py.CurrentEndPrecision != "day" {
		t.Fatalf("python baseline identity: %+v", py)
	}
}

// TestBaselineExplainsUnavailableDestination: when no line has twelve months of security support
// left at the assessment time, the baseline names no recommended line and keeps the schedule's
// reason as a limit, as the lifecycle row does, so the missing destination is explained.
func TestBaselineExplainsUnavailableDestination(t *testing.T) {
	// Every line of the legacy snapshot ends before 2041.
	at := time.Date(2040, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		runtime, current string
		rebind           bool
		compare          func(a, b string) int
	}{
		{"node", "22.0.0", true, model.CompareVersions},
		{"node", "", true, model.CompareVersions},
		{"php", "8.1.0", true, model.CompareComposerVersions},
		{"python", "3.10.0", false, nil},
	} {
		base, _ := buildBaseline(freshness.Legacy(), tc.runtime, tc.current, "engines", at, tc.compare, tc.rebind, nil, false)
		if base.Recommended != "" || base.Evaluated != tc.current || !slices.Contains(base.Limits, "no_line_with_twelve_months") {
			t.Errorf("%s %q: recommended %q, evaluated %q, limits %v", tc.runtime, tc.current, base.Recommended, base.Evaluated, base.Limits)
		}
	}
	// A destination that exists records no such limit.
	if base, _ := buildBaseline(freshness.Legacy(), "node", "22.0.0", "engines", time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC),
		model.CompareVersions, true, nil, false); slices.Contains(base.Limits, "no_line_with_twelve_months") {
		t.Errorf("limit with a destination: %v", base.Limits)
	}
}

func TestRuntimeImpactListsPackagesExcludingRecommendedRuntime(t *testing.T) {
	nodeImpact := func(data []byte, ecosystem, version string) ([]facts.RuntimeImpact, bool) {
		requirements, ok := nodeLockRequirements(data, ecosystem)
		return impactOn(requirements, impactLine{version: version, line: "24"}, nodeRanges), ok
	}
	// The root entry is the project's own engines and is listed when it excludes the runtime.
	npmLock := `{"lockfileVersion":3,"packages":{"":{"name":"app","engines":{"node":"18 - 22"}},
	 "node_modules/old":{"version":"1.0.0","engines":{"node":"<=20"}},
	 "node_modules/legacy":{"version":"2.0.0","engines":["node"]},
	 "node_modules/fine":{"version":"1.0.0","engines":{"node":">=18"}},
	 "node_modules/odd":{"version":"1.0.0","engines":{"node":"nonsense range"}}}}`
	got, _ := nodeImpact([]byte(npmLock), "npm", "24.0.0")
	if len(got) != 2 || got[0].Package != "old" || got[0].Location != "node_modules/old" || got[0].Requires != "<=20" ||
		got[1].Package != "app" || got[1].Location != "package.json" {
		t.Fatalf("npm impact: %+v", got)
	}
	pnpmLock := "lockfileVersion: '9.0'\npackages:\n  a@1.0.0:\n    engines: {node: '>=12 <22'}\n  b@1.0.0:\n    engines: {node: '>=12'}\n"
	if got, ok := nodeImpact([]byte(pnpmLock), "pnpm", "24.0.0"); !ok || len(got) != 1 || got[0].Package != "a" || got[0].Version != "1.0.0" {
		t.Fatalf("pnpm impact: %+v", got)
	}
	// Package manager dependencies do not affect the project runtime.
	multi := "lockfileVersion: '9.0'\nimporters:\n  .:\n    configDependencies: {}\n    packageManagerDependencies: {}\n---\nlockfileVersion: '9.0'\nimporters:\n  .: {}\npackages:\n  a@1.0.0:\n    engines: {node: '>=12 <22'}\n"
	if got, ok := nodeImpact([]byte(multi), "pnpm", "24.0.0"); !ok || len(got) != 1 || got[0].Package != "a" {
		t.Fatalf("multi-document pnpm impact: %+v %v", got, ok)
	}
	// An unreadable lock is unavailable, never an empty impact (rule C3).
	if got, ok := nodeImpact([]byte("packages: [unterminated"), "pnpm", "24.0.0"); ok || got != nil {
		t.Fatalf("unparsable pnpm lock: %+v %v", got, ok)
	}
	if _, ok := nodeImpact([]byte("{not json"), "npm", "24.0.0"); ok {
		t.Fatal("unparsable npm lock reported available")
	}
	if _, ok := composer.ReadRuntimeInput([]byte(`{}`), []byte("{not json")); ok {
		t.Fatal("unparsable composer lock reported available")
	}
	composerLock := `{"packages":[{"name":"Vendor/Old","version":"1.0.0","require":{"php":"<8.2"}},{"name":"vendor/new","version":"2.0.0","require":{"php":">=8.1"}}],
	 "packages-dev":[{"name":"vendor/dev","version":"1.0.0","require":{"php":"^7.4"}}]}`
	input, ok := composer.ReadRuntimeInput([]byte(`{"require":{"php":"~8.1.0"}}`), []byte(composerLock))
	if !ok {
		t.Fatal("valid Composer lock reported unavailable")
	}
	got = impactOn(input.Requirements, impactLine{version: "8.3.0", line: "8.3"}, phpRanges)
	if len(got) != 3 || got[0].Location != "composer.json" || got[0].Package != "php" ||
		got[1].Location != "vendor/dev" || got[2].Location != "vendor/old" {
		t.Fatalf("composer impact: %+v", got)
	}
}

func TestComposerCopyGraphOnRebindsExtensions(t *testing.T) {
	manifest := `{"require":{"php":"^8.1","ext-json":"*","ext-custom":"*"},"config":{"platform":{"php":"8.1.2","ext-json":"8.1.2","ext-custom":"1.2.3"}}}`
	lock := `{"packages":[{"name":"vendor/a","version":"1.0.0"}],"packages-dev":[]}`
	// Extensions bound to the old PHP move with it; an independently pinned one stays.
	graph, err := composer.CopyGraphOn([]byte(manifest), []byte(lock), "8.3.0")
	if err != nil {
		t.Fatal(err)
	}
	env := graph.Nodes["vendor/a"].Environment
	if env["php"] != "8.3.0" || env["ext-json"] != "8.3.0" || env["ext-custom"] != "1.2.3" {
		t.Fatalf("environment: %v", env)
	}
	if version, source := composer.DeclaredPHP([]byte(manifest), []byte(lock)); version != "8.1.2" || source != "platform" {
		t.Fatalf("declared php %q from %q", version, source)
	}
	if version, source := composer.DeclaredPHP([]byte(`{"require":{"php":"^8.1"}}`), []byte(lock)); version != "8.1.0" || source != "require" {
		t.Fatalf("declared php %q from %q", version, source)
	}
}

func TestComposerRuntimeBaselineEvaluatesOnRecommendedAndReplays(t *testing.T) {
	fakeTools(t)
	dir := t.TempDir()
	target, out := filepath.Join(dir, "target"), filepath.Join(dir, "out")
	manifest, lock, all, prod := phpRecommendationFixture()
	// A project that pins config.platform.php lists the pin as impact of the move (rule C9).
	// Pin PHP to a line that is ending at the fixed assessment time.
	manifest = strings.ReplaceAll(manifest, "8.4.1", "8.2.4")
	lock = strings.Replace(lock, `"name":"fixture/cache"`, `"require":{"php":">=8.3 <8.4"},"name":"fixture/cache"`, 1)
	allFile, prodFile := filepath.Join(dir, "composer-all.json"), filepath.Join(dir, "composer-prod.json")
	put(t, filepath.Join(target, "composer.json"), []byte(manifest))
	put(t, filepath.Join(target, "composer.lock"), []byte(lock))
	put(t, allFile, []byte(all))
	put(t, prodFile, []byte(prod))
	env := testEnv()
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path != "/p2/fixture/framework.json" {
			return packagistFixtureResponse(req)
		}
		// Framework 1.0.1 needs PHP 8.3, which only the recommended runtime provides.
		data := `{"minified":"composer/2.0","packages":{"fixture/framework":[{"name":"fixture/framework","version":"1.0.1","require":{"fixture/cache":"^1.1","php":"^8.3"}},{"version":"1.0.0","require":{"fixture/cache":"1.0.0","php":"^8.2"}}]}}`
		return releaseReply([]byte(data))
	})
	expect(t, 0, env, "ingest", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts", "--composer-all", allFile, "--composer-prod", prodFile)
	entry := readRecommendationCompanion(t, out).Candidates[0]
	base := entry.Runtime
	if base == nil || base.Runtime != "php" || base.Current != "8.2.4" || base.CurrentSource != "platform" || base.CurrentStatus != "ending" ||
		base.Recommended != "8.3.x" || base.Evaluated != "8.3.x" || base.RecommendedReason != freshness.ReasonExcludesLine ||
		!slices.ContainsFunc(base.Impact, func(row facts.RuntimeImpact) bool {
			return row.Line == "8.3" && row.Location == phpPlatformLocation && row.Requires == "8.2.4"
		}) || !slices.ContainsFunc(base.Impact, func(row facts.RuntimeImpact) bool {
		return row.Line == "8.4" && row.Package == "fixture/cache" && row.Reason == "excludes_line"
	}) {
		t.Fatalf("unexpected baseline: %+v", base)
	}
	if entry.Plan == nil || len(entry.Plan.Actions) == 0 || entry.Plan.Actions[0].Action != "runtime-upgrade" ||
		entry.Plan.Actions[0].Package != "php" || entry.Plan.Actions[0].Target != "8.3.x" {
		t.Fatalf("runtime move is not the first plan action: %+v", entry.Plan)
	}
	// The release requiring PHP 8.3 is not held for the runtime once evaluated on 8.3.
	if !evaluatedWithoutRuntimeHold(*entry.Recommendations, "1.0.1") {
		t.Fatalf("recommendations were not evaluated on PHP 8.3: %+v", *entry.Recommendations)
	}
	// Replay uses the saved assessment time, so the companion is byte-identical.
	replay := filepath.Join(dir, "replay")
	expect(t, 0, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
	later := env
	later.Now = func() time.Time { return fixedTime.AddDate(2, 0, 0) }
	replayLater := filepath.Join(dir, "replay-later")
	expect(t, 0, later, "ingest", "--raw", filepath.Join(out, "raw"), "--out", replayLater)
	for _, folder := range []string{replay, replayLater} {
		if !bytes.Equal(get(t, filepath.Join(out, companionName)), get(t, filepath.Join(folder, companionName))) {
			t.Fatalf("replay in %s changed the runtime baseline", filepath.Base(folder))
		}
	}
}

func evaluatedWithoutRuntimeHold(recommendations []facts.Recommendation, target string) bool {
	found := false
	for _, r := range recommendations {
		for _, e := range r.Evaluated {
			if e.Target == target {
				found = true
				if slices.Contains(e.Held, "runtime_incompatible") {
					return false
				}
			}
		}
	}
	return found
}
