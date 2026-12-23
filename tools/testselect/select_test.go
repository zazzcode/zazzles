package main

import (
	"slices"
	"strings"
	"testing"
)

// fixtureModule is a small module graph:
//
//	scan/internal/lex       (embeds rules/default.json)
//	scan/internal/parse     imports lex
//	scan/cli                imports parse; tests read scan/internal/lex/testdata
//	audit/cli               tests read docs/audit, docs/shared, audit/scripts and audit/testdata;
//	                        TestRules reads docs/audit, TestGolden audit/scripts, every test docs/shared
//	audit/internal/model    no tests
//	agent                   one race-skipped test
func fixtureModule() *module {
	dep := func(paths ...string) map[string]bool {
		m := map[string]bool{}
		for _, p := range paths {
			m["example.com/m/"+p] = true
		}
		return m
	}
	return &module{Pkgs: []*pkg{
		{Path: "example.com/m/agent", Dir: "agent", HasTests: true, Deps: dep("agent"), RaceSkipped: []string{"TestBig"}},
		{Path: "example.com/m/audit/cli", Dir: "audit/cli", HasTests: true, Deps: dep("audit/cli", "audit/internal/model"),
			Reads: []string{"audit/scripts", "audit/testdata", "docs/audit", "docs/shared"},
			Tests: []string{"TestGolden", "TestRules", "TestSize"},
			ReadTests: map[string][]string{"audit/scripts": {"TestGolden"}, "audit/testdata": nil, "docs/audit": {"TestRules"},
				"docs/shared": {"TestGolden", "TestRules", "TestSize"}}},
		{Path: "example.com/m/audit/internal/model", Dir: "audit/internal/model", Deps: dep("audit/internal/model")},
		{Path: "example.com/m/scan/cli", Dir: "scan/cli", HasTests: true, Deps: dep("scan/cli", "scan/internal/parse", "scan/internal/lex"),
			Reads: []string{"scan/internal/lex/testdata"}},
		{Path: "example.com/m/scan/internal/lex", Dir: "scan/internal/lex", HasTests: true, Deps: dep("scan/internal/lex"),
			Embeds: []string{"scan/internal/lex/rules/default.json"}, EmbedPatterns: []string{"rules/*.json", "all:tables"}},
		{Path: "example.com/m/scan/internal/parse", Dir: "scan/internal/parse", HasTests: true, Deps: dep("scan/internal/parse", "scan/internal/lex")},
	}}
}

// reviewNarrowing replaces reviewedNarrowing for one test.
func reviewNarrowing(t *testing.T, entries ...narrowing) {
	t.Helper()
	saved := reviewedNarrowing
	reviewedNarrowing = entries
	t.Cleanup(func() { reviewedNarrowing = saved })
}

// fixtureNarrowing is the fixture module's reviewed entry: audit/cli, for its
// documentation and script reads.
var fixtureNarrowing = narrowing{"example.com/m/audit/cli", []string{"docs", "audit/scripts"}, "test"}

func selectedNames(s selection) []string {
	var out []string
	for _, p := range s.selected() {
		out = append(out, strings.TrimPrefix(p.Path, "example.com/m/"))
	}
	return out
}

