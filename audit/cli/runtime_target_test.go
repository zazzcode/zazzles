package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// withLockedNodeEngines adds a locked package with the given engines.node to an npm fixture's lock.
func withLockedNodeEngines(t *testing.T, name, engines string) func(string) {
	return func(target string) {
		editJSON(t, filepath.Join(target, "package-lock.json"), func(doc map[string]any) {
			packages := doc["packages"].(map[string]any)
			packages["node_modules/"+name] = map[string]any{"version": "1.0.0",
				"resolved": "https://registry.npmjs.org/" + name + "/-/" + name + "-1.0.0.tgz", "engines": map[string]any{"node": engines}}
		})
	}
}

// fallbackLine is a baseline's fallback line, "" without one.
func fallbackLine(base *facts.RuntimeBaseline) string {
	if base.Fallback == nil {
		return ""
	}
	return base.Fallback.Line
}

// TestRuntimeTargetNode: an end-of-life Node.js pin moves to 24 at 2026-12-12, the smallest LTS line
// whose support ends more than six months later, and the baseline names 26 as the newest.
func TestRuntimeTargetNode(t *testing.T) {
	parallel(t)
	out := nodeFixtureRun(t, "node-ordering", nil)
	base := baselineOf(t, out)
	if base.Recommended != "24.x" || base.RecommendedEOL != "2028-04-30" || base.RecommendedReason != "enough_support" ||
		base.Evaluated != "24.x" || base.Upgrade != "ended" {
		t.Errorf("target %s until %s (%s), evaluated %s", base.Recommended, base.RecommendedEOL, base.RecommendedReason, base.Evaluated)
	}
	if n := base.Newest; base.Fallback != nil || n == nil || n.Line != "26.x" || n.End != "2029-04-30" {
		t.Errorf("newest %+v, fallback %+v", n, base.Fallback)
	}
	plan := readRecommendationCompanion(t, out).Candidates[0].Plan
	if plan == nil || len(plan.Actions) == 0 || plan.Actions[0].Action != "runtime-upgrade" || plan.Actions[0].Target != "24.x" {
		t.Errorf("plan %+v", plan)
	}
}

// TestRuntimeTargetMeetsLockedMinimum: a locked package needing Node 26 is admitted by
// the target, so the limit recommended_below_locked_minimum is gone. With one needing 27, which no
// supported line admits, the target is the newest line, with the limit.
func TestRuntimeTargetMeetsLockedMinimum(t *testing.T) {
	parallel(t)
	allow26 := func(target string) {
		editJSON(t, filepath.Join(target, "package-lock.json"), func(doc map[string]any) {
			doc["packages"].(map[string]any)["node_modules/zz-legacy"].(map[string]any)["engines"] = map[string]any{"node": ">=14 <20 || >=26"}
		})
	}
	base := baselineOf(t, nodeFixtureRun(t, "node-floor", allow26))
	if base.Recommended != "26.x" || slices.Contains(base.Limits, "recommended_below_locked_minimum") || base.Newest != nil ||
		slices.ContainsFunc(base.Impact, func(r facts.RuntimeImpact) bool { return r.Line == "26" && r.Reason == "requires_newer" }) {
		t.Errorf("node-floor: target %s, newest %+v, limits %v, impact %+v", base.Recommended, base.Newest, base.Limits, base.Impact)
	}
	newer := func(target string) {
		allow26(target)
		editJSON(t, filepath.Join(target, "package-lock.json"), func(doc map[string]any) {
			doc["packages"].(map[string]any)["node_modules/zz-modern"].(map[string]any)["engines"] = map[string]any{"node": ">=27"}
		})
	}
	base = baselineOf(t, nodeFixtureRun(t, "node-floor", newer))
	if base.Recommended != "26.x" || !slices.Contains(base.Limits, "recommended_below_locked_minimum") || base.Fallback != nil ||
		!slices.ContainsFunc(base.Impact, func(r facts.RuntimeImpact) bool {
			return r.Package == "zz-modern" && r.Line == "26" && r.Reason == "requires_newer" && r.Requires == ">=27"
		}) {
		t.Errorf("needs 27: target %s, fallback %+v, limits %v, impact %+v", base.Recommended, base.Fallback, base.Limits, base.Impact)
	}

	base = baselineOf(t, nodeFixtureRun(t, "node-floor", nil))
	if base.Recommended != "26.x" || !slices.Contains(base.Limits, "no_compatible_maintained_line") || !slices.ContainsFunc(base.Impact, func(r facts.RuntimeImpact) bool {
		return r.Package == "zz-legacy" && r.Line == "26" && r.Reason == "excludes_line"
	}) {
		t.Errorf("original fixture with an incompatible locked package: %+v", base)
	}

	ownMinimum := func(target string) {
		editJSON(t, filepath.Join(target, "package.json"), func(doc map[string]any) {
			doc["engines"] = map[string]any{"node": ">=27"}
		})
	}
	base = baselineOf(t, nodeFixtureRun(t, "node-ordering", ownMinimum))
	if base.Recommended != "24.x" || slices.Contains(base.Limits, "recommended_below_locked_minimum") ||
		!slices.ContainsFunc(base.Impact, func(r facts.RuntimeImpact) bool {
			return r.Location == "package.json" && r.Line == "24" && r.Reason == "requires_newer"
		}) {
		t.Errorf("project minimum: target %s, limits %v, impact %+v", base.Recommended, base.Limits, base.Impact)
	}
}

