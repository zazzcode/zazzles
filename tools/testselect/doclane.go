package main

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// docLaneSelection scans the repository's *_test.go files without loading the
// Go package graph and returns the packages and -run pattern of the reading
// tests that cover changed files.
//
// It returns ok == true when every non-docguard/non-testselect package whose
// tests read a changed file is on reviewedNarrowing for that read and traces
// the read to particular tests. Otherwise it returns ok == false so the caller
// exits the documentation-only lane and falls back to the normal Go lane.
func docLaneSelection(root string, changed []string) (packages, run string, ok bool) {
	scanned, err := scanDocLanePackages(root, changed...)
	if err != nil {
		return "", "", false
	}
	return selectDocLane(scanned, changed)
}

func scanDocLanePackages(root string, changed ...string) ([]*pkg, error) {
	modPath, err := readModulePath(root)
	if err != nil {
		return nil, err
	}
	testFilesByDir, err := collectTestFiles(root)
	if err != nil {
		return nil, err
	}
	dirs := make([]string, 0, len(testFilesByDir))
	for dir := range testFilesByDir {
		dirs = append(dirs, dir)
	}
	sort.Strings(dirs)

	scanned := make([]*pkg, 0, len(dirs))
	for _, dir := range dirs {
		if dir == "tools/docguard" || dir == "tools/testselect" {
			continue // docguard always runs via doc_guard; testselect holds fixture literals
		}
		p := &pkg{
			Path:     importPath(modPath, dir),
			Dir:      dir,
			HasTests: true,
		}
		if err := scanTests(root, p, testFilesByDir[dir], changed...); err != nil {
			return nil, err
		}
		scanned = append(scanned, p)
	}
	return scanned, nil
}

func selectDocLane(scanned []*pkg, changed []string) (packages, run string, ok bool) {
	var pkgs, tests []string
	for _, p := range scanned {
		var pkgTests []string
		for _, r := range p.Reads {
			matched := false
			for _, f := range changed {
				if within(f, r) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
			traced := p.ReadTests[r]
			if !narrowingReviewed(p.Path, r) || len(traced) == 0 {
				return "", "", false
			}
			pkgTests = append(pkgTests, traced...)
		}
		if len(pkgTests) == 0 {
			continue
		}
		pkgArg := "."
		if p.Dir != "." {
			pkgArg = "./" + p.Dir
		}
		pkgs = append(pkgs, pkgArg)
		tests = append(tests, pkgTests...)
	}
	if len(pkgs) == 0 {
		return "", "", true
	}
	return strings.Join(pkgs, " "), runPattern(tests), true
}

func readModulePath(root string) (string, error) {
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	for line := range strings.SplitSeq(string(data), "\n") {
		line, _, _ = strings.Cut(line, "//")
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == "module" {
			if unquoted, err := strconv.Unquote(fields[1]); err == nil {
				return unquoted, nil
			}
			return fields[1], nil
		}
	}
	return "", nil
}

func importPath(modPath, dir string) string {
	if modPath == "" {
		return dir
	}
	if dir == "." {
		return modPath
	}
	return modPath + "/" + dir
}

func collectTestFiles(root string) (map[string][]string, error) {
	byDir := map[string][]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p == root {
				return nil
			}
			name := d.Name()
			if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") ||
				name == "testdata" || name == "vendor" || name == "node_modules" {
				return filepath.SkipDir
			}
			if _, err := os.Stat(filepath.Join(p, "go.mod")); err == nil {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		rel, err := filepath.Rel(root, filepath.Dir(p))
		if err != nil {
			return err
		}
		dir := path.Clean(filepath.ToSlash(rel))
		byDir[dir] = append(byDir[dir], d.Name())
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, files := range byDir {
		slices.Sort(files)
	}
	return byDir, nil
}
