package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/compare"
)

const frozenProfileFixture = "compare/npm/frozen-loop"

func TestFrozenProfilePublicRoundTrip(t *testing.T) {
	startLog := fakeTools(t, "npm")
	root := t.TempDir()
	target := cloneFixture(t, root, frozenProfileFixture+"/start")
	snapshot := filepath.Join(root, "frozen")
	catalog := filepath.Join("../testdata", frozenProfileFixture, "catalog.json")
	startContext := writeJSON(t, filepath.Join(root, "start.json"), frozenProfileDeclaration(
		map[string]any{"class": "saved_outputs"}))
	start := filepath.Join(root, "start-bundle")
	expect(t, 0, testEnv(), "run", "--target", target, "--out", start, "--no-input",
		"--comparison-context", startContext, "--export-frozen-input", snapshot,
		"--frozen-catalog", catalog, "--frozen-catalog-sha256", digest(get(t, catalog)))
	for _, pass := range []string{"audit --json --include=dev", "audit --json --omit=dev"} {
		if n := strings.Count(string(get(t, startLog)), "\t"+pass+"\t"); n != 2 {
			t.Errorf("%s ran %d times for two roots", pass, n)
		}
	}

	t.Run("invalid export", func(t *testing.T) {
		for _, tc := range []struct{ name, rangeValue, reason string }{
			{"unsupported advisory range", "1.x", "unsupported frozen npm advisory range"},
			{"start report disagreement", "<1.0.0", "start_reconciliation_failed"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				body := bytes.Replace(get(t, catalog), []byte("<2.0.0"), []byte(tc.rangeValue), 1)
				dir := t.TempDir()
				badCatalog := filepath.Join(dir, "catalog.json")
				put(t, badCatalog, body)
				badSnapshot := filepath.Join(dir, "export")
				got := invoke(testEnv(), "run", "--target", target, "--out", filepath.Join(dir, "bundle"),
					"--no-input", "--comparison-context", startContext, "--export-frozen-input", badSnapshot,
					"--frozen-catalog", badCatalog, "--frozen-catalog-sha256", digest(body))
				if got.code == 0 || !strings.Contains(got.stderr, tc.reason) {
					t.Fatalf("invalid catalog was not held, exit %d stderr=%q", got.code, got.stderr)
				}
				if _, err := os.Stat(filepath.Join(badSnapshot, "snapshot.json")); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("invalid catalog exported a snapshot: %v", err)
				}
			})
		}
	})

	alternate := filepath.Join(root, "alternate-frozen")
	alternateContext := frozenProfileDeclaration(map[string]any{"class": "saved_outputs"})
	alternateContext["lineage"] = "unrelated-frozen-loop"
	alternateDeclaration := writeJSON(t, filepath.Join(root, "alternate.json"), alternateContext)
	expect(t, 0, testEnv(), "run", "--target", target, "--out", filepath.Join(root, "alternate-bundle"), "--no-input",
		"--comparison-context", alternateDeclaration, "--export-frozen-input", alternate,
		"--frozen-catalog", catalog, "--frozen-catalog-sha256", digest(get(t, catalog)))

	env := frozenProfileDenyExternal(t)
	snapshotFile := filepath.Join(snapshot, "snapshot.json")
	for _, name := range []string{snapshot, snapshotFile} {
		info, err := os.Stat(name)
		if err != nil {
			t.Fatal(err)
		}
		if mode := info.Mode().Perm(); mode&0077 != 0 {
			t.Errorf("frozen export exposes %s with mode %04o", filepath.Base(name), mode)
		}
	}
	declaration := func(dir, file, sha string, edit func(map[string]any)) string {
		t.Helper()
		doc := frozenProfileDeclaration(map[string]any{
			"class": "frozen_fixture", "feed_fixture": "synthetic-frozen-loop",
			"feed_fixture_file": file, "feed_fixture_sha256": sha,
		})
		if edit != nil {
			edit(doc)
		}
		return writeJSON(t, filepath.Join(dir, "replay.json"), doc)
	}
	snapshotHash := digest(get(t, snapshotFile))
	context := declaration(root, snapshotFile, snapshotHash, nil)
	runArgs := func(tree, out, context string) []string {
		return []string{"run", "--target", tree, "--out", out, "--frozen-input", "--comparison-context", context}
	}
	replay := func(tree string) string {
		t.Helper()
		out := filepath.Join(t.TempDir(), "bundle")
		expect(t, 0, env, runArgs(tree, out, context)...)
		return out
	}
	base := replay(target)
	capture, err := readCapture(get(t, filepath.Join(base, contextPath)))
	if err != nil {
		t.Fatal(err)
	}
	if capture.Observed.Profile != "local_npm_snapshot_v1" {
		t.Errorf("captured comparison profile = %q, want local_npm_snapshot_v1", capture.Observed.Profile)
	}
	_, rows, _ := compareStream(t, start, base)
	assertFrozenProfileOutcomes(t, rows, map[string][]string{compare.OutcomeRemaining: {"frozen-risk"}})

	fixed := cloneFixture(t, t.TempDir(), frozenProfileFixture+"/start")
	editFrozenProfileTree(t, fixed, ".", "frozen-risk", "2.0.0", false, false)
	fixedBundle := replay(fixed)
	assertGate(t, base, fixedBundle, "")
	_, rows, _ = compareStream(t, base, fixedBundle)
	assertFrozenProfileOutcomes(t, rows, map[string][]string{compare.OutcomeCleared: {"frozen-risk"}})

	regressed := cloneFixture(t, t.TempDir(), frozenProfileFixture+"/start")
	editFrozenProfileTree(t, regressed, ".", "frozen-risk", "2.0.0", false, false)
	editFrozenProfileTree(t, regressed, "tools", "frozen-unrelated", "1.0.0", true, false)
	bad := replay(regressed)
	assertGate(t, base, bad, "", "new_advisories")
	summary, rows, lines := compareStream(t, base, bad)
	assertFrozenProfileOutcomes(t, rows, map[string][]string{
		compare.OutcomeCleared: {"frozen-risk"}, compare.OutcomeNew: {"frozen-unrelated"},
	})
	checkTally(t, "whole workspace", summary.Counts.Copy.Whole, compare.Tally{BeforeAffected: 1, AfterAffected: 1, Cleared: 1, New: 1})
	for _, row := range rows {
		if row.Kind == compare.KindAdvisory && row.Outcome == compare.OutcomeNew &&
			(row.Project.Dir != "tools" || len(row.After.Units) != 1 || row.After.Units[0].Scope != "dev") {
			t.Errorf("unexpected position or scope of regression: %+v", row)
		}
	}
	_, _, again := compareStream(t, replay(target), replay(regressed))
	if !slices.Equal(lines[1:], again[1:]) {
		t.Error("repeated frozen matches changed decision rows")
	}

	t.Run("fail closed", func(t *testing.T) {
		for _, tc := range []struct {
			name, reason string
			changeTree   func(string)
			editContext  func(map[string]any)
			swapSnapshot bool
		}{
			{name: "unobserved version", reason: "unobserved frozen version: frozen-risk@3.0.0", changeTree: func(tree string) {
				editFrozenProfileTree(t, tree, ".", "frozen-risk", "3.0.0", false, false)
			}},
			{name: "missing package coverage", reason: "missing frozen package coverage: frozen-missing", changeTree: func(tree string) {
				editFrozenProfileTree(t, tree, "tools", "frozen-missing", "1.0.0", true, false)
			}},
			{name: "incomplete graph", reason: "graph", changeTree: func(tree string) {
				editFrozenProfileTree(t, tree, ".", "frozen-missing", "1.0.0", false, true)
			}},
			{name: "manifest does not match upgraded lock", reason: "npm manifest and lock disagree", changeTree: func(tree string) {
				original := filepath.Join("..", "testdata", frozenProfileFixture, "start", "package.json")
				put(t, filepath.Join(tree, "package.json"), get(t, original))
			}},
			{name: "upgrade violates persisted selector", reason: "resolved version violates its declared selector", changeTree: func(tree string) {
				original := filepath.Join("..", "testdata", frozenProfileFixture, "start", "package.json")
				put(t, filepath.Join(tree, "package.json"), get(t, original))
				lockPath := filepath.Join(tree, "package-lock.json")
				var lock map[string]any
				if err := json.Unmarshal(get(t, lockPath), &lock); err != nil {
					t.Fatal(err)
				}
				entries := lock["packages"].(map[string]any)
				entry := entries[""].(map[string]any)
				entry["dependencies"].(map[string]any)["frozen-risk"] = "1.0.0"
				writeJSON(t, lockPath, lock)
			}},
			{name: "alternative authoritative lock", reason: "input_inventory_changed", changeTree: func(tree string) {
				put(t, filepath.Join(tree, "npm-shrinkwrap.json"), get(t, filepath.Join(tree, "package-lock.json")))
			}},
			{name: "unproven override", reason: "unsupported npm overrides", changeTree: func(tree string) {
				path := filepath.Join(tree, "package.json")
				var manifest map[string]any
				if err := json.Unmarshal(get(t, path), &manifest); err != nil {
					t.Fatal(err)
				}
				manifest["overrides"] = map[string]string{"frozen-safe": "2.0.0"}
				writeJSON(t, path, manifest)
			}},
			{name: "unsupported ecosystem", reason: "unsupported ecosystem in whole-workspace capture", changeTree: func(tree string) {
				put(t, filepath.Join(tree, "requirements.txt"), []byte("synthetic-package==1.0.0\n"))
			}},
			{name: "swapped snapshot", reason: "snapshot_digest_mismatch", swapSnapshot: true},
			{name: "mismatched lineage", reason: "snapshot_binding_mismatch", editContext: func(doc map[string]any) {
				doc["lineage"] = "unrelated-frozen-loop"
			}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				dir := t.TempDir()
				tree := cloneFixture(t, dir, frozenProfileFixture+"/start")
				editFrozenProfileTree(t, tree, ".", "frozen-risk", "2.0.0", false, false)
				if tc.changeTree != nil {
					tc.changeTree(tree)
				}
				file := snapshotFile
				if tc.swapSnapshot {
					file = filepath.Join(alternate, "snapshot.json")
				}
				context := declaration(dir, file, snapshotHash, tc.editContext)
				out := filepath.Join(dir, "bundle")
				got := invoke(env, runArgs(tree, out, context)...)
				if got.code == 0 || !strings.Contains(got.stderr, tc.reason) {
					t.Fatalf("exit %d, want frozen hold %q; stdout=%q stderr=%q", got.code, tc.reason, got.stdout, got.stderr)
				}
				if _, err := os.Stat(out); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("failed match published a bundle: %v", err)
				}
			})
		}
	})

	t.Run("modified receipt", func(t *testing.T) {
		bundle := filepath.Join(t.TempDir(), "bundle")
		copyTree(t, fixedBundle, bundle)
		path := filepath.Join(bundle, contextPath)
		capture, err := readCapture(get(t, path))
		if err != nil {
			t.Fatal(err)
		}
		receipts := capture.Declared.EvidenceOrigin.Receipts
		if len(receipts) != 4 {
			t.Fatalf("captured %d match receipts, want one per root and scope", len(receipts))
		}
		receipts[0].ResponseSHA256 = digest([]byte("replacement response"))
		writeJSON(t, path, capture)
		got := expect(t, 3, env, compareArgs(base, bundle, "--gate")...)
		if got.stdout != "" || !strings.Contains(got.stderr, "comparison-context") {
			t.Fatalf("modified receipt emitted decision data: stdout=%q stderr=%q", got.stdout, got.stderr)
		}
	})
}

