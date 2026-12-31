package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

type changeSet struct {
	files    []string
	docsOnly bool
}

// changedFiles retains modes as well as paths so a symlink or mode change cannot
// take the documentation lane. Renames count as a deletion and an addition.
func changedFiles(dir, base, head string) (changeSet, error) {
	cmd := exec.Command("git", "diff", "--raw", "--no-relative", "--no-renames", "-z", "--end-of-options", base, head, "--")
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return changeSet{}, fmt.Errorf("git diff %s %s: %w: %s", base, head, err, bytes.TrimSpace(stderr.Bytes()))
	}
	if len(out) == 0 {
		return changeSet{}, nil
	}
	records := strings.Split(string(out), "\x00")
	if len(records)%2 != 1 || records[len(records)-1] != "" {
		return changeSet{}, fmt.Errorf("malformed git diff records")
	}
	diff := changeSet{docsOnly: true}
	for i := 0; i < len(records)-1; i += 2 {
		header := strings.Fields(records[i])
		file := records[i+1]
		if len(header) != 5 || !strings.HasPrefix(header[0], ":") || file == "" {
			return changeSet{}, fmt.Errorf("malformed git diff record")
		}
		diff.files = append(diff.files, file)
		oldMode, newMode := strings.TrimPrefix(header[0], ":"), header[1]
		proseChange := (oldMode == "100644" && newMode == "100644" && header[4] == "M") ||
			(oldMode == "000000" && newMode == "100644" && header[4] == "A") ||
			(oldMode == "100644" && newMode == "000000" && header[4] == "D")
		diff.docsOnly = diff.docsOnly && proseChange && (proseMarkdown(file) || unreadData(file))
	}
	return diff, nil
}

// proseMarkdown is deliberately narrower than noGoImpact: documentation can
// bypass the Go graph only in locations that hold prose, not runtime inputs.
func proseMarkdown(file string) bool {
	switch strings.ToLower(path.Ext(file)) {
	case ".md", ".markdown", ".mdx", ".mdc":
	default:
		return false
	}
	dir := path.Dir(file)
	if dir == "." {
		return true
	}
	dirs := strings.Split(dir, "/")
	if slices.Contains(dirs, "testdata") || slices.Contains(dirs, "fixtures") {
		return false
	}
	switch dirs[0] {
	case "docs":
		return len(dirs) == 1 || dirs[1] != "samples"
	case ".zazz", ".agents", ".claude":
		return true
	}
	// Module overview files sit directly beneath a public top-level directory.
	// Tooling stays on the Go lane, including its own documentation.
	return len(dirs) == 1 && strings.EqualFold(strings.TrimSuffix(path.Base(file), path.Ext(file)), "README") &&
		!strings.HasPrefix(dir, ".") && !runsAll(file)
}

// savedScannerResults names the folders of docs/samples/<application> that hold the
// saved results of other scanners.
var savedScannerResults = []string{"bearer", "codeql", "opengrep", "semgrep"}

// unreadData reports whether file is a sample page or saved data that no Go test
// reads, so it can take the documentation-only lane. The Dependency Audit gallery,
// the schemas under docs and the folders below .zazz/evaluation are test inputs and
// stay on the Go lane. Code Scan's own saved reports (docs/samples/<application>/findings.json
// and its neighbors) stay there too, by choice: the tests read their own copies in
// scan/testdata/saved-reports.
// TestUnreadDataIsNotRead holds this to the paths that tests name.
func unreadData(file string) bool {
	ext := strings.ToLower(path.Ext(file))
	data := ext == ".json" || ext == ".jsonl"
	if evaluationFile(file) {
		return data || ext == ".py"
	}
	dirs := strings.Split(path.Dir(file), "/")
	if dirs[0] == ".zazz" {
		return data && !strings.HasPrefix(file, ".zazz/evaluation/")
	}
	if len(dirs) < 2 || dirs[0] != "docs" || dirs[1] != "samples" {
		return false
	}
	if len(dirs) > 2 && dirs[2] == "dependency-audit" {
		return false
	}
	return ext == ".md" || ext != ".go" && len(dirs) > 3 && slices.Contains(savedScannerResults, dirs[3])
}

