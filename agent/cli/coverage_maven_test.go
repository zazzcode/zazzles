package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/internal/intake"
	audit "github.com/zazzcode/zazzles/audit/cli"
	"github.com/zazzcode/zazzles/internal/mavenprobe"
)

const mavenRun = "../internal/intake/testdata/maven-probe-run"

func coverageOf(t *testing.T, want int, args ...string) (intake.CoverageDiagnostic, string, string) {
	t.Helper()
	var out, log bytes.Buffer
	if code := journeyCommand(append([]string{"coverage"}, args...), "", &out, &log); code != want {
		t.Fatalf("coverage %v exited %d, want %d: %s%s", args, code, want, out.String(), log.String())
	}
	var doc intake.CoverageDiagnostic
	if want != 1 {
		if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
			t.Fatal(err)
		}
	}
	return doc, out.String(), log.String()
}

func TestMavenCoverageCommand(t *testing.T) {
	repo, revision := mavenprobe.Repository(t)
	doc, answer, _ := coverageOf(t, 0, repo, revision, mavenRun)
	if len(doc.Projects) != 1 || doc.Projects[0].ID != "maven:." || len(doc.Projects[0].Observations) != 10 || len(doc.Inputs) != 3 ||
		!strings.Contains(answer, `"recommendation_evidence":{"status":"unsupported","reasons":["unsupported_assessment"]`) ||
		!strings.Contains(answer, `"recommendations_available":false`) {
		t.Errorf("answer %s", answer)
	}
	if _, strict, _ := coverageOf(t, 2, "--require-recommendations", repo, revision, mavenRun); strict != answer {
		t.Errorf("the strict check gave another answer: %s", strict)
	}

	// A run on an archive copy records no revision.
	archive := filepath.Join(t.TempDir(), "archive")
	if err := os.CopyFS(archive, os.DirFS(mavenRun)); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"raw/run.json", "findings.json"} {
		file := filepath.Join(archive, name)
		var document map[string]json.RawMessage
		if err := json.Unmarshal(get(t, file), &document); err != nil {
			t.Fatal(err)
		}
		delete(document, "target_revision")
		put(t, file, document)
	}
	if _, _, log := coverageOf(t, 1, repo, revision, archive); !strings.Contains(log, "records no Git revision") || !strings.Contains(log, "--target is the root of a checkout or a clone") {
		t.Errorf("message %q", log)
	}
	// A run of another commit keeps its message.
	put(t, filepath.Join(repo, "README.md"), []byte("later\n"))
	if _, _, log := coverageOf(t, 1, repo, mavenprobe.Commit(t, repo), mavenRun); !strings.Contains(log, "replayed Audit capture does not match the requested Git revision") {
		t.Errorf("message %q", log)
	}

	var out, log bytes.Buffer
	if code := journeyCommand([]string{"inventory", repo, revision, mavenRun}, "", &out, &log); code != 1 ||
		log.String() != "Git revision has no supported locked npm, pnpm or Yarn project. Its Maven projects are read with `remediate coverage`\n" {
		t.Errorf("inventory exited %d: %q", code, log.String())
	}
	empty := t.TempDir()
	put(t, filepath.Join(empty, "README.md"), []byte("no project\n"))
	log.Reset()
	if code := journeyCommand([]string{"inventory", empty, mavenprobe.Commit(t, empty), mavenRun}, "", &out, &log); code != 1 ||
		log.String() != "Git revision has no supported locked npm, pnpm or Yarn project\n" {
		t.Errorf("inventory exited %d: %q", code, log.String())
	}
}

func TestInspectStillRefusesMaven(t *testing.T) {
	repo, revision := mavenprobe.Repository(t)
	bundle, err := filepath.Abs(mavenRun)
	if err != nil {
		t.Fatal(err)
	}
	request := intake.Request{Tree: strings.Repeat("a", 40), Revision: revision}
	for _, scope := range []string{"all", "production"} {
		request.Bundles = append(request.Bundles, intake.Bundle{Scope: scope, Directory: bundle,
			ManifestSHA256: pin(t, filepath.Join(bundle, "raw", "run.json")), FindingsSHA256: pin(t, filepath.Join(bundle, "findings.json"))})
	}
	inspect := func(lock string) (int, string, string) {
		request.Projects = []intake.Project{{ID: "maven:.", Dir: ".", Ecosystem: "maven", Members: []string{".", "app", "lib"}, ExpectedLockSHA256: lock}}
		var out, log bytes.Buffer
		code := journeyCommand([]string{"inspect", put(t, filepath.Join(t.TempDir(), "request.json"), request), repo}, "", &out, &log)
		return code, out.String(), log.String()
	}
	code, answer, log := inspect(strings.Repeat("0", 64))
	var result intake.Result
	if code != 0 || json.Unmarshal([]byte(answer), &result) != nil {
		t.Fatalf("inspect exited %d: %s%s", code, answer, log)
	}
	if result.Qualified || result.RecommendationsAvailable || len(result.Keys) != 0 || len(result.Coverage) != 2 {
		t.Errorf("result %s", answer)
	}
	for _, row := range result.Coverage {
		if row.Qualified || row.RecommendationEvidence.Status != "unsupported" ||
			!slices.Contains(row.Reasons, `ecosystem "maven" has no qualified installed-copy intake`) ||
			row.Scope == "all" && !slices.Contains(row.Reasons, "installed copy evidence is unavailable") {
			t.Errorf("row %+v", row)
		}
	}
	if code, _, log := inspect(""); code != 1 || !strings.Contains(log, "requires a pinned lock SHA-256") {
		t.Errorf("inspect without a lock digest exited %d: %s", code, log)
	}
}

