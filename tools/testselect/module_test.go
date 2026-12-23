package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var fixtureFiles = map[string]string{
	"go.mod": "module example.com/m\n\ngo 1.22\n",
	"lex/lex.go": `package lex

import _ "embed"

//go:embed rules/default.json
var Default []byte
`,
	"lex/rules/default.json": "{}\n",
	"lex/testdata/in.txt":    "in\n",
	"lex/lex_test.go": `package lex

import (
	"os"
	"testing"
)

func TestLex(t *testing.T) { _, _ = os.ReadFile("testdata/in.txt") }
`,
	"parse/parse.go": "package parse\n\nimport \"example.com/m/lex\"\n\nvar X = lex.Default\n",
	"cli/cli.go":     "package cli\n\nimport \"example.com/m/parse\"\n\nvar Y = parse.X\n",
	"cli/cli_test.go": `package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const raceDetector = false

func skipUnderRace(t *testing.T) {
	if raceDetector {
		t.Skip("large")
	}
}

func TestReads(t *testing.T) {
	name := "in.txt"
	_, _ = os.ReadFile(filepath.Join("..", "lex", "testdata", name))
	_, _ = os.ReadFile("../docs/guide.md")
	_, _ = os.ReadFile("../shared/data-" + name)
	_ = strings.Contains(name, "../outside")
	_ = strings.HasPrefix(name, "..")
	_, _ = filepath.Glob("../parse/*.go")
	_ = filepath.Join("..", "..", "escape")
}

func TestBig(t *testing.T) {
	skipUnderRace(t)
}
`,
	"cli/x_test.go": `package cli_test

import (
	"testing"

	_ "example.com/m/lex"
)

func TestExternal(t *testing.T) {}
`,
	"odd/odd.go": "package odd\n",
	"odd/odd_test.go": `package odd

import "testing"

func skipUnderRace(t *testing.T) {}

func large(t *testing.T) { skipUnderRace(t) }

func TestOne(t *testing.T) { large(t) }
`,
	"docs/guide.md":      "# Guide\n",
	"shared/data-1.json": "{}\n",
}

func writeFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range fixtureFiles {
		writeFile(t, dir, name, content)
	}
	return dir
}

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func isolateGo(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
}

