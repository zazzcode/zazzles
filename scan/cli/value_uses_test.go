package cli

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/langjs"
	"github.com/zazzcode/zazzles/scan/internal/langphp"
	"github.com/zazzcode/zazzles/scan/internal/langpy"
	"github.com/zazzcode/zazzles/scan/internal/parse"
	"github.com/zazzcode/zazzles/scan/internal/walk"
)

// The collection of value uses (issue 328, part 2 A; contract
// .zazz/specifications/scan/328-form-route-uses.md): each language reader lists the places
// where a definition of the project stands as a value or carries a mark. No scan reads it
// yet, so it must not change any report.

// valueRunner runs one language with or without the collection.
type valueRunner struct {
	name  string
	plain func(parse.Inventory) (*analysis.AnalysisReport, error)
	with  func(parse.Inventory) (*analysis.AnalysisReport, parse.ValueUses, error)
}

var valueRunners = []valueRunner{
	{"js",
		func(inv parse.Inventory) (*analysis.AnalysisReport, error) {
			return langjs.Run(inv, "", nil, parse.Options{})
		},
		func(inv parse.Inventory) (*analysis.AnalysisReport, parse.ValueUses, error) {
			return langjs.RunWithValueUses(inv, "", nil, parse.Options{})
		}},
	{"py",
		func(inv parse.Inventory) (*analysis.AnalysisReport, error) { return langpy.Run(inv, "", nil) },
		func(inv parse.Inventory) (*analysis.AnalysisReport, parse.ValueUses, error) {
			return langpy.RunWithValueUses(inv, "", nil)
		}},
	{"php",
		func(inv parse.Inventory) (*analysis.AnalysisReport, error) { return langphp.Run(inv, "", nil) },
		func(inv parse.Inventory) (*analysis.AnalysisReport, parse.ValueUses, error) {
			return langphp.RunWithValueUses(inv, "", nil)
		}},
}

func valueInventory(t *testing.T, root string) parse.Inventory {
	t.Helper()
	files, err := walk.Walk(root, walk.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return parse.WalkInventory(files)
}

// renderValueLines writes each use with its files: "<kind> <file>:<line> <site>
// <file>:<line> [by <receiver>[?]] [result] [unclear]", and "unread <file>".
func renderValueLines(uses parse.ValueUses) []string {
	out := []string{}
	for _, u := range uses.Uses {
		s := fmt.Sprintf("%s %s:%d %s %s:%d", u.DefinitionKind, u.Definition.File, u.Definition.StartLine, u.Site, u.Line.File, u.Line.StartLine)
		if u.Receiver != "" {
			s += " by " + u.Receiver
			if u.ReceiverAt == nil {
				s += "?"
			}
		}
		if u.ResultHanded {
			s += " result"
		}
		if slices.Contains(u.Limits, parse.LimitUnclear) {
			s += " unclear"
		}
		out = append(out, s)
	}
	for _, f := range uses.FilesUnread {
		out = append(out, "unread "+f)
	}
	slices.Sort(out)
	return out
}

// TestValueUsesAcrossFiles checks the fixtures of testdata/value-uses, whose uses stand in
// other files than their definitions, against expected.txt of each language.
func TestValueUsesAcrossFiles(t *testing.T) {
	for _, r := range valueRunners {
		t.Run(r.name, func(t *testing.T) {
			dir := filepath.Join("testdata", "value-uses", r.name)
			_, uses, err := r.with(valueInventory(t, dir))
			if err != nil {
				t.Fatal(err)
			}
			want, err := os.ReadFile(filepath.Join(dir, "expected.txt"))
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Join(renderValueLines(uses), "\n") + "\n"; got != string(want) {
				t.Errorf("uses\n%s\nwant\n%s", got, want)
			}
		})
	}
}

// TestValueUsesChangeNothing scans the fixture trees of this package with and without the
// collection: the reports are byte equal. The captures of these trees pin the reports of
// the parent (TestSharedCodeCapture, the operation-function parity files and the others).
func TestValueUsesChangeNothing(t *testing.T) {
	roots := []string{"testdata/value-uses"}
	for _, pattern := range []string{"testdata/shared-code/*", "testdata/operation-function/*", "testdata/setting-scope/*", "testdata/data-exposure/app"} {
		found, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}
		for _, dir := range found {
			if info, err := os.Stat(dir); err == nil && info.IsDir() {
				roots = append(roots, dir)
			}
		}
	}
	if len(roots) < 5 {
		t.Fatalf("fixture trees %v", roots)
	}
	collected := 0
	for _, root := range roots {
		inv := valueInventory(t, root)
		for _, r := range valueRunners {
			plain, err := r.plain(inv)
			if err != nil {
				t.Fatalf("%s %s: %v", root, r.name, err)
			}
			with, uses, err := r.with(inv)
			if err != nil {
				t.Fatalf("%s %s: %v", root, r.name, err)
			}
			collected += len(uses.Uses)
			a, _ := json.Marshal(plain)
			b, _ := json.Marshal(with)
			if string(a) != string(b) {
				t.Errorf("%s %s: the report changed with the collection", root, r.name)
			}
		}
	}
	if collected == 0 {
		t.Fatal("no use collected in any fixture tree")
	}
	t.Logf("%d fixture trees, %d uses", len(roots), collected)
}

