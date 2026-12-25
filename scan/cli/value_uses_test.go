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

// valueRunner runs one language with or without the collection, on the whole project or
// on one entry.
type valueRunner struct {
	name  string
	plain func(inv parse.Inventory, entry string) (*analysis.AnalysisReport, error)
	with  func(inv parse.Inventory, entry string) (*analysis.AnalysisReport, parse.ValueUses, error)
}

var valueRunners = []valueRunner{
	{"js",
		func(inv parse.Inventory, entry string) (*analysis.AnalysisReport, error) {
			return langjs.Run(inv, entry, nil, parse.Options{})
		},
		func(inv parse.Inventory, entry string) (*analysis.AnalysisReport, parse.ValueUses, error) {
			return langjs.RunWithValueUses(inv, entry, nil, parse.Options{})
		}},
	{"py",
		func(inv parse.Inventory, entry string) (*analysis.AnalysisReport, error) {
			return langpy.Run(inv, entry, nil)
		},
		func(inv parse.Inventory, entry string) (*analysis.AnalysisReport, parse.ValueUses, error) {
			return langpy.RunWithValueUses(inv, entry, nil)
		}},
	{"php",
		func(inv parse.Inventory, entry string) (*analysis.AnalysisReport, error) {
			return langphp.Run(inv, entry, nil)
		},
		func(inv parse.Inventory, entry string) (*analysis.AnalysisReport, parse.ValueUses, error) {
			return langphp.RunWithValueUses(inv, entry, nil)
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
// <file>:<line> [to call|to mark] [by <receiver>[?]] [result] [unclear] [text]", and
// "unread <file> <reason>".
func renderValueLines(uses parse.ValueUses) []string {
	out := []string{}
	for _, u := range uses.Uses {
		s := fmt.Sprintf("%s %s:%d %s %s:%d", u.DefinitionKind, u.Definition.File, u.Definition.StartLine, u.Site, u.Line.File, u.Line.StartLine)
		if u.HandedTo != "" {
			s += " to " + u.HandedTo
		}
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
		if slices.Contains(u.Limits, parse.LimitTextName) {
			s += " text"
		}
		out = append(out, s)
	}
	for _, f := range uses.FilesUnread {
		out = append(out, "unread "+f+" "+uses.UnreadWhy[f])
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
			_, uses, err := r.with(valueInventory(t, dir), "")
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
			uses, different, err := valueReportsDiffer(r, inv, "")
			if err != nil {
				t.Fatalf("%s %s: %v", root, r.name, err)
			}
			collected += len(uses.Uses)
			if different != "" {
				t.Errorf("%s %s: the report changed with the collection: %s", root, r.name, different)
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
	for _, file := range collectorSources(t, files) {
		for _, text := range textsAndComments(t, file) {
			for _, w := range word.FindAllString(text, -1) {
				if names[strings.ToLower(w)] {
					t.Errorf("%s names %q: %q", file, w, text)
				}
			}
		}
	}
}

// collectorSources keeps the required entry files and includes the production
// files split out beside them. Tests contain framework names in their fixtures.
func collectorSources(t *testing.T, files []string) []string {
	t.Helper()
	for _, file := range files {
		var pattern string
		switch filepath.Base(file) {
		case "value_uses.go":
			pattern = "value_*.go"
		case "registrations.go":
			// Language-specific reader bridges may name the frameworks they read.
			if filepath.Base(filepath.Dir(file)) != "parse" {
				continue
			}
			pattern = "registrations_*.go"
		default:
			continue
		}
		matches, err := filepath.Glob(filepath.Join(filepath.Dir(file), pattern))
		if err != nil {
			t.Fatal(err)
		}
		for _, match := range matches {
			if match != file && !strings.HasSuffix(match, "_test.go") {
				files = append(files, match)
			}
		}
	}
	return files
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
// language), "values" (the same scan with the collection) or "equal" (both scans, whose
// reports must be byte equal as JSON). ZAZZLES_VALUE_USES_COST_ENTRY, as
// "<js|py|php>:<file>", measures the scan of that one entry in its language instead of the
// whole project. Run it through guard.py, one mode after the other. For the cost, compare
// the seconds that the test logs for "plain" and "values", and the peak memory that
// guard.py prints: the bar and its statistic are in contract section 7. "equal" proves on
// a whole application that switching the collection on changes no report, which the
// consumers of the collection depend on. The log names each file in which a use may be
// hidden, with its reason.
func TestValueUsesCost(t *testing.T) {
	dir, mode := os.Getenv("ZAZZLES_VALUE_USES_COST_DIR"), os.Getenv("ZAZZLES_VALUE_USES_COST_MODE")
	if dir == "" {
		t.Skip("set ZAZZLES_VALUE_USES_COST_DIR and ZAZZLES_VALUE_USES_COST_MODE to measure")
	}
	only, entry, _ := strings.Cut(os.Getenv("ZAZZLES_VALUE_USES_COST_ENTRY"), ":")
	inv := valueInventory(t, dir)
	for _, r := range valueRunners {
		if only != "" && r.name != only {
			continue
		}
		runtime.GC()
		start, uses, unread := time.Now(), 0, map[string]int{}
		var hiding []string
		count := func(got parse.ValueUses) {
			uses = len(got.Uses)
			for _, why := range got.UnreadWhy {
				unread[why]++
			}
			for _, file := range got.FilesHidingUsesOf() {
				hiding = append(hiding, file+" "+got.UnreadWhy[file])
			}
		}
		switch mode {
		case "plain":
			if _, err := r.plain(inv, entry); err != nil {
				t.Fatal(err)
			}
		case "values":
			_, got, err := r.with(inv, entry)
			if err != nil {
				t.Fatal(err)
			}
			count(got)
		case "equal":
			got, different, err := valueReportsDiffer(r, inv, entry)
			if err != nil {
				t.Fatal(err)
			}
			if count(got); different != "" {
				t.Errorf("%s: the report changed with the collection: %s", r.name, different)
			}
			// 06.3: the collection of registered functions, as production runs it,
			// changes nothing but the rows it adds to the shared code.
			rows, different, err := registrationReportsDiffer(r, inv, entry)
			if err != nil {
				t.Fatal(err)
			}
			if different != "" {
				t.Errorf("%s: the report changed with the registered functions: %s", r.name, different)
			}
			t.Logf("%s equal entry %q: %d registered rows, %d objects", r.name, entry, rows.rows, rows.objects)
		default:
			t.Fatalf("mode %q, want plain, values or equal", mode)
		}
		var mem runtime.MemStats
		runtime.ReadMemStats(&mem)
		t.Logf("%s %s entry %q: %.2f s, %d uses, files unread %v, heap %d MB", r.name, mode, entry, time.Since(start).Seconds(), uses, unread, mem.HeapAlloc>>20)
		for _, file := range hiding {
			t.Logf("%s a use may be hidden in %s", r.name, file)
		}
	}
}

// valueReportsDiffer runs one language without and with the collection and compares the
// two reports as JSON, byte for byte. different is empty when they are equal; else it
// gives the sizes and the first byte that differs, with the text around it.
func valueReportsDiffer(r valueRunner, inv parse.Inventory, entry string) (uses parse.ValueUses, different string, err error) {
	plain, err := r.plain(inv, entry)
	if err != nil {
		return uses, "", err
	}
	with, uses, err := r.with(inv, entry)
	if err != nil {
		return uses, "", err
	}
	a, err := json.Marshal(plain)
	if err != nil {
		return uses, "", err
	}
	b, err := json.Marshal(with)
	if err != nil {
		return uses, "", err
	}
	if string(a) == string(b) {
		return uses, "", nil
	}
	at := 0
	for at < len(a) && at < len(b) && a[at] == b[at] {
		at++
	}
	around := func(x []byte) string { return string(x[max(0, at-80):min(len(x), at+80)]) }
	return uses, fmt.Sprintf("%d and %d bytes, first difference at byte %d: %q against %q", len(a), len(b), at, around(a), around(b)), nil
}

// registeredCounts are the rows and objects that a registration runner saved.
type registeredCounts struct{ rows, objects int }

// registrationReportsDiffer runs one language without the collection and with the
// collection of registered functions, as production runs it, and compares the two reports
// as JSON, byte for byte, then their shared code with the rows of rule 4 left out: the
// original IDs, statuses, request bytes, access, gaps, stages and evidence are in the
// report, the card links of rule 3 in the shared code (06.3).
func registrationReportsDiffer(r valueRunner, inv parse.Inventory, entry string) (counts registeredCounts, different string, err error) {
	plain, err := r.plain(inv, entry)
	if err != nil {
		return counts, "", err
	}
	with, _, err := registrationRunners[r.name](inv, entry)
	if err != nil {
		return counts, "", err
	}
	if different, err = jsonDiffer(plain, with); err != nil || different != "" {
		return counts, different, err
	}
	a, b := analysis.SharedCode(plain), analysis.SharedCode(with)
	counts = registeredCounts{len(b.Registrations), len(b.Objects)}
	for _, s := range []*analysis.SharedCodeReport{a, b} {
		s.Registrations, s.Objects, s.FileDigests, s.UntiedLeftOut, s.UntiedWithoutObject = nil, nil, nil, 0, 0
	}
	different, err = jsonDiffer(a, b)
	if different != "" {
		different = "shared code: " + different
	}
	return counts, different, err
}

// jsonDiffer compares two values as JSON, byte for byte, as valueReportsDiffer does.
func jsonDiffer(x, y any) (string, error) {
	a, err := json.Marshal(x)
	if err != nil {
		return "", err
	}
	b, err := json.Marshal(y)
	if err != nil {
		return "", err
	}
	if string(a) == string(b) {
		return "", nil
	}
	at := 0
	for at < len(a) && at < len(b) && a[at] == b[at] {
		at++
	}
	around := func(x []byte) string { return string(x[max(0, at-80):min(len(x), at+80)]) }
	return fmt.Sprintf("%d and %d bytes, first difference at byte %d: %q against %q", len(a), len(b), at, around(a), around(b)), nil
}

// TestRegistrationsChangeNothingElse is 06.3 on the fixture trees of this package and the
// blind fixtures: the collection of registered functions changes no report and no card
// link of rule 3; it only adds rows. On whole applications, TestValueUsesCost with the
// mode "equal" checks the same.
func TestRegistrationsChangeNothingElse(t *testing.T) {
	roots := []string{"testdata/value-uses", "testdata/registrations/blind/js", "testdata/registrations/blind/py", "testdata/registrations/blind/php"}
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
	rows := 0
	for _, root := range roots {
		inv := valueInventory(t, root)
		for _, r := range valueRunners {
			counts, different, err := registrationReportsDiffer(r, inv, "")
			if err != nil {
				t.Fatalf("%s %s: %v", root, r.name, err)
			}
			rows += counts.rows
			if different != "" {
				t.Errorf("%s %s: the report changed with the registered functions: %s", root, r.name, different)
			}
		}
	}
	if rows < 25 {
		t.Errorf("%d registered rows in all, want the rows of the blind fixtures at least", rows)
	}
}

// TestValueReportsDiffer checks the comparison of the "equal" mode: equal reports give no
// difference, and a runner whose second report differs is caught.
func TestValueReportsDiffer(t *testing.T) {
	inv := valueInventory(t, filepath.Join("testdata", "value-uses"))
	for _, r := range valueRunners {
		uses, different, err := valueReportsDiffer(r, inv, "")
		if err != nil || different != "" {
			t.Errorf("%s: %q %v, want equal reports", r.name, different, err)
		}
		if len(uses.Uses) == 0 {
			t.Errorf("%s: no use collected", r.name)
		}
		broken := r
		broken.with = func(inv parse.Inventory, entry string) (*analysis.AnalysisReport, parse.ValueUses, error) {
			report, uses, err := r.with(inv, entry)
			if report != nil {
				changed := *report
				changed.Limitations = append(slices.Clone(changed.Limitations), "changed")
				report = &changed
			}
			return report, uses, err
		}
		if _, different, _ := valueReportsDiffer(broken, inv, ""); different == "" {
			t.Errorf("%s: a changed report was not caught", r.name)
		}
	}
}