func TestLoadModule(t *testing.T) {
	isolateGo(t)
	dir := writeFixture(t)

	// Without an override, the bare ".." literal reads the whole module.
	m, err := loadModule(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range m.Pkgs {
		if p.Dir == "cli" && !slices.Contains(p.Reads, ".") {
			t.Errorf("bare \"..\" from cli must read the module root, got %q", p.Reads)
		}
	}

	saved := readOverrides
	readOverrides = append(slices.Clone(saved), readOverride{"cli", "..", nil, "test", false})
	t.Cleanup(func() { readOverrides = saved })
	m, err = loadModule(dir)
	if err != nil {
		t.Fatal(err)
	}
	byDir := map[string]*pkg{}
	for _, p := range m.Pkgs {
		byDir[p.Dir] = p
	}
	cli, lex, parse, odd := byDir["cli"], byDir["lex"], byDir["parse"], byDir["odd"]
	if cli == nil || lex == nil || parse == nil || odd == nil {
		t.Fatalf("packages: %+v", m.Pkgs)
	}
	if parse.HasTests || !cli.HasTests {
		t.Errorf("HasTests: parse %v, cli %v", parse.HasTests, cli.HasTests)
	}
	for _, d := range []string{"example.com/m/cli", "example.com/m/parse", "example.com/m/lex"} {
		if !cli.Deps[d] {
			t.Errorf("cli test binary should link %s: %v", d, cli.Deps)
		}
	}
	if !parse.Deps["example.com/m/lex"] {
		t.Errorf("a package without tests keeps its imports for vetting: %v", parse.Deps)
	}
	if !slices.Equal(lex.EmbedPatterns, []string{"rules/default.json"}) {
		t.Errorf("lex embed patterns %q", lex.EmbedPatterns)
	}
	if lex.Deps["example.com/m/parse"] {
		t.Error("lex does not link parse")
	}
	if !slices.Equal(lex.Embeds, []string{"lex/rules/default.json"}) {
		t.Errorf("lex embeds %q", lex.Embeds)
	}
	if want := []string{"docs/guide.md", "lex/testdata", "parse", "shared"}; !slices.Equal(cli.Reads, want) {
		t.Errorf("cli reads %q, want %q", cli.Reads, want)
	}
	if len(lex.Reads) != 0 {
		t.Errorf("lex reads only its own directory, got %q", lex.Reads)
	}
	if !slices.Equal(cli.RaceSkipped, []string{"TestBig"}) || cli.RaceSkipAll {
		t.Errorf("cli race skips %q (all %v)", cli.RaceSkipped, cli.RaceSkipAll)
	}
	if !odd.RaceSkipAll {
		t.Error("skipUnderRace called from a helper must make the skipped set unknown")
	}

	for _, tc := range []struct {
		changed []string
		want    []string
	}{
		{[]string{"lex/rules/default.json"}, []string{"cli", "lex"}},
		{[]string{"lex/testdata/in.txt"}, []string{"cli", "lex"}},
		{[]string{"shared/data-2.json"}, []string{"cli"}},
		{[]string{"docs/guide.md"}, []string{"cli"}},
		{[]string{"docs/other.md"}, nil},
		{[]string{"parse/parse.go"}, []string{"cli"}},
	} {
		var got []string
		for _, p := range choose(m, tc.changed).selected() {
			got = append(got, p.Dir)
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("choose(%q) = %q, want %q", tc.changed, got, tc.want)
		}
	}
}

func TestLoadModuleRefusesABrokenPackage(t *testing.T) {
	isolateGo(t)
	dir := writeFixture(t)
	writeFile(t, dir, "parse/parse.go", "package parse\n\nimport \"example.com/m/missing\"\n")
	if _, err := loadModule(dir); err == nil {
		t.Fatal("a package that does not load must fail, so the caller selects everything")
	}
}

func TestRunWritesMatrix(t *testing.T) {
	isolateGo(t)
	saved := readOverrides
	readOverrides = append(slices.Clone(saved), readOverride{"cli", "..", nil, "test", false})
	t.Cleanup(func() { readOverrides = saved })
	reviewNarrowing(t, narrowing{"example.com/m/cli", []string{"lex/testdata"}, "test"})
	dir := writeFixture(t)
	gitIn(t, dir, "init", "-q")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "base")
	if err := os.Rename(filepath.Join(dir, "lex", "testdata", "in.txt"), filepath.Join(dir, "lex", "testdata", "renamed.txt")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, "docs/new.md", "# New\n")
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "head")

	changed, err := changedFiles(dir, "HEAD~1", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"docs/new.md", "lex/testdata/in.txt", "lex/testdata/renamed.txt"}; !slices.Equal(changed.files, want) || changed.docsOnly {
		t.Errorf("changed %+v, want a mixed diff with %q (a rename lists both paths)", changed, want)
	}

	output := filepath.Join(t.TempDir(), "github-output")
	var stdout, stderr strings.Builder
	if code := run(dir, []string{"-base", "HEAD~1", "-head", "HEAD", "-github-output", output}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if want := []string{"areas=cli lex", "go_files=", "vet=example.com/m/cli example.com/m/lex", "lint_assets=false", "installer=false", "doc_guard=false", "doc_tests=", "doc_tests_run=", "eval_tests=false", "docs_only=false"}; len(lines) != 11 || !slices.Equal(lines[1:], want) {
		t.Fatalf("output:\n%s", data)
	}
	var matrix struct{ Include []matrixEntry }
	if err := json.Unmarshal([]byte(strings.TrimPrefix(lines[0], "matrix=")), &matrix); err != nil {
		t.Fatal(err)
	}
	// Only TestReads reads lex/testdata from cli, so cli runs it alone; the
	// race-skipped TestBig is not among them. lex owns the files: all of it.
	want := []matrixEntry{
		{Area: "cli", RunPackages: "example.com/m/cli", Run: "^(TestReads)$"},
		{Area: "lex", Packages: "example.com/m/lex"},
	}
	if !slices.Equal(matrix.Include, want) {
		t.Errorf("matrix %+v, want %+v", matrix.Include, want)
	}
	if !strings.Contains(stdout.String(), "no tests: docs/new.md") ||
		!strings.Contains(stdout.String(), "with -race, only the tests that read changed files [cli]: example.com/m/cli -run ^(TestReads)$") {
		t.Errorf("stdout:\n%s", stdout.String())
	}

	// An unknown base cannot be diffed: every package, with a warning.
	stdout.Reset()
	stderr.Reset()
	if code := run(dir, []string{"-base", "no-such-commit"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "::warning::") || !strings.Contains(stdout.String(), "example.com/m/odd") {
		t.Errorf("unknown base must select every package:\nstdout %s\nstderr %s", stdout.String(), stderr.String())
	}
}

func TestRunUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"-all", "-base", "x"}, {"-all", "extra"}, {"-reads", "-all"}} {
		var stdout, stderr strings.Builder
		if code := run(".", args, &stdout, &stderr); code != 2 {
			t.Errorf("run(%q) = %d, want 2", args, code)
		}
	}
}

