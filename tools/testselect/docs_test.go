package main

import (
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestRunDocumentationOnly(t *testing.T) {
	dir := t.TempDir() // No Go module: this lane must not load the package graph.
	gitIn(t, dir, "init", "-q")
	writeFile(t, dir, "retired/README.md", "# Retired\n")
	writeFile(t, dir, "docs/old.md", "# Guide\n")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "base")
	if err := os.Remove(filepath.Join(dir, "retired/README.md")); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "mv", "docs/old.md", "docs/new.md")
	writeFile(t, dir, ".zazz/project/guide.MARKDOWN", "# Project\n")
	writeFile(t, dir, "docs/updated.MDX", "# Updated\n")
	writeFile(t, dir, ".agents/guide.MDC", "# Agent\n")
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "documentation")

	for _, mode := range []string{"pull request", "push"} {
		t.Run(mode, func(t *testing.T) {
			args := []string{"-base", "HEAD^"}
			if mode == "push" {
				args = append(args, "-push")
			}
			got := selectionOutput(t, dir, args...)
			for _, line := range []string{`matrix={"include":[]}`, "areas=", "go_files=", "vet=", "lint_assets=false", "installer=false", "doc_guard=true", "docs_only=true"} {
				if !strings.Contains("\n"+got, "\n"+line+"\n") {
					t.Errorf("selection must include %q, got:\n%s", line, got)
				}
			}
		})
	}
}

// TestRunDataOnly: sample pages, the saved results of other scanners and the
// evaluation files take the documentation-only lane, on a pull request and a push.
// Only a change to the evaluation files runs the tests of their scripts.
func TestRunDataOnly(t *testing.T) {
	dir := t.TempDir() // No Go module: this lane must not load the package graph.
	gitIn(t, dir, "init", "-q")
	writeFile(t, dir, "README.md", "# Base\n")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "base")
	for _, tc := range []struct{ file, eval string }{
		{"docs/samples/README.md", "false"},
		{"docs/samples/app/README.md", "false"},
		{"docs/samples/app/semgrep/run-01/results.json", "false"},
		{"docs/samples/app/opengrep/run-01/metadata.json", "false"},
		{"docs/samples/app/bearer/run-01/results.json", "false"},
		{"docs/samples/app/codeql/run-01/results.sarif", "false"},
		{".zazz/project/data.json", "false"},
		{".zazz/evaluation/app-key.json", "true"},
		{".zazz/evaluation/score.py", "true"},
	} {
		t.Run(tc.file, func(t *testing.T) {
			writeFile(t, dir, tc.file, "{}\n")
			gitIn(t, dir, "add", ".")
			gitIn(t, dir, "commit", "-q", "-m", "data")
			for _, args := range [][]string{{"-base", "HEAD^"}, {"-push", "-base", "HEAD^"}} {
				got := selectionOutput(t, dir, args...)
				for _, line := range []string{"docs_only=true", "doc_guard=true", "areas=", "eval_tests=" + tc.eval} {
					if !strings.Contains("\n"+got, "\n"+line+"\n") {
						t.Errorf("%q must include %q, got:\n%s", args, line, got)
					}
				}
			}
		})
	}
}

// sampleFolderReaders lists the packages whose tests name a folder that holds data
// unreadData accepts. The trace sees the folder and not the file opened in it, so an
// entry is added only after reading the tests: each of these joins the folder with
// findings.json, findings.json.gz or scan-run.json, which stay on the Go lane.
// No package reads one now: the saved reports of the tests are in scan/testdata/saved-reports.
var sampleFolderReaders = map[string][]string{}

// holdsUnreadData reports whether dir is a folder with data that unreadData accepts below it.
func holdsUnreadData(dir string) bool {
	if path.Ext(dir) != "" && dir != ".zazz" && dir != "." {
		return false
	}
	return slices.ContainsFunc([]string{"docs/samples/app/semgrep/x.json", ".zazz/evaluation/x.json", ".zazz/x.json"}, func(file string) bool {
		return within(file, dir)
	}) || unreadData(dir+"/x.json") || unreadData(dir+"/semgrep/x.json")
}

