package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func TestCopyCompanionReplay(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	out := filepath.Join(dir, "run")
	env := testEnv()
	expect(t, 0, env, "run", "--target", target, "--out", out)
	original := findings(t, out)
	data := get(t, filepath.Join(out, companionName))
	// The bundle holds the companion once, at the top level; raw/run.json records its digest.
	rawPath := filepath.Join(out, companionName)
	if _, err := os.Stat(filepath.Join(out, filepath.FromSlash(rawCompanion))); !os.IsNotExist(err) ||
		original.Remediation == nil || original.Remediation.Path != companionName || original.Remediation.SHA256 != digest(data) {
		t.Fatal("companion is not bound to the findings evidence or is duplicated under raw/")
	}
	var companion copyCompanion
	if err := json.Unmarshal(data, &companion); err != nil || len(companion.Projects) != 1 ||
		len(companion.Projects[0].Copies) == 0 || len(companion.Projects[0].Records) == 0 {
		t.Fatalf("missing installed copy evidence: %v", err)
	}
	ingested := filepath.Join(dir, "external")
	expect(t, 0, env, "ingest", "--target", target, "--out", ingested,
		"--npm-all", filepath.Join(target, "all.json"), "--npm-prod", filepath.Join(target, "prod.json"))
	if !bytes.Equal(get(t, filepath.Join(ingested, companionName)), data) {
		t.Fatal("external ingest and live run disagree on saved copy evidence")
	}
	replayed := filepath.Join(dir, "replayed")
	expect(t, 0, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", replayed)
	if !bytes.Equal(get(t, filepath.Join(replayed, companionName)), data) {
		t.Fatal("replay changed the installed copy companion")
	}
	put(t, rawPath, append(bytes.Clone(data), ' '))
	expect(t, 3, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", filepath.Join(dir, "bad-digest"))
	put(t, rawPath, data)
	manifestPath := filepath.Join(out, "raw", "run.json")
	saved := get(t, manifestPath)
	var manifest manifest
	if err := json.Unmarshal(saved, &manifest); err != nil {
		t.Fatal(err)
	}
	companion.Projects[0].Copies[0].Location = "node_modules/unrelated-copy"
	tampered, err := json.Marshal(companion)
	if err != nil {
		t.Fatal(err)
	}
	manifest.Remediation.SHA256 = digest(tampered)
	put(t, rawPath, tampered)
	saveManifest := func() {
		t.Helper()
		payload, err := json.Marshal(manifest)
		if err != nil {
			t.Fatal(err)
		}
		put(t, manifestPath, payload)
	}
	saveManifest()
	expect(t, 3, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", filepath.Join(dir, "bad-location"))
	manifest.Remediation.Path = "../remediation.json"
	saveManifest()
	expect(t, 3, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", filepath.Join(dir, "unsafe-path"))
	put(t, manifestPath, saved)
	if err := os.Truncate(rawPath, copyByteLimit+1); err != nil {
		t.Fatal(err)
	}
	expect(t, 3, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", filepath.Join(dir, "oversized"))
	put(t, rawPath, data)
	if err := os.Remove(filepath.Join(out, companionName)); err != nil {
		t.Fatal(err)
	}
	expect(t, 0, env, "report", "--out", out)
	// 09: summary.md carries the digest's first screen; the notice stays in report.html.
	for _, name := range []string{"report.html"} {
		body := get(t, filepath.Join(out, name))
		if !bytes.Contains(body, []byte("Installed copy details are unavailable.")) {
			t.Errorf("%s lacks missing-companion notice", name)
		}
	}
}

func TestCopyCompanionPublication(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	out := filepath.Join(dir, "run")
	env := testEnv()
	expect(t, 0, env, "run", "--target", target, "--out", out)
	previous := get(t, filepath.Join(out, companionName))
	err := publish(out, []string{companionName, "findings.json"}, true, func(stage string) error {
		return os.WriteFile(filepath.Join(stage, companionName), []byte("new copy evidence"), 0644)
	})
	if err == nil || !bytes.Equal(get(t, filepath.Join(out, companionName)), previous) {
		t.Fatal("failed publication did not preserve the prior companion")
	}
	expect(t, 3, env, "run", "--target", target, "--out", out, "--ecosystems", "pnpm", "--replace")
	current := findings(t, out)
	if _, err := os.Lstat(filepath.Join(out, companionName)); !os.IsNotExist(err) ||
		current.Remediation == nil || current.Remediation.Path != "" || current.Totals.Copies != nil {
		t.Fatal("replacement retained stale copy coverage")
	}
}

func TestCopyDeclarationsProjection(t *testing.T) {
	dir := t.TempDir()
	put(t, filepath.Join(dir, "package.json"), []byte(`{
		"scripts":{"test":"private-script-text"},
		"overrides":{"safe-package":"~1.2.3","nested":{"child":"1.0.0"},"private":"https://example.invalid/secret"}
	}`))
	put(t, filepath.Join(dir, "scoped.json"), []byte(`{"overrides":{
		"lru-cache@^11":"~11.2.7","zz-r@>=1.0.0 <1.6.0":">=1.6.0","peer-host":{"@angular/core":"$@angular/core"},"foo":"$foo","parent":{".":"2.0.0"}
	}}`))
	put(t, filepath.Join(dir, "unknown.json"), []byte(`{"overrides":{"not a package":"1.0.0"}}`))
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	var declarations copyDeclarations
	declarations.readOverrides(root, "package.json")
	data, err := json.Marshal(declarations)
	if err != nil {
		t.Fatal(err)
	}
	saved, ok := loadCopyDeclarations(data)
	// A nested override and a non-registry override are held for the packages they pin, not
	// for the whole project, and the projection keeps only their names.
	if !ok || saved.Overrides["safe-package"] != "~1.2.3" || len(saved.Overrides) != 1 ||
		!slices.Equal(saved.UncapturedOverrides, []string{"child", "private"}) || len(saved.Reasons) != 0 ||
		bytes.Contains(data, []byte("secret")) || bytes.Contains(data, []byte("private-script-text")) {
		t.Fatalf("unexpected projection: %s", data)
	}
	var scoped copyDeclarations
	scoped.readOverrides(root, "scoped.json")
	// A `$name` reference, top level or nested, forces every copy of the package onto the root spec, so it is held (rule C2).
	if !slices.Equal(scoped.UncapturedOverrides, []string{"@angular/core", "foo", "lru-cache", "parent", "zz-r"}) || len(scoped.Reasons) != 0 || len(scoped.Overrides) != 0 {
		t.Fatalf("scoped overrides were not held per package: %+v", scoped)
	}
	var unknown copyDeclarations
	unknown.readOverrides(root, "unknown.json")
	if !slices.Equal(unknown.Reasons, []string{"overrides_incompletely_captured"}) {
		t.Fatalf("an override npm does not define did not hold the project: %+v", unknown)
	}
}

func TestRepeatAuditWithEvidenceUnderTarget(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	target := cloneFixture(t, t.TempDir(), "npm/mixed")
	outputs := filepath.Join(target, ".zazzles", "ephemeral")
	env := testEnv()
	for _, name := range []string{"baseline", "fresh"} {
		out := filepath.Join(outputs, name)
		expect(t, 0, env, "run", "--target", target, "--out", out, "--no-input")
		f := findings(t, out)
		if len(f.Projects) != 1 || f.Projects[0].Dir != "." || f.Projects[0].Status != "audited" {
			t.Fatalf("audit discovered its prior evidence as a project: %+v", f.Projects)
		}
	}
}

func TestStableCopyIDs(t *testing.T) {
	parallel(t)
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	// An alias of the direct dependency beside the dependency itself.
	var manifest, lock map[string]any
	for file, value := range map[string]*map[string]any{"package.json": &manifest, "package-lock.json": &lock} {
		if err := json.Unmarshal(get(t, filepath.Join(target, file)), value); err != nil {
			t.Fatal(err)
		}
	}
	alias := "npm:" + recommendationDirect + "@1.0.0"
	manifest["dependencies"].(map[string]any)["zazzles-alias"] = alias
	packages := lock["packages"].(map[string]any)
	packages[""].(map[string]any)["dependencies"].(map[string]any)["zazzles-alias"] = alias
	packages["node_modules/zazzles-alias"] = map[string]any{"name": recommendationDirect, "version": "1.0.0",
		"resolved": "https://registry.npmjs.org/" + recommendationDirect + "/-/" + recommendationDirect + "-1.0.0.tgz"}
	for file, value := range map[string]any{"package.json": manifest, "package-lock.json": lock} {
		data, _ := json.Marshal(value)
		put(t, filepath.Join(target, file), data)
	}
	first, second, replay := filepath.Join(dir, "first"), filepath.Join(dir, "second"), filepath.Join(dir, "replay")
	recommendationRun(t, env, target, first)
	recommendationRun(t, env, target, second)
	expect(t, 0, env, "ingest", "--raw", first, "--out", replay)
	data := get(t, filepath.Join(first, companionName))
	if !bytes.Equal(data, get(t, filepath.Join(second, companionName))) || !bytes.Equal(data, get(t, filepath.Join(replay, companionName))) {
		t.Fatal("copy IDs differ across runs or replay")
	}
	companion := readRecommendationCompanion(t, first)
	ids, anchors := map[string]string{}, map[string]bool{}
	for _, c := range companion.Projects[0].Copies {
		if c.ID == "" || c.Anchor == "" || anchors[c.Anchor] || slices.Contains(slices.Collect(maps.Values(ids)), c.ID) {
			t.Fatalf("copy %s has a missing or repeated ID or anchor", c.Location)
		}
		ids[c.Location], anchors[c.Anchor] = c.ID, true
	}
	if !anchors["package.json>"+recommendationDirect] || !anchors["package.json>zazzles-alias"] {
		t.Fatalf("the alias and the package it resolves to do not have distinct anchors: %v", anchors)
	}
	recommendations := *companion.Candidates[0].Recommendations
	checked := 0
	for _, r := range recommendations {
		for _, c := range append(slices.Clone(r.Covered), r.Remaining...) {
			if c.Copy != ids[c.Location] || c.Copy == "" {
				t.Errorf("%s at %s carries copy %q, want %q", r.ID, c.Location, c.Copy, ids[c.Location])
			}
			checked++
		}
	}
	plan := companion.Candidates[0].Plan
	if checked == 0 || plan == nil || len(plan.Covered) == 0 || len(plan.CoveredCopies) != len(plan.Covered) {
		t.Fatalf("plan covered copies: %+v", plan)
	}
	for i, location := range plan.Covered {
		if plan.CoveredCopies[i] != ids[location] {
			t.Errorf("plan.covered_copies[%d] = %s, want the copy at %s", i, plan.CoveredCopies[i], location)
		}
	}
	for _, c := range plan.Remaining {
		if c.Copy != ids[c.Location] {
			t.Errorf("plan remaining %s carries copy %q", c.Location, c.Copy)
		}
	}
	// plan.covered stays a list of location strings.
	var raw struct {
		Candidates []struct {
			Plan struct {
				Covered []string `json:"covered"`
			} `json:"plan"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(data, &raw); err != nil || !slices.Equal(raw.Candidates[0].Plan.Covered, plan.Covered) {
		t.Fatalf("plan.covered is not a list of strings: %v", err)
	}
}

func TestCompanionLimitIgnoresPretty(t *testing.T) {
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	full := filepath.Join(dir, "full")
	recommendationRun(t, env, target, full)
	compactSize := len(get(t, filepath.Join(full, companionName)))
	serial(t)
	saved := companionLimit
	t.Cleanup(func() { companionLimit = saved })
	// Between the compact and the indented size: both encodings keep the candidates. Below the
	// compact size: both drop them alike.
	for _, tc := range []struct {
		limit int
		kept  bool
	}{{compactSize + compactSize/4, true}, {compactSize - 1, false}} {
		companionLimit = tc.limit
		compact, pretty := filepath.Join(dir, fmt.Sprint("compact-", tc.limit)), filepath.Join(dir, fmt.Sprint("pretty-", tc.limit))
		recommendationRun(t, env, target, compact)
		recommendationRun(t, env, target, pretty, "--pretty")
		if tc.kept && len(get(t, filepath.Join(pretty, companionName))) <= tc.limit {
			t.Fatal("the indented companion fits the limit; the case proves nothing")
		}
		a, b := readRecommendationCompanion(t, compact), readRecommendationCompanion(t, pretty)
		if !reflect.DeepEqual(a, b) || (len(a.Candidates) > 0) != tc.kept {
			t.Fatalf("limit %d: compact keeps %d candidate sections, pretty %d, want kept=%v", tc.limit, len(a.Candidates), len(b.Candidates), tc.kept)
		}
		if !reflect.DeepEqual(findings(t, compact).Remediation.Projects, findings(t, pretty).Remediation.Projects) {
			t.Fatalf("limit %d: project statuses differ between compact and pretty", tc.limit)
		}
	}
}