// evaluationFile reports whether file is a key, a score or a script directly in
// .zazz/evaluation. The scripts have Python tests there, which the check job runs.
func evaluationFile(file string) bool {
	return path.Dir(file) == ".zazz/evaluation"
}

func isAncestor(dir, base, head string) bool {
	cmd := exec.Command("git", "merge-base", "--is-ancestor", "--", base, head)
	cmd.Dir = dir
	return cmd.Run() == nil
}

// runsAll identifies build and test infrastructure, including tools by default.
func runsAll(file string) bool {
	switch file {
	case "go.mod", "go.sum", "go.work", "go.work.sum":
		return true
	}
	return strings.HasPrefix(file, ".github/") || strings.HasPrefix(file, "tools/")
}

// The standalone context CLI does not drive CI. Its sources and README can
// use ordinary ownership, dependency and read tracking when its tests exist.
// Keep scripts, subdirectories and unknown inputs on the full-suite path.
func contextToolInput(file string, owner *pkg) bool {
	return owner != nil && owner.HasTests && path.Dir(file) == "tools/context" &&
		(path.Ext(file) == ".go" || path.Base(file) == "README.md")
}

// noGoImpact reports whether a file that no package owns, embeds or reads can be left
// out of Go testing: documentation and agent or editor configuration. Any other
// unclaimed file selects every package.
func noGoImpact(file string) bool {
	for _, prefix := range []string{"docs/", ".zazz/", ".agents/", ".claude/"} {
		if strings.HasPrefix(file, prefix) {
			return true
		}
	}
	if strings.HasSuffix(file, ".md") {
		return true
	}
	switch file {
	case "LICENSE", ".gitignore", ".gitattributes", ".editorconfig", ".env.sample":
		return true
	}
	return false
}

// selection is the chosen packages and why each was chosen.
type selection struct {
	m        *module
	reasons  map[string][]string // import path -> reasons
	notes    []string            // changed files that select nothing, and why
	fallback string              // set when every package is tested without a package graph
	all      bool                // every package and every check: no diff narrows anything
	docsOnly bool                // verified prose-only diff; no Go graph was loaded
	// docTests and docTestsRun are the documentation tests a prose-only diff
	// still runs: the pages they read changed (see docLaneSelection).
	docTests, docTestsRun string
	affected              map[string]bool // packages to vet, with or without tests
	changed               []string        // the changed files, when the selection came from a diff
	// whole holds the packages selected for a reason other than a non-Go file their
	// tests read; reads lists the read paths that selected the others.
	whole map[string]bool
	reads map[string][]string
	// narrow maps a package selected only through reads its tests trace to the only
	// tests it runs: those that read the changed files (see pkg.ReadTests).
	narrow map[string][]string
}

func (s *selection) add(p *pkg, reason string) {
	s.affected[p.Path] = true
	if !p.HasTests {
		return
	}
	if s.whole != nil {
		s.whole[p.Path] = true
	}
	s.reason(p, reason)
}

// addRead selects p because file is under r, a path its tests read. A Go file can
// change what the tests build, so it runs the whole package like any other reason.
func (s *selection) addRead(p *pkg, file, r string) {
	if strings.HasSuffix(file, ".go") || compiled(file) {
		s.add(p, file+" is under "+r+", which its tests read")
		return
	}
	s.affected[p.Path] = true
	if !p.HasTests {
		return
	}
	s.reads[p.Path] = append(s.reads[p.Path], r)
	s.reason(p, file+" is under "+r+", which its tests read")
}

func (s *selection) reason(p *pkg, reason string) {
	for _, r := range s.reasons[p.Path] {
		if r == reason {
			return
		}
	}
	s.reasons[p.Path] = append(s.reasons[p.Path], reason)
}

func selectAll(m *module, reason string) selection {
	s := selection{m: m, reasons: map[string][]string{}, affected: map[string]bool{}, all: true}
	for _, p := range m.Pkgs {
		s.add(p, reason)
	}
	return s
}

// compiled reports whether a file can be part of a package's build: a non-test Go
// file, or an assembly, C, C++, Objective-C, Fortran or object file.
func compiled(file string) bool {
	if strings.HasSuffix(file, "_test.go") {
		return false
	}
	switch path.Ext(file) {
	case ".go", ".s", ".S", ".sx", ".c", ".h", ".cc", ".cpp", ".cxx", ".hh", ".hpp", ".hxx", ".m", ".f", ".F", ".for", ".f90", ".syso":
		return true
	}
	return false
}

