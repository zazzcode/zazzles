package main

import (
	"errors"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// docLaneTest is a test file that holds documentation pages to a tool. The
// documentation-only lane loads no package graph, so it parses this one file
// for the pages it reads, as scanTests does for every test file, and runs the
// file's tests when one of those pages changes. Pages no such file reads stay
// in the fast lane.
type docLaneTest struct {
	file string // module-relative test file
	run  string // go test -run pattern that selects exactly the file's tests
}

var docLaneTests = []docLaneTest{
	{"scan/cli/automation_docs_test.go", "^TestAutomation"},
	{"audit/cli/automation_docs_test.go", "^TestAutomation"},
	{"audit/cli/docs_test.go", "^Test(Schema|Rules|Flags)Documented$"},
	{"scan/internal/report/docs_lists_test.go", "^TestGeneratedLists"},
	{"scan/cli/flags_docs_test.go", "^TestGeneratedFlags"},
	{"scan/cli/how_it_works_doc_test.go", "^TestHowItWorks"},
	// The owner table of .zazz/architecture/decisions.md, held to the code.
	{"internal/scanmeaning/owners_test.go", "^TestMeaningOwners$"},
}

// docLaneSelection returns the packages and the -run pattern of the
// documentation tests that read a changed file. A test file that does not
// exist reads nothing; one that cannot be parsed is selected.
func docLaneSelection(root string, changed []string) (packages, run string) {
	var pkgs, runs []string
	for _, test := range docLaneTests {
		dir := path.Dir(test.file)
		file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(root, filepath.FromSlash(test.file)), nil, parser.SkipObjectResolution)
		selected := false
		switch {
		case errors.Is(err, fs.ErrNotExist):
		case err != nil:
			selected = true
		default:
			for _, lit := range pathLiterals(file) {
				r, ok := resolveRead(root, dir, lit)
				for _, f := range changed {
					selected = selected || ok && within(f, r)
				}
			}
		}
		if !selected {
			continue
		}
		if !slices.Contains(pkgs, "./"+dir) {
			pkgs = append(pkgs, "./"+dir)
		}
		if !slices.Contains(runs, test.run) {
			runs = append(runs, test.run)
		}
	}
	return strings.Join(pkgs, " "), strings.Join(runs, "|")
}