// TestRepositoryReads guards the selection of this repository: no package may read
// the whole module, or every change, documentation included, would select it.
// A new module-root literal needs a reviewed entry in readOverrides.
func TestRepositoryReads(t *testing.T) {
	m, err := loadModule("../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range m.Pkgs {
		if slices.Contains(p.Reads, ".") {
			t.Errorf("%s: a test path literal resolves to the module root; read it more narrowly or add a reviewed readOverride", p.Path)
		}
	}
	// Living guides are read by tools/docguard; dated records stay unread prose.
	if got := choose(m, []string{".zazz/evaluation/corpus/README.md", ".zazz/learnings/README.md"}).selected(); len(got) != 0 {
		t.Errorf("unread prose selects %d packages in the ordinary selector", len(got))
	}
	// The docs-only lane bypasses selection. When a PR mixes these paths with
	// code, the ordinary selector must still know which tests read them.
	for _, tc := range []struct{ file, reader string }{
		{"docs/README.md", "audit/cli"},
		{"docs/agent/running-a-remediation.md", "agent/install"},
		{"agent/assets/remediate/SKILL.md", "agent/install"},
	} {
		selected := choose(m, []string{tc.file}).selected()
		if !slices.ContainsFunc(selected, func(p *pkg) bool { return p.Dir == tc.reader }) {
			t.Errorf("%s must select %s", tc.file, tc.reader)
		}
	}
	// A pull request that changes code and the root README runs only the tests of
	// audit/cli that read it: those the documentation lane runs for that page.
	s := choose(m, []string{"README.md", "scan/cli/changed.go"})
	found := false
	for _, p := range s.selected() {
		if p.Dir != "audit/cli" {
			continue
		}
		found = true
		tests := s.narrow[p.Path]
		if len(tests) == 0 || slices.ContainsFunc(tests, func(t string) bool { return !strings.HasPrefix(t, "TestAutomation") }) {
			t.Errorf("README.md must run only audit/cli's TestAutomation tests, runs %q", tests)
		}
	}
	if !found {
		t.Error("README.md must select audit/cli")
	}
	// Every reviewed entry says why and names a package of this module and paths
	// its tests read.
	for _, n := range reviewedNarrowing {
		i := slices.IndexFunc(m.Pkgs, func(p *pkg) bool { return p.Path == n.pkg })
		if i < 0 || len(n.under) == 0 || n.why == "" {
			t.Errorf("reviewedNarrowing entry %+v: unknown package, no paths or no reason", n)
			continue
		}
		for _, u := range n.under {
			if !slices.ContainsFunc(m.Pkgs[i].Reads, func(r string) bool { return within(r, u) }) {
				t.Errorf("reviewedNarrowing entry for %s: its tests read nothing under %s", n.pkg, u)
			}
		}
	}
	// tools/docguard is not on the reviewed list. TestAutomationGuideLinksResolve
	// opens every page the automation pages link to, and no literal names those
	// pages, so a linked guide changed beside code runs all of tools/docguard. A
	// change under audit/testdata, which the audit/cli entry does not cover, runs
	// all of audit/cli.
	s = choose(m, []string{"docs/scan/decision-models.md", "scan/cli/changed.go", "audit/testdata/changed.json"})
	for _, dir := range []string{"tools/docguard", "audit/cli"} {
		i := slices.IndexFunc(s.selected(), func(p *pkg) bool { return p.Dir == dir })
		if i < 0 {
			t.Errorf("the change must select %s", dir)
			continue
		}
		if tests, narrowed := s.narrow[s.selected()[i].Path]; narrowed {
			t.Errorf("%s must run whole, runs only %q", dir, tests)
		}
	}
	for _, e := range s.matrix() {
		if strings.Contains(e.RunPackages, "tools/docguard") || (e.Area == "tools" && !slices.Contains(strings.Fields(e.Packages), "github.com/zazzcode/zazzles/tools/docguard")) {
			t.Errorf("the tools job must run all of tools/docguard: %+v", e)
		}
	}
}