// TestUnreadDataIsNotRead: no Go test names a file that unreadData sends to the
// documentation-only lane, and only the reviewed packages name a folder that holds
// one. It cannot see a reviewed package open another file of its folder, or a path
// that no literal names. Whoever adds such a read must take the data out of
// unreadData.
func TestUnreadDataIsNotRead(t *testing.T) {
	m, err := loadModule("../..") // TestRepositoryReads reviews this literal
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, p := range m.Pkgs {
		if p.Dir == "tools/testselect" || p.Dir == "tools/docguard" {
			continue // fixtures that are never opened; the guard, which this lane runs
		}
		for read := range p.ReadTests {
			if unreadData(read) {
				t.Errorf("a test of %s reads %s, which takes the documentation-only lane", p.Path, read)
			}
			if holdsUnreadData(read) {
				if !slices.Contains(sampleFolderReaders[p.Dir], read) {
					t.Errorf("a test of %s reads the folder %s, which holds data of the documentation-only lane: review it for sampleFolderReaders", p.Path, read)
				}
				found[p.Dir+" "+read] = true
			}
		}
	}
	for dir, reads := range sampleFolderReaders {
		for _, read := range reads {
			if !found[dir+" "+read] {
				t.Errorf("no test of %s reads %s: remove the entry", dir, read)
			}
		}
	}
}

// TestCheckJobRunsEvaluationTests: the check job runs in both lanes, so the
// evaluation scripts are tested whichever lane a change takes.
func TestCheckJobRunsEvaluationTests(t *testing.T) {
	data, err := os.ReadFile("../../.github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	check, _, _ := strings.Cut(string(data), "\n  build:")
	_, step, ok := strings.Cut(check, "- name: Test the evaluation scripts\n")
	step, _, _ = strings.Cut(step, "- name:")
	for _, line := range []string{"if: steps.select.outputs.eval_tests == 'true'", "working-directory: .zazz/evaluation",
		"run: python3 -B -m unittest discover -p 'test_*.py'"} {
		if !ok || !strings.Contains(step, line) {
			t.Fatalf("the check job does not run the evaluation tests (%q):\n%s", line, step)
		}
	}
}

func TestRunPushCoverage(t *testing.T) {
	isolateGo(t)
	dir := writeFixture(t)
	gitIn(t, dir, "init", "-q")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "base")
	writeFile(t, dir, "cli/cli.go", "package cli\n\nconst Change = true\n")
	writeFile(t, dir, "docs/new.md", "# New\n")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "mixed")

	got := selectionOutput(t, dir, "-base", "HEAD^")
	if !strings.Contains(got, "\nareas=cli\n") || !strings.Contains(got, "\ndocs_only=false\n") {
		t.Errorf("mixed PR should still select only the affected area, got:\n%s", got)
	}
	gitIn(t, dir, "switch", "-q", "-c", "other")
	writeFile(t, dir, "docs/other.md", "# Other\n")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "other")
	gitIn(t, dir, "switch", "-q", "-")
	for _, base := range []string{"HEAD^", "HEAD", "other", "", strings.Repeat("0", 40), "bad-revision"} {
		t.Run(base, func(t *testing.T) {
			got := selectionOutput(t, dir, "-push", "-base", base)
			for _, line := range []string{"areas=cli lex odd", "go_files=.", "vet=./...", "lint_assets=true", "installer=true", "doc_guard=false", "docs_only=false"} {
				if !strings.Contains(got, "\n"+line+"\n") {
					t.Errorf("push must select %q, got:\n%s", line, got)
				}
			}
		})
	}
}

