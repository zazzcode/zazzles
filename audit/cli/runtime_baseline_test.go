package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// runtimeFixtureRegistry serves a runtime fixture's local npm and Packagist responses from its
// registry folder; an unknown package is a 404 and any other host fails the test.
func runtimeFixtureRegistry(t *testing.T, fixture string) adviceTransport {
	dir := filepath.Join("..", "testdata", "runtime", fixture, "registry")
	return func(req *http.Request) (*http.Response, error) {
		var file string
		switch req.URL.Host {
		case "registry.npmjs.org":
			name, err := url.PathUnescape(strings.TrimPrefix(req.URL.EscapedPath(), "/"))
			if err != nil {
				return nil, err
			}
			file = filepath.Join(dir, "npm", filepath.FromSlash(name)+".json")
		case "repo.packagist.org":
			file = filepath.Join(dir, "packagist", filepath.FromSlash(strings.TrimPrefix(req.URL.Path, "/p2/")))
		default:
			t.Errorf("unexpected request: %s", req.URL)
			return nil, errors.New("refused")
		}
		data, err := os.ReadFile(file)
		if err != nil {
			return &http.Response{StatusCode: 404, Body: http.NoBody}, nil
		}
		return releaseReply(data)
	}
}

// runtimeFixtureTarget clones a runtime fixture without its registry responses, audit outputs
// and evidence records, then applies edit to the clone.
func runtimeFixtureTarget(t *testing.T, fixture string, edit func(target string)) string {
	t.Helper()
	target := cloneFixture(t, t.TempDir(), filepath.Join("runtime", fixture))
	for _, name := range []string{"registry", "audit", "evidence"} {
		if err := os.RemoveAll(filepath.Join(target, name)); err != nil {
			t.Fatal(err)
		}
	}
	if edit != nil {
		edit(target)
	}
	return target
}

// withoutRuntimeRequirement serves the fixture registry with the runtime requirement of one
// release removed: npm engines, or Packagist require.php.
func withoutRuntimeRequirement(t *testing.T, registry adviceTransport, name, version string) adviceTransport {
	return func(req *http.Request) (*http.Response, error) {
		resp, err := registry(req)
		if err != nil || resp.StatusCode != 200 {
			return resp, err
		}
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		}
		var doc map[string]any
		if err := json.Unmarshal(data, &doc); err != nil {
			t.Fatal(err)
		}
		if versions, ok := doc["versions"].(map[string]any); ok && doc["name"] == name {
			if release, ok := versions[version].(map[string]any); ok {
				delete(release, "engines")
			}
		}
		if packages, ok := doc["packages"].(map[string]any); ok {
			releases, _ := packages[name].([]any)
			for _, item := range releases {
				if release := item.(map[string]any); release["version"] == version {
					release["require"] = map[string]any{}
				}
			}
		}
		data, err = json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		return releaseReply(data)
	}
}

// nodeFixtureRun audits an npm runtime fixture with remediation facts at lifecycleTime.
func nodeFixtureRun(t *testing.T, fixture string, edit func(target string), extra ...string) string {
	t.Helper()
	return nodeFixtureRunOn(t, fixture, runtimeFixtureRegistry(t, fixture), edit, extra...)
}

// nodeFixtureRunOn is nodeFixtureRun with the package registry served by registry.
func nodeFixtureRunOn(t *testing.T, fixture string, registry adviceTransport, edit func(target string), extra ...string) string {
	t.Helper()
	fakeTools(t, "npm")
	target := runtimeFixtureTarget(t, fixture, edit)
	out := filepath.Join(t.TempDir(), "out")
	env := lifecycleEnv()
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	env.packageTransport = registry
	expect(t, 0, env, append([]string{"run", "--target", target, "--out", out, "--no-input", "--sources", "osv",
		"--remediation-facts", "--min-release-age=0"}, extra...)...)
	return out
}

// phpFixtureRun audits a Composer runtime fixture with remediation facts at lifecycleTime.
func phpFixtureRun(t *testing.T, fixture string, edit func(target string), extra ...string) string {
	t.Helper()
	return phpFixtureRunOn(t, fixture, runtimeFixtureRegistry(t, fixture), edit, extra...)
}