// matchesEmbed reports whether file could be embedded by p: it matches one of the
// package's //go:embed patterns or lies under a directory one names.
func matchesEmbed(p *pkg, file string) bool {
	if !strings.HasPrefix(file, p.Dir+"/") && p.Dir != "." {
		return false
	}
	rel := strings.TrimPrefix(file, p.Dir+"/")
	for _, pattern := range p.EmbedPatterns {
		pattern = strings.TrimPrefix(pattern, "all:")
		for prefix := rel; ; prefix = path.Dir(prefix) {
			if ok, _ := path.Match(pattern, prefix); ok {
				return true
			}
			if !strings.Contains(prefix, "/") {
				break
			}
		}
	}
	return false
}

// within reports whether file is target itself or lies under directory target.
func within(file, target string) bool {
	return target == "." || file == target || strings.HasPrefix(file, target+"/")
}

// choose selects the packages whose tests a set of changed files can affect:
//
//   - module files, .github/ and tools/ except contextToolInput select every package;
//   - a non-test Go file, or a file a package embeds, selects the package that owns it
//     and every package whose test binary links that package;
//   - any other file in a package directory (a _test.go file, testdata) selects that
//     package;
//   - a file under a path some package's tests read selects that package;
//   - documentation selects nothing, and any other unclaimed file selects everything.
//
// A package selected only by non-Go files its tests read runs only the tests that
// read them, when reviewedNarrowing lists every such read, each is traced to
// particular tests and those are not all of the package's tests.
func choose(m *module, changed []string) selection {
	s := selection{m: m, reasons: map[string][]string{}, affected: map[string]bool{}, changed: changed,
		whole: map[string]bool{}, reads: map[string][]string{}}
	dirs := map[string]*pkg{}
	for _, p := range m.Pkgs {
		dirs[p.Dir] = p
	}
	for _, file := range changed {
		if runsAll(file) && !contextToolInput(file, dirs[path.Dir(file)]) {
			return selectAll(m, file+" changes how every package is built or tested")
		}
		claimed := false
		dependents := func(changedPkg *pkg) {
			for _, p := range m.Pkgs {
				if p.Deps[changedPkg.Path] {
					if p == changedPkg {
						s.add(p, file+" is in the package")
					} else {
						s.add(p, file+" is in "+changedPkg.Path+", which its tests link")
					}
				}
			}
		}
		for _, p := range m.Pkgs {
			if slices.Contains(p.Embeds, file) || matchesEmbed(p, file) {
				claimed = true
				dependents(p)
			}
		}
		// The nearest enclosing package directory owns the file.
		for d := path.Dir(file); ; d = path.Dir(d) {
			if p := dirs[d]; p != nil {
				claimed = true
				// A Go file below the package directory may be a package deleted by this
				// change; its dependents are the ones its removal can break.
				if compiled(file) {
					dependents(p)
				} else {
					s.add(p, file+" is in the package directory")
				}
				break
			}
			if d == "." {
				break
			}
		}
		for _, p := range m.Pkgs {
			for _, r := range p.Reads {
				if within(file, r) {
					claimed = true
					s.addRead(p, file, r)
				}
			}
		}
		if claimed {
			continue
		}
		if noGoImpact(file) {
			s.notes = append(s.notes, file+": documentation or configuration no test reads")
			continue
		}
		return selectAll(m, file+" belongs to no package and is not known to be documentation")
	}
	s.narrow = map[string][]string{}
	for _, p := range m.Pkgs {
		if s.whole[p.Path] || len(s.reads[p.Path]) == 0 {
			continue
		}
		var tests []string
		for _, r := range s.reads[p.Path] {
			traced := p.ReadTests[r]
			if !narrowingReviewed(p.Path, r) {
				traced = nil
			}
			if traced == nil {
				tests = nil // missing or untraced: the whole package
				break
			}
			tests = append(tests, traced...)
		}
		sort.Strings(tests)
		if tests = compactStrings(tests); len(tests) > 0 && len(tests) < len(p.Tests) {
			s.narrow[p.Path] = tests
		}
	}
	return s
}

