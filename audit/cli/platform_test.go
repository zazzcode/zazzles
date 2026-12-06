package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestPlatformDeclarationReplay(t *testing.T) {
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	put(t, filepath.Join(target, "compose.yaml"), []byte("services:\n  db:\n    image: mongo:4.4\n"))
	env := testEnv()
	out := filepath.Join(dir, "capture")
	expect(t, 0, env, "run", "--target", target, "--out", out, "--no-input")
	f := findings(t, out)
	if f.Platform == nil || len(f.Platform.Images) != 1 || len(f.Platform.Services) != 1 ||
		f.Platform.Services[0].Version != "4.4" || f.Platform.Services[0].Status != "end-of-life" {
		t.Fatalf("missing known database lifecycle: %+v", f.Platform)
	}
	if !bytes.Contains(get(t, filepath.Join(out, "report.html")), []byte("Database server lifecycle")) ||
		!bytes.Contains(get(t, filepath.Join(out, "summary.md")), []byte("Database and image declarations")) {
		t.Fatal("platform declarations missing from one of the reports")
	}
	if err := os.RemoveAll(target); err != nil {
		t.Fatal(err)
	}
	replay := filepath.Join(dir, "replay")
	expect(t, 0, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
	got := findings(t, replay)
	if !reflect.DeepEqual(got.Platform, f.Platform) || !reflect.DeepEqual(got.Totals, f.Totals) {
		t.Fatal("replay changed platform evidence or dependency totals")
	}
}

func TestContainerOnlyPlatformCoverage(t *testing.T) {
	fakeTools(t)
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	put(t, filepath.Join(target, "Dockerfile"), []byte("FROM alpine:3.20 AS build\nFROM scratch\n"))
	out := filepath.Join(dir, "audit")
	got := invoke(testEnv(), "run", "--target", target, "--out", out, "--no-input")
	if got.code != 0 && got.code != 3 {
		t.Fatalf("audit exited %d: %s", got.code, got.stderr)
	}
	f := findings(t, out)
	if len(f.Projects) != 0 || f.Platform == nil || len(f.Platform.Images) != 2 {
		t.Fatalf("missing container-only image declarations: %+v", f.Platform)
	}
}

func TestPHPRuntimeEvidenceInput(t *testing.T) {
	fakeTools(t)
	dir := t.TempDir()
	target := cloneFixture(t, dir, "composer/vuln-symfony")
	evidence := filepath.Join(dir, "php.json")
	data := []byte(`{"project":".","environment":"local","php":"8.6.0","ext_mongodb":"2.1.0"}`)
	put(t, evidence, data)
	out := filepath.Join(dir, "audit")
	env := testEnv()
	expect(t, 2, env, "run", "--target", target, "--out", out, "--php-runtime-evidence", evidence, "--php-runtime-evidence", evidence)
	got := invoke(env, "run", "--target", target, "--out", out, "--no-input", "--php-runtime-evidence", evidence)
	if got.code != 0 && got.code != 3 {
		t.Fatalf("audit exited %d: %s", got.code, got.stderr)
	}
	f := findings(t, out)
	if f.Platform == nil || len(f.Platform.PHPRuntimes) != 1 ||
		f.Platform.PHPRuntimes[0].ExtMongoDB != "2.1.0" || f.Platform.PHPRuntimes[0].SHA256 != digest(data) {
		t.Fatalf("unexpected external PHP runtime evidence: %+v", f.Platform)
	}
	if err := os.Remove(evidence); err != nil {
		t.Fatal(err)
	}
	replayed := filepath.Join(dir, "replay")
	expect(t, got.code, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", replayed)
	if !reflect.DeepEqual(findings(t, replayed).Platform, f.Platform) {
		t.Fatal("replay lost supplied runtime evidence")
	}
}

func TestPlatformComposerDriverRequirements(t *testing.T) {
	fakeTools(t)
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	put(t, filepath.Join(target, "composer.json"), []byte(`{"name":"example/app","require":{"mongodb/mongodb":"^1.20"}}`))
	put(t, filepath.Join(target, "composer.lock"), []byte(`{"packages":[{"name":"mongodb/mongodb","version":"1.20.0","require":{"php":"^8.1","ext-mongodb":"^1.20"}}],"packages-dev":[]}`))
	put(t, filepath.Join(target, "compose.yaml"), []byte("services:\n  db:\n    image: mongo:7.0\n"))
	out := filepath.Join(dir, "audit")
	result := invoke(testEnv(), "run", "--target", target, "--out", out, "--no-input")
	if result.code != 0 && result.code != 3 || !bytes.Contains([]byte(result.stdout), []byte("report.html")) {
		t.Fatalf("audit did not publish the compatibility report: %+v", result)
	}
	f := findings(t, out)
	if f.Platform == nil || len(f.Platform.Drivers) != 1 || len(f.Platform.Compatibility) == 0 ||
		f.Platform.Compatibility[0].RuntimeSource != "composer.lock" {
		t.Fatalf("missing Composer requirement provenance: %+v", f.Platform)
	}
}
