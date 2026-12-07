package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestCopyCompanionReplay(t *testing.T) {
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	out := filepath.Join(dir, "run")
	env := testEnv()
	expect(t, 0, env, "run", "--target", target, "--out", out)
	original := findings(t, out)
	data := get(t, filepath.Join(out, companionName))
	rawPath := filepath.Join(out, filepath.FromSlash(rawCompanion))
	if original.Remediation == nil || original.Remediation.Path != companionName ||
		original.Remediation.SHA256 != digest(data) || !bytes.Equal(get(t, rawPath), data) {
		t.Fatal("companion is not bound to raw and findings evidence")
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
	for _, name := range []string{"report.html", "summary.md"} {
		body := get(t, filepath.Join(out, name))
		if !bytes.Contains(body, []byte("Installed copy details are unavailable.")) {
			t.Errorf("%s lacks missing-companion notice", name)
		}
	}
}

func TestCopyCompanionPublication(t *testing.T) {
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
		"lru-cache@^11":"~11.2.7","peer-host":{"@angular/core":"$@angular/core"},"foo":"$foo","parent":{".":"2.0.0"}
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
	if !slices.Equal(scoped.UncapturedOverrides, []string{"@angular/core", "foo", "lru-cache", "parent"}) || len(scoped.Reasons) != 0 || len(scoped.Overrides) != 0 {
		t.Fatalf("scoped overrides were not held per package: %+v", scoped)
	}
	var unknown copyDeclarations
	unknown.readOverrides(root, "unknown.json")
	if !slices.Equal(unknown.Reasons, []string{"overrides_incompletely_captured"}) {
		t.Fatalf("an override npm does not define did not hold the project: %+v", unknown)
	}
}

func TestRepeatAuditWithEvidenceUnderTarget(t *testing.T) {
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