func TestChoose(t *testing.T) {
	every := []string{"agent", "audit/cli", "scan/cli", "scan/internal/lex", "scan/internal/parse"}
	for _, tc := range []struct {
		name    string
		changed []string
		want    []string
	}{
		{"source file selects dependents", []string{"scan/internal/lex/lex.go"}, []string{"scan/cli", "scan/internal/lex", "scan/internal/parse"}},
		{"mid-graph source file", []string{"scan/internal/parse/parse.go"}, []string{"scan/cli", "scan/internal/parse"}},
		{"test file selects its package only", []string{"scan/internal/lex/lex_test.go"}, []string{"scan/internal/lex"}},
		{"testdata selects its package and readers", []string{"scan/internal/lex/testdata/case/in.js"}, []string{"scan/cli", "scan/internal/lex"}},
		{"embedded file selects dependents", []string{"scan/internal/lex/rules/default.json"}, []string{"scan/cli", "scan/internal/lex", "scan/internal/parse"}},
		{"deleted file matching an embed pattern selects dependents", []string{"scan/internal/lex/rules/old.json"}, []string{"scan/cli", "scan/internal/lex", "scan/internal/parse"}},
		{"file under an embedded directory selects dependents", []string{"scan/internal/lex/tables/a/b.txt"}, []string{"scan/cli", "scan/internal/lex", "scan/internal/parse"}},
		{"file beside the embed pattern selects its package", []string{"scan/internal/lex/rules/notes.txt"}, []string{"scan/internal/lex"}},
		{"assembly file selects dependents", []string{"scan/internal/lex/fast_amd64.s"}, []string{"scan/cli", "scan/internal/lex", "scan/internal/parse"}},
		{"package without tests selects test dependents", []string{"audit/internal/model/model.go"}, []string{"audit/cli"}},
		{"file in a deleted package directory falls to its parent area", []string{"audit/internal/model/gone/gone.go"}, []string{"audit/cli"}},
		{"shared testdata outside any package", []string{"audit/testdata/npm/lock.json"}, []string{"audit/cli"}},
		{"documentation a test reads", []string{"docs/audit/rules.md"}, []string{"audit/cli"}},
		{"documentation no test reads", []string{"docs/scan/README.md", "README.md", ".zazz/project/plan.md"}, nil},
		{"Markdown inside a package directory", []string{"agent/README.md"}, []string{"agent"}},
		{"two areas", []string{"agent/agent.go", "audit/testdata/x.json"}, []string{"agent", "audit/cli"}},
		{"go.mod selects everything", []string{"docs/x.md", "go.mod"}, every},
		{"workflow selects everything", []string{".github/workflows/ci.yml"}, every},
		{"tools select everything", []string{"tools/testselect/select.go"}, every},
		{"unclaimed file selects everything", []string{"Makefile"}, every},
		{"unclaimed file under an area selects everything", []string{"scan/notes.txt"}, every},
		{"no change", nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := selectedNames(choose(fixtureModule(), tc.changed))
			if !slices.Equal(got, tc.want) {
				t.Errorf("choose(%q) = %q, want %q", tc.changed, got, tc.want)
			}
		})
	}
}

func TestContextToolSelection(t *testing.T) {
	const dir = "tools/context"
	const name = "example.com/m/" + dir
	m := fixtureModule()
	helper := &pkg{Dir: dir, Path: name, HasTests: true, Deps: map[string]bool{name: true}}
	m.Pkgs = append(m.Pkgs, helper)
	for _, files := range [][]string{
		{"tools/context/main.go", "tools/context/README.md", ".zazz/specifications/spec-index.md"},
		{"tools/context/README.md"}, {"tools/context/workspace_test.go"},
	} {
		if got := selectedNames(choose(m, files)); !slices.Equal(got, []string{dir}) {
			t.Errorf("choose(%q) = %q, want only the helper", files, got)
		}
	}
	// Other dependencies still contribute to a mixed diff.
	m.Pkgs[0].Reads = []string{"tools/context/README.md"}
	m.Pkgs[1].Deps[name] = true
	files := []string{"tools/context/main.go", "tools/context/README.md", "scan/cli/main.go"}
	if got := selectedNames(choose(m, files)); !slices.Equal(got, []string{"agent", "audit/cli", "scan/cli", dir}) {
		t.Errorf("lost a reader, dependent or changed package: %q", got)
	}
	for _, other := range []string{"tools/context/build.sh", "tools/context/sub/x.go",
		"tools/contextual/main.go", "tools/testselect/select.go", ".github/workflows/ci.yml", "go.mod"} {
		if !choose(m, []string{"tools/context/main.go", other}).all {
			t.Errorf("missing full suite for %s", other)
		}
	}
	helper.HasTests = false
	if !choose(m, files).all || !choose(fixtureModule(), files).all {
		t.Fatal("a missing or untested helper must retain full coverage")
	}
}