// TestRuntimeTargetStepsDown: a locked package that refuses Node 24 makes 26 the target, and its row
// on line 24 explains why.
func TestRuntimeTargetStepsDown(t *testing.T) {
	parallel(t)
	out := nodeFixtureRun(t, "node-ordering", withLockedNodeEngines(t, "zz-capped", ">=18 <24 || >=26"))
	base := baselineOf(t, out)
	if base.Recommended != "26.x" || base.RecommendedReason != "enough_support" || base.Evaluated != "26.x" {
		t.Errorf("target %s (%s), evaluated %s", base.Recommended, base.RecommendedReason, base.Evaluated)
	}
	if !slices.ContainsFunc(base.Impact, func(r facts.RuntimeImpact) bool {
		return r.Package == "zz-capped" && r.Line == "24" && r.Reason == "excludes_line"
	}) || slices.ContainsFunc(base.Impact, func(r facts.RuntimeImpact) bool { return r.Package == "zz-capped" && r.Line == "26" }) {
		t.Errorf("impact %+v", base.Impact)
	}
	// The project's own engines range is what the move edits: it never blocks the target.
	own := func(target string) {
		editJSON(t, filepath.Join(target, "package.json"), func(doc map[string]any) {
			doc["engines"] = map[string]any{"node": ">=18 <21"}
		})
	}
	if base := baselineOf(t, nodeFixtureRun(t, "node-ordering", own)); base.Recommended != "24.x" || base.RecommendedReason != "enough_support" {
		t.Errorf("own range: target %s (%s)", base.Recommended, base.RecommendedReason)
	}
}

// TestRuntimeTargetPHP: PHP 8.1 targets 8.3, the smallest branch with more than six months of
// support. When a locked package refuses 8.3, the target is 8.4.
func TestRuntimeTargetPHP(t *testing.T) {
	parallel(t)
	base := baselineOf(t, phpFixtureRun(t, "php-conflict", nil))
	if base.Recommended != "8.3.x" || base.RecommendedReason != "enough_support" || base.Evaluated != "8.3.x" || base.Newest == nil || base.Newest.Line != "8.6.x" {
		t.Errorf("php-conflict: target %s (%s), evaluated %s, newest %+v", base.Recommended, base.RecommendedReason, base.Evaluated, base.Newest)
	}
	capped := func(target string) {
		editJSON(t, filepath.Join(target, "composer.lock"), func(doc map[string]any) {
			for _, p := range doc["packages"].([]any) {
				if pkg := p.(map[string]any); pkg["name"] == "zz/easy" {
					pkg["require"].(map[string]any)["php"] = ">=8.1 <8.3 || >=8.4"
				}
			}
		})
	}
	if !slices.ContainsFunc(base.Impact, func(r facts.RuntimeImpact) bool {
		return r.Location == "composer.json config.platform" && r.Line == "8.3" && r.Requires == "8.1.27"
	}) {
		t.Errorf("the impact omits the platform pin: %+v", base.Impact)
	}
	base = baselineOf(t, phpFixtureRun(t, "php-conflict", capped))
	if base.Recommended != "8.4.x" || base.RecommendedReason != "enough_support" || base.Evaluated != "8.4.x" ||
		!slices.ContainsFunc(base.Impact, func(r facts.RuntimeImpact) bool {
			return r.Package == "zz/easy" && r.Line == "8.3" && r.Reason == "excludes_line"
		}) {
		t.Errorf("capped: target %s (%s), evaluated %s, impact %+v", base.Recommended, base.RecommendedReason, base.Evaluated, base.Impact)
	}
}

