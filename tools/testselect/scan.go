package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"slices"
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
	{"agent/install", "../..", []string{"agent/assets/remediate"}, "installer guidance tests read the shipped remediation assets from the module root; documentation reads use direct paths", true},
	{"agent/install", "..", nil, `install_test and preferences_test use ".." only as a temp-dir flag or path-prefix check`, false},
	{"agent/install", "../", nil, `skill_index_guidance_test uses "../" only as a relative Markdown link prefix`, false},
	{"agent/cli", "..", nil, `scan_packet_test uses ".." only to reject parent segments in path checks`, false},
	{"scan/cli", "../..", nil, "predecessorRepositoryRoot only labels report roots; nothing is read from it", false},
	{"agent", "..", nil, `assets_test uses ".." only to reject parent segments in asset paths`, false},
	{"scan/internal/langphp", "..", nil, `configuration_test uses ".." only in strings.Contains checks`, false},
	{"tools/testselect", "../..", nil, "TestRepositoryReads loads this module's package graph; a new root literal there only over-selects, and full CI checks it", false},
}

// scanTests parses a package's test files. It records the module paths the tests name
// relative to their directory ("../testdata/x", filepath.Join("..", "docs")), keeping
// those that leave the package directory and exist (or appear in changed, so deleted or
// renamed paths stay tracked), and the tests that call skipUnderRace. A path built
// partly at run time keeps its literal prefix, widened to the nearest directory that
// exists, so an unknown suffix selects more, not less.
// It also traces each read to the tests that reach it (see traceReads).
func scanTests(root string, p *pkg, files []string, changed ...string) error {
	known := knownPaths(changed)
	var found []literalRead
	mentions := map[string]map[string]bool{} // top-level name -> names its declarations mention
	assigns := map[string][]string{}         // top-level name -> names its declarations assign to
	receivers := map[string][]string{}       // method name -> the types that declare it
	vars := map[string]bool{}                // top-level package variables declared in test files
	tests := map[string]bool{}
	fset := token.NewFileSet()
	for _, name := range files {
		file, err := parser.ParseFile(fset, filepath.Join(root, filepath.FromSlash(p.Dir), name), nil, parser.SkipObjectResolution)
		if err != nil {
			return fmt.Errorf("parse %s: %w", path.Join(p.Dir, name), err)
		}
		for _, decl := range file.Decls {
			names := declNames(decl)
			for _, n := range names {
				if mentions[n] == nil {
					mentions[n] = map[string]bool{}
				}
				ast.Inspect(decl, func(node ast.Node) bool {
					if id, ok := node.(*ast.Ident); ok {
						mentions[n][id.Name] = true
					}
					return true
				})
				assigns[n] = append(assigns[n], assigned(decl)...)
			}
			if gen, ok := decl.(*ast.GenDecl); ok && gen.Tok == token.VAR {
				for _, n := range names {
					vars[n] = true
				}
			}
			if fn, ok := decl.(*ast.FuncDecl); ok {
				if typ := receiverType(fn); typ != "" {
					receivers[fn.Name.Name] = append(receivers[fn.Name.Name], typ)
				} else if fn.Recv == nil && runnable(fn.Name.Name) {
					tests[fn.Name.Name] = true
				}
			}
		literals:
			for _, lit := range pathLiterals(decl) {
				if !lit.partial {
					for _, o := range readOverrides {
						if o.pkgDir == p.Dir && o.literal == lit.value && (!lit.joined || o.allowJoin) {
							for _, r := range o.reads {
								found = append(found, literalRead{r, names})
							}
							continue literals
						}
					}
				}
				if r, ok := resolveRead(root, p.Dir, lit, known); ok {
					found = append(found, literalRead{r, names})
				}
			}
		}
		raceSkips(file, p)
	}
	p.ReadTests = traceReads(found, mentions, assigns, receivers, vars, tests)
	for r := range p.ReadTests {
		p.Reads = append(p.Reads, r)
	}
	for t := range tests {
		p.Tests = append(p.Tests, t)
	}
	sort.Strings(p.Reads)
	sort.Strings(p.Tests)
	sort.Strings(p.RaceSkipped)
	return nil
}

// literalRead is one path literal's read and the top-level names whose declaration
// holds it; names is empty when nothing can refer to that declaration (init).
type literalRead struct {
	read  string
	names []string
}

// declNames returns the names a declaration defines: a function or method name, or
// a type, variable or constant name. Every init function is named init, which no
// test can mention. Imports define none. Methods are named without their type, so
// every method of that name counts as mentioned: more tests, never fewer.
// traceReads also counts a method as mentioned wherever its receiver type is.
func declNames(decl ast.Decl) []string {
	var names []string
	switch d := decl.(type) {
	case *ast.FuncDecl:
		names = append(names, d.Name.Name)
	case *ast.GenDecl:
		for _, spec := range d.Specs {
			switch s := spec.(type) {
			case *ast.ValueSpec:
				for _, id := range s.Names {
					names = append(names, id.Name)
				}
			case *ast.TypeSpec:
				names = append(names, s.Name.Name)
			}
		}
	}
	return names
}

// receiverType returns the name of the type a method is declared on, without its
// pointer or type arguments, and "" for a function.
func receiverType(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) != 1 {
		return ""
	}
	x := fn.Recv.List[0].Type
	for {
		switch e := x.(type) {
		case *ast.Ident:
			return e.Name
		case *ast.StarExpr:
			x = e.X
		case *ast.ParenExpr:
			x = e.X
		case *ast.IndexExpr:
			x = e.X
		case *ast.IndexListExpr:
			x = e.X
		default:
			return ""
		}
	}
}