// TestChooseNarrowsToReadingTests: a package selected only because its tests read
// changed non-Go files runs only the tests that read them, when the reviewed list
// names the package for those reads. Any other reason, a read no particular test
// owns, or a read every test makes runs the whole package.
func TestChooseNarrowsToReadingTests(t *testing.T) {
	reviewNarrowing(t, fixtureNarrowing)
	for _, tc := range []struct {
		name    string
		changed []string
		want    map[string][]string
	}{
		{"documentation a test reads", []string{"docs/audit/rules.md"}, map[string][]string{"audit/cli": {"TestRules"}}},
		{"beside code in another area", []string{"docs/audit/rules.md", "agent/agent.go"}, map[string][]string{"audit/cli": {"TestRules"}}},
		{"two read paths", []string{"docs/audit/rules.md", "audit/scripts/gen.sh"}, map[string][]string{"audit/cli": {"TestGolden", "TestRules"}}},
		{"beside a package its tests link", []string{"docs/audit/rules.md", "audit/internal/model/model.go"}, nil},
		{"a read no particular test owns", []string{"audit/testdata/x.json"}, nil},
		{"one traced read and one untraced", []string{"docs/audit/rules.md", "audit/testdata/x.json"}, nil},
		{"a read every test makes", []string{"docs/shared/terms.md"}, nil},
		{"a Go file under a read path", []string{"audit/scripts/gen.go"}, nil},
		{"a package with no traces", []string{"scan/internal/lex/testdata/in.js"}, nil},
		{"every package", []string{"go.mod", "docs/audit/rules.md"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := choose(fixtureModule(), tc.changed)
			got := map[string][]string{}
			for path, tests := range s.narrow {
				got[strings.TrimPrefix(path, "example.com/m/")] = tests
			}
			if len(got) != len(tc.want) {
				t.Fatalf("choose(%q) narrows %v, want %v", tc.changed, got, tc.want)
			}
			for p, tests := range tc.want {
				if !slices.Equal(got[p], tests) {
					t.Errorf("choose(%q) runs %s tests %q, want %q", tc.changed, p, got[p], tests)
				}
			}
		})
	}
}

// TestChooseNarrowsOnlyReviewedReads: the trace alone never narrows. A test can
// read a file no literal names, such as a page another page links to, so a package
// runs whole unless the reviewed list names it for every read that selected it.
func TestChooseNarrowsOnlyReviewedReads(t *testing.T) {
	changed := []string{"docs/audit/rules.md", "audit/scripts/gen.sh"}
	for _, tc := range []struct {
		name    string
		entries []narrowing
		want    bool
	}{
		{"no entry", nil, false},
		{"another package's entry", []narrowing{{"example.com/m/scan/cli", []string{"docs", "audit/scripts"}, "test"}}, false},
		{"an entry for one of the two reads", []narrowing{{"example.com/m/audit/cli", []string{"docs"}, "test"}}, false},
		{"an entry for a path below the read", []narrowing{{"example.com/m/audit/cli", []string{"docs/audit/rules.md", "audit/scripts"}, "test"}}, false},
		{"an entry for both reads", []narrowing{fixtureNarrowing}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reviewNarrowing(t, tc.entries...)
			s := choose(fixtureModule(), changed)
			if got := selectedNames(s); !slices.Equal(got, []string{"audit/cli"}) {
				t.Fatalf("selected %q", got)
			}
			if got := len(s.narrow) > 0; got != tc.want {
				t.Errorf("narrowed %v (%v), want %v", got, s.narrow, tc.want)
			}
			if m := s.matrix(); !tc.want && (len(m) != 1 || m[0].Packages != "example.com/m/audit/cli" || m[0].RunPackages != "") {
				t.Errorf("matrix %+v, want the whole package", m)
			}
		})
	}
}

