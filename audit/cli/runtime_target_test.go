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

// TestRuntimeTargetNode: an end-of-life Node.js pin moves to the newest LTS line, 26
// at 2026-12-12, and the fallback is 24, the smallest line with twelve months left.
func TestRuntimeTargetNode(t *testing.T) {
	out := nodeFixtureRun(t, "node-ordering", nil)
	base := baselineOf(t, out)
	if base.Recommended != "26.x" || base.RecommendedEOL != "2029-04-30" || base.RecommendedReason != "newest_maintained" ||
		base.Evaluated != "26.x" {
		t.Errorf("target %s until %s (%s), evaluated %s", base.Recommended, base.RecommendedEOL, base.RecommendedReason, base.Evaluated)
	}
	if f := base.Fallback; f == nil || f.Line != "24.x" || f.End != "2028-04-30" || f.EndPrecision != "day" || f.Impact == nil {
		t.Errorf("fallback %+v", f)
	}
	plan := readRecommendationCompanion(t, out).Candidates[0].Plan
	if plan == nil || len(plan.Actions) == 0 || plan.Actions[0].Action != "runtime-upgrade" || plan.Actions[0].Target != "26.x" {
		t.Errorf("plan %+v", plan)
	}
}

// TestRuntimeTargetMeetsLockedMinimum: a locked package needing Node 26 is admitted by
// the target, so the limit recommended_below_locked_minimum is gone and the fallback is 26; one
// needing 27, which no maintained line admits, keeps the limit and leaves no fallback.
func TestRuntimeTargetMeetsLockedMinimum(t *testing.T) {
	allow26 := func(target string) {
		editJSON(t, filepath.Join(target, "package-lock.json"), func(doc map[string]any) {
			doc["packages"].(map[string]any)["node_modules/zz-legacy"].(map[string]any)["engines"] = map[string]any{"node": ">=14 <20 || >=26"}
		})
	}
	base := baselineOf(t, nodeFixtureRun(t, "node-floor", allow26))
	if base.Recommended != "26.x" || slices.Contains(base.Limits, "recommended_below_locked_minimum") || fallbackLine(base) != "26.x" ||
		slices.ContainsFunc(base.Impact, func(r facts.RuntimeImpact) bool { return r.Line == "26" && r.Reason == "requires_newer" }) {
		t.Errorf("node-floor: target %s, fallback %s, limits %v, impact %+v", base.Recommended, fallbackLine(base), base.Limits, base.Impact)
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
	if base.Recommended != "26.x" || base.Fallback != nil || !slices.Contains(base.Limits, "every_maintained_line_excluded") ||
		!slices.Contains(base.Limits, "no_compatible_fallback") || !slices.ContainsFunc(base.Impact, func(r facts.RuntimeImpact) bool {
		return r.Package == "zz-legacy" && r.Line == "26" && r.Reason == "excludes_line"
	}) {
		t.Errorf("original fixture with an incompatible locked package: %+v", base)
	}

	ownMinimum := func(target string) {
		editJSON(t, filepath.Join(target, "package-lock.json"), func(doc map[string]any) {
			doc["packages"].(map[string]any)[""].(map[string]any)["engines"] = map[string]any{"node": ">=27"}
		})
	}
	base = baselineOf(t, nodeFixtureRun(t, "node-ordering", ownMinimum))
	if base.Recommended != "26.x" || fallbackLine(base) != "24.x" || slices.Contains(base.Limits, "recommended_below_locked_minimum") ||
		!slices.ContainsFunc(base.Impact, func(r facts.RuntimeImpact) bool {
			return r.Location == "package.json" && r.Line == "26" && r.Reason == "requires_newer"
		}) {
		t.Errorf("project minimum: target %s, fallback %s, limits %v, impact %+v", base.Recommended, fallbackLine(base), base.Limits, base.Impact)
	}
}

// TestRuntimeTargetStepsDown: a locked package whose upper bound excludes Node 26 steps
// the target down to 24 with the reason, and its row on line 26 explains the step.
func TestRuntimeTargetStepsDown(t *testing.T) {
	out := nodeFixtureRun(t, "node-ordering", withLockedNodeEngines(t, "zz-capped", ">=18 <26"))
	base := baselineOf(t, out)
	if base.Recommended != "24.x" || base.RecommendedReason != "stepped_down:excludes_line" || base.Evaluated != "24.x" ||
		fallbackLine(base) != "24.x" {
		t.Errorf("target %s (%s), evaluated %s, fallback %s", base.Recommended, base.RecommendedReason, base.Evaluated, fallbackLine(base))
	}
	if !slices.ContainsFunc(base.Impact, func(r facts.RuntimeImpact) bool {
		return r.Package == "zz-capped" && r.Line == "26" && r.Reason == "excludes_line"
	}) || slices.ContainsFunc(base.Impact, func(r facts.RuntimeImpact) bool { return r.Package == "zz-capped" && r.Line == "24" }) {
		t.Errorf("impact %+v", base.Impact)
	}
	// The project's own engines range is what the move edits: it never blocks the target.
	own := func(target string) {
		editJSON(t, filepath.Join(target, "package-lock.json"), func(doc map[string]any) {
			doc["packages"].(map[string]any)[""].(map[string]any)["engines"] = map[string]any{"node": ">=18 <21"}
		})
	}
	if base := baselineOf(t, nodeFixtureRun(t, "node-ordering", own)); base.Recommended != "26.x" || base.RecommendedReason != "newest_maintained" {
		t.Errorf("own range: target %s (%s)", base.Recommended, base.RecommendedReason)
	}
}

// TestRuntimeTargetPHP: PHP targets the newest supported branch, 8.6, with fallback
// 8.3; a locked package's require.php cap below 8.6 steps the target down to 8.5.
func TestRuntimeTargetPHP(t *testing.T) {
	base := baselineOf(t, phpFixtureRun(t, "php-conflict", nil))
	if base.Recommended != "8.6.x" || base.RecommendedReason != "newest_maintained" || base.Evaluated != "8.6.x" || fallbackLine(base) != "8.3.x" {
		t.Errorf("php-conflict: target %s (%s), evaluated %s, fallback %s", base.Recommended, base.RecommendedReason, base.Evaluated, fallbackLine(base))
	}
	capped := func(target string) {
		editJSON(t, filepath.Join(target, "composer.lock"), func(doc map[string]any) {
			for _, p := range doc["packages"].([]any) {
				if pkg := p.(map[string]any); pkg["name"] == "zz/easy" {
					pkg["require"].(map[string]any)["php"] = ">=8.1 <8.6"
				}
			}
		})
	}
	if base.Fallback != nil {
		for _, tc := range []struct {
			line string
			rows []facts.RuntimeImpact
		}{{"8.6", base.Impact}, {"8.3", base.Fallback.Impact}} {
			if !slices.ContainsFunc(tc.rows, func(r facts.RuntimeImpact) bool {
				return r.Location == "composer.json config.platform" && r.Line == tc.line && r.Requires == "8.1.27"
			}) {
				t.Errorf("PHP %s impact omits the platform pin: %+v", tc.line, tc.rows)
			}
		}
	}
	base = baselineOf(t, phpFixtureRun(t, "php-conflict", capped))
	if base.Recommended != "8.5.x" || base.RecommendedReason != "stepped_down:excludes_line" || base.Evaluated != "8.5.x" ||
		!slices.ContainsFunc(base.Impact, func(r facts.RuntimeImpact) bool {
			return r.Package == "zz/easy" && r.Line == "8.6" && r.Reason == "excludes_line"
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

// TestRuntimeTargetPythonStepDown: Python targets the newest released line, 3.15,
// with fallback 3.12 projected beside it; a locked release capped below 3.15 steps the target
// down to 3.14; capped below 3.12, three lines are projected, none is free of blockers and the
// target stays 3.15.
func TestRuntimeTargetPythonStepDown(t *testing.T) {
	registry := pythonFixtureRegistry(t, "python-eol-plan", nil)
	entry, p := projectionOf(t, pythonFixtureRun(t, "python-eol-plan", registry, nil))
	base := entry.Runtime
	if base.Recommended != "3.15.x" || base.RecommendedReason != "newest_maintained" || p.Line != "3.15" ||
		base.Fallback == nil || base.Fallback.Line != "3.12.x" || base.Fallback.Projection == nil || base.Fallback.Projection.Line != "3.12" {
		t.Errorf("target %s (%s), projection %s, fallback %+v", base.Recommended, base.RecommendedReason, p.Line, base.Fallback)
	}
	if entry.Plan.Actions[0].Target != "3.15.x" {
		t.Errorf("runtime action %+v", entry.Plan.Actions[0])
	}

	stepped := pythonFixtureRun(t, "python-eol-plan", cappedPyPI(t, registry, "zz-easy", "1.0.0", ">=3.8,<3.15"), nil)
	entry, p = projectionOf(t, stepped)
	base = entry.Runtime
	if base.Recommended != "3.14.x" || base.RecommendedReason != "stepped_down:projection_blockers" || p.Line != "3.14" ||
		len(p.Blockers) != 0 || !slices.Contains(base.Limits, "projection_blocked:3.15") || base.RecommendedEOL != "2030-10" ||
		entry.Plan.Actions[0].Target != "3.14.x" || base.Fallback == nil || base.Fallback.Projection == nil {
		t.Errorf("capped <3.15: target %s (%s) until %s, projection %s %+v, limits %v, fallback %+v", base.Recommended,
			base.RecommendedReason, base.RecommendedEOL, p.Line, p.Blockers, base.Limits, base.Fallback)
	}

	replay := filepath.Join(t.TempDir(), "replay")
	expect(t, 0, replayEnv(t, lifecycleTime), "ingest", "--raw", filepath.Join(stepped, "raw"), "--out", replay)
	if !bytes.Equal(get(t, filepath.Join(stepped, companionName)), get(t, filepath.Join(replay, companionName))) {
		t.Error("raw replay changed the stepped-down Python target or its blockers")
	}

	entry, p = projectionOf(t, pythonFixtureRun(t, "python-eol-plan", cappedPyPI(t, registry, "zz-easy", "1.0.0", ">=3.8,<3.12"), nil))
	base = entry.Runtime
	want := []string{"projection_blocked:3.14", "projection_blocked:3.12", "projection_lines_bounded"}
	for _, limit := range want {
		if !slices.Contains(base.Limits, limit) {
			t.Errorf("capped <3.12: limit %s missing from %v", limit, base.Limits)
		}
	}
	if base.Recommended != "3.15.x" || base.RecommendedReason != "newest_maintained" || p.Line != "3.15" || len(p.Blockers) == 0 ||
		slices.ContainsFunc(base.Limits, func(l string) bool { return strings.HasPrefix(l, "projection_blocked:3.13") }) ||
		base.Fallback == nil || base.Fallback.Projection == nil || len(base.Fallback.Projection.Blockers) == 0 {
		t.Errorf("capped <3.12: target %s (%s), projection %s %+v, limits %v", base.Recommended, base.RecommendedReason, p.Line, p.Blockers, base.Limits)
	}

	fallbackOnly := cappedPyPI(t, registry, "zz-easy", "1.0.0", ">=3.8,<3.13")
	fallbackOnly = cappedPyPI(t, fallbackOnly, "zz-tool", "3.0.0", ">=3.12")
	entry, p = projectionOf(t, pythonFixtureRun(t, "python-eol-plan", fallbackOnly, nil))
	base = entry.Runtime
	if base.Recommended != "3.12.x" || p.Line != "3.12" || base.Fallback == nil || base.Fallback.Projection == nil ||
		base.Fallback.Projection.Line != p.Line || !slices.Equal(base.Fallback.Projection.Blockers, p.Blockers) {
		t.Errorf("same target and fallback: target %s, projection %s, fallback %+v", base.Recommended, p.Line, base.Fallback)
	}
}

// TestRuntimeTargetViews: the report, summary.md, the digest, audit query runtime and
// findings.runtimes state the target, its reason and the fallback.
func TestRuntimeTargetViews(t *testing.T) {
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
	for _, want := range []string{"target `26.x` (`newest_maintained`), fallback `24.x`", "(`newest_maintained`); fallback `24` until `2028-04-30`"} {
		if !strings.Contains(summary, want) {
			t.Errorf("summary.md lacks %q", want)
		}
	}
	html := string(get(t, filepath.Join(out, "report.html")))
	for _, want := range []string{"target 26.x (newest_maintained), fallback 24.x", "<code>newest_maintained</code>", "fallback <code>24 until 2028-04-30</code>"} {
		if !strings.Contains(html, want) {
			t.Errorf("report.html lacks %q", want)
		}
	}
	digest := string(get(t, filepath.Join(out, "digest.md")))
	if !strings.Contains(digest, "evaluated on `26.x`; target `26.x` (`newest_maintained`; fallback `24.x`)") {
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
		if rt["recommended"] == "26.x" && rt["recommended_reason"] == "newest_maintained" && rt["fallback"] == "24.x" && rt["fallback_eol"] == "2028-04-30" {
			found = true
		}
	}
	if !found {
		t.Error("dependencies.jsonl has no runtime record with the target, its reason and the fallback")
	}
	query := strings.Join(queryRuntimeLines(t, out), "\n")
	for _, want := range []string{`"suggested_reason":"newest_maintained"`, `"fallback":"24"`, `"recommended_reason":"newest_maintained"`,
		`"fallback":{"line":"24.x","end":"2028-04-30"`} {
		if !strings.Contains(query, want) {
			t.Errorf("audit query runtime lacks %s", want)
		}
	}
}

func TestRuntimeTargetViewsKeepBoundEvaluation(t *testing.T) {
	for _, tc := range []struct {
		current, target, engine string
	}{
		{"24.11.1", "26.x", ">=24"},
		{"26.1.0", "26.x", ">=26 <26.9"},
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
			if !strings.Contains(digest, "`"+tc.current+"` (supported); target `"+tc.target+"`") {
				t.Errorf("digest conflates bound release and target: %s", digest)
			}
			query := strings.Join(queryRuntimeLines(t, out), "\n")
			if strings.Contains(query, `"package":"zz-capped"`) {
				t.Errorf("the current release was incorrectly blocked: %s", query)
			}
			if tc.current == "26.1.0" && !slices.Contains(base.Limits, "every_maintained_line_excluded") {
				t.Errorf("missing prospective target exclusion: %+v", base)
			}
		})
	}
}

// TestRuntimeTargetReplay: a raw replay reproduces the companion on its saved
// snapshot. A bundle captured on a snapshot without Node.js LTS starts, as the legacy snapshot
// and snapshots saved before 19H are, names the fallback as its target with
// stepped_down:lts_unrecorded and keeps it on replay after the build's snapshot gains them.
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
	if base.Recommended != "24.x" || base.RecommendedReason != "stepped_down:lts_unrecorded" || fallbackLine(base) != "24.x" {
		t.Errorf("snapshot without LTS: target %s (%s), fallback %s", base.Recommended, base.RecommendedReason, fallbackLine(base))
	}
	useSnapshot(t, current)
	again := filepath.Join(t.TempDir(), "again")
	expect(t, 0, replayEnv(t, lifecycleTime), "ingest", "--raw", filepath.Join(saved, "raw"), "--out", again)
	legacy := filepath.Join(t.TempDir(), "legacy-reevaluation")
	expect(t, 0, replayEnv(t, lifecycleTime), "ingest", "--raw", "../testdata/recommendations/legacy10/raw", "--out", legacy, "--reevaluate")
	legacyBase := runtimeOf(t, legacy)
	if legacyBase.ScheduleSHA256 != freshness.Legacy().SHA256() || legacyBase.RecommendedReason != "stepped_down:lts_unrecorded" ||
		legacyBase.Recommended != "24.x" || fallbackLine(legacyBase) != "24.x" {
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
		{"node-ordering", "24.x", "24.x", "stepped_down:lts_unrecorded"},
		{"python-eol-plan", "3.12.x", "3.15.x", "newest_maintained"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			saved := filepath.Join("..", "testdata", "runtime", "pre-target", tc.name)
			original := baselineOf(t, saved)
			if original.Recommended != tc.previous || original.RecommendedReason != "" || original.Fallback != nil {
				t.Fatalf("fixture changed: %+v", original)
			}
			queryRuntimeLines(t, saved)
			out := filepath.Join(t.TempDir(), "replay")
			env := replayEnv(t, lifecycleTime)
			expect(t, 0, env, "ingest", "--raw", filepath.Join(saved, "raw"), "--out", out)
			for _, name := range []string{companionName, "findings.json"} {
				if !bytes.Equal(get(t, filepath.Join(saved, name)), get(t, filepath.Join(out, name))) {
					t.Errorf("plain replay changed %s", name)
				}
			}
			migrated := filepath.Join(t.TempDir(), "reevaluated")
			expect(t, 0, env, "ingest", "--raw", filepath.Join(saved, "raw"), "--out", migrated, "--reevaluate")
			if base := baselineOf(t, migrated); base.Recommended != tc.target || base.RecommendedReason != tc.reason ||
				base.Fallback == nil || base.ScheduleSHA256 != original.ScheduleSHA256 {
				t.Errorf("reevaluated baseline: %+v", base)
			}
		})
	}
}