// narrowing names one package that may run only the tests reading a changed file,
// and the read paths that holds under.
type narrowing struct {
	pkg   string   // import path
	under []string // module-relative paths: a read at or below one may be narrowed
	why   string
}

// reviewedNarrowing lists the only reads choose and docLaneSelection narrow a
// package for. A package that is not listed, or a read outside an entry's paths,
// runs whole on the Go lane (and exits the documentation-only lane).
//
// The trace in scanTests knows which tests hold a path literal. It cannot know
// that those are the only tests a file affects: a test can open a file another
// file names (a link checker), call a reader in another package or a non-test
// file, build a path at run time, or use what an earlier test stored. Running the
// whole package hid all of that. So an entry is added only after reading the
// package's tests, and says why the tests holding the literals are every test
// those files can affect. The full suite on every push to stage is the backstop.
var reviewedNarrowing = []narrowing{
	{"github.com/zazzcode/zazzles/audit/cli", []string{"README.md", "docs"},
		"its tests open README.md, docs/README.md, docs/automation.md and the files under docs/audit by literal alone, read their text and never open a file a page links to; no non-test file, init or TestMain reads documentation. The whole package takes 3 to 4 minutes under the race detector on a CI runner"},
	{"github.com/zazzcode/zazzles/agent/install", []string{"docs", ".zazz/docs/scan-remediation-iterative-improvement-guide.md"},
		"its documentation tests open guides under docs/ and .zazz/docs/ by literal alone, read their text and never open a file a page links to; no non-test file, init or TestMain reads repository documentation"},
	{"github.com/zazzcode/zazzles/agent/internal/codescan", []string{"docs/agent/code-scan-evidence.md", "docs/scan/findings-schema.md"},
		"only TestHoldTextsMatchDocs opens those two pages by literal alone and checks their tables; no non-test file, init or TestMain reads documentation"},
	{"github.com/zazzcode/zazzles/audit/internal/lifecycle", []string{"docs/audit/reference/rules/runtime.md"},
		"only stated_test opens runtime.md by literal alone and checks its table rows; no non-test file, init or TestMain reads documentation"},
	{"github.com/zazzcode/zazzles/audit/internal/report", []string{".zazz/specifications/audit/13-agent-ready-output/09-decision-first-report.md"},
		"only specFlawWords opens that specification by literal alone and extracts its flaw word block; no non-test file, init or TestMain reads documentation"},
	{"github.com/zazzcode/zazzles/internal/scanmeaning", []string{".zazz/architecture/decisions.md", "agent", "scan"},
		"owners_test (TestMeaningOwners) opens decisions.md and walks agent/ and scan/ by literal alone, and impact_test (TestOneRepairComparator, TestHomeListsSortByRank) inspects .go files under agent/ and scan/ by literal alone; Go file changes still run the whole package via addRead, and no non-test file, init or TestMain reads documentation"},
	{"github.com/zazzcode/zazzles/internal/sensitivefields", []string{"agent", "scan"},
		"only TestNoNameListsInCode walks agent/ and scan/ by literal alone and inspects .go files; Go file changes still run the whole package via addRead"},
	{"github.com/zazzcode/zazzles/scan/cli", []string{"docs/automation.md", "docs/scan"},
		"its documentation tests open docs/automation.md and pages under docs/scan by literal alone and never follow links to other repository pages; no non-test file, init or TestMain reads documentation"},
	{"github.com/zazzcode/zazzles/scan/internal/analysispacks", []string{"docs/scan/detection-capabilities.md", "docs/scan/protection-forms.md"},
		"only protection_forms_test and registered_kinds_file_test open those two pages by literal alone; no non-test file, init or TestMain reads documentation"},
	{"github.com/zazzcode/zazzles/scan/internal/judge", []string{"README.md", "docs"},
		"only decided_docs_test opens README.md and the listed docs/ pages via complete literals in decidedDocs; no non-test file, init or TestMain reads documentation. The whole package takes 3 to 4 minutes under the race detector on a CI runner"},
	{"github.com/zazzcode/zazzles/scan/internal/report", []string{"docs/scan/detection-capabilities.md", "docs/scan/interpreting-results.md", "docs/scan/running-scans.md"},
		"only docs_lists_test opens those three pages by literal alone; no non-test file, init or TestMain reads documentation"},
}

