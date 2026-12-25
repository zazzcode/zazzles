package parse

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	js "github.com/tree-sitter/tree-sitter-javascript/bindings/go"
	php "github.com/tree-sitter/tree-sitter-php/bindings/go"
	py "github.com/tree-sitter/tree-sitter-python/bindings/go"
	ts "github.com/tree-sitter/tree-sitter-typescript/bindings/go"
)

// This is a test inventory. The pipeline still selects ordinary package
// functions. A missing shared binding says nothing about a local reader.
var adapterFiles = map[string]string{
	"BindingForms":    "adapter_bindings.go",
	"GuardForms":      "adapter_guards.go",
	"ReturnForms":     "adapter_returns.go",
	"UnreadCallForms": "adapter_unread_calls.go",
}

var moduleGrammars = map[string][]*sitter.Language{
	"langjs":  {sitter.NewLanguage(js.Language()), sitter.NewLanguage(ts.LanguageTypescript()), sitter.NewLanguage(ts.LanguageTSX())},
	"langphp": {sitter.NewLanguage(php.LanguagePHP())},
	"langpy":  {sitter.NewLanguage(py.Language())},
}

func adapterSources(t *testing.T, fs *token.FileSet, dir string) []*ast.File {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("source files for %s: %v", dir, err)
	}
	var files []*ast.File
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fs, path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	return files
}

func TestAdapterList(t *testing.T) {
	fs := token.NewFileSet()
	shared := adapterSources(t, fs, ".")
	names, unused := adapterFields(fs, shared)
	if want := slices.Sorted(maps.Keys(adapterFiles)); !slices.Equal(names, want) {
		t.Errorf("shared syntax tables %v, inventory %v", names, want)
	}
	if len(unused) > 0 {
		t.Errorf("no shared consumer of %v", unused)
	}
	for _, module := range slices.Sorted(maps.Keys(moduleGrammars)) {
		built := map[string][]string{}
		for _, file := range adapterSources(t, fs, filepath.Join("..", module)) {
			path := filepath.Base(fs.Position(file.Pos()).Filename)
			for _, misplaced := range misplacedForms(file, module, path) {
				t.Errorf("%s/%s: unexpected parse reference %s", module, path, misplaced)
			}
			if module == "langjs" {
				for _, decl := range file.Decls {
					if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.Name == "componentBindingLanguage" && path != adapterFiles["GuardForms"] {
						t.Errorf("component guard variant in %s", path)
					}
				}
			}
			ast.Inspect(file, func(n ast.Node) bool {
				lit, ok := n.(*ast.CompositeLit)
				if !ok {
					return true
				}
				typ, ok := lit.Type.(*ast.SelectorExpr)
				if ok && adapterFiles[typ.Sel.Name] != "" {
					built[typ.Sel.Name] = append(built[typ.Sel.Name], path)
				}
				return true
			})
		}
		for _, name := range slices.Sorted(maps.Keys(adapterFiles)) {
			var want []string
			if path := adapterLocation(module, name); path != "" {
				want = []string{path}
			}
			if !slices.Equal(built[name], want) {
				t.Errorf("%s.%s: constructors in %v, want %v", module, name, built[name], want)
			}
		}
	}
}

// Resolve field selections against their declaring struct. A literal key
// or the same field name on a different type cannot keep a field alive.
// The package has already compiled. Partial checking without an importer
// resolves the local structs without invoking go list or loading C bindings.
func adapterFields(fs *token.FileSet, files []*ast.File) (names, unused []string) {
	info := types.Info{Selections: map[*ast.SelectorExpr]*types.Selection{}}
	conf := types.Config{Error: func(error) {}}
	pkg, _ := conf.Check("parse", fs, files, &info)
	// A write is not a consumer. Ignore selectors used only as the
	// destination of an assignment.
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			if a, ok := n.(*ast.AssignStmt); ok && a.Tok == token.ASSIGN {
				for _, lhs := range a.Lhs {
					if target, ok := lhs.(*ast.SelectorExpr); ok {
						delete(info.Selections, target)
					}
				}
			}
			return true
		})
	}
	used := map[types.Object]bool{}
	for _, sel := range info.Selections {
		if sel.Kind() == types.FieldVal {
			used[sel.Obj()] = true
		}
	}
	for _, name := range pkg.Scope().Names() {
		if !ast.IsExported(name) || !strings.HasSuffix(name, "Forms") {
			continue
		}
		obj, ok := pkg.Scope().Lookup(name).(*types.TypeName)
		if !ok {
			continue
		}
		names = append(names, name)
		fields, ok := obj.Type().Underlying().(*types.Struct)
		if !ok {
			unused = append(unused, name)
			continue
		}
		for i := range fields.NumFields() {
			f := fields.Field(i)
			if !used[f] {
				unused = append(unused, name+"."+f.Name())
			}
		}
	}
	return names, unused
}

func TestAdapterFieldOwnership(t *testing.T) {
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "forms.go", `package parse
type DemoForms struct{ Read, Unused, Written int }
type Other struct{ Unused int }
func read(d DemoForms, o Other) int {
    d.Written=1
    _=DemoForms{Unused: 1}
    return d.Read+o.Unused
}`, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	_, unused := adapterFields(fs, []*ast.File{file})
	if !slices.Equal(unused, []string{"DemoForms.Unused", "DemoForms.Written"}) {
		t.Errorf("unused fields %v", unused)
	}
}