// runnable reports whether go test -run can select a top-level function: a test, an
// example or a fuzz target. TestMain is not one: it runs around every test.
func runnable(name string) bool {
	if name == "TestMain" {
		return false
	}
	if rest, ok := strings.CutPrefix(name, "Fuzz"); ok {
		return rest == "" || !(rest[0] >= 'a' && rest[0] <= 'z')
	}
	return isTestName(name) || strings.HasPrefix(name, "Example")
}

// assigned returns the names a declaration's code assigns to with =, op= or ++:
// the variable at the root of each left-hand side. A function that stores what it
// read in a package variable passes the read to every test that mentions it.
func assigned(decl ast.Decl) []string {
	var names []string
	root := func(x ast.Expr) {
		for {
			switch e := x.(type) {
			case *ast.Ident:
				if e.Name != "_" {
					names = append(names, e.Name)
				}
				return
			case *ast.IndexExpr:
				x = e.X
			case *ast.IndexListExpr:
				x = e.X
			case *ast.SelectorExpr:
				x = e.X
			case *ast.StarExpr:
				x = e.X
			case *ast.ParenExpr:
				x = e.X
			default:
				return
			}
		}
	}
	ast.Inspect(decl, func(n ast.Node) bool {
		switch s := n.(type) {
		case *ast.AssignStmt:
			if s.Tok != token.DEFINE {
				for _, x := range s.Lhs {
					root(x)
				}
			}
		case *ast.IncDecStmt:
			root(s.X)
		}
		return true
	})
	return names
}

// traceReads maps each read to the tests whose declarations mention, directly or
// through other test-file declarations, the declaration that holds a literal naming
// it. A declaration that assigns to a variable passes the read on to the tests that
// mention the variable. Names are matched as identifiers, so a local variable that
// shares a helper's name only adds tests. A method also counts as mentioned by
// whoever mentions its receiver type: a value of that type can reach the method
// with no mention of its name, through an interface another package calls
// (fmt.Stringer, http.Handler) or by reflection, as a suite runner does. A read
// maps to nil, the whole package, when one of its literals sits where every test
// depends on it or no test reaches it: in init, a blank variable, a declaration
// TestMain reaches, or code only benchmarks reach.
//
// The trace covers only literals in the package's own test files. It cannot see a
// path a test takes from a file's content, a read made by code outside these files
// or a path built from runtime.Caller or os.Getwd. So choose narrows a package
// only for the reads reviewedNarrowing lists.
func traceReads(found []literalRead, mentions map[string]map[string]bool, assigns, receivers map[string][]string, vars, tests map[string]bool) map[string][]string {
	mentionedBy := map[string][]string{}
	for n, ms := range mentions {
		for m := range ms {
			mentionedBy[m] = append(mentionedBy[m], n)
		}
	}
	readers := map[string]map[string]bool{}
	whole := map[string]bool{}
	for _, f := range found {
		if readers[f.read] == nil {
			readers[f.read] = map[string]bool{}
		}
		reached := map[string]bool{}
		queue := slices.Clone(f.names)
		for _, n := range queue {
			reached[n] = true
		}
		some := false
		for len(queue) > 0 {
			n := queue[0]
			queue = queue[1:]
			if n == "TestMain" || n == "init" || n == "_" {
				whole[f.read] = true
			}
			if tests[n] {
				readers[f.read][n] = true
				some = true
			}
			users := slices.Clone(mentionedBy[n])
			for _, v := range assigns[n] {
				if vars[v] {
					users = append(users, v)
				}
			}
			for _, typ := range receivers[n] {
				users = append(users, mentionedBy[typ]...)
			}
			for _, next := range users {
				if _, declared := mentions[next]; declared && !reached[next] {
					reached[next] = true
					queue = append(queue, next)
				}
			}
		}
		if !some {
			whole[f.read] = true
		}
	}
	out := map[string][]string{}
	for r, set := range readers {
		out[r] = nil
		if !whole[r] {
			for t := range set {
				out[r] = append(out[r], t)
			}
			sort.Strings(out[r])
		}
	}
	return out
}

type pathLiteral struct {
	value   string
	partial bool // the run-time path continues past this literal
	joined  bool // from a Join call, so the literal ends at a path separator
}

// pathLiterals returns the string literals that may name a path relative to the test's
// directory. A filepath.Join or path.Join call contributes its leading literal
// arguments joined together; a literal on the left of + is a prefix.
func pathLiterals(node ast.Node) []pathLiteral {
	var out []pathLiteral
	used := map[*ast.BasicLit]bool{}
	ast.Inspect(node, func(n ast.Node) bool {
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

func knownPaths(paths []string) map[string]bool {
	if len(paths) == 0 {
		return nil
	}
	known := make(map[string]bool, len(paths)*2)
	for _, f := range paths {
		f = path.Clean(f)
		if f == "" || f == "." {
			continue
		}
		known[f] = true
		for d := path.Dir(f); d != "." && d != "/"; d = path.Dir(d) {
			known[d] = true
		}
	}
	return known
}

// resolveRead turns a literal into the module-relative path it reads, if it names one
// outside the package directory. A complete literal must exist on disk or in known
// (so deleted or renamed paths from a diff stay tracked); a partial one is widened to
// its nearest existing directory. A concatenated prefix may end inside a file name,
// so it first drops its last element; a Join prefix ends at a separator.
func resolveRead(root, dir string, pl pathLiteral, known map[string]bool) (string, bool) {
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
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err == nil || known[rel] {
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
