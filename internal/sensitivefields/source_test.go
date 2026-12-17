package sensitivefields

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// nameLists are declarations in Go code that have several sensitive names and
// answer another question than the list of sensitive fields.
var nameLists = map[string]string{
	"scan/internal/langjs/mass_assignment.go securityNameHints":          "fields that a client must not set",
	"scan/internal/langphp/security_fields.go securityNameHints":         "fields that a client must not set",
	"scan/internal/langjs/next_practice.go secretName":                   "names of variables in practice checks of Next.js, not of logged fields",
	"scan/internal/langjs/next_practice_extended.go sensitiveExpression": "values that a Next.js page sends to the browser, not logged fields",
}

var nameText = regexp.MustCompile(`[A-Za-z][A-Za-z0-9_-]*`)

// TestNoNameListsInCode looks for a list of sensitive field names in Go code.
// Such a list would count for every project and could not be edited.
func TestNoNameListsInCode(t *testing.T) {
	seen := map[string]bool{}
	for _, dir := range []string{"../../scan", "../../agent", "../../internal/sensitivefields"} {
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && d.Name() == "testdata" {
				return filepath.SkipDir
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			for _, decl := range file.Decls {
				for _, part := range declarations(decl) {
					where := strings.ReplaceAll(filepath.ToSlash(path), "../", "") + " " + part.name
					if names := sensitiveNames(part.node); len(names) >= 3 {
						seen[where] = true
						if nameLists[where] == "" {
							t.Errorf("%s has sensitive field names: %v", where, names)
						}
					}
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for where := range nameLists {
		if !seen[where] {
			t.Errorf("%s is not there any more", where)
		}
	}
}

type declaration struct {
	name string
	node ast.Node
}

func declarations(decl ast.Decl) []declaration {
	if f, ok := decl.(*ast.FuncDecl); ok {
		return []declaration{{f.Name.Name, f}}
	}
	var out []declaration
	for _, spec := range decl.(*ast.GenDecl).Specs {
		if v, ok := spec.(*ast.ValueSpec); ok {
			out = append(out, declaration{v.Names[0].Name, v})
		}
	}
	return out
}

// sensitiveNames returns the names that are exactly the letters of a foundation
// entry, in strings that are one name or a list of names. Text without "|" in
// which less than half of the words are such names is a sentence.
func sensitiveNames(node ast.Node) []string {
	entries := map[string]bool{}
	for _, e := range Foundation().entries {
		entries[e.letters] = true
	}
	found := map[string]bool{}
	var names []string
	ast.Inspect(node, func(n ast.Node) bool {
		lit, ok := n.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		text, err := strconv.Unquote(lit.Value)
		if err != nil {
			return true
		}
		words := nameText.FindAllString(text, -1)
		hits := slices.DeleteFunc(slices.Clone(words), func(name string) bool {
			p, _ := parseEntry(name)
			return !entries[p.letters]
		})
		if 2*len(hits) < len(words) && !strings.Contains(text, "|") {
			return true
		}
		for _, name := range hits {
			if p, _ := parseEntry(name); !found[p.letters] {
				found[p.letters] = true
				names = append(names, name)
			}
		}
		return true
	})
	return names
}

func TestNameListsAreRecognized(t *testing.T) {
	for source, want := range map[string]int{
		`map[string]bool{"email": true, "phone": true, "ssn": true}`:  3,
		"strings.Fields(`password token email`)":                      3,
		"regexp.MustCompile(`(?i)(private|secret|passport|iban)`)":    3,
		`errors.New("the password, the token or the email is wrong")`: 0,
	} {
		node, err := parser.ParseExpr(source)
		if err != nil {
			t.Fatal(err)
		}
		if got := sensitiveNames(node); len(got) != want {
			t.Errorf("%s: %v", source, got)
		}
	}
}