// TestValueUsesNameNothing checks that the new files of the collection name no framework,
// queue or library: no name of a package that a fixture of the readers imports, and no
// framework that a reader records, stands in their texts or comments.
func TestValueUsesNameNothing(t *testing.T) {
	files := []string{"../internal/parse/value_uses.go", "../internal/langjs/value_uses.go", "../internal/langpy/value_uses.go", "../internal/langphp/value_uses.go"}
	names := packageNamesOfFixtures(t)
	for name := range readerFrameworks(t) {
		names[name] = true
	}
	if len(names) < 20 {
		t.Fatalf("only %d names: the fixtures were not read", len(names))
	}
	word := regexp.MustCompile(`[A-Za-z][A-Za-z0-9_-]*`)
	for _, file := range files {
		for _, text := range textsAndComments(t, file) {
			for _, w := range word.FindAllString(text, -1) {
				if names[strings.ToLower(w)] {
					t.Errorf("%s names %q: %q", file, w, text)
				}
			}
		}
	}
}

// packageNamesOfFixtures returns the packages that the fixtures of the readers import, by
// their first name, without the names of the files and folders of the fixtures.
func packageNamesOfFixtures(t *testing.T) map[string]bool {
	t.Helper()
	js := regexp.MustCompile(`(?:from\s+|require\(\s*)['"]([^'".][^'"]*)['"]`)
	py := regexp.MustCompile(`(?m)^\s*(?:from|import)\s+([A-Za-z_]\w*)`)
	php := regexp.MustCompile(`(?m)^\s*use\s+\\?([A-Za-z_]\w*)\\`)
	names, local := map[string]bool{}, map[string]bool{}
	for _, base := range []string{"../internal/langjs/testdata", "../internal/langpy/testdata", "../internal/langphp/testdata", "testdata"} {
		_ = filepath.WalkDir(base, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			local[strings.ToLower(strings.TrimSuffix(d.Name(), filepath.Ext(d.Name())))] = true
			if d.IsDir() {
				return nil
			}
			src, err := os.ReadFile(path)
			if err != nil {
				return nil
			}
			var found [][]string
			switch filepath.Ext(path) {
			case ".js", ".ts", ".mjs", ".cjs", ".jsx", ".tsx":
				found = js.FindAllStringSubmatch(string(src), -1)
			case ".py":
				found = py.FindAllStringSubmatch(string(src), -1)
			case ".php":
				found = php.FindAllStringSubmatch(string(src), -1)
			}
			for _, f := range found {
				name := strings.ToLower(strings.TrimPrefix(strings.SplitN(f[1], "/", 2)[0], "@"))
				names[strings.TrimPrefix(name, "node:")] = true
			}
			return nil
		})
	}
	for name := range names {
		if local[name] || len(name) < 3 {
			delete(names, name)
		}
	}
	return names
}

// readerFrameworks returns the frameworks that the readers write on their entries.
func readerFrameworks(t *testing.T) map[string]bool {
	t.Helper()
	framework := regexp.MustCompile(`Framework:\s*"([a-z][a-z0-9.-]*)"`)
	names := map[string]bool{}
	for _, dir := range []string{"../internal/langjs", "../internal/langpy", "../internal/langphp"} {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			src, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			for _, m := range framework.FindAllStringSubmatch(string(src), -1) {
				for _, part := range strings.Split(m[1], "-") {
					names[part] = true
				}
			}
		}
	}
	delete(names, "unknown")
	delete(names, "php")
	delete(names, "pages")
	return names
}

// textsAndComments returns the string literals and the comments of a Go file: the places
// where a rule would name a framework.
func textsAndComments(t *testing.T, file string) []string {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, g := range f.Comments {
		out = append(out, g.Text())
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if _, ok := n.(*ast.ImportSpec); ok {
			return false
		}
		if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			if s, err := strconv.Unquote(lit.Value); err == nil {
				out = append(out, s)
			}
		}
		return true
	})
	return out
}

// TestValueUsesCost measures the collection on one sample directory, given in
// ZAZZLES_VALUE_USES_COST_DIR. ZAZZLES_VALUE_USES_COST_MODE is "plain" (the scan of each
// language) or "values" (the same scan with the collection). Run it through guard.py, one
// mode after the other, and compare the seconds and the peak memory that guard.py prints:
// the bar is 10% more time and 200 MB more memory (contract section 7).
func TestValueUsesCost(t *testing.T) {
	dir, mode := os.Getenv("ZAZZLES_VALUE_USES_COST_DIR"), os.Getenv("ZAZZLES_VALUE_USES_COST_MODE")
	if dir == "" {
		t.Skip("set ZAZZLES_VALUE_USES_COST_DIR and ZAZZLES_VALUE_USES_COST_MODE to measure")
	}
	inv := valueInventory(t, dir)
	for _, r := range valueRunners {
		runtime.GC()
		start, uses := time.Now(), 0
		switch mode {
		case "plain":
			if _, err := r.plain(inv); err != nil {
				t.Fatal(err)
			}
		case "values":
			_, got, err := r.with(inv)
			if err != nil {
				t.Fatal(err)
			}
			uses = len(got.Uses)
		default:
			t.Fatalf("mode %q, want plain or values", mode)
		}
		var mem runtime.MemStats
		runtime.ReadMemStats(&mem)
		t.Logf("%s %s: %.2f s, %d uses, heap %d MB", r.name, mode, time.Since(start).Seconds(), uses, mem.HeapAlloc>>20)
	}
}