func TestRunDocumentationExcludesRuntimeAndConfiguration(t *testing.T) {
	isolateGo(t)
	dir := writeFixture(t)
	gitIn(t, dir, "init", "-q")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "base")
	for _, name := range []string{
		"agent/assets/remediate/SKILL.md",
		"agent/install/specs/README.md",
		"scan/internal/guidelines/file.md",
		"audit/testdata/control.md",
		"docs/testdata/control.md",
		"docs/samples/app/findings.json",
		"docs/samples/app/metadata.json",
		"docs/samples/dependency-audit/app/README.md",
		"docs/samples/dependency-audit/app/semgrep/results.json",
		"docs/samples/refresh.py",
		".zazz/settings.yaml",
		".zazz/evaluation/corpus/cases.json",
		"docs/audit/schema/example.json",
		".github/workflows/ci.yml",
		"tools/README.md",
	} {
		t.Run(name, func(t *testing.T) {
			writeFile(t, dir, name, "updated\n")
			gitIn(t, dir, "add", ".")
			gitIn(t, dir, "commit", "-q", "-m", "runtime or configuration")
			got := selectionOutput(t, dir, "-base", "HEAD^")
			if !strings.Contains(got, "\ndocs_only=false\n") || !strings.Contains(got, "\ndoc_guard=false\n") {
				t.Errorf("must stay on the Go lane, got:\n%s", got)
			}
		})
	}
	t.Run("symlink", func(t *testing.T) {
		if err := os.Symlink("guide.md", filepath.Join(dir, "docs/linked.md")); err != nil {
			t.Fatal(err)
		}
		gitIn(t, dir, "add", "docs/linked.md")
		gitIn(t, dir, "commit", "-q", "-m", "symlink")
		if got := selectionOutput(t, dir, "-base", "HEAD^"); !strings.Contains(got, "\ndocs_only=false\n") {
			t.Errorf("symlink must stay on the Go lane, got:\n%s", got)
		}
	})
	t.Run("executable mode", func(t *testing.T) {
		gitIn(t, dir, "update-index", "--chmod=+x", "docs/guide.md")
		gitIn(t, dir, "commit", "-q", "-m", "make the Markdown file executable")
		if got := selectionOutput(t, dir, "-base", "HEAD^"); !strings.Contains(got, "\ndocs_only=false\n") {
			t.Errorf("mode-only change must stay on the Go lane, got:\n%s", got)
		}
	})
}