// cappedPyPI serves a Python fixture's registry with a locked release's Requires-Python set.
func cappedPyPI(t *testing.T, registry adviceTransport, name, version, requires string) adviceTransport {
	return func(req *http.Request) (*http.Response, error) {
		resp, err := registry(req)
		if err != nil || resp.StatusCode != 200 {
			return resp, err
		}
		defer resp.Body.Close()
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		}
		var doc map[string]any
		if err := json.Unmarshal(data, &doc); err != nil {
			t.Fatal(err)
		}
		info, _ := doc["info"].(map[string]any)
		var files []any
		switch {
		case info["name"] == name && info["version"] == version:
			files, _ = doc["urls"].([]any)
			info["requires_python"] = requires
		case info["name"] == name:
			releases, _ := doc["releases"].(map[string]any)
			files, _ = releases[version].([]any)
		}
		for _, file := range files {
			file.(map[string]any)["requires_python"] = requires
		}
		data, err = json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		return releaseReply(data)
	}
}

// TestRuntimeTargetPythonStepDown: 3.11 is the smallest line with more than six months of support for
// Python 3.9. A fix that needs 3.13 makes 3.13 the target. When each of the three lines that Audit tries
// has blockers, it is the smallest one with the fewest.
func TestRuntimeTargetPythonStepDown(t *testing.T) {
	parallel(t)
	registry := pythonFixtureRegistry(t, "python-eol-plan", nil)
	entry, p := projectionOf(t, pythonFixtureRun(t, "python-eol-plan", registry, nil))
	base := entry.Runtime
	if base.Recommended != "3.13.x" || base.RecommendedReason != "enough_support" || p.Line != "3.13" || base.Fallback != nil {
		t.Errorf("target %s (%s), projection %s, fallback %+v, limits %v", base.Recommended, base.RecommendedReason, p.Line, base.Fallback, base.Limits)
	}
	if entry.Plan.Actions[0].Target != base.Recommended {
		t.Errorf("runtime action %+v", entry.Plan.Actions[0])
	}

	refused := cappedPyPI(t, cappedPyPI(t, registry, "zz-tool", "3.0.0", ">=3.8"), "zz-easy", "1.0.0", ">=3.8,!=3.11.*")
	stepped := pythonFixtureRun(t, "python-eol-plan", refused, nil)
	entry, p = projectionOf(t, stepped)
	base = entry.Runtime
	if base.Recommended != "3.12.x" || p.Line != "3.12" || len(p.Blockers) != 0 || !slices.Equal(base.Limits, []string{"projection_blocked:3.11"}) ||
		base.RecommendedEOL != "2028-10" || entry.Plan.Actions[0].Target != "3.12.x" {
		t.Errorf("not on 3.11: target %s until %s, projection %s %+v, limits %v", base.Recommended, base.RecommendedEOL, p.Line, p.Blockers, base.Limits)
	}

	replay := filepath.Join(t.TempDir(), "replay")
	expect(t, 0, replayEnv(t, lifecycleTime), "ingest", "--raw", filepath.Join(stepped, "raw"), "--out", replay)
	if !bytes.Equal(get(t, filepath.Join(stepped, companionName)), get(t, filepath.Join(replay, companionName))) {
		t.Error("raw replay changed the Python target or its blockers")
	}

	for needed, target := range map[string]string{">=3.8": "3.11.x", ">=3.13": "3.13.x"} {
		capped := cappedPyPI(t, cappedPyPI(t, registry, "zz-tool", "3.0.0", needed), "zz-easy", "1.0.0", ">=3.8,<3.11")
		entry, p = projectionOf(t, pythonFixtureRun(t, "python-eol-plan", capped, nil))
		base = entry.Runtime
		if base.Recommended != target || p.Line+".x" != target || len(p.Blockers) != 1 || !slices.Contains(base.Limits, "projection_lines_bounded") ||
			slices.Contains(base.Limits, "projection_blocked:"+p.Line) || slices.Contains(base.Limits, "projection_blocked:3.14") {
			t.Errorf("a fix needs %s: target %s, projection %s %+v, limits %v", needed, base.Recommended, p.Line, p.Blockers, base.Limits)
		}
	}
}