func TestMatrixRunsOnlyReadingTests(t *testing.T) {
	reviewNarrowing(t, fixtureNarrowing)
	m := fixtureModule()
	cli := m.Pkgs[1]
	cli.RaceSkipped = []string{"TestGolden", "TestRules"}
	s := choose(m, []string{"docs/audit/rules.md", "agent/agent.go"})
	want := []matrixEntry{
		{Area: "audit", RunPackages: "example.com/m/audit/cli", Run: "^(TestRules)$", NoRacePackages: "example.com/m/audit/cli", NoRaceRun: "^(TestRules)$"},
		{Area: "agent", Packages: "example.com/m/agent", NoRacePackages: "example.com/m/agent", NoRaceRun: "^(TestBig)$"},
	}
	if got := s.matrix(); !slices.Equal(got, want) {
		t.Errorf("matrix:\n got %+v\nwant %+v", got, want)
	}
	var b strings.Builder
	s.print(&b)
	for _, line := range []string{
		"example.com/m/audit/cli [audit]\n    docs/audit/rules.md is under docs/audit, which its tests read\n    only the tests that read these files: -run ^(TestRules)$\n",
		"with -race, only the tests that read changed files [audit]: example.com/m/audit/cli -run ^(TestRules)$\n",
		"without -race [audit]: example.com/m/audit/cli -run ^(TestRules)$\n",
	} {
		if !strings.Contains(b.String(), line) {
			t.Errorf("output lacks %q:\n%s", line, b.String())
		}
	}

	// A race-skipped test outside the narrowed set does not run again; an unknown
	// race-skipped set runs the narrowed tests again without -race.
	cli.RaceSkipped = []string{"TestGolden"}
	if got := choose(m, []string{"docs/audit/rules.md"}).matrix(); len(got) != 1 || got[0].NoRacePackages != "" || got[0].NoRaceRun != "" {
		t.Errorf("matrix %+v", got)
	}
	cli.RaceSkipAll = true
	if got := choose(m, []string{"docs/audit/rules.md"}).matrix(); len(got) != 1 || got[0].NoRaceRun != "^(TestRules)$" {
		t.Errorf("matrix %+v", got)
	}
}

func TestChooseExplainsEachPackage(t *testing.T) {
	s := choose(fixtureModule(), []string{"scan/internal/lex/lex.go", "docs/guide.md"})
	var b strings.Builder
	s.print(&b)
	for _, want := range []string{
		"no tests: docs/guide.md: documentation or configuration no test reads",
		"example.com/m/scan/cli [scan]\n    scan/internal/lex/lex.go is in example.com/m/scan/internal/lex, which its tests link",
		"example.com/m/scan/internal/lex [scan]\n    scan/internal/lex/lex.go is in the package",
	} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, b.String())
		}
	}
}

