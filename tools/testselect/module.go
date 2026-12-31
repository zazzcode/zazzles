package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// pkg is one package of the module, with everything selection needs to know about it.
type pkg struct {
	Path     string          // import path
	Dir      string          // directory relative to the module root, slash-separated; "." for the root
	HasTests bool            // has _test.go files
	Deps     map[string]bool // import paths it and its test binary link, itself included
	Embeds   []string        // embedded files, module-relative
	// EmbedPatterns are the package's //go:embed patterns, relative to Dir. A file that
	// matches one, even one deleted by the change, can alter what the package embeds.
	EmbedPatterns []string
	Reads         []string // paths its tests read outside Dir, module-relative; "." is the whole module
	// Tests are the names go test -run matches: top-level tests, examples and fuzz targets.
	Tests []string
	// ReadTests maps each path in Reads to the tests that reach a literal naming it.
	// It maps to nil when the readers cannot be told apart, so a change under that path
	// runs the whole package.
	ReadTests map[string][]string
	// RaceSkipped lists the top-level tests that call skipUnderRace. RaceSkipAll is set
	// when skipUnderRace is called from somewhere else, so the tests it skips are unknown.
	RaceSkipped []string
	RaceSkipAll bool
}

type module struct {
	Root string // absolute module root
	Pkgs []*pkg // sorted by import path
}

type listedPackage struct {
	ImportPath         string
	Dir                string
	GoFiles            []string
	TestGoFiles        []string
	XTestGoFiles       []string
	EmbedFiles         []string
	TestEmbedFiles     []string
	XTestEmbedFiles    []string
	EmbedPatterns      []string
	TestEmbedPatterns  []string
	XTestEmbedPatterns []string
	Deps               []string
	Error              *struct{ Err string }
	DepsErrors         []*struct{ Err string }
}

func goCommand(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go %s: %w: %s", strings.Join(args, " "), err, bytes.TrimSpace(stderr.Bytes()))
	}
	return out, nil
}

// loadModule lists the module's packages and their test dependency sets, then scans
// each package's test files for the paths they read and the race-skipped tests.
func loadModule(dir string, changed ...string) (*module, error) {
	rootOut, err := goCommand(dir, "list", "-m", "-f", "{{.Dir}}")
	if err != nil {
		return nil, err
	}
	root := strings.TrimSpace(string(rootOut))
	if root == "" || strings.Contains(root, "\n") {
		return nil, fmt.Errorf("expected one main module, got %q", root)
	}

	listed, err := goCommand(dir, "list", "-e", "-json=ImportPath,Dir,GoFiles,TestGoFiles,XTestGoFiles,EmbedFiles,TestEmbedFiles,XTestEmbedFiles,EmbedPatterns,TestEmbedPatterns,XTestEmbedPatterns,Deps,Error,DepsErrors", "./...")
	if err != nil {
		return nil, err
	}
	m := &module{Root: root}
	byPath := map[string]*pkg{}
	dec := json.NewDecoder(bytes.NewReader(listed))
	for {
		var lp listedPackage
		if err := dec.Decode(&lp); err == io.EOF {
			break
		} else if err != nil {
			return nil, fmt.Errorf("decode go list: %w", err)
		}
		if lp.Error != nil {
			return nil, fmt.Errorf("package %s: %s", lp.ImportPath, lp.Error.Err)
		}
		if len(lp.DepsErrors) > 0 {
			return nil, fmt.Errorf("package %s: %s", lp.ImportPath, lp.DepsErrors[0].Err)
		}
		rel, err := filepath.Rel(root, lp.Dir)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return nil, fmt.Errorf("package %s is outside the module root", lp.ImportPath)
		}
		p := &pkg{
			Path:     lp.ImportPath,
			Dir:      filepath.ToSlash(rel),
			HasTests: len(lp.TestGoFiles)+len(lp.XTestGoFiles) > 0,
			Deps:     map[string]bool{lp.ImportPath: true},
		}
		for _, files := range [][]string{lp.EmbedFiles, lp.TestEmbedFiles, lp.XTestEmbedFiles} {
			for _, f := range files {
				p.Embeds = append(p.Embeds, path.Join(p.Dir, f))
			}
		}
		for _, patterns := range [][]string{lp.EmbedPatterns, lp.TestEmbedPatterns, lp.XTestEmbedPatterns} {
			p.EmbedPatterns = append(p.EmbedPatterns, patterns...)
		}
		// A package without tests still needs vetting when what it imports changes.
		for _, d := range lp.Deps {
			p.Deps[d] = true
		}
		tests := append(append([]string{}, lp.TestGoFiles...), lp.XTestGoFiles...)
		if err := scanTests(root, p, tests, changed...); err != nil {
			return nil, err
		}
		m.Pkgs = append(m.Pkgs, p)
		byPath[p.Path] = p
	}
	if len(m.Pkgs) == 0 {
		return nil, fmt.Errorf("go list found no packages")
	}

	// The test binary "p.test" links p, its external test package and everything they
	// import, so its Deps are exactly the packages whose change can alter p's tests.
	deps, err := goCommand(dir, "list", "-e", "-test", "-f", "{{.ImportPath}}\t{{join .Deps \" \"}}", "./...")
	if err != nil {
		return nil, err
	}
	scanner := bufio.NewScanner(bytes.NewReader(deps))
	scanner.Buffer(make([]byte, 0, 1<<20), 1<<26)
	for scanner.Scan() {
		name, list, _ := strings.Cut(scanner.Text(), "\t")
		owner, ok := strings.CutSuffix(name, ".test")
		if !ok || byPath[owner] == nil {
			continue
		}
		for _, d := range strings.Fields(list) {
			d, _, _ = strings.Cut(d, " ") // "x [p.test]" is x recompiled for p's tests
			byPath[owner].Deps[d] = true
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	sort.Slice(m.Pkgs, func(i, j int) bool { return m.Pkgs[i].Path < m.Pkgs[j].Path })
	return m, nil
}

func (m *module) printReads(w io.Writer) {
	for _, p := range m.Pkgs {
		if len(p.Reads) == 0 && len(p.RaceSkipped) == 0 && !p.RaceSkipAll {
			continue
		}
		fmt.Fprintln(w, p.Path)
		for _, r := range p.Reads {
			fmt.Fprintf(w, "    reads %s\n", r)
		}
		for _, t := range p.RaceSkipped {
			fmt.Fprintf(w, "    skips under -race: %s\n", t)
		}
		if p.RaceSkipAll {
			fmt.Fprintln(w, "    skips unknown tests under -race")
		}
	}
}