func frozenProfileDenyExternal(t *testing.T) Env {
	t.Helper()
	bin := t.TempDir()
	log := filepath.Join(t.TempDir(), "process-calls")
	t.Setenv("PATH", bin)
	t.Setenv("FROZEN_PROFILE_CALL_LOG", log)
	cache := t.TempDir()
	t.Setenv("ZAZZLES_AUDIT_CACHE", cache)
	saved := http.DefaultTransport
	http.DefaultTransport = failingTransport(t)
	t.Cleanup(func() { http.DefaultTransport = saved })
	for _, command := range []string{"npm", "pnpm", "node", "corepack", "composer", "php", "pip-audit", "pip", "uv", "python", "python3", "curl", "git"} {
		script := []byte("#!/bin/sh\nprintf '%s %s\\n' \"$0\" \"$*\" >> \"$FROZEN_PROFILE_CALL_LOG\"\nexit 93\n")
		if err := os.WriteFile(filepath.Join(bin, command), script, 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		data, err := os.ReadFile(log)
		if !errors.Is(err, os.ErrNotExist) {
			t.Errorf("frozen replay used process dispatch: %q (%v)", data, err)
		}
		entries, err := os.ReadDir(cache)
		if err != nil || len(entries) != 0 {
			t.Errorf("frozen replay touched the empty cache: %v (%v)", entries, err)
		}
	})
	env := testEnv()
	env.advisoryTransport, env.packageTransport = failingTransport(t), failingTransport(t)
	return env
}

