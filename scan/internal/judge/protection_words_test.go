package judge

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

const analysisPath = "github.com/zazzcode/zazzles/scan/internal/analysis"

// protectionWords is the row that each word the judges save has in the table
// of scanmeaning.ProtectionAnswer, for a completed assessment. A new word
// needs its meaning there and its row here.
var protectionWords = map[string]string{
	"sufficient": "protects", "protected": "protects",
	"insufficient": "does_not_protect", "vulnerable": "does_not_protect",
	"uncertain": "not_judged", "not_applicable": "not_judged",
}

// TestProtectionWordsHaveMeaning: every word that Code Scan writes into the
// saved protection of an assessment has a meaning for the readers of the
// report.
func TestProtectionWordsHaveMeaning(t *testing.T) {
	fset := token.NewFileSet()
	from := importer.ForCompiler(fset, "source", nil)
	written := map[string]bool{}
	for _, dir := range []string{".", filepath.Join("..", "analysis")} {
		names, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		sources := map[string]string{}
		for _, name := range names {
			if strings.HasSuffix(name, "_test.go") {
				continue
			}
			raw, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			sources[name] = string(raw)
		}
		path := analysisPath
		if dir == "." {
			path = "github.com/zazzcode/zazzles/scan/internal/judge"
		}
		words, problems := protectionWrites(t, fset, from, path, sources)
		for _, p := range problems {
			t.Error(p)
		}
		maps.Copy(written, words)
	}
	for word := range written {
		want, ok := protectionWords[word]
		if !ok {
			t.Errorf("protection %q is written and has no meaning in scanmeaning.ProtectionAnswer", word)
			continue
		}
		if got, _ := scanmeaning.ProtectionAnswer("completed", word, scanmeaning.OutcomeReview); got != want {
			t.Errorf("protection %q reads %s, want %s", word, got, want)
		}
	}
	for word := range protectionWords {
		if !written[word] {
			t.Errorf("protection %q has a row and is written nowhere", word)
		}
	}
}

// TestProtectionWritesForms holds the collector itself to the forms a write
// can have.
func TestProtectionWritesForms(t *testing.T) {
	fset := token.NewFileSet()
	from := importer.ForCompiler(fset, "source", nil)
	const head = "package p\nimport \"" + analysisPath + "\"\nfunc two() (string, string) { return \"\", \"\" }\nfunc f(a, b *analysis.Assessment, s string) {\n"
	for body, want := range map[string]string{
		`a.Protection = "partly"`:                                 "partly",
		`a.Protection, a.Reason = "first", "r"`:                   "first",
		`a.Reason, a.Protection = "r", "second"`:                  "second",
		`_ = analysis.Assessment{Protection: "kept"}`:             "kept",
		`_ = []analysis.Assessment{{Protection: "inner"}}`:        "inner",
		`a.Protection = b.Protection`:                             "",
		`a.Protection = a.Answers["protection"]`:                  "insufficient not_applicable sufficient uncertain",
		`a.Protection = a.Answers["validation"]`:                  "refused",
		`a.Protection = s`:                                        "refused",
		`a.Protection = "x" + s`:                                  "refused",
		`a.Reason, a.Protection = two()`:                          "refused",
		`a.Protection += "x"`:                                     "refused",
		`_ = analysis.Assessment{Protection: s}`:                  "refused",
		`p := &a.Protection; *p = s`:                              "refused",
		`var p analysis.CommandPath; p.Protection = s; _ = p`:     "",
		`var g analysis.PathGroupResult; g.Protection, _ = two()`: "",
	} {
		words, problems := protectionWrites(t, fset, from, "p", map[string]string{"p.go": head + body + "\n}\n"})
		got := strings.Join(slices.Sorted(maps.Keys(words)), " ")
		if len(problems) > 0 {
			got = "refused"
		}
		if got != want {
			t.Errorf("%s: %q, want %q (%v)", body, got, want, problems)
		}
	}
}

// protectionWrites returns the words written to Assessment.Protection in one
// package, and each write whose words cannot be read from the code.
func protectionWrites(t *testing.T, fset *token.FileSet, from types.Importer, path string, sources map[string]string) (map[string]bool, []string) {
	t.Helper()
	var files []*ast.File
	for _, name := range slices.Sorted(maps.Keys(sources)) {
		f, err := parser.ParseFile(fset, name, sources[name], parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	if _, err := (&types.Config{Importer: from}).Check(path, fset, files, info); err != nil {
		t.Fatal(err)
	}
	words := map[string]bool{}
	var problems []string
	write := func(at ast.Node, value ast.Expr) {
		read, ok := protectionValue(info, value)
		if !ok {
			problems = append(problems, fmt.Sprintf("%s: the words of this protection cannot be read", fset.Position(at.Pos())))
		}
		for _, word := range read {
			words[word] = true
		}
	}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				for i, left := range n.Lhs {
					if !assessmentField(info, left, "Protection") {
						continue
					}
					if n.Tok != token.ASSIGN || len(n.Lhs) != len(n.Rhs) {
						write(n, nil)
						continue
					}
					write(n, n.Rhs[i])
				}
			case *ast.UnaryExpr:
				if n.Op == token.AND && assessmentField(info, n.X, "Protection") {
					write(n, nil)
				}
			case *ast.CompositeLit:
				if !isAssessment(info.Types[n].Type) {
					return true
				}
				for _, e := range n.Elts {
					kv, keyed := e.(*ast.KeyValueExpr)
					if !keyed {
						write(n, nil)
						break
					}
					if key, ok := kv.Key.(*ast.Ident); ok && key.Name == "Protection" {
						write(kv, kv.Value)
					}
				}
			}
			return true
		})
	}
	return words, problems
}

// protectionValue is the words one written value can hold: a literal, the
// choices of the model's protection answer, or none of its own for a copy of
// another assessment's protection.
func protectionValue(info *types.Info, value ast.Expr) ([]string, bool) {
	switch value := value.(type) {
	case *ast.BasicLit:
		word, err := strconv.Unquote(value.Value)
		return []string{word}, err == nil
	case *ast.SelectorExpr:
		return nil, assessmentField(info, value, "Protection")
	case *ast.IndexExpr:
		key, ok := value.Index.(*ast.BasicLit)
		if !ok || key.Value != `"protection"` || !assessmentField(info, value.X, "Answers") {
			return nil, false
		}
		var words []string
		for _, choice := range analysispacks.PracticeChoices() {
			words = append(words, choice["value"])
		}
		return words, true
	}
	return nil, false
}

func assessmentField(info *types.Info, e ast.Expr, name string) bool {
	s, ok := e.(*ast.SelectorExpr)
	return ok && s.Sel.Name == name && isAssessment(info.Types[s.X].Type)
}

func isAssessment(t types.Type) bool {
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	named, ok := t.(*types.Named)
	return ok && named.Obj().Name() == "Assessment" && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == analysisPath
}
