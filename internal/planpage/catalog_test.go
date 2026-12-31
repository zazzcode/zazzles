package planpage

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const catalogFile = "words.go"

// productFiles parses the Go files of the page, by their names.
func productFiles(t *testing.T) (*token.FileSet, map[string]*ast.File) {
	t.Helper()
	set, out := token.NewFileSet(), map[string]*ast.File{}
	files, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if !strings.HasSuffix(f.Name(), ".go") || strings.HasSuffix(f.Name(), "_test.go") {
			continue
		}
		if out[f.Name()], err = parser.ParseFile(set, f.Name(), nil, 0); err != nil {
			t.Fatal(err)
		}
	}
	if len(out) < 10 || out[catalogFile] == nil {
		t.Fatalf("only %d files were read", len(out))
	}
	return set, out
}

// TestWordsStandInTheCatalog: a Go file of the page other than words.go has no words of its own. It accepts the names that
// a machine reads and refuses every other text with a letter or with a mark of a sentence, so a new sentence does not start
// outside the catalog. It does not see texts that are joined there from the catalog's own. text.go has the marks between the names of a list.
func TestWordsStandInTheCatalog(t *testing.T) {
	machine := []string{
		"a", "b", "open", // classes of the styles
		"p%d", "#p%d", "%s-decision-%d", // places in the page
		"page", "styles", "add", "spans", "script", "hash", // the template
		`<script type="application/json" id="pull-requests">`, "</script", "<script", // where the list of pull requests stands in a page
		"beside.stays_open", "moves", "remediation-plan.json", // the record
		"https", "https://", "2006-01-02 15:04 UTC",
		".", ", %s (%s)", // the folder at the top, and what makes the name of a region one of its kind
		":", // what stands in Audit's own words before a name
	}
	verb := regexp.MustCompile(`%[+#0-9.]*[a-z]`)
	words, marks := regexp.MustCompile(`\pL`), regexp.MustCompile(`[.,:;·→]`)
	set, files := productFiles(t)
	used := map[string]bool{}
	for name, file := range files {
		if name == catalogFile {
			continue
		}
		ast.Inspect(file, func(n ast.Node) bool {
			if _, ok := n.(*ast.ImportSpec); ok {
				return false
			}
			literal, ok := n.(*ast.BasicLit)
			if !ok || literal.Kind != token.STRING {
				return true
			}
			text, err := strconv.Unquote(literal.Value)
			if err != nil {
				t.Fatal(err)
			}
			rest := verb.ReplaceAllString(text, "")
			if slices.Contains(machine, text) {
				used[text] = true
			} else if words.MatchString(rest) || name != "text.go" && marks.MatchString(rest) {
				t.Errorf("%s: %q belongs in words.go", set.Position(literal.Pos()), text)
			}
			return true
		})
	}
	for _, text := range machine {
		if !used[text] {
			t.Errorf("no file has %q any more: take it off the list", text)
		}
	}
}

// TestTheCatalogHasOnlyStatements: words.go has no function, so no rule can hide there, and no name that nothing uses.
func TestTheCatalogHasOnlyStatements(t *testing.T) {
	set, files := productFiles(t)
	names, uses := map[string]token.Pos{}, map[string]int{}
	for _, declaration := range files[catalogFile].Decls {
		general, ok := declaration.(*ast.GenDecl)
		if !ok {
			t.Errorf("%s: the catalog has a function", set.Position(declaration.Pos()))
			continue
		}
		for _, spec := range general.Specs {
			if value, ok := spec.(*ast.ValueSpec); ok {
				for _, name := range value.Names {
					names[name.Name] = name.Pos()
				}
			}
		}
	}
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncLit:
				if set.Position(n.Pos()).Filename == catalogFile {
					t.Errorf("%s: the catalog has a function", set.Position(n.Pos()))
				}
			case *ast.Ident:
				uses[n.Name]++ // its declaration is the first
			}
			return true
		})
	}
	for name, at := range names {
		if uses[name] < 2 {
			t.Errorf("%s: nothing uses %s", set.Position(at), name)
		}
	}
	if len(names) < 200 {
		t.Errorf("only %d names were read", len(names))
	}
}

// gluedIn finds the texts of a template that have words beside a value. A text goes from one element to the next one,
// where <strong>, <code> and <a> are inside a text. Words that end with a colon or a question mark are a label, and a
// value can stand after a label. It does not find a sentence in an attribute, one without a value that an {{if}} chooses,
// or one after a colon.
func gluedIn(template string) []string {
	const value = "\x00"
	text := regexp.MustCompile(`(?s)<style>.*?</style>`).ReplaceAllString(template, "")
	text = regexp.MustCompile(`{{(?:if|else|end|with|range|define|\$\w+ :=)[^}]*}}`).ReplaceAllString(text, "")
	text = regexp.MustCompile(`{{[^}]*}}`).ReplaceAllString(text, value)
	text = regexp.MustCompile(`</?(?:strong|code|a)\b[^>]*>`).ReplaceAllString(text, "")
	label, letter := regexp.MustCompile(`[^:?`+value+`]*[:?]`), regexp.MustCompile(`\pL`)
	var out []string
	for _, piece := range regexp.MustCompile(`<[^>]*>|·|\n`).Split(text, -1) {
		if strings.Contains(piece, value) && letter.MatchString(label.ReplaceAllString(piece, "")) {
			out = append(out, strings.ReplaceAll(piece, value, "…"))
		}
	}
	return out
}

// TestTheTemplateGluesNoSentence: a sentence that has a value of the plan stands in words.go as a whole.
func TestTheTemplateGluesNoSentence(t *testing.T) {
	for _, found := range gluedIn(pageSource) {
		t.Errorf("page.html puts a sentence together, which belongs in words.go: %q", found)
	}
	for glued, want := range map[string]int{
		`<summary>What {{.First}} and {{.Second}} write differently</summary>`:                        1,
		`<li><strong>{{.Value}}</strong> in {{.File}}: {{$first}} writes {{template "text" .}}.</li>`: 1,
		`{{with .Today}} Today it is {{template "text" .}}.{{end}}`:                                   1,
		`<h4>{{.Says}}The releases that the steps write</h4>`:                                         1,
		`<p class="sub">Every number here counts {{.Unit}} that Audit found.</p>`:                     1,
		`<p><strong>Merge:</strong> {{.Merge}}</p><p>A plan. {{.More}}</p>`:                           1,
		`<p><strong>The trade:</strong> {{.}}</p><li>Moves: {{.}}</li><p>No plan.</p><b>{{.}}</b>`:    0,
	} {
		if got := gluedIn(glued); len(got) != want {
			t.Errorf("%s has %d glued sentences, want %d: %q", glued, len(got), want, got)
		}
	}
}

// TestEveryStatementIsFilled: a place that has no value, or a value without a place, shows on the page as "%!".
func TestEveryStatementIsFilled(t *testing.T) {
	for _, at := range allPages(t) {
		if i := strings.Index(at.doc, "%!"); i >= 0 {
			t.Errorf("%s has a statement that was not filled: %q", at.name, at.doc[max(0, i-60):min(len(at.doc), i+60)])
		}
	}
}