func assertFrozenProfileOutcomes(t *testing.T, rows []compare.Row, want map[string][]string) {
	t.Helper()
	if got := advisoryOutcomes(rows); !equalOutcomes(got, want) {
		t.Errorf("frozen advisory outcomes = %v, want %v", got, want)
	}
}

func editFrozenProfileTree(t *testing.T, tree, root, name, version string, dev, omitInstall bool) {
	t.Helper()
	dir := filepath.Join(tree, root)
	read := func(name string) map[string]any {
		t.Helper()
		var doc map[string]any
		if err := json.Unmarshal(get(t, filepath.Join(dir, name)), &doc); err != nil {
			t.Fatal(err)
		}
		return doc
	}
	section := "dependencies"
	if dev {
		section = "devDependencies"
	}
	manifest := read("package.json")
	manifest[section].(map[string]any)[name] = version
	writeJSON(t, filepath.Join(dir, "package.json"), manifest)
	lock := read("package-lock.json")
	packages := lock["packages"].(map[string]any)
	packages[""].(map[string]any)[section].(map[string]any)[name] = version
	if !omitInstall {
		copy := map[string]any{
			"version":  version,
			"resolved": "https://registry.npmjs.org/" + name + "/-/" + name + "-" + version + ".tgz",
		}
		if dev {
			copy["dev"] = true
		}
		packages["node_modules/"+name] = copy
	}
	writeJSON(t, filepath.Join(dir, "package-lock.json"), lock)
}

func frozenProfileDeclaration(origin map[string]any) map[string]any {
	return map[string]any{
		"schema": "zazzles.audit.comparison-context/v1", "kind": "declaration",
		"lineage": "frozen-loop-synthetic", "baseline_revision": "frozen-loop-start",
		"project_roots":   []string{".", "tools"},
		"resolver":        map[string]any{"executable": "npm", "version": "12.2.0"},
		"runtime":         []map[string]string{{"runtime": "node 24", "platform": "linux-x64"}},
		"evidence_origin": origin,
	}
}