// TestRuntimeTargetViews: the report, summary.md, the digest, audit query runtime and
// findings.runtimes state the target and its reason. The lifecycle row describes the schedule, so it
// keeps the newest line and the smallest one with a year of support.
func TestRuntimeTargetViews(t *testing.T) {
	parallel(t)
	out := nodeFixtureRun(t, "node-ordering", nil)
	var f model.Findings
	if err := json.Unmarshal(get(t, filepath.Join(out, "findings.json")), &f); err != nil {
		t.Fatal(err)
	}
	row := runtimeRow(t, f, ".", "local", "")
	if row.Suggested != "26" || row.SuggestedReason != "newest_maintained" || row.Fallback != "24" || row.FallbackEnd != "2028-04-30" {
		t.Errorf("lifecycle row %+v", row)
	}
	summary := string(get(t, filepath.Join(out, "summary.md")))
	for _, want := range []string{"target `24.x` (`enough_support`)", "(`newest_maintained`); fallback `24` until `2028-04-30`"} {
		if !strings.Contains(summary, want) {
			t.Errorf("summary.md lacks %q", want)
		}
	}
	html := string(get(t, filepath.Join(out, "report.html")))
	for _, want := range []string{"target 24.x (enough_support)", "<code>newest_maintained</code>", "fallback <code>24 until 2028-04-30</code>"} {
		if !strings.Contains(html, want) {
			t.Errorf("report.html lacks %q", want)
		}
	}
	digest := string(get(t, filepath.Join(out, "digest.md")))
	if !strings.Contains(digest, "evaluated on `24.x`; target `24.x` (`enough_support`)") {
		t.Errorf("digest.md runtime clause: %s", digest)
	}
	found := false
	for _, line := range bytes.Split(bytes.TrimSpace(get(t, filepath.Join(out, "dependencies.jsonl"))), []byte("\n")) {
		var raw map[string]json.RawMessage
		if json.Unmarshal(line, &raw) != nil || raw["runtime"] == nil {
			continue
		}
		var rt map[string]string
		_ = json.Unmarshal(raw["runtime"], &rt)
		if rt["recommended"] == "24.x" && rt["recommended_reason"] == "enough_support" && rt["fallback"] == "" {
			found = true
		}
	}
	if !found {
		t.Error("dependencies.jsonl has no runtime record with the target and its reason")
	}
	query := strings.Join(queryRuntimeLines(t, out), "\n")
	for _, want := range []string{`"suggested_reason":"newest_maintained"`, `"fallback":"24"`, `"recommended_reason":"enough_support"`} {
		if !strings.Contains(query, want) {
			t.Errorf("audit query runtime lacks %s", want)
		}
	}
}

func TestRuntimeTargetViewsKeepBoundEvaluation(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		current, target, engine string
	}{
		{"24.11.1", "26.x", ">=24"},
		{"26.1.0", "", ">=26 <26.9"},
	} {
		t.Run(tc.current, func(t *testing.T) {
			out := nodeFixtureRun(t, "node-ordering", func(target string) {
				put(t, filepath.Join(target, ".nvmrc"), []byte(tc.current+"\n"))
				withLockedNodeEngines(t, "zz-capped", tc.engine)(target)
			})
			base := baselineOf(t, out)
			if base.Evaluated != tc.current || base.Recommended != tc.target {
				t.Fatalf("target %s, evaluated on %s", base.Recommended, base.Evaluated)
			}
			digest := string(get(t, filepath.Join(out, digestName)))
			want := "`" + tc.current + "` (supported), from `.nvmrc`"
			if tc.target != "" {
				want += "; target `" + tc.target + "`"
			}
			if !strings.Contains(digest, want) {
				t.Errorf("digest conflates bound release and target: %s", digest)
			}
			query := strings.Join(queryRuntimeLines(t, out), "\n")
			if strings.Contains(query, `"package":"zz-capped"`) {
				t.Errorf("the current release was incorrectly blocked: %s", query)
			}
			if base.Upgrade != "" || len(base.Limits) != 0 {
				t.Errorf("a supported line has no upgrade and no limit: %+v", base)
			}
		})
	}
}