// auditedMaven puts the Maven project of the saved run in the place of the first project of a run, and
// lets Audit write the findings that belong to the result.
func auditedMaven(t *testing.T, bundle string) string {
	t.Helper()
	read := func(dir string) (run map[string]any) {
		if err := json.Unmarshal(get(t, filepath.Join(dir, "raw", "run.json")), &run); err != nil {
			t.Fatal(err)
		}
		return run
	}
	run, saved := read(bundle), read(mavenRun)
	run["projects"].([]any)[0] = saved["projects"].([]any)[0]
	record := run["run"].(map[string]any)
	record["tools"] = append(record["tools"].([]any), saved["run"].(map[string]any)["tools"].([]any)...)
	put(t, filepath.Join(bundle, "raw", "run.json"), run)
	if err := os.CopyFS(filepath.Join(bundle, "raw", "projects", "1"), os.DirFS(filepath.Join(mavenRun, "raw", "projects", "1"))); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "audited")
	var log bytes.Buffer
	if code := audit.Run([]string{"ingest", "--raw", bundle, "--out", out}, audit.Env{}, &log, &log); code != 0 {
		t.Fatalf("Audit exited %d: %s", code, log.String())
	}
	return out
}

// composerShop puts a Composer project that can be planned in the directory shop of a repository,
// commits it, and runs Audit. Audit finds no OSV-Scanner, so it asks nobody about a Maven project.
// change edits the working tree after the commit, and can be nil.
func composerShop(t *testing.T, repo string, code int, change func()) (revision, bundle string) {
	t.Helper()
	root := t.TempDir()
	composer := put(t, filepath.Join(root, "composer"), []byte(`#!/bin/sh
case "$*" in
  '--version '*) printf '%s\n' 'Composer version 2.11.3 2026-11-24 10:14:18' ;;
  'audit --help '*) printf '%s\n' '--locked --format=FORMAT --no-dev --no-interaction --no-plugins --no-scripts' ;;
  'audit --locked '*) printf '%s\n' '{"advisories":[],"abandoned":[]}' ;;
  *) exit 79 ;;
esac
`))
	if err := os.Chmod(composer, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", root)
	t.Setenv("PATH", root+":/usr/bin:/bin")
	if err := os.MkdirAll(filepath.Join(repo, "shop"), 0700); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(repo, "shop", "composer.json"), []byte(`{"name":"fixture/shop","require":{"php":">=8.4","prod/pkg":"^1.0"}}`))
	put(t, filepath.Join(repo, "shop", "composer.lock"), []byte(`{"packages":[{"name":"prod/pkg","version":"v1.0.0"}],"packages-dev":[]}`))
	revision, bundle = mavenprobe.Commit(t, repo), t.TempDir()
	if change != nil {
		change()
	}
	var log bytes.Buffer
	args := []string{"run", "--target", repo, "--out", bundle, "--offline", "--no-input", "--no-cache", "--remediation-facts"}
	if got := audit.Run(args, audit.Env{}, &log, &log); got != code {
		t.Fatalf("Audit exited %d, want %d: %s", got, code, log.String())
	}
	return revision, bundle
}

