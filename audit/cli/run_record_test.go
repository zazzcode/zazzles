package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime/debug"
	"slices"
	"strings"
	"testing"
)

func TestRunRecord(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	setenv(t, "CI", "private-ci-environment-value")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	out := filepath.Join(dir, "first")
	env := testEnv()
	env.IsTerminal = func() bool { return true }
	expect(t, 0, env, "run", "--target", target, "--out", out,
		"--scope", "prod", "--ecosystems", "pnpm,npm,npm", "--sources", "kev,osv,kev",
		"--max-age", "1h", "--timeout", "37s", "--package-freshness",
		"--package-freshness-include", "z-package", "--package-freshness-include", "a-package")
	record := findings(t, out).Run
	if record == nil || record.Command != "run" || record.Options == nil || record.PromptAllowed == nil || *record.PromptAllowed {
		t.Fatalf("incomplete run provenance: %+v", record)
	}
	wantArgs := []string{
		"--scope=prod", "--ecosystems=npm,pnpm", "--sources=kev,osv", "--offline=true",
		"--max-age=1h0m0s", "--remediation-facts=false", "--inspect-artifacts=false",
		"--package-freshness=true", "--package-freshness-include=a-package",
		"--package-freshness-include=z-package", "--timeout=37s", "--no-input=false",
	}
	if !slices.Equal(record.Args, wantArgs) {
		t.Fatalf("args = %v, want %v", record.Args, wantArgs)
	}
	data, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{target, out, "private-ci-environment-value", "--target", "--out", "--replace"} {
		if strings.Contains(string(data), forbidden) {
			t.Errorf("record contains invocation-only data %q", forbidden)
		}
	}
	raw, err := readBundle(filepath.Join(out, "raw"))
	if err != nil || !reflect.DeepEqual(raw.Manifest.Run, record) {
		t.Fatalf("manifest provenance differs: %v", err)
	}
	second := filepath.Join(dir, "second")
	expect(t, 0, env, append([]string{"run", "--target", target, "--out", second}, record.Args...)...)
	if got := findings(t, second).Run.Options; !reflect.DeepEqual(got, record.Options) {
		t.Fatalf("recorded flags did not reconstruct options: %+v vs %+v", got, record.Options)
	}
}

func TestRunRecordTools(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	env := testEnv()
	revision := strings.Repeat("a", 40)
	env.buildInfo = func() (*debug.BuildInfo, bool) {
		return &debug.BuildInfo{Settings: []debug.BuildSetting{
			{Key: "vcs.revision", Value: revision}, {Key: "vcs.modified", Value: "false"},
		}}, true
	}
	first := filepath.Join(dir, "run")
	expect(t, 0, env, "run", "--target", target, "--out", first)
	record := findings(t, first).Run
	if record.Build.AuditVersion != strings.TrimSpace(expect(t, 0, env, "version").stdout) ||
		record.Build.VCSRevision != revision || record.Build.VCSModified == nil || *record.Build.VCSModified ||
		len(record.Tools) != 1 || record.Tools[0].Version != "12.2.0" ||
		record.Tools[0].Origin != "observed" || record.Tools[0].Runtime != nil {
		t.Fatalf("unexpected live provenance: %+v, %v, %+v", record, record.Build, record.Tools)
	}
	second := filepath.Join(dir, "ingest")
	expect(t, 0, env, "ingest", "--target", target, "--out", second,
		"--npm-all", filepath.Join(target, "all.json"), "--npm-prod", filepath.Join(target, "prod.json"),
		"--tool-version", "npm=11.0.0", "--tool-version", "pnpm=12.0.0")
	record = findings(t, second).Run
	if record.Command != "ingest" || record.Options.NoInput != nil ||
		len(record.Tools) != 1 || record.Tools[0].Version != "11.0.0" || record.Tools[0].Origin != "supplied" {
		t.Fatalf("unexpected supplied provenance: %+v, %+v", record, record.Tools)
	}
}