// TestRuntimeTargetReplay: a raw replay reproduces the companion on its saved
// snapshot. A bundle captured on a snapshot without Node.js LTS starts, as the legacy snapshot
// and snapshots saved before 19H are, counts every released line, and keeps its target on replay after
// the build's snapshot gains them.
// A bundle frozen by evaluator 11 before 19H is refused on plain replay and re-evaluated.
func TestRuntimeTargetReplay(t *testing.T) {
	out := nodeFixtureRun(t, "node-ordering", nil)
	replay := filepath.Join(t.TempDir(), "replay")
	expect(t, 0, replayEnv(t, lifecycleTime), "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
	if !bytes.Equal(get(t, filepath.Join(out, companionName)), get(t, filepath.Join(replay, companionName))) {
		t.Error("raw replay changed the companion")
	}
	t.Run("previously recorded bundle", testPreviousRuntimeTargetReplay)
	current := embeddedSnapshot()
	useSnapshot(t, withoutLTS(t, current))
	saved := nodeFixtureRun(t, "node-ordering", nil)
	base := baselineOf(t, saved)
	if base.Recommended != "24.x" || base.RecommendedReason != "enough_support" {
		t.Errorf("snapshot without LTS: target %s (%s)", base.Recommended, base.RecommendedReason)
	}
	useSnapshot(t, current)
	again := filepath.Join(t.TempDir(), "again")
	expect(t, 0, replayEnv(t, lifecycleTime), "ingest", "--raw", filepath.Join(saved, "raw"), "--out", again)
	legacy := filepath.Join(t.TempDir(), "legacy-reevaluation")
	expect(t, 0, replayEnv(t, lifecycleTime), "ingest", "--raw", "../testdata/recommendations/legacy10/raw", "--out", legacy, "--reevaluate")
	legacyBase := runtimeOf(t, legacy)
	if legacyBase.ScheduleSHA256 != freshness.Legacy().SHA256() || legacyBase.RecommendedReason != "enough_support" ||
		legacyBase.Recommended != "24.x" {
		t.Errorf("legacy reevaluation: %+v", legacyBase)
	}
	for _, name := range []string{companionName, "findings.json"} {
		if !bytes.Equal(get(t, filepath.Join(saved, name)), get(t, filepath.Join(again, name))) {
			t.Errorf("replay on a snapshot with LTS starts changed %s", name)
		}
	}
}

func testPreviousRuntimeTargetReplay(t *testing.T) {
	for _, tc := range []struct {
		name, previous, target, reason string
	}{
		{"node-ordering", "24.x", "24.x", "enough_support"},
		{"python-eol-plan", "3.12.x", "3.13.x", "enough_support"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			saved := filepath.Join("..", "testdata", "runtime", "pre-target", tc.name)
			original := baselineOf(t, saved)
			if original.Recommended != tc.previous || original.RecommendedReason != "" || original.Fallback != nil {
				t.Fatalf("fixture changed: %+v", original)
			}
			queryRuntimeLines(t, saved)
			env := replayEnv(t, lifecycleTime)
			refuseOlderEvaluator(t, env, saved)
			migrated := filepath.Join(t.TempDir(), "reevaluated")
			expect(t, 0, env, "ingest", "--raw", filepath.Join(saved, "raw"), "--out", migrated, "--reevaluate")
			if base := baselineOf(t, migrated); base.Recommended != tc.target || base.RecommendedReason != tc.reason ||
				base.Fallback != nil || base.ScheduleSHA256 != original.ScheduleSHA256 {
				t.Errorf("reevaluated baseline: %+v", base)
			}
		})
	}
}

// refuseOlderEvaluator: a plain replay of a bundle frozen by evaluator 11, before 19H, is refused
// and names --reevaluate.
func refuseOlderEvaluator(t *testing.T, env Env, saved string) {
	t.Helper()
	got := expect(t, 3, env, "ingest", "--raw", filepath.Join(saved, "raw"), "--out", filepath.Join(t.TempDir(), "replay"))
	if !strings.Contains(got.stderr, "saved candidate evaluator 11 differs") || !strings.Contains(got.stderr, "--reevaluate") {
		t.Errorf("plain replay of an evaluator-11 bundle: %s", got.stderr)
	}
}