func selectionOutput(t *testing.T, dir string, args ...string) string {
	t.Helper()
	output := filepath.Join(t.TempDir(), "github-output")
	var stdout, stderr strings.Builder
	if code := run(dir, append(args, "-github-output", output), &stdout, &stderr); code != 0 {
		t.Fatalf("run(%q) returned %d: %s", args, code, stderr.String())
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestDocumentationLaneRunsGuard: a documentation-only change loads no package
// graph and runs no Go tests, so the check job runs the living-documentation
// guard on the selector's doc_guard output. The guard's patterns live only in
// tools/docguard.
func TestDocumentationLaneRunsGuard(t *testing.T) {
	data, err := os.ReadFile("../../.github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	workflow := string(data)
	_, step, ok := strings.Cut(workflow, "- name: Guard living documentation\n")
	step, _, _ = strings.Cut(step, "- name:")
	if !ok || !strings.Contains(step, "if: steps.select.outputs.doc_guard == 'true'") ||
		!strings.Contains(step, "run: go test -count=1 ./tools/docguard") {
		t.Fatalf("the check job does not run the documentation guard on doc_guard:\n%s", step)
	}
	check, _, _ := strings.Cut(workflow, "\n  build:")
	if !strings.Contains(check, step) {
		t.Fatal("the guard must run in the check job, which the documentation-only lane keeps")
	}
}

// TestRunDocumentationLaneRunsToolTests: a documentation-only change to a page
// that a reviewed package's documentation test reads runs that test in the fast
// lane without loading the Go package graph; a change to any other page runs none.
func TestRunDocumentationLaneRunsToolTests(t *testing.T) {
	dir := t.TempDir() // No Go module: this lane must not load the package graph.
	gitIn(t, dir, "init", "-q")
	writeFile(t, dir, "scan/cli/automation_docs_test.go", `package cli

import "testing"

const guide = "../../docs/automation.md"
const ci = "../../docs/scan/ci.md"

func TestAutomationGuide(t *testing.T) { _ = guide; _ = ci }
`)
	writeFile(t, dir, "audit/cli/automation_docs_test.go", `package cli

import "testing"

var pages = []string{"../../docs/automation.md", "../../README.md"}

func TestAutomationAudit(t *testing.T) { _ = pages }
`)
	for _, page := range []string{"docs/automation.md", "docs/scan/ci.md", "README.md", "docs/other.md"} {
		writeFile(t, dir, page, "# Page\n")
	}
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "base")
	reviewNarrowing(t,
		narrowing{"audit/cli", []string{"README.md", "docs"}, "test"},
		narrowing{"scan/cli", []string{"docs"}, "test"},
	)
	for _, tc := range []struct{ page, tests, run string }{
		{"docs/automation.md", "./audit/cli ./scan/cli", "^(TestAutomationAudit|TestAutomationGuide)$"},
		{"docs/scan/ci.md", "./scan/cli", "^(TestAutomationGuide)$"},
		{"README.md", "./audit/cli", "^(TestAutomationAudit)$"},
		{"docs/other.md", "", ""},
	} {
		t.Run(tc.page, func(t *testing.T) {
			writeFile(t, dir, tc.page, "# Page\n\nChanged "+tc.page+".\n")
			gitIn(t, dir, "add", ".")
			gitIn(t, dir, "commit", "-q", "-m", "change "+tc.page)
			got := selectionOutput(t, dir, "-base", "HEAD^")
			t.Logf("selection for a change to %s only:\n%s", tc.page, got)
			for _, line := range []string{"docs_only=true", "doc_guard=true", "doc_tests=" + tc.tests, "doc_tests_run=" + tc.run, `matrix={"include":[]}`} {
				if !strings.Contains("\n"+got, "\n"+line+"\n") {
					t.Errorf("selection must include %q, got:\n%s", line, got)
				}
			}
		})
	}
}

// TestDocLaneCoversRepositoryReads holds AST discovery in docLaneSelection to
// the real repository: every prose Markdown page read by any Go test either
// runs its narrowed reading tests in the fast lane or exits the fast lane so
// the Go lane runs the reading package.
func TestDocLaneCoversRepositoryReads(t *testing.T) {
	root := "../.." // the module; TestRepositoryReads reviews this literal
	m, err := loadModule(root)
	if err != nil {
		t.Fatal(err)
	}
	scanned, err := scanDocLanePackages(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range m.Pkgs {
		if p.Dir == "tools/docguard" || p.Dir == "tools/testselect" {
			continue
		}
		for _, read := range p.Reads {
			if !proseMarkdown(read) {
				continue
			}
			pkgs, run, ok := selectDocLane(scanned, []string{read})
			if !ok {
				continue // exits docs-only lane to Go lane: never skipped
			}
			wantPkg := "./" + p.Dir
			if p.Dir == "." {
				wantPkg = "."
			}
			if !slices.Contains(strings.Fields(pkgs), wantPkg) || run == "" {
				t.Errorf("prose page %s read by %s is skipped by docLaneSelection (pkgs=%q, run=%q)", read, p.Path, pkgs, run)
			}
		}
	}

	for page, wantPkgs := range map[string]string{
		"docs/automation.md":                     "./audit/cli ./scan/cli",
		"docs/scan/detection-capabilities.md":    "./scan/internal/analysispacks ./scan/internal/report",
		"docs/scan/interpreting-results.md":      "./scan/internal/judge ./scan/internal/report",
		"docs/scan/running-scans.md":             "./scan/cli ./scan/internal/report",
		"docs/audit/rules.md":                    "./audit/cli",
		"docs/audit/reference/rules/findings.md": "./audit/cli",
		"docs/audit/guides/recommendations.md":   "./audit/cli",
		"docs/audit/reference/rules/runtime.md":  "./audit/cli ./audit/internal/lifecycle",
		"docs/scan/decision-models.md":           "./scan/internal/judge",
		"docs/scan/protection-forms.md":          "./scan/internal/analysispacks",
		"docs/scan/findings-schema.md":           "./agent/internal/codescan",
		"docs/agent/running-a-remediation.md":    "./agent/install",
		"docs/agent/installing.md":               "./agent/install",
		".zazz/specifications/audit/13-agent-ready-output/09-decision-first-report.md": "./audit/internal/report",
		".zazz/architecture/decisions.md":                                              "./internal/scanmeaning",
		"agent/README.md":                                                              "./internal/scanmeaning ./internal/sensitivefields",
	} {
		pkgs, run, ok := selectDocLane(scanned, []string{page})
		if !ok || pkgs != wantPkgs || run == "" {
			for _, p := range scanned {
				for _, r := range p.Reads {
					if within(page, r) {
						t.Logf("  reader for %s: %s reads %s (reviewed=%v, traced=%q)", page, p.Path, r, narrowingReviewed(p.Path, r), p.ReadTests[r])
					}
				}
			}
			t.Errorf("docLaneSelection(%q) = (%q, %q, %v), want (%q, non-empty, true)", page, pkgs, run, ok, wantPkgs)
		}
	}

	// Verify the full entry point end-to-end once.
	if pkgs, run, ok := docLaneSelection(root, []string{"docs/automation.md", "docs/audit/rules.md"}); !ok || pkgs != "./audit/cli ./scan/cli" || run == "" {
		t.Errorf("combined pages = (%q, %q, %v), want ./audit/cli ./scan/cli", pkgs, run, ok)
	}

	// An unreviewed package reading a prose page exits the fast lane to the Go lane.
	if pkgs, run, ok := selectDocLane(scanned, []string{".zazz/evaluation/vuln-symfony-detection-guide.md"}); ok {
		t.Errorf("unreviewed reader must exit docs-only lane, got (%q, %q, true)", pkgs, run)
	}

	// Pages no Go test reads stay in the fast lane with no doc tests.
	for _, page := range []string{".zazz/architecture/saved-results.md", "docs/scan/getting-started.md"} {
		if pkgs, run, ok := selectDocLane(scanned, []string{page}); !ok || pkgs != "" || run != "" {
			t.Errorf("unread page %s = (%q, %q, %v), want (\"\", \"\", true)", page, pkgs, run, ok)
		}
	}
}

// TestRunDocumentationLaneDiscoversReaders verifies issue #504: a docs-only
// change to a prose page read by any Go test never skips that test. Reviewed
// packages with traced reads run their reading tests in the fast lane; an
// unreviewed package or an untraced read exits the docs-only lane so the Go
// lane runs the package.
func TestRunDocumentationLaneDiscoversReaders(t *testing.T) {
	isolateGo(t)
	dir := t.TempDir()
	writeFile(t, dir, "go.mod", "module example.com/m\n\ngo 1.22\n")
	writeFile(t, dir, "reviewed/reviewed.go", "package reviewed\n")
	writeFile(t, dir, "reviewed/doc_test.go", `package reviewed

import (
	"os"
	"testing"
)

func init() { _, _ = os.ReadFile("../docs/init.md") }

func TestReviewedDoc(t *testing.T) { _, _ = os.ReadFile("../docs/reviewed.md") }

func TestOther(t *testing.T) {}
`)
	writeFile(t, dir, "unreviewed/unreviewed.go", "package unreviewed\n")
	writeFile(t, dir, "unreviewed/doc_test.go", `package unreviewed

import (
	"os"
	"testing"
)

func TestUnreviewedDoc(t *testing.T) { _, _ = os.ReadFile("../docs/unreviewed.md") }
`)
	for _, page := range []string{"docs/reviewed.md", "docs/init.md", "docs/unreviewed.md", "docs/unread.md"} {
		writeFile(t, dir, page, "# Page\n")
	}
	gitIn(t, dir, "init", "-q")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "base")

	reviewNarrowing(t, narrowing{"example.com/m/reviewed", []string{"docs"}, "test"})

	t.Run("reviewed traced reader stays in fast lane", func(t *testing.T) {
		writeFile(t, dir, "docs/reviewed.md", "# Changed\n")
		gitIn(t, dir, "add", ".")
		gitIn(t, dir, "commit", "-q", "-m", "reviewed")
		got := selectionOutput(t, dir, "-base", "HEAD^")
		for _, line := range []string{"docs_only=true", "doc_guard=true", "doc_tests=./reviewed", "doc_tests_run=^(TestReviewedDoc)$", `matrix={"include":[]}`} {
			if !strings.Contains("\n"+got, "\n"+line+"\n") {
				t.Errorf("selection must include %q, got:\n%s", line, got)
			}
		}
	})

	t.Run("unreviewed reader falls back to Go lane", func(t *testing.T) {
		writeFile(t, dir, "docs/unreviewed.md", "# Changed\n")
		gitIn(t, dir, "add", ".")
		gitIn(t, dir, "commit", "-q", "-m", "unreviewed")
		got := selectionOutput(t, dir, "-base", "HEAD^")
		for _, line := range []string{"docs_only=false", "areas=unreviewed"} {
			if !strings.Contains("\n"+got, "\n"+line+"\n") {
				t.Errorf("selection must include %q, got:\n%s", line, got)
			}
		}
	})

	t.Run("untraced read in reviewed package falls back to Go lane", func(t *testing.T) {
		writeFile(t, dir, "docs/init.md", "# Changed\n")
		gitIn(t, dir, "add", ".")
		gitIn(t, dir, "commit", "-q", "-m", "init")
		got := selectionOutput(t, dir, "-base", "HEAD^")
		for _, line := range []string{"docs_only=false", "areas=reviewed"} {
			if !strings.Contains("\n"+got, "\n"+line+"\n") {
				t.Errorf("selection must include %q, got:\n%s", line, got)
			}
		}
	})

	t.Run("unread prose stays in fast lane with no doc tests", func(t *testing.T) {
		writeFile(t, dir, "docs/unread.md", "# Changed\n")
		gitIn(t, dir, "add", ".")
		gitIn(t, dir, "commit", "-q", "-m", "unread")
		got := selectionOutput(t, dir, "-base", "HEAD^")
		for _, line := range []string{"docs_only=true", "doc_guard=true", "doc_tests=", "doc_tests_run="} {
			if !strings.Contains("\n"+got, "\n"+line+"\n") {
				t.Errorf("selection must include %q, got:\n%s", line, got)
			}
		}
	})

	t.Run("deleted reviewed page still runs its reading test", func(t *testing.T) {
		if err := os.Remove(filepath.Join(dir, "docs/reviewed.md")); err != nil {
			t.Fatal(err)
		}
		gitIn(t, dir, "add", "-A")
		gitIn(t, dir, "commit", "-q", "-m", "delete reviewed")
		got := selectionOutput(t, dir, "-base", "HEAD^")
		for _, line := range []string{"docs_only=true", "doc_guard=true", "doc_tests=./reviewed", "doc_tests_run=^(TestReviewedDoc)$"} {
			if !strings.Contains("\n"+got, "\n"+line+"\n") {
				t.Errorf("selection must include %q, got:\n%s", line, got)
			}
		}
	})

	t.Run("renamed unreviewed page falls back to Go lane and selects reader", func(t *testing.T) {
		gitIn(t, dir, "mv", "docs/unreviewed.md", "docs/unreviewed-renamed.md")
		gitIn(t, dir, "commit", "-q", "-m", "rename unreviewed")
		got := selectionOutput(t, dir, "-base", "HEAD^")
		for _, line := range []string{"docs_only=false", "areas=unreviewed"} {
			if !strings.Contains("\n"+got, "\n"+line+"\n") {
				t.Errorf("selection must include %q, got:\n%s", line, got)
			}
		}
	})
}

// TestDocumentationLaneRunsToolTests: the check job, which the
// documentation-only lane keeps, runs the selected documentation tests.
func TestDocumentationLaneRunsToolTests(t *testing.T) {
	data, err := os.ReadFile("../../.github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	check, _, _ := strings.Cut(string(data), "\n  build:")
	_, step, ok := strings.Cut(check, "- name: Test documentation against the tools\n")
	step, _, _ = strings.Cut(step, "- name:")
	for _, line := range []string{"if: steps.select.outputs.doc_tests != ''", "PACKAGES: ${{ steps.select.outputs.doc_tests }}",
		"RUN: ${{ steps.select.outputs.doc_tests_run }}", `run: go test -count=1 -run "$RUN" $PACKAGES`} {
		if !ok || !strings.Contains(step, line) {
			t.Fatalf("the check job does not run the documentation tests (%q):\n%s", line, step)
		}
	}
}

// TestTestJobRunsReadingTestsUnderRace: each area job runs its whole packages
// and, with the same race detector, only the reading tests of narrowed packages.
func TestTestJobRunsReadingTestsUnderRace(t *testing.T) {
	data, err := os.ReadFile("../../.github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	_, job, _ := strings.Cut(string(data), "\n  test:\n")
	job, _, _ = strings.Cut(job, "\n  size:")
	for name, lines := range map[string][]string{
		"Test with the race detector": {"if: matrix.packages != ''", "PACKAGES: ${{ matrix.packages }}", "run: go test -race -timeout 20m $PACKAGES"},
		"Test only the tests that read changed files, with the race detector": {"if: matrix.run_packages != ''",
			"PACKAGES: ${{ matrix.run_packages }}", "RUN: ${{ matrix.run }}", `run: go test -race -timeout 20m -run "$RUN" $PACKAGES`},
		"Test race-skipped tests without the race detector": {"if: matrix.norace_packages != ''",
			"PACKAGES: ${{ matrix.norace_packages }}", "RUN: ${{ matrix.norace_run }}", `run: go test -timeout 20m -run "$RUN" $PACKAGES`},
	} {
		_, step, ok := strings.Cut(job, "- name: "+name+"\n")
		step, _, _ = strings.Cut(step, "- name:")
		for _, line := range lines {
			if !ok || !strings.Contains(step, line) {
				t.Errorf("the test job's %q step lacks %q:\n%s", name, line, step)
			}
		}
	}
}
