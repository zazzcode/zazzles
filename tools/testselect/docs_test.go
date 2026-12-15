package main

import (
	"os"
	"path/filepath"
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
		"docs/samples/example.md",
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
