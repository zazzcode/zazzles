package analysispacks

import (
	"fmt"
	"go/token"
	"maps"
	"slices"
	"testing"
)

// expectedDeclaredCounts makes additions and removals visible in review.
func expectedDeclaredCounts() map[string]int {
	return map[string]int{
		"php/callback/PHPCallback":                       37,
		"php/input/PHPSymfonyInputMethod":                30,
		"php/sql/PHPMySQLiCall":                          10,
		"php/path/PHPFileCall":                           6,
		"php/content_effect/PHPUnknownStringEffect":      6,
		"php/content_effect/PHPStringTransform":          12,
		"java/command/JavaCommandMethod":                 1,
		"java/path/JavaPathMethod":                       1,
		"java/deserialization/JavaDeserializationMethod": 1,
		"java/outbound/JavaOutboundMethod":               1,
		"java/redirect/JavaRedirectMethod":               1,
		"java/code/JavaCodeMethod":                       2,
		"java/input/JavaRequestMethod":                   74,

		"javascript/sql/JSSQLMethod": 7,

		"javascript/authorization/JSModelWrite": 6,
		"javascript/nosql/JSDocumentUpdate":     4,

		"javascript/nosql/JSPrismaFilterMethod": 13,
		"javascript/sql/JSPrismaRawMethod":      2,

		"javascript/nosql/JSStorePackage": 1,

		"javascript/account/JSAccountFinder":     4,
		"javascript/authorization/JSModelRead":   4,
		"javascript/sql/JSSequelizeFinderSuffix": 5,

		"javascript/independent_result/JSIndependentResult": 53,

		"javascript/code/NodeTemplateEngine":   7,
		"javascript/command/NodeCommandCall":   6,
		"javascript/command/NodeCommandModule": 2,
		"javascript/path/NodeFSCall":           24,
		"javascript/path/NodeFSModule":         4,
		"javascript/xss/NodeOutputLibrary":     7,
		"javascript/xss/NodePageCompiler":      3,
		"javascript/xss/NodeUnescapedMarkup":   2,
		"javascript/xss/NodeViewEngine":        4,
		"php/account/PHPDigestCall":            6,
		"php/command/PHPCommandCall":           6,
		"php/command/PHPShellQuote":            2,
		"php/content_effect/PHPContentEffect":  6,
		"php/numeric_result/PHPNumberResult":   6,
		"php/validation/PHPValidator":          11,
		"php/xss/PHPOutputTransform":           5,
		"python/command/PythonCommandCall":     28,
		"python/path/PythonFileMethod":         6,
		"python/path/PythonPathCall":           20,
		"python/path/PythonPathMethod":         8,
		"python/path/PythonPathTransform":      25,
		"python/redirect/PythonRedirect":       9,
		"python/ssrf/PythonNetworkClient":      15,

		"python/input/PythonFrameworkInput": 1,
		"python/sql/PythonConnectionCall":   5,
		"python/path/PythonFileResponse":    4,
		"python/code/PythonTemplateSource":  4,
		"python/xss/PythonFrameworkOutput":  15,

		"python/code/PythonCodeRoot":                       6,
		"python/path/PythonPathRoot":                       10,
		"python/deserialization/PythonDeserializationRoot": 8,
		"python/sql/PythonSQLRoot":                         4,
		"python/xss/PythonPageRoot":                        5,
		"python/ssrf/PythonNetworkRoot":                    1,
	}
}

func TestDeclaredFactsCount(t *testing.T) {
	want := expectedDeclaredCounts()
	got := map[string]int{}
	for _, table := range DeclaredTables() {
		key := fmt.Sprintf("%s/%s/%s", table.Language, table.Tag, table.Row)
		if _, twice := got[key]; twice {
			t.Errorf("%s: two tables of one language, category and row type", key)
		}
		got[key] = len(table.Names)
		family := FamilyForName(string(table.Tag))
		if table.Tag == tagCallback {
			if family != nil {
				t.Errorf("%s: the callback category %q collides with a family", key, table.Tag)
			}
		} else if table.Tag == tagInput {
			if family != nil {
				t.Errorf("%s: the input category %q collides with a family", key, table.Tag)
			}
		} else if table.Tag == tagIndependentResult {
			if family != nil {
				t.Errorf("%s: the independent result category %q collides with a family", key, table.Tag)
			}
		} else if table.Tag == tagContentEffect {
			if family != nil {
				t.Errorf("%s: the content category %q collides with a family", key, table.Tag)
			}
		} else if table.Tag == TagNumericResult {
			if family != nil {
				t.Errorf("%s: the result category %q collides with a family", key, table.Tag)
			}
		} else if family == nil {
			t.Errorf("%s: the category %q is no family of Families", key, table.Tag)
		} else if !family.supports(table.Language) {
			t.Errorf("%s: the family %q has no adapter for %s", key, table.Tag, table.Language)
		}
		if !token.IsExported(table.Row) {
			t.Errorf("%s: the row type needs a name of its own, which tells the tables of one category apart", key)
		}
		if !slices.IsSorted(table.Names) || slices.Contains(table.Names, "") {
			t.Errorf("%s: the names are not sorted, or one is empty", key)
		}
	}
	if !maps.Equal(got, want) {
		t.Errorf("rows by table\n got: %v\nwant: %v\nA change of a table edits the number in this test.", got, want)
	}
}

// TestDeclaredLookupAllocatesNothing fails when a lookup allocates: a reader asks for
// every call of the scanned code.
func TestDeclaredLookupAllocatesNothing(t *testing.T) {
	names := []string{"subprocess.run", "os.spawnvpe", "no.such.name", ""}
	found := 0
	allocations := testing.AllocsPerRun(1000, func() {
		for _, name := range names {
			if row, ok := PythonCommandCalls.Get(name); ok && row.Contract != "" {
				found++
			}
		}
	})
	if allocations != 0 {
		t.Errorf("a lookup allocates %v times, want 0", allocations)
	}
	if found == 0 {
		t.Error("no name was found")
	}
}

func TestDeclaredTableNames(t *testing.T) {
	names := PythonCommandCalls.Names()
	if len(names) == 0 || !slices.IsSorted(names) {
		t.Fatalf("names %q", names)
	}
	for _, name := range names {
		if _, ok := PythonCommandCalls.Get(name); !ok {
			t.Errorf("%s is a name of the table and no row", name)
		}
	}
	if _, ok := PythonCommandCalls.Get("subprocess.run"); !ok {
		t.Error("subprocess.run is no row")
	}
	if _, ok := PythonCommandCalls.Get("run"); ok {
		t.Error("a last name alone is a row")
	}
}

// BenchmarkDeclaredLookup measures one lookup that finds a row and one that finds none.
// BenchmarkReaderMapLookup is the same on a plain map, as the reader had it before.
func BenchmarkDeclaredLookup(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		PythonCommandCalls.Get("subprocess.check_output")
		PythonCommandCalls.Get("requests.get")
	}
}

func BenchmarkReaderMapLookup(b *testing.B) {
	plain := map[string]PythonCommandCall{}
	for _, name := range PythonCommandCalls.Names() {
		plain[name], _ = PythonCommandCalls.Get(name)
	}
	b.ReportAllocs()
	for b.Loop() {
		_, _ = plain["subprocess.check_output"]
		_, _ = plain["requests.get"]
	}
}