func TestReplayRunRecord(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	out := filepath.Join(dir, "out")
	env := testEnv()
	expect(t, 0, env, "run", "--target", target, "--out", out, "--sources", "osv")
	origin := findings(t, out).Run
	useServices(&env, fixtureServices(t))
	expect(t, 0, env, "enrich", "--out", out, "--sources", "kev")
	manifestPath := filepath.Join(out, "raw", "run.json")
	evidencePath := filepath.Join(out, advisoryEvidencePath)
	originalManifest, originalEvidence := get(t, manifestPath), get(t, evidencePath)
	b, err := readBundle(filepath.Join(out, "raw"))
	if err != nil {
		t.Fatal(err)
	}
	tampered := findings(t, out)
	tampered.Run.Steps[0].Options.MaxAge = "0s"
	tampered.Run.Steps[0].Args = tampered.Run.Steps[0].Options.Arguments()
	evidence, err := json.Marshal(tampered)
	if err != nil {
		t.Fatal(err)
	}
	b.Manifest.AdvisoryEvidence.SHA256 = digest(evidence)
	manifestData, err := json.Marshal(b.Manifest)
	if err != nil {
		t.Fatal(err)
	}
	put(t, evidencePath, evidence)
	put(t, manifestPath, manifestData)
	expect(t, 3, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", filepath.Join(dir, "tampered"))
	put(t, evidencePath, originalEvidence)
	put(t, manifestPath, originalManifest)
	expect(t, 0, env, "enrich", "--out", out, "--sources", "epss", "--offline")
	current := findings(t, out)
	withoutSteps := *current.Run
	withoutSteps.Steps = nil
	if !reflect.DeepEqual(&withoutSteps, origin) || len(current.Run.Steps) != 2 ||
		!slices.Equal(current.Run.Steps[0].Options.Sources, []string{"kev"}) ||
		!slices.Equal(current.Run.Steps[1].Options.Sources, []string{"epss"}) ||
		current.Totals.BandSource != "tool" {
		t.Fatalf("enrichment changed origin or steps: %+v, %+v", current.Run, current.Run.Steps)
	}
	fakeTools(t)
	replay := filepath.Join(dir, "replay")
	expect(t, 0, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
	got := findings(t, replay)
	if !reflect.DeepEqual(current.Run, got.Run) || !reflect.DeepEqual(current.Totals, got.Totals) {
		t.Fatal("replay changed the run record or totals")
	}
}

func TestOlderFindingsLoad(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	out := filepath.Join(dir, "out")
	env := testEnv()
	expect(t, 0, env, "run", "--target", target, "--out", out)
	findingsPath := filepath.Join(out, "findings.json")
	data := get(t, findingsPath)
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	delete(fields, "run")
	delete(fields, "totals")
	legacy, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	put(t, findingsPath, legacy)
	if err := os.RemoveAll(filepath.Join(out, "raw")); err != nil {
		t.Fatal(err)
	}
	expect(t, 0, env, "report", "--out", out)
	if got := get(t, findingsPath); !slices.Equal(got, legacy) {
		t.Fatal("report changed the legacy findings file")
	}
	expect(t, 0, env, "enrich", "--out", out, "--offline")
	upgraded := findings(t, out)
	if upgraded.Run == nil || upgraded.Run.Command != "" || len(upgraded.Run.Steps) != 1 || upgraded.Totals == nil {
		t.Fatalf("legacy enrichment invented origin or omitted current data: %+v", upgraded.Run)
	}
	upgraded.Run.Steps[0].Args = append(upgraded.Run.Steps[0].Args, "--target=secret")
	bad, err := json.Marshal(upgraded)
	if err != nil {
		t.Fatal(err)
	}
	put(t, findingsPath, bad)
	expect(t, 3, env, "report", "--out", out)
}

func TestRunAndTotalsValidation(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	out := filepath.Join(dir, "out")
	env := testEnv()
	expect(t, 0, env, "run", "--target", target, "--out", out)
	raw := filepath.Join(out, "raw")
	b, err := readBundle(raw)
	if err != nil {
		t.Fatal(err)
	}
	b.Manifest.Run.Options.Offline = false
	b.Manifest.Run.Args = b.Manifest.Run.Options.Arguments()
	write := func(path string, value any) {
		t.Helper()
		data, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		put(t, path, data)
	}
	write(filepath.Join(raw, "run.json"), b.Manifest)
	expect(t, 3, env, "ingest", "--raw", raw, "--out", filepath.Join(dir, "mismatched"))

	path := filepath.Join(out, "findings.json")
	original := get(t, path)
	f := findings(t, out)
	f.Run.Options.Offline = false
	f.Run.Args = f.Run.Options.Arguments()
	write(path, f)
	expect(t, 3, env, "report", "--out", out)
	put(t, path, original)
	f = findings(t, out)
	f.Totals.Records++
	write(path, f)
	expect(t, 3, env, "report", "--out", out)
	put(t, path, original)
	f = findings(t, out)
	f.Run.Tools[0].Version = "99.88.77"
	write(path, f)
	expect(t, 3, env, "report", "--out", out)
}