// shopRow is the Composer project of an answer, without the digest of the companion, which holds
// every project of the run.
func shopRow(t *testing.T, doc intake.CoverageDiagnostic) string {
	t.Helper()
	// Projects are sorted by ID, so php:shop is the last one.
	row := doc.Projects[len(doc.Projects)-1]
	if row.ID != "php:shop" || !row.Expected || row.Outcome != "audited" || len(row.Passes) != 2 || row.RecommendationEvidence.Status != "available" {
		t.Fatalf("projects %+v", doc.Projects)
	}
	row.RecommendationEvidence.CompanionSHA256 = ""
	data, err := json.Marshal(row)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func reasonWith(doc intake.CoverageDiagnostic, text string) bool {
	return slices.ContainsFunc(doc.Reasons, func(r string) bool { return strings.Contains(r, text) })
}

// A Composer project can be planned. With a Maven project beside it the whole repository is held, and
// the Composer project's own answer stays the same.
func TestComposerBesideMaven(t *testing.T) {
	// A pom.xml below target is a copy that a build wrote, for Audit and for the Agent. The answer names
	// it and holds nothing.
	alone := t.TempDir()
	if err := os.MkdirAll(filepath.Join(alone, "target", "classes"), 0700); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(alone, "target", "classes", "pom.xml"), []byte("<project/>"))
	revision, bundle := composerShop(t, alone, 0, nil)
	before, answer, _ := coverageOf(t, 0, "--require-recommendations", alone, revision, bundle)
	if !before.RecommendationsAvailable || strings.Count(answer, "pom.xml") != 2 || !reasonWith(before, "taken for a copy that a build wrote and starts no project: target/classes/pom.xml") {
		t.Errorf("a repository without Maven: %s", answer)
	}

	mixed, _ := mavenprobe.Repository(t)
	revision, bundle = composerShop(t, mixed, 3, nil)
	failed, _, _ := coverageOf(t, 2, "--require-recommendations", mixed, revision, bundle)
	if len(failed.Projects) != 2 || failed.Projects[0].ID != "maven:." || failed.Projects[0].Outcome != "failed" || shopRow(t, failed) != shopRow(t, before) {
		t.Errorf("a failed Maven project: %+v", failed.Projects)
	}

	// The saved run of the probe takes the place of the failed project.
	audited := auditedMaven(t, bundle)
	got, answer, _ := coverageOf(t, 2, "--require-recommendations", mixed, revision, audited)
	if len(got.Projects) != 2 || shopRow(t, got) != shopRow(t, before) || got.RecommendationsAvailable {
		t.Errorf("projects %+v", got.Projects)
	}
	if p := got.Projects[0]; p.ID != "maven:." || p.Outcome != "audited" || len(p.Observations) != 10 || p.Passes[0].Status != "audited" || p.RecommendationEvidence.Status != "unsupported" {
		t.Errorf("Maven project %+v", p)
	}
	for _, in := range got.Inputs {
		if in.Status != "bound" {
			t.Errorf("input %+v", in)
		}
	}
	if len(got.Inputs) != 5 {
		t.Errorf("answer %s", answer)
	}
}

// The commit has a Maven project and the run names none: its files were gone when Audit ran. The
// Composer project can be planned, and the repository is held.
func TestComposerBesideMavenThatTheRunMissed(t *testing.T) {
	repo, _ := mavenprobe.Repository(t)
	revision, bundle := composerShop(t, repo, 0, func() {
		for _, name := range mavenprobe.Files {
			if err := os.Remove(filepath.Join(repo, name)); err != nil {
				t.Fatal(err)
			}
		}
	})
	doc, answer, _ := coverageOf(t, 2, "--require-recommendations", repo, revision, bundle)
	if len(doc.Projects) != 1 || len(doc.Inputs) != 5 || doc.RecommendationsAvailable ||
		!reasonWith(doc, "a committed pom.xml is in no Maven project of the run: app/pom.xml, lib/pom.xml, pom.xml") {
		t.Errorf("answer %s", answer)
	}
	shopRow(t, doc)
}

// 1,024 Maven files are listed. One more, and none is; the Composer project keeps its row.
func TestComposerBesideManyMavenFiles(t *testing.T) {
	for _, files := range []int{1024, 1025} {
		t.Run(fmt.Sprint(files), func(t *testing.T) { composerBesideMavenFiles(t, files, files > 1024) })
	}
}

func composerBesideMavenFiles(t *testing.T, files int, over bool) {
	repo := t.TempDir()
	var modules strings.Builder
	for i := range files - 1 {
		name := fmt.Sprintf("m%04d", i)
		if err := os.Mkdir(filepath.Join(repo, name), 0700); err != nil {
			t.Fatal(err)
		}
		put(t, filepath.Join(repo, name, "pom.xml"), []byte("<project/>"))
		modules.WriteString("<module>" + name + "</module>")
	}
	put(t, filepath.Join(repo, "pom.xml"), []byte("<project><modules>"+modules.String()+"</modules></project>"))
	revision, bundle := composerShop(t, repo, 3, nil)
	doc, _, _ := coverageOf(t, 2, "--require-recommendations", repo, revision, bundle)
	if len(doc.Projects) != 2 || doc.Projects[0].ID != "maven:." || !doc.Projects[0].Expected || len(doc.Inputs) != 2+map[bool]int{false: files}[over] ||
		reasonWith(doc, fmt.Sprint(files, " Maven files are over the limit of 1024")) != over {
		t.Errorf("projects %+v, reasons %q, %d inputs", doc.Projects, doc.Reasons, len(doc.Inputs))
	}
	shopRow(t, doc)
}