func TestRuntimeTargetReplayWithoutDestination(t *testing.T) {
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
			replay := filepath.Join(t.TempDir(), "replay")
			expect(t, 0, env, "ingest", "--raw", filepath.Join(saved, "raw"), "--out", replay)
			for _, file := range []string{companionName, "findings.json"} {
				if !bytes.Equal(get(t, filepath.Join(saved, file)), get(t, filepath.Join(replay, file))) {
					t.Errorf("plain replay of the expired baseline changed %s", file)
				}
			}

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
			copyTree(t, saved, tampered)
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
	for _, tc := range []struct {
		runtime                string
		at                     time.Time
		historical, wantLegacy bool
	}{
		{"node", time.Date(2029, 6, 1, 0, 0, 0, 0, time.UTC), false, false},
		{"php", time.Date(2030, 6, 1, 0, 0, 0, 0, time.UTC), true, true},
		{"python", time.Date(2032, 6, 1, 0, 0, 0, 0, time.UTC), true, true},
	} {
		t.Run(tc.runtime, func(t *testing.T) {
			base, _ := buildBaseline(s, tc.runtime, "", "", tc.at, nil, false, nil, tc.historical)
			if base.Recommended != "" || base.Fallback != nil || !slices.Contains(base.Limits, "no_line_with_twelve_months") {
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