func grammarWord(grammars []*sitter.Language, word string) bool {
	if word == "" {
		return true // no field name
	}
	for _, g := range grammars {
		if g.FieldIdForName(word) != 0 || g.IdForNodeKind(word, true) != 0 || g.IdForNodeKind(word, false) != 0 {
			return true
		}
	}
	return false
}

func TestAdaptersSpeakGrammar(t *testing.T) {
	fs := token.NewFileSet()
	for _, module := range slices.Sorted(maps.Keys(moduleGrammars)) {
		grammars := moduleGrammars[module]
		for _, file := range adapterSources(t, fs, filepath.Join("..", module)) {
			path := filepath.Base(fs.Position(file.Pos()).Filename)
			if !strings.HasPrefix(path, "adapter_") {
				continue
			}
			for _, issue := range adapterViolations(file, grammars) {
				t.Errorf("%s/%s: %s", module, path, issue)
			}
		}
	}
}

// Check the adapter file, including locally declared callbacks. The
// behavioral tests cover functions a language supplies from other files.
func adapterViolations(file *ast.File, grammars []*sitter.Language) []string {
	var issues []string
	ast.Inspect(file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.ImportSpec:
			path, _ := strconv.Unquote(x.Path.Value)
			pkg, internal := strings.CutPrefix(path, "github.com/zazzcode/zazzles/scan/internal/")
			module, _, _ := strings.Cut(pkg, "/")
			if internal && moduleGrammars[module] != nil {
				issues = append(issues, "language import "+path)
			}
			switch filepath.Base(path) {
			case "judge", "analysis", "analysispacks", "report":
				issues = append(issues, "policy import "+path)
			}
			return false
		case *ast.BasicLit:
			if x.Kind == token.STRING {
				word, _ := strconv.Unquote(x.Value)
				if !grammarWord(grammars, word) {
					issues = append(issues, fmt.Sprintf("unknown grammar name %q", word))
				}
			}
		case *ast.CompositeLit:
			// A composite literal can omit the element type inside a
			// slice or map. Check the enclosing literal's type as well.
			if x.Type != nil {
				ast.Inspect(x.Type, func(n ast.Node) bool {
					if typ, ok := n.(*ast.SelectorExpr); ok {
						switch typ.Sel.Name {
						case "CandidateUse", "Gap", "Assessment":
							issues = append(issues, "constructs "+typ.Sel.Name)
						}
					}
					return true
				})
			}
		}
		return true
	})
	return issues
}

func TestAdapterBoundary(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "adapter.go", `package demo
import p "example/judge"
import a "example/analysis"
import other "github.com/zazzcode/zazzles/scan/internal/langjs"
var call = "pebble.exit"
var use = a.CandidateUse{}
var missing = []a.Gap{{}}
var decisions = map[int]*a.Assessment{0: {}}
var field = "name"
`, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"policy import example/judge", "policy import example/analysis", "language import github.com/zazzcode/zazzles/scan/internal/langjs",
		`unknown grammar name "pebble.exit"`, "constructs CandidateUse", "constructs Gap", "constructs Assessment"}
	if got := adapterViolations(file, moduleGrammars["langpy"]); !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestAdapterLocations(t *testing.T) {
	for _, tc := range []struct {
		module, path, src string
		want              int
	}{
		{"langphp", "reader.go", "var forms p.UnreadCallForms; func read(){ p.ReadUnreadCalls(out,forms) }", 1},
		{"langphp", "adapter_unread_calls.go", "type F = p.UnreadCallForms", 1},
		{"langphp", "adapter_returns.go", "var forms = &p.ReturnForms{}", 0},
		{"langjs", "reader.go", "var forms p.GuardForms", 1},
		{"langjs", "adapter_guards.go", "func g() p.GuardForms { return p.GuardForms{} }", 0},
	} {
		src := `package demo
import p "github.com/zazzcode/zazzles/scan/internal/parse"
` + tc.src
		file, err := parser.ParseFile(token.NewFileSet(), tc.path, src, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		if got := misplacedForms(file, tc.module, tc.path); len(got) != tc.want {
			t.Errorf("%s/%s: %v, want %d violations", tc.module, tc.path, got, tc.want)
		}
	}
}

// PHP has all three syntax forms, but its readers do not yet use
// the shared tables. See langphp.TestSameFactEveryLanguage.
func adapterLocation(module, name string) string {
	if module == "langphp" {
		switch name {
		case "GuardForms", "BindingForms", "UnreadCallForms":
			return ""
		}
	}
	return adapterFiles[name]
}

// Check references as well as literals. A typed variable can be filled
// field by field without ever constructing a composite literal.
func misplacedForms(file *ast.File, module, path string) []string {
	var issues []string
	for _, imp := range file.Imports {
		if imported, _ := strconv.Unquote(imp.Path.Value); imported != "github.com/zazzcode/zazzles/scan/internal/parse" {
			continue
		}
		alias := "parse"
		if imp.Name != nil {
			alias = imp.Name.Name
		}
		if alias == "." {
			issues = append(issues, "dot import")
			continue
		}
		ast.Inspect(file, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			pkg, ok := sel.X.(*ast.Ident)
			name := sel.Sel.Name
			if ok && pkg.Name == alias && adapterFiles[name] != "" && adapterLocation(module, name) != path {
				issues = append(issues, name)
			}
			return true
		})
	}
	return issues
}