// narrowingReviewed reports whether pkg may be narrowed for a change under read.
func narrowingReviewed(pkg, read string) bool {
	for _, n := range reviewedNarrowing {
		if n.pkg == pkg && slices.ContainsFunc(n.under, func(u string) bool { return within(read, u) }) {
			return true
		}
	}
	return false
}

// runPattern is a go test -run pattern that matches exactly the named top-level tests.
func runPattern(names []string) string {
	names = compactStrings(slices.Sorted(slices.Values(names)))
	return "^(" + strings.Join(names, "|") + ")$"
}

// areaOf groups packages into CI test jobs by top-level directory. The scan command's
// compatibility entry point at cmd/ belongs with Code Scan.
func areaOf(dir string) string {
	top, _, _ := strings.Cut(dir, "/")
	switch top {
	case "cmd":
		return "scan"
	case ".":
		return "root"
	}
	return top
}

var areaOrder = map[string]int{"audit": 0, "scan": 1, "agent": 2}

// ownJob lists packages that get a test job of their own, named after their area and
// base name, because sharing a runner with their area's other heavy packages pushed
// them toward Go's per-package time limit. scan/internal/judge took 202-258 s beside
// scan/cli, pipeline and langjs on a four-core runner.
var ownJob = map[string]bool{"scan/internal/judge": true}

// jobOf names the test job for a package directory.
func jobOf(dir string) string {
	if ownJob[dir] {
		return areaOf(dir) + "-" + path.Base(dir)
	}
	return areaOf(dir)
}

func (s selection) selected() []*pkg {
	var out []*pkg
	if s.m == nil {
		return nil
	}
	for _, p := range s.m.Pkgs {
		if len(s.reasons[p.Path]) > 0 {
			out = append(out, p)
		}
	}
	return out
}

func (s selection) matrix() []matrixEntry {
	if s.fallback != "" {
		return []matrixEntry{{Area: "all", Packages: "./...", NoRacePackages: "./...", NoRaceRun: "."}}
	}
	byArea := map[string][]*pkg{}
	for _, p := range s.selected() {
		a := jobOf(p.Dir)
		byArea[a] = append(byArea[a], p)
	}
	areas := make([]string, 0, len(byArea))
	for a := range byArea {
		areas = append(areas, a)
	}
	sort.Slice(areas, func(i, j int) bool {
		ai, _, _ := strings.Cut(areas[i], "-")
		aj, _, _ := strings.Cut(areas[j], "-")
		oi, iok := areaOrder[ai]
		oj, jok := areaOrder[aj]
		switch {
		case iok && jok && oi != oj:
			return oi < oj
		case iok != jok:
			return iok
		}
		return areas[i] < areas[j]
	})
	entries := []matrixEntry{}
	for _, a := range areas {
		e := matrixEntry{Area: a}
		var pkgs, norace, names, run, runNames []string
		all := false
		for _, p := range byArea[a] {
			// One pattern serves every narrowed package of the area: a test name
			// two of them share only adds a test.
			if tests := s.narrow[p.Path]; tests != nil {
				run = append(run, p.Path)
				runNames = append(runNames, tests...)
				skipped := tests
				if !p.RaceSkipAll {
					skipped = slices.DeleteFunc(slices.Clone(tests), func(t string) bool { return !slices.Contains(p.RaceSkipped, t) })
				}
				if len(skipped) > 0 {
					norace = append(norace, p.Path)
					names = append(names, skipped...)
				}
				continue
			}
			pkgs = append(pkgs, p.Path)
			if p.RaceSkipAll || len(p.RaceSkipped) > 0 {
				norace = append(norace, p.Path)
				names = append(names, p.RaceSkipped...)
				all = all || p.RaceSkipAll
			}
		}
		e.Packages = strings.Join(pkgs, " ")
		e.NoRacePackages = strings.Join(norace, " ")
		if len(run) > 0 {
			e.RunPackages = strings.Join(run, " ")
			e.Run = runPattern(runNames)
		}
		switch {
		case all:
			e.NoRaceRun = "."
		case len(names) > 0:
			e.NoRaceRun = runPattern(names)
		}
		entries = append(entries, e)
	}
	return entries
}