// phpFixtureRunOn is phpFixtureRun with the package registry served by registry.
func phpFixtureRunOn(t *testing.T, fixture string, registry adviceTransport, edit func(target string), extra ...string) string {
	t.Helper()
	fakeTools(t)
	source := filepath.Join("..", "testdata", "runtime", fixture, "audit")
	all := composerFakePass{stdout: string(get(t, filepath.Join(source, "all.json"))), exit: 1}
	prod := composerFakePass{stdout: string(get(t, filepath.Join(source, "prod.json"))), exit: 1}
	target := runtimeFixtureTarget(t, fixture, edit)
	installFakeComposer(t, target, "", target, all, prod)
	out := filepath.Join(t.TempDir(), "out")
	env := lifecycleEnv()
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	env.packageTransport = registry
	expect(t, 0, env, append([]string{"run", "--target", target, "--out", out, "--no-input", "--sources", "osv",
		"--remediation-facts", "--min-release-age=0"}, extra...)...)
	return out
}

// companionDocument reads remediation.json as generic JSON.
func companionDocument(t *testing.T, out string) map[string]any {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(get(t, filepath.Join(out, companionName)), &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

// orderingView keeps, per project, what the ordering control compares with the slice base: the
// plan, the recommendations and the runtime impact on the recommended line. It drops the
// fields the prerequisite links add: action basis, prerequisite and prerequisite_reason, and impact line and
// reason, and the impact rows of the current line.
func orderingView(t *testing.T, out string) []byte {
	t.Helper()
	var view []map[string]any
	candidates, _ := companionDocument(t, out)["candidates"].([]any)
	for _, item := range candidates {
		entry := item.(map[string]any)
		project := map[string]any{"dir": entry["dir"], "ecosystem": entry["ecosystem"],
			"plan": entry["plan"], "recommendations": entry["recommendations"]}
		if plan, ok := entry["plan"].(map[string]any); ok {
			actions, _ := plan["actions"].([]any)
			for _, action := range actions {
				for _, field := range []string{"basis", "prerequisite", "prerequisite_reason"} {
					delete(action.(map[string]any), field)
				}
			}
		}
		// The slice base recorded no baseline for a disabled PHP platform (a named change).
		if rt, ok := entry["runtime"].(map[string]any); ok && rt["current_source"] != "platform-disabled" {
			// Rows on the move line only, as the slice base listed impact only for a move.
			evaluated, _ := rt["evaluated"].(string)
			line, moved := strings.CutSuffix(evaluated, ".x")
			impact := []any{}
			rows, _ := rt["impact"].([]any)
			for _, row := range rows {
				fields := row.(map[string]any)
				if at, ok := fields["line"].(string); ok && (!moved || at != line) {
					continue
				}
				delete(fields, "line")
				delete(fields, "reason")
				impact = append(impact, fields)
			}
			project["impact"] = impact
		}
		view = append(view, project)
	}
	data, err := json.MarshalIndent(view, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return append(data, '\n')
}

// genericPackagist answers each Packagist name with its locked release, as the lock records
// it, and a 99.0.0 release with no requirement.
func genericPackagist(t *testing.T, lock []byte) adviceTransport {
	var document struct {
		Packages    []map[string]any `json:"packages"`
		PackagesDev []map[string]any `json:"packages-dev"`
	}
	if err := json.Unmarshal(lock, &document); err != nil {
		t.Fatal(err)
	}
	locked := map[string]map[string]any{}
	for _, row := range append(document.Packages, document.PackagesDev...) {
		name, _ := row["name"].(string)
		locked[strings.ToLower(name)] = row
	}
	return func(req *http.Request) (*http.Response, error) {
		if req.URL.Host != "repo.packagist.org" {
			return noAdvisoryLookup(req)
		}
		name := strings.TrimSuffix(strings.TrimPrefix(req.URL.Path, "/p2/"), ".json")
		row, ok := locked[name]
		if !ok {
			return &http.Response{StatusCode: 404, Body: http.NoBody}, nil
		}
		versions := []map[string]any{{"name": name, "version": "99.0.0", "require": map[string]string{}},
			{"version": row["version"], "require": row["require"]}}
		data, _ := json.Marshal(map[string]any{"minified": "composer/2.0", "packages": map[string]any{name: versions}})
		return releaseReply(data)
	}
}

// checkOrderingBase compares a bundle's ordering view with the slice base's, recorded in
// testdata/runtime/ordering/<name>.base.json by -update before the prerequisite links existed.
func checkOrderingBase(t *testing.T, name, out string) {
	t.Helper()
	got := orderingView(t, out)
	golden := filepath.Join("..", "testdata", "runtime", "ordering", name+".base.json")
	if *update {
		put(t, golden, got)
	}
	if !bytes.Equal(got, get(t, golden)) {
		t.Errorf("%s ordering differs from the slice base", name)
	}
}

// TestRuntimeOrderingUnchanged: for vuln-nextjs, vuln-symfony and the synthetic
// node-ordering, the plan, recommendations and next steps equal the slice base's, recorded in
// testdata/runtime/ordering by -update on the slice base, apart from the prerequisite-link fields; the
// impact equals it apart from line, reason and current-line rows.
func TestRuntimeOrderingUnchanged(t *testing.T) {
	check := checkOrderingBase
	t.Run("node-ordering", func(t *testing.T) {
		out := nodeFixtureRun(t, "node-ordering", nil)
		check(t, "node-ordering", out)
		plan := readRecommendationCompanion(t, out).Candidates[0].Plan
		if plan == nil || len(plan.Actions) < 2 || plan.Actions[0].Action != "runtime-upgrade" ||
			!slices.ContainsFunc(plan.Actions, func(a facts.PlanAction) bool { return a.Package == "zz-server" && a.Target == "2.0.0" }) {
			t.Fatalf("node-ordering plan: %+v", plan)
		}
	})
	t.Run("vuln-nextjs", func(t *testing.T) {
		fakeTools(t, "pnpm")
		stubs := newAuditStubs(t)
		target := cloneFixture(t, t.TempDir(), "pnpm/vuln-nextjs")
		out := filepath.Join(t.TempDir(), "out")
		expect(t, 0, stubs.env(), "run", "--target", target, "--out", out, "--no-input", "--sources", "osv", "--remediation-facts")
		check(t, "vuln-nextjs", out)
		// The engines floor 24.0.0 is on the recommended line; packages that need ^24.15.0
		// admit that line from a later patch, so they do not exclude it.
		base := baselineOf(t, out)
		patched := 0
		for _, row := range base.Impact {
			if strings.Contains(row.Requires, "^24.15.0") {
				patched++
				if row.Line != "24" || row.Reason != "requires_newer_patch" {
					t.Errorf("%s: line %s reason %s, want 24 requires_newer_patch", row.Package, row.Line, row.Reason)
				}
			}
		}
		if base.CurrentBasis != "floor" || patched == 0 || slices.Contains(base.Limits, "recommended_below_locked_minimum") {
			t.Errorf("vuln-nextjs baseline: basis %s, %d later-patch rows, limits %v", base.CurrentBasis, patched, base.Limits)
		}
	})
	t.Run("vuln-symfony", func(t *testing.T) {
		fakeTools(t)
		target := cloneFixture(t, t.TempDir(), "composer/vuln-symfony")
		all := composerFakePass{stdout: string(get(t, filepath.Join(target, "all.json"))), exit: 1}
		prod := composerFakePass{stdout: string(get(t, filepath.Join(target, "prod.json"))), exit: 1}
		installFakeComposer(t, target, "", target, all, prod)
		out := filepath.Join(t.TempDir(), "out")
		env := testEnv()
		env.advisoryTransport = adviceTransport(noAdvisoryLookup)
		env.packageTransport = genericPackagist(t, get(t, filepath.Join(target, "composer.lock")))
		expect(t, 0, env, "run", "--target", target, "--out", out, "--ecosystems", "php", "--no-input", "--sources", "osv", "--remediation-facts")
		check(t, "vuln-symfony", out)
	})
}

// editJSON rewrites a JSON file of the target with edit.
func editJSON(t *testing.T, file string, edit func(map[string]any)) {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(get(t, file), &doc); err != nil {
		t.Fatal(err)
	}
	edit(doc)
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	put(t, file, data)
}

// Fixture variants of the runtime baseline tests.
func withPHPPlatformDisabled(t *testing.T) func(string) {
	return func(target string) {
		editJSON(t, filepath.Join(target, "composer.json"), func(doc map[string]any) {
			doc["config"] = map[string]any{"platform": map[string]any{"php": false}}
		})
	}
}

// withPHPFloor leaves require.php as the only PHP declaration, set to spec ("" removes it).
func withPHPFloor(t *testing.T, spec string) func(string) {
	return func(target string) {
		editJSON(t, filepath.Join(target, "composer.json"), func(doc map[string]any) {
			delete(doc, "config")
			require := doc["require"].(map[string]any)
			delete(require, "php")
			if spec != "" {
				require["php"] = spec
			}
		})
		editJSON(t, filepath.Join(target, "composer.lock"), func(doc map[string]any) { delete(doc, "platform-overrides") })
	}
}

func withoutNodeEngines(t *testing.T) func(string) {
	return func(target string) {
		editJSON(t, filepath.Join(target, "package.json"), func(doc map[string]any) { delete(doc, "engines") })
		editJSON(t, filepath.Join(target, "package-lock.json"), func(doc map[string]any) {
			delete(doc["packages"].(map[string]any)[""].(map[string]any), "engines")
		})
	}
}

func baselineOf(t *testing.T, out string) *facts.RuntimeBaseline {
	t.Helper()
	candidates := readRecommendationCompanion(t, out).Candidates
	if len(candidates) != 1 || candidates[0].Runtime == nil {
		t.Fatalf("expected one project with a runtime baseline: %+v", candidates)
	}
	return candidates[0].Runtime
}

// TestPHPRuntimeDisabledVisible: config.platform.php false keeps a visible PHP
// baseline, unbound and not moved, and Composer eligibility stays runtime_incompatible.
func TestPHPRuntimeDisabledVisible(t *testing.T) {
	out := phpFixtureRun(t, "php-conflict", withPHPPlatformDisabled(t))
	checkOrderingBase(t, "php-disabled", out)
	entry := readRecommendationCompanion(t, out).Candidates[0]
	base := entry.Runtime
	if base == nil || base.Runtime != "php" || base.Current != "" || base.CurrentStatus != "unknown" ||
		base.CurrentSource != "platform-disabled" || base.CurrentBasis != "unbound" || base.Evaluated != "" ||
		base.Recommended != "8.3.x" || base.Conflicts == nil || base.Observed == nil || len(base.Impact) != 0 {
		t.Fatalf("disabled baseline: %+v", base)
	}
	if entry.Plan != nil && slices.ContainsFunc(entry.Plan.Actions, func(a facts.PlanAction) bool { return a.Action == "runtime-upgrade" }) {
		t.Fatal("a disabled platform moved the runtime")
	}
	for _, r := range *entry.Recommendations {
		if r.Reason != "runtime_incompatible" || r.Status != "unknown" {
			t.Errorf("recommendation %s: %s %s", r.Controller.Name, r.Status, r.Reason)
		}
	}
}

// TestPHPRuntimeConflictImpact: a platform pin, a conflicting lock override, a
// require.php range and measured server and CLI releases.
func TestPHPRuntimeConflictImpact(t *testing.T) {
	evidence := filepath.Join("..", "testdata", "runtime", "php-conflict", "evidence")
	out := phpFixtureRun(t, "php-conflict", nil, "--php-runtime-evidence", filepath.Join(evidence, "production.json"),
		"--php-runtime-evidence", filepath.Join(evidence, "cli.json"))
	checkOrderingBase(t, "php-conflict", out)
	entry := readRecommendationCompanion(t, out).Candidates[0]
	base := entry.Runtime
	if base == nil || base.Current != "8.1.27" || base.CurrentSource != "platform" || base.CurrentBasis != "exact" ||
		base.CurrentStatus != "eol" || base.Recommended != "8.3.x" || base.Evaluated != "8.3.x" {
		t.Fatalf("baseline: %+v", base)
	}
	wantImpact := []facts.RuntimeImpact{
		{Package: "php", Version: "", Location: "composer.json", Requires: ">=8.1 <8.3", Line: "8.3", Reason: "excludes_line"},
		{Package: "php", Version: "8.1.27", Location: "composer.json config.platform", Requires: "8.1.27", Line: "8.3", Reason: "excludes_line"},
	}
	if !slices.Equal(base.Impact, wantImpact) {
		t.Errorf("impact:\n got %+v\nwant %+v", base.Impact, wantImpact)
	}
	f := findings(t, out)
	platform := runtimeRow(t, f, ".", "platform", "")
	wantConflict := []facts.RuntimeConflict{{Environment: "platform", Declarations: platform.Declarations, Lines: []string{"8.1", "8.2"}}}
	if !platform.Conflict || len(platform.Declarations) != 2 || !slices.EqualFunc(base.Conflicts, wantConflict, func(a, b facts.RuntimeConflict) bool {
		return a.Environment == b.Environment && slices.Equal(a.Declarations, b.Declarations) && slices.Equal(a.Lines, b.Lines)
	}) {
		t.Errorf("conflicts %+v, want %+v", base.Conflicts, wantConflict)
	}
	wantObserved := []facts.RuntimeObserved{
		{Environment: "cli", Version: "8.1.2", Line: "8.1", Status: "eol", End: "2025-12-31", EndPrecision: "day"},
		{Environment: "production", Version: "8.2.10", Line: "8.2", Status: "ending", End: "2026-12-31", EndPrecision: "day"},
	}
	if !slices.Equal(base.Observed, wantObserved) {
		t.Errorf("observed:\n got %+v\nwant %+v", base.Observed, wantObserved)
	}
	if entry.Plan == nil || entry.Plan.Actions[0].Action != "runtime-upgrade" || entry.Plan.Actions[0].Target != "8.3.x" {
		t.Errorf("runtime-upgrade is not first: %+v", entry.Plan)
	}
}

// TestRuntimeCurrentBasis: the kind of the bound value and the
// measured releases, kept apart from the binding.
func TestRuntimeCurrentBasis(t *testing.T) {
	for _, tc := range []struct {
		name, basis, current string
		run                  func(t *testing.T) string
		observed             []facts.RuntimeObserved
	}{
		{name: "node nvmrc", basis: "exact", current: "18.19.0",
			run: func(t *testing.T) string { return nodeFixtureRun(t, "node-ordering", nil) }},
		{name: "node engines floor", basis: "floor", current: "18.0.0",
			run: func(t *testing.T) string { return nodeFixtureRun(t, "node-floor", nil) }},
		{name: "node unbound", basis: "unbound", current: "",
			run: func(t *testing.T) string { return nodeFixtureRun(t, "node-floor", withoutNodeEngines(t)) }},
		{name: "php require floor", basis: "floor", current: "8.1.0",
			run: func(t *testing.T) string { return phpFixtureRun(t, "php-conflict", withPHPFloor(t, "^8.1")) }},
		{name: "php platform pin", basis: "exact", current: "8.1.27",
			run: func(t *testing.T) string { return phpFixtureRun(t, "php-conflict", nil) }},
		{name: "node floor observed", basis: "floor", current: "18.0.0",
			run: func(t *testing.T) string {
				return nodeFixtureRun(t, "node-floor", nil, "--runtime-evidence", observationRecord(t, t.TempDir(), "node.json", ".", "node", "22.11.0"))
			},
			observed: []facts.RuntimeObserved{{Environment: "production", Version: "22.11.0", Line: "22", Status: "ending", End: "2027-04-30", EndPrecision: "day"}}},
		{name: "python observed", basis: "", current: "3.7.0",
			run: func(t *testing.T) string {
				fakeTools(t)
				pythonTool(t, "pip-audit", "2.10.1", "", get(t, "../testdata/pip-audit/outputs/clean.json"), 0)
				target := cloneFixture(t, t.TempDir(), "runtime/eol-python")
				out := filepath.Join(t.TempDir(), "out")
				env := lifecycleEnv()
				env.advisoryTransport, env.packageTransport = refusingTransport(t), refusingTransport(t)
				expect(t, 0, env, "run", "--target", target, "--out", out, "--no-input", "--sources", "osv", "--remediation-facts",
					"--runtime-evidence", observationRecord(t, t.TempDir(), "python.json", ".", "python", "3.12.7"))
				return out
			},
			observed: []facts.RuntimeObserved{{Environment: "production", Version: "3.12.7", Line: "3.12", Status: "supported", End: "2028-10", EndPrecision: "month"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := baselineOf(t, tc.run(t))
			if base.CurrentBasis != tc.basis || base.Current != tc.current {
				t.Errorf("current %q basis %q, want %q %q", base.Current, base.CurrentBasis, tc.current, tc.basis)
			}
			want := tc.observed
			if want == nil {
				want = []facts.RuntimeObserved{}
			}
			if base.Observed == nil || !slices.Equal(base.Observed, want) {
				t.Errorf("observed %+v, want %+v", base.Observed, want)
			}
		})
	}
}

// TestRuntimeImpactCurrentLine: impact on the current engines floor
// and on the recommended line, with the limit for a recommended line below a locked minimum.
func TestRuntimeImpactCurrentLine(t *testing.T) {
	out := nodeFixtureRun(t, "node-floor", nil)
	checkOrderingBase(t, "node-floor", out)
	base := baselineOf(t, out)
	want := []facts.RuntimeImpact{
		{Package: "zz-modern", Version: "1.0.0", Location: "node_modules/zz-modern", Requires: ">=26", Line: "18", Reason: "requires_newer"},
		{Package: "zz-legacy", Version: "1.0.0", Location: "node_modules/zz-legacy", Requires: ">=14 <20", Line: "24", Reason: "excludes_line"},
		{Package: "zz-modern", Version: "1.0.0", Location: "node_modules/zz-modern", Requires: ">=26", Line: "24", Reason: "requires_newer"},
	}
	if base.Recommended != "24.x" || base.CurrentBasis != "floor" || !slices.Equal(base.Impact, want) {
		t.Errorf("recommended %s basis %s impact:\n got %+v\nwant %+v", base.Recommended, base.CurrentBasis, base.Impact, want)
	}
	if !slices.Contains(base.Limits, "recommended_below_locked_minimum") {
		t.Errorf("limits %v", base.Limits)
	}
	// A supported current line with no move still lists its own rows; the current line is the
	// recommended line, so its requires_newer row keeps the limit.
	none := nodeFixtureRun(t, "node-floor", func(target string) {
		put(t, filepath.Join(target, ".nvmrc"), []byte("24.11.1\n"))
	})
	got := baselineOf(t, none)
	if got.Evaluated != "24.11.1" || len(got.Impact) != 2 || got.Impact[0].Line != "24" || got.Impact[0].Package != "zz-legacy" ||
		got.Impact[1].Package != "zz-modern" || got.Impact[1].Reason != "requires_newer" || !slices.Contains(got.Limits, "recommended_below_locked_minimum") {
		t.Errorf("no-move impact: %+v", got)
	}
	// A locked package admitting the floor's line only from a later patch: the line is not
	// excluded, the floor is stale within it, and the recommended line keeps no limit.
	patch := nodeFixtureRun(t, "node-floor", func(target string) {
		editJSON(t, filepath.Join(target, "package-lock.json"), func(doc map[string]any) {
			packages := doc["packages"].(map[string]any)
			packages["node_modules/zz-modern"].(map[string]any)["engines"] = map[string]any{"node": "^18.20.0 || >=20"}
			delete(packages["node_modules/zz-legacy"].(map[string]any), "engines")
		})
	})
	got = baselineOf(t, patch)
	wantPatch := []facts.RuntimeImpact{
		{Package: "zz-modern", Version: "1.0.0", Location: "node_modules/zz-modern", Requires: "^18.20.0 || >=20", Line: "18", Reason: "requires_newer_patch"},
	}
	if !slices.Equal(got.Impact, wantPatch) || slices.Contains(got.Limits, "recommended_below_locked_minimum") {
		t.Errorf("later-patch impact:\n got %+v limits %v\nwant %+v", got.Impact, got.Limits, wantPatch)
	}
}

// TestRuntimePrerequisiteLinks: with a runtime-upgrade action, an
// action admitted on the current line stays independent, one admitted only on the evaluated line
// links to the runtime action, and an unknown current runtime links every package action.
func TestRuntimePrerequisiteLinks(t *testing.T) {
	type link struct{ basis, prerequisite, reason string }
	for _, tc := range []struct {
		name, base string
		run        func(t *testing.T) string
		want       map[string]link
	}{
		{"node floor", "node-floor", func(t *testing.T) string { return nodeFixtureRun(t, "node-floor", nil) },
			map[string]link{"zz-easy": {}, "zz-hard": {"runtime", "runtime-upgrade", ""}}},
		{"node unbound", "node-floor-unbound", func(t *testing.T) string { return nodeFixtureRun(t, "node-floor", withoutNodeEngines(t)) },
			map[string]link{"zz-easy": {"runtime", "runtime-upgrade", "current_runtime_unknown"}, "zz-hard": {"runtime", "runtime-upgrade", "current_runtime_unknown"}}},
		{"composer pin", "php-conflict", func(t *testing.T) string { return phpFixtureRun(t, "php-conflict", nil) },
			map[string]link{"zz/easy": {}, "zz/fixable": {"runtime", "runtime-upgrade", ""}}},
		{"composer unbound", "php-unbound", func(t *testing.T) string { return phpFixtureRun(t, "php-conflict", withPHPFloor(t, "")) },
			map[string]link{"zz/easy": {"runtime", "runtime-upgrade", "current_runtime_unknown"}, "zz/fixable": {"runtime", "runtime-upgrade", "current_runtime_unknown"}}},
		// A target release that declares no runtime requirement works on any runtime, so it
		// stays independent even when the current runtime is unknown.
		// Their release evidence differs from the recorded base, so no ordering view is compared.
		{"node unbound, requirement-free release", "", func(t *testing.T) string {
			registry := withoutRuntimeRequirement(t, runtimeFixtureRegistry(t, "node-floor"), "zz-easy", "1.0.1")
			return nodeFixtureRunOn(t, "node-floor", registry, withoutNodeEngines(t))
		}, map[string]link{"zz-easy": {}, "zz-hard": {"runtime", "runtime-upgrade", "current_runtime_unknown"}}},
		{"composer unbound, requirement-free release", "", func(t *testing.T) string {
			registry := withoutRuntimeRequirement(t, runtimeFixtureRegistry(t, "php-conflict"), "zz/easy", "1.0.1")
			return phpFixtureRunOn(t, "php-conflict", registry, withPHPFloor(t, ""))
		}, map[string]link{"zz/easy": {}, "zz/fixable": {"runtime", "runtime-upgrade", "current_runtime_unknown"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := tc.run(t)
			if tc.base != "" {
				checkOrderingBase(t, tc.base, out)
			}
			plan := readRecommendationCompanion(t, out).Candidates[0].Plan
			if plan == nil || len(plan.Actions) != 1+len(tc.want) || plan.Actions[0].Action != "runtime-upgrade" {
				t.Fatalf("plan: %+v", plan)
			}
			if first := plan.Actions[0]; first.Basis != "" || first.Prerequisite != "" || first.PrerequisiteReason != "" {
				t.Errorf("the runtime action carries a link: %+v", first)
			}
			for _, action := range plan.Actions[1:] {
				want, ok := tc.want[action.Package]
				got := link{action.Basis, action.Prerequisite, action.PrerequisiteReason}
				if !ok || got != want {
					t.Errorf("%s: %+v, want %+v", action.Package, got, want)
				}
			}
		})
	}
}

// TestRuntimeImpactReasons: the reason rules on one row, for Node.js ranges and Composer
// constraints, on the current bound value and on a move target.
func TestRuntimeImpactReasons(t *testing.T) {
	for _, tc := range []struct {
		name, requires, reason string
		at                     impactLine
		rules                  rangeRules
	}{
		{"node floor later patch", "^18.20.0 || >=20", "requires_newer_patch", impactLine{"18.0.0", "18", true}, nodeRanges},
		{"node pin later patch", ">=22.12.0", "requires_newer_patch", impactLine{"22.11.0", "22", true}, nodeRanges},
		{"node exclusive partial", ">18.19 <19 || >=20", "requires_newer_patch", impactLine{"18.19.1", "18", true}, nodeRanges},
		{"node hyphen", "18.20.0 - 18.30.0", "requires_newer_patch", impactLine{"18.0.0", "18", true}, nodeRanges},
		{"node newer line", ">=26", "requires_newer", impactLine{"18.0.0", "18", true}, nodeRanges},
		{"node older patches only", ">=24.0.0 <24.10.0", "excludes_line", impactLine{"24.11.1", "24", true}, nodeRanges},
		{"node upper bound", ">=14 <20", "excludes_line", impactLine{"24.11.1", "24", true}, nodeRanges},
		{"node move target", ">=24.15.0 <24.20.0", "excludes_line", impactLine{lineCeiling("24.x"), "24", false}, nodeRanges},
		{"php pin later patch", "^8.1.30 || ^8.3", "requires_newer_patch", impactLine{"8.1.27", "8.1", true}, phpRanges},
		{"php newer line", ">=8.3", "requires_newer", impactLine{"8.1.27", "8.1", true}, phpRanges},
		{"php upper bound", ">=7.4 <8.1", "excludes_line", impactLine{"8.1.27", "8.1", true}, phpRanges},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := lineImpact([]facts.RuntimeImpact{{Package: "p", Requires: tc.requires}}, tc.at, tc.rules)
			if rows[0].Line != tc.at.line || rows[0].Reason != tc.reason {
				t.Errorf("line %s reason %s, want %s %s", rows[0].Line, rows[0].Reason, tc.at.line, tc.reason)
			}
		})
	}
}
