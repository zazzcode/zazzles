package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// raceSkipHelper is the per-package test helper that skips a test under the race
// detector. CI runs the tests that call it again without -race.
const raceSkipHelper = "skipUnderRace"

// readOverride replaces what one complete string literal in a package's tests appears
// to read with what the tests really depend on. It exists for bare ".." and "../.."
// literals, which would otherwise make the package read its whole parent directory or
// module. A complete Join can match only when the override opts in. A partial
// path is still resolved. Each entry says why.
type readOverride struct {
	pkgDir, literal string
	reads           []string
	why             string
	allowJoin       bool
}

var readOverrides = []readOverride{
	{"audit/cli", "../..", []string{"audit"}, "TestNoForbiddenImports runs go list -deps ./audit/... from the module root; go.mod and go.sum already select everything", false},
	{"agent/install", "../..", []string{"agent/assets/remediate", "docs/agent/running-a-remediation.md"}, "installer guidance tests read the shipped remediation assets and walkthrough from the module root", true},
	{"scan/cli", "../..", nil, "predecessorRepositoryRoot only labels report roots; nothing is read from it", false},
	{"agent", "..", nil, `assets_test uses ".." only to reject parent segments in asset paths`, false},
	{"scan/internal/langphp", "..", nil, `configuration_test uses ".." only in strings.Contains checks`, false},
	{"tools/testselect", "../..", nil, "TestRepositoryReads loads this module's package graph; a new root literal there only over-selects, and full CI checks it", false},
}

// scanTests parses a package's test files. It records the module paths the tests name
// relative to their directory ("../testdata/x", filepath.Join("..", "docs")), keeping
// those that leave the package directory and exist, and the tests that call
// skipUnderRace. A path built partly at run time keeps its literal prefix, widened to
// the nearest directory that exists, so an unknown suffix selects more, not less.
func scanTests(root string, p *pkg, files []string) error {
	reads := map[string]bool{}
	fset := token.NewFileSet()
	for _, name := range files {
		file, err := parser.ParseFile(fset, filepath.Join(root, filepath.FromSlash(p.Dir), name), nil, parser.SkipObjectResolution)
		if err != nil {
			return fmt.Errorf("parse %s: %w", path.Join(p.Dir, name), err)
		}
	literals:
		for _, lit := range pathLiterals(file) {
			if !lit.partial {
				for _, o := range readOverrides {
					if o.pkgDir == p.Dir && o.literal == lit.value && (!lit.joined || o.allowJoin) {
						for _, r := range o.reads {
							reads[r] = true
						}
						continue literals
					}
				}
			}
			if r, ok := resolveRead(root, p.Dir, lit); ok {
				reads[r] = true
			}
		}
		raceSkips(file, p)
	}
	for r := range reads {
		p.Reads = append(p.Reads, r)
	}
	sort.Strings(p.Reads)
	sort.Strings(p.RaceSkipped)
	return nil
}

type pathLiteral struct {
	value   string
	partial bool // the run-time path continues past this literal
	joined  bool // from a Join call, so the literal ends at a path separator
}

// pathLiterals returns the string literals that may name a path relative to the test's
// directory. A filepath.Join or path.Join call contributes its leading literal
// arguments joined together; a literal on the left of + is a prefix.
func pathLiterals(file *ast.File) []pathLiteral {
	var out []pathLiteral
	used := map[*ast.BasicLit]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			sel, ok := n.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Join" {
				return true
			}
			var parts []string
			for _, arg := range n.Args {
				lit, ok := arg.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					break
				}
				s, err := strconv.Unquote(lit.Value)
				if err != nil {
					break
				}
				parts = append(parts, s)
				used[lit] = true
			}
			if len(parts) > 0 {
				out = append(out, pathLiteral{path.Join(parts...), len(parts) < len(n.Args), true})
			}
		case *ast.BinaryExpr:
			if lit, ok := n.X.(*ast.BasicLit); ok && n.Op == token.ADD && lit.Kind == token.STRING && !used[lit] {
				if s, err := strconv.Unquote(lit.Value); err == nil {
					out = append(out, pathLiteral{s, true, false})
					used[lit] = true
				}
			}
		case *ast.BasicLit:
			if n.Kind == token.STRING && !used[n] {
				if s, err := strconv.Unquote(n.Value); err == nil {
					out = append(out, pathLiteral{s, false, false})
				}
			}
		}
		return true
	})
	return out
}

// resolveRead turns a literal into the module-relative path it reads, if it names one
// outside the package directory. A complete literal must exist; a partial one is
// widened to its nearest existing directory. A concatenated prefix may end inside a
// file name, so it first drops its last element; a Join prefix ends at a separator.
func resolveRead(root, dir string, pl pathLiteral) (string, bool) {
	lit, partial := pl.value, pl.partial
	if lit != ".." && !strings.HasPrefix(lit, "../") {
		return "", false
	}
	if strings.ContainsAny(lit, "\n\r\t") {
		return "", false
	}
	// A glob reads whatever it matches: keep the part before its first pattern
	// character and widen it like any other partial path.
	if i := strings.IndexAny(lit, "*?["); i >= 0 {
		lit, partial = lit[:i], true
		pl.joined = false
		if lit == "" || (lit != ".." && !strings.HasPrefix(lit, "../")) {
			return "", false
		}
	}
	rel := path.Join(dir, lit)
	if rel == ".." || strings.HasPrefix(rel, "../") {
		return "", false // outside the module: a fixture's own escape case
	}
	if rel == dir || strings.HasPrefix(rel, dir+"/") {
		return "", false
	}
	if partial && !pl.joined && !strings.HasSuffix(lit, "/") {
		rel = path.Dir(rel)
	}
	for {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err == nil {
			return rel, true
		}
		if !partial || rel == "." {
			return "", false
		}
		rel = path.Dir(rel)
	}
}

// raceSkips records the top-level tests that call skipUnderRace. A call anywhere else
// (a helper, a closure stored for later) makes the skipped set unknown.
func raceSkips(file *ast.File, p *pkg) {
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil || fn.Name.Name == raceSkipHelper {
			continue
		}
		calls := false
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if id, ok := call.Fun.(*ast.Ident); ok && id.Name == raceSkipHelper {
					calls = true
				}
			}
			return true
		})
		if !calls {
			continue
		}
		if fn.Recv == nil && isTestName(fn.Name.Name) {
			p.RaceSkipped = append(p.RaceSkipped, fn.Name.Name)
		} else {
			p.RaceSkipAll = true
		}
	}
	// A call outside any function body (a package-level var initializer) is also unknown.
	for _, decl := range file.Decls {
		if gen, ok := decl.(*ast.GenDecl); ok {
			ast.Inspect(gen, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					if id, ok := call.Fun.(*ast.Ident); ok && id.Name == raceSkipHelper {
						p.RaceSkipAll = true
					}
				}
				return true
			})
		}
	}
}

func isTestName(name string) bool {
	rest, ok := strings.CutPrefix(name, "Test")
	return ok && (rest == "" || !(rest[0] >= 'a' && rest[0] <= 'z'))
}