func compactStrings(in []string) []string {
	out := in[:0]
	for i, s := range in {
		if i == 0 || s != in[i-1] {
			out = append(out, s)
		}
	}
	return out
}

func (s selection) print(w io.Writer) {
	if s.docsOnly {
		if s.docTests != "" {
			fmt.Fprintf(w, "documentation-only diff: documentation tests %s -run %s\n", s.docTests, s.docTestsRun)
			return
		}
		fmt.Fprintln(w, "documentation-only diff: no Go checks selected")
		return
	}
	if s.fallback != "" {
		fmt.Fprintf(w, "every package: %s\n", s.fallback)
		return
	}
	for _, n := range s.notes {
		fmt.Fprintf(w, "no tests: %s\n", n)
	}
	sel := s.selected()
	if len(sel) == 0 {
		fmt.Fprintln(w, "no Go test package selected")
		return
	}
	for _, p := range sel {
		fmt.Fprintf(w, "%s [%s]\n", p.Path, jobOf(p.Dir))
		for _, r := range s.reasons[p.Path] {
			fmt.Fprintf(w, "    %s\n", r)
		}
		if tests := s.narrow[p.Path]; tests != nil {
			fmt.Fprintf(w, "    only the tests that read these files: -run %s\n", runPattern(tests))
		}
	}
	for _, e := range s.matrix() {
		if e.RunPackages != "" {
			fmt.Fprintf(w, "with -race, only the tests that read changed files [%s]: %s -run %s\n", e.Area, e.RunPackages, e.Run)
		}
		if e.NoRacePackages != "" {
			fmt.Fprintf(w, "without -race [%s]: %s -run %s\n", e.Area, e.NoRacePackages, e.NoRaceRun)
		}
	}
}

// checks says which whole-module checks a change needs. Every value covers everything
// when the selection is not narrowed by a diff.
type checks struct {
	GoFiles    string // files for gofmt -l: "." for the whole tree, empty for none
	Vet        string // packages for go vet: "./..." for all, empty for none
	LintAssets bool   // lint every Markdown file of the shipped agent/assets tree
	Installer  bool   // check the installer's shell syntax
	// DocGuard runs the tools/docguard test in the documentation-only lane,
	// which loads no package graph. On the Go lane the guard is selected
	// through the living guides it reads.
	DocGuard bool
	// DocTests and DocTestsRun name the documentation tests that the
	// documentation-only lane runs because a page they read changed.
	DocTests, DocTestsRun string
	// EvalTests runs the Python tests of the evaluation scripts, in either lane.
	EvalTests bool
}

func (s selection) checks(dir string) checks {
	evalTests := slices.ContainsFunc(s.changed, evaluationFile)
	if s.docsOnly {
		return checks{DocGuard: true, DocTests: s.docTests, DocTestsRun: s.docTestsRun, EvalTests: evalTests}
	}
	if s.all || s.fallback != "" {
		return checks{GoFiles: ".", Vet: "./...", LintAssets: true, Installer: true, EvalTests: true}
	}
	c := checks{EvalTests: evalTests}
	var goFiles, vet []string
	awkward := false
	for _, f := range s.changed {
		switch {
		case strings.HasPrefix(f, "agent/assets/"):
			c.LintAssets = true
		case f == "agent/install/install.sh":
			c.Installer = true
		}
		if !strings.HasSuffix(f, ".go") {
			continue
		}
		if strings.ContainsAny(f, " \t\r\n\"'$`\\*?[") || strings.HasPrefix(f, "-") || strings.HasPrefix(path.Base(f), "-") {
			awkward = true // a name the workflow cannot pass word by word: check the tree
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(f))); err == nil {
			goFiles = append(goFiles, f) // a deleted file has nothing to format
		}
	}
	c.GoFiles = strings.Join(goFiles, " ")
	if awkward {
		c.GoFiles = "."
	}
	for _, p := range s.m.Pkgs {
		if s.affected[p.Path] {
			vet = append(vet, p.Path)
		}
	}
	c.Vet = strings.Join(vet, " ")
	return c
}