func TestRuntimeTargetReplayWithoutDestination(t *testing.T) {
	parallel(t)
	expired := time.Date(2034, 1, 1, 0, 0, 0, 0, time.UTC)
	env := replayEnv(t, expired)
	for _, name := range []string{"node-ordering", "python-eol-plan"} {
		t.Run(name, func(t *testing.T) {
			saved := filepath.Join("..", "testdata", "runtime", "pre-target", "expired", name)
			before := baselineOf(t, saved)
			if before.Recommended != "" || before.Fallback != nil ||
				!slices.Contains(before.Limits, "no_line_with_twelve_months") ||
				slices.Contains(before.Limits, "no_maintained_line") {
				t.Fatalf("want a frozen baseline without a destination: %+v", before)
			}
			queryRuntimeLines(t, saved)
			refuseOlderEvaluator(t, env, saved)

			current := filepath.Join(t.TempDir(), "current")
			expect(t, 0, env, "ingest", "--raw", filepath.Join(saved, "raw"), "--reevaluate", "--out", current)
			if base := baselineOf(t, current); base.Recommended != "" || base.Fallback != nil ||
				!slices.Contains(base.Limits, "no_maintained_line") {
				t.Fatalf("want an adaptive baseline without a destination: %+v", base)
			}
			again := filepath.Join(t.TempDir(), "current-replay")
			expect(t, 0, env, "ingest", "--raw", filepath.Join(current, "raw"), "--out", again)
			if !bytes.Equal(get(t, filepath.Join(current, companionName)), get(t, filepath.Join(again, companionName))) {
				t.Error("replay changed the modern empty companion")
			}

			tampered := filepath.Join(t.TempDir(), "tampered")
			copyTree(t, current, tampered)
			file := filepath.Join(tampered, companionName)
			editJSON(t, file, func(doc map[string]any) {
				runtime := doc["candidates"].([]any)[0].(map[string]any)["runtime"].(map[string]any)
				runtime["limits"] = append(runtime["limits"].([]any), "modified_saved_limit")
			})
			sha := digest(get(t, file))
			findingsFile := filepath.Join(tampered, "findings.json")
			editJSON(t, findingsFile, func(doc map[string]any) {
				doc["remediation"].(map[string]any)["sha256"] = sha
			})
			rewriteManifest(t, tampered, func(doc map[string]any) {
				doc["remediation"].(map[string]any)["sha256"] = sha
				doc["advisory_evidence"].(map[string]any)["sha256"] = digest(get(t, findingsFile))
			})
			rejected := expect(t, 3, env, "ingest", "--raw", filepath.Join(tampered, "raw"), "--out", filepath.Join(t.TempDir(), "refused"))
			if !strings.Contains(rejected.stderr, "remediation evidence does not match the audit inputs") {
				t.Errorf("wrong tamper diagnosis: %s", rejected.stderr)
			}
		})
	}
}

func TestRuntimeTargetEmptyShape(t *testing.T) {
	s := withoutLTS(t, embeddedSnapshot())
	limits := map[bool]string{false: "no_maintained_line", true: "no_line_with_twelve_months"}
	for _, tc := range []struct {
		runtime                string
		at                     time.Time
		historical, wantLegacy bool
	}{
		{"node", time.Date(2034, 1, 1, 0, 0, 0, 0, time.UTC), false, false},
		{"php", time.Date(2030, 6, 1, 0, 0, 0, 0, time.UTC), true, true},
		{"python", time.Date(2032, 6, 1, 0, 0, 0, 0, time.UTC), true, true},
	} {
		t.Run(tc.runtime, func(t *testing.T) {
			base, _ := buildBaseline(s, tc.runtime, "", "", tc.at, nil, false, nil, tc.historical)
			if base.Recommended != "" || base.Fallback != nil || !slices.Contains(base.Limits, limits[tc.historical]) {
				t.Fatalf("want an empty baseline: %+v", base)
			}
			companion, err := encodeCompanion(copyCompanion{Candidates: []facts.ProjectCandidates{{Runtime: base}}}, false)
			if err != nil {
				t.Fatal(err)
			}
			b := bundle{Manifest: manifest{CandidateEvaluationVersion: new(runtimeScheduleEvaluator),
				CandidateAssessedAt: tc.at.Format(time.RFC3339), RuntimeSchedules: &runtimeSchedules{SHA256: s.SHA256()}}, schedule: s}
			if err := b.checkBaselineSchedules(companion); err != nil || b.legacyRuntimeTargets != tc.wantLegacy {
				t.Errorf("older target shape = %t, want %t, error %v", b.legacyRuntimeTargets, tc.wantLegacy, err)
			}
		})
	}
}

// withoutLTS is a snapshot without lts_start, as one saved before 19H.
func withoutLTS(t *testing.T, s *freshness.Snapshot) *freshness.Snapshot {
	t.Helper()
	var doc freshness.Snapshot
	if err := json.Unmarshal(s.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	for i := range doc.Runtimes {
		for j := range doc.Runtimes[i].Lines {
			doc.Runtimes[i].Lines[j].LTSStart = nil
		}
	}
	stripped, err := freshness.LoadSnapshot(freshness.Canonical(&doc))
	if err == nil {
		err = stripped.Validate()
	}
	if err != nil {
		t.Fatal(err)
	}
	return stripped
}