func TestMatrix(t *testing.T) {
	m := fixtureModule()
	m.Pkgs = append(m.Pkgs,
		&pkg{Path: "example.com/m/cmd/scan", Dir: "cmd/scan", HasTests: true, Deps: map[string]bool{"example.com/m/cmd/scan": true}},
		&pkg{Path: "example.com/m/scan/internal/judge", Dir: "scan/internal/judge", HasTests: true, Deps: map[string]bool{"example.com/m/scan/internal/judge": true}},
		&pkg{Path: "example.com/m/tools/lint", Dir: "tools/lint", HasTests: true, Deps: map[string]bool{"example.com/m/tools/lint": true},
			RaceSkipped: []string{"TestB"}},
		&pkg{Path: "example.com/m/tools/fmt", Dir: "tools/fmt", HasTests: true, Deps: map[string]bool{"example.com/m/tools/fmt": true},
			RaceSkipped: []string{"TestA", "TestB"}},
	)
	got := selectAll(m, "all").matrix()
	want := []matrixEntry{
		{Area: "audit", Packages: "example.com/m/audit/cli"},
		{Area: "scan", Packages: "example.com/m/scan/cli example.com/m/scan/internal/lex example.com/m/scan/internal/parse example.com/m/cmd/scan"},
		{Area: "scan-judge", Packages: "example.com/m/scan/internal/judge"},
		{Area: "agent", Packages: "example.com/m/agent", NoRacePackages: "example.com/m/agent", NoRaceRun: "^(TestBig)$"},
		{Area: "tools", Packages: "example.com/m/tools/lint example.com/m/tools/fmt",
			NoRacePackages: "example.com/m/tools/lint example.com/m/tools/fmt", NoRaceRun: "^(TestA|TestB)$"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("matrix:\n got %+v\nwant %+v", got, want)
	}

	m.Pkgs[0].RaceSkipAll = true
	if e := selectAll(m, "all").matrix()[3]; e.NoRaceRun != "." {
		t.Errorf("an unknown race-skipped set must run the whole package without -race, got %q", e.NoRaceRun)
	}
	if got := choose(fixtureModule(), []string{"docs/x.md"}).matrix(); len(got) != 0 {
		t.Errorf("documentation-only change has test jobs: %+v", got)
	}
	if got := (selection{fallback: "broken"}).matrix(); len(got) != 1 || got[0].Packages != "./..." || got[0].NoRaceRun != "." {
		t.Errorf("fallback matrix = %+v", got)
	}
}

func TestChecks(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"scan/internal/lex/lex.go", "agent/agent.go"} {
		writeFile(t, dir, f, "package x\n")
	}
	for _, tc := range []struct {
		name    string
		changed []string
		want    checks
	}{
		{"documentation only", []string{"docs/a.md"}, checks{}},
		{"Go source", []string{"scan/internal/lex/lex.go"},
			checks{GoFiles: "scan/internal/lex/lex.go", Vet: "example.com/m/scan/cli example.com/m/scan/internal/lex example.com/m/scan/internal/parse"}},
		{"deleted Go file is vetted, not formatted", []string{"audit/internal/model/old.go"},
			checks{Vet: "example.com/m/audit/cli example.com/m/audit/internal/model"}},
		{"test data", []string{"scan/internal/lex/testdata/in.js"}, checks{Vet: "example.com/m/scan/cli example.com/m/scan/internal/lex"}},
		{"shipped assets", []string{"agent/assets/skills/a/SKILL.md"}, checks{LintAssets: true, Vet: "example.com/m/agent"}},
		{"installer", []string{"agent/install/install.sh"}, checks{Installer: true, Vet: "example.com/m/agent"}},
		{"awkward Go file name checks the tree", []string{"agent/a b.go", "agent/agent.go", "agent/assets/x.md"}, checks{GoFiles: ".", Vet: "example.com/m/agent", LintAssets: true}},
		{"Go file name starting with a dash checks the tree", []string{"agent/-x.go"}, checks{GoFiles: ".", Vet: "example.com/m/agent"}},
		{"everything", []string{"go.mod"}, checks{GoFiles: ".", Vet: "./...", LintAssets: true, Installer: true, EvalTests: true}},
		{"evaluation script", []string{".zazz/evaluation/score.py"}, checks{EvalTests: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := choose(fixtureModule(), tc.changed).checks(dir); got != tc.want {
				t.Errorf("checks(%q) = %+v, want %+v", tc.changed, got, tc.want)
			}
		})
	}
	if got := (selection{fallback: "x"}).checks(dir); got != (checks{GoFiles: ".", Vet: "./...", LintAssets: true, Installer: true, EvalTests: true}) {
		t.Errorf("fallback checks = %+v", got)
	}
}
