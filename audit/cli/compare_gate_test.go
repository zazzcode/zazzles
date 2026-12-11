package cli

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/compare"
)

func assertGate(t *testing.T, before, after, objective string, reasons ...string) {
	t.Helper()
	flags := []string{"--gate"}
	if objective != "" {
		flags = append(flags, "--objective", objective)
	}
	code := 0
	if len(reasons) > 0 {
		code = 4
	}
	run := expect(t, code, testEnv(), compareArgs(before, after, flags...)...)
	summary := decodeSummary(t, run.stdout)
	if summary.ComparisonID == "" {
		t.Fatal("the gate did not preserve the comparison receipt")
	}
	if code == 0 {
		return
	}
	var hold struct {
		Error   string   `json:"error"`
		Reasons []string `json:"reasons"`
	}
	if err := json.Unmarshal([]byte(run.stderr), &hold); err != nil || hold.Error != "promotion_held" {
		t.Fatalf("gate diagnostic = %q (%v)", run.stderr, err)
	}
	for _, reason := range reasons {
		if !slices.Contains(hold.Reasons, reason) {
			t.Errorf("gate reasons %v missing %s", hold.Reasons, reason)
		}
	}
}

func TestResolvedGateNode(t *testing.T) {
	for _, tc := range []struct{ tool, baseline, after string }{
		{"npm", "npm/base", "npm/fix-one"},
		{"pnpm", "pnpm/workspace-oracle/before", "pnpm/workspace-oracle/after"},
	} {
		t.Run(tc.tool, func(t *testing.T) {
			fakeTools(t, "npm", "pnpm")
			root := t.TempDir()
			frozen := func(name, fixture string) string {
				t.Helper()
				dir := filepath.Join("../testdata/compare", fixture)
				return frozenContext(t, root, tc.tool, name, nil, filepath.Join(dir, "all.json"), filepath.Join(dir, "prod.json"))
			}
			base := auditFixture(t, tc.baseline, frozen("base", tc.baseline))
			after := auditFixture(t, tc.after, frozen("after", tc.after))
			live := auditFixture(t, tc.baseline, tc.tool)
			wrong := auditFixture(t, tc.after, frozen("wrong", tc.baseline))
			assertGate(t, base, base, "")
			assertGate(t, base, live, "", "no_common_frozen_source")
			assertGate(t, base, wrong, "", "no_common_frozen_source", "new_advisories")
			assertGate(t, base, after, "", "new_advisories")
			if tc.tool == "pnpm" {
				summary, rows, _ := compareStream(t, base, after)
				var objective string
				for _, row := range rows {
					if row.Kind != compare.KindAdvisory || row.Subject != "zz-dup" || row.Outcome != compare.OutcomeCleared {
						continue
					}
					targets := []map[string]string{{
						"dir": ".", "ecosystem": "pnpm", "unit": "copy", "id": row.Before.Units[0].ID, "advisory": row.Advisory.Key,
					}}
					objective = workspaceObjective(t, summary.BeforeID, "bounded", map[string]any{"targets": targets})
					break
				}
				if objective == "" {
					t.Fatal("workspace fixture did not clear the duplicate")
				}
				assertGate(t, base, after, objective, "new_advisories")
				tree := cloneFixture(t, t.TempDir(), "compare/"+tc.baseline)
				lock := filepath.Join(tree, "pnpm-lock.yaml")
				put(t, lock, []byte(strings.ReplaceAll(string(get(t, lock)), "zz-boot", "zz-other-boot")))
				changedBoot := auditTarget(t, tree, filepath.Join(t.TempDir(), "bundle"), frozen("boot", tc.baseline))
				assertGate(t, base, changedBoot, "", "unaudited_lock_document_changed")
			}
		})
	}
}

func TestResolvedGateCaptureIntegrity(t *testing.T) {
	fakeTools(t, "npm")
	fixtures := "../testdata/compare/npm/base/"
	root := t.TempDir()
	reports := []string{fixtures + "all.json", fixtures + "prod.json"}
	before := auditFixture(t, "npm/base", frozenContext(t, root, "npm", "before", nil, reports...))
	otherFeed := frozenContext(t, root, "npm", "other-feed", func(o map[string]any) {
		different := []byte("a separate feed snapshot")
		put(t, filepath.Join(root, "other.bin"), different)
		o["feed_fixture_file"], o["feed_fixture_sha256"] = "other.bin", digest(different)
		for _, receipt := range o["receipts"].([]map[string]string) {
			receipt["fixture_sha256"] = digest(different)
		}
	}, reports...)
	assertGate(t, before, auditFixture(t, "npm/base", otherFeed), "", "no_common_frozen_source")

	target := cloneFixture(t, t.TempDir(), "compare/npm/base")
	after, build := filepath.Join(t.TempDir(), "bundle"), filepath.Join(root, "other-build")
	put(t, build, []byte("a separate Audit executable"))
	env := testEnv()
	env.executable = func() (string, error) { return build, nil }
	expect(t, 0, env, "run", "--target", target, "--out", after, "--no-input",
		"--comparison-context", frozenContext(t, root, "npm", "other-build-context", nil, reports...))
	assertGate(t, before, after, "", "audit_build_unmatched")
}

func TestResolvedGateComposer(t *testing.T) {
	fakeTools(t)
	before := composerBundle(t, "before", 1, 1, false)
	after := composerBundle(t, "after", 1, 0, false)
	s := compareSummary(t, before, after)
	o := func(scope string) string {
		return writeJSON(t, filepath.Join(t.TempDir(), "objective.json"), map[string]any{
			"schema": compare.ObjectiveSchema, "kind": "all", "before_id": s.BeforeID, "scope": scope,
			"projects": []map[string]any{{"dir": ".", "ecosystem": "php", "members": []string{"."}}},
		})
	}
	assertGate(t, before, after, o("prod"))
	assertGate(t, before, after, o("all"), "objective_open")
}

func TestResolvedGatePython(t *testing.T) {
	fakeTools(t)
	root := t.TempDir()
	capture := func(name, tree, scan, version string, exit int) string {
		project := cloneFixture(t, t.TempDir(), "compare/python/"+tree)
		report := filepath.Join("../testdata/compare/python", scan, "all.json")
		pythonTool(t, "pip-audit", version, "", get(t, report), exit)
		context := frozenContext(t, root, "python", name, nil, report)
		return auditTarget(t, project, filepath.Join(t.TempDir(), "bundle"), context)
	}
	before := capture("before", "before", "before", "2.10.1", 1)
	after := capture("after", "after", "after", "2.10.1", 0)
	newDetector := capture("new-detector", "after", "after", "2.10.2", 0)
	omitted := capture("omitted", "before", "after", "2.10.1", 0)
	s := compareSummary(t, before, after)
	objective := writeJSON(t, filepath.Join(root, "objective.json"), map[string]any{
		"schema": compare.ObjectiveSchema, "kind": "all", "before_id": s.BeforeID, "scope": "all",
		"projects": []map[string]any{{"dir": ".", "ecosystem": "python", "members": []string{"."}}},
	})
	assertGate(t, before, after, objective)
	assertGate(t, before, newDetector, objective, "detector_version_changed")
	assertGate(t, before, before, objective, "objective_open")
	assertGate(t, before, omitted, objective, "inconclusive_advisories")
}
