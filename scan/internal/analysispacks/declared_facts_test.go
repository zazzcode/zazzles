package analysispacks

import (
	"fmt"
	"go/token"
	"maps"
	"regexp"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/lang"
)

// expectedDeclaredCounts makes additions and removals visible in review.
func expectedDeclaredCounts() map[string]int {
	return map[string]int{
		"php/control_flow/PHPExitCall":                   2,
		"php/callback/PHPCallback":                       37,
		"php/input/PHPSymfonyInputMethod":                30,
		"php/input/PHPSymfonyRequestProperty":            7,
		"php/name_resolution/PHPInvocationMethod":        3,
		"php/sql/PHPMySQLiCall":                          10,
		"php/sql/PHPDoctrineBuilderText":                 21,
		"php/sql/PHPDoctrineDBALMethod":                  12,
		"php/sql/PHPDoctrineFinder":                      5,
		"php/sql/PHPDoctrineFluentSetter":                19,
		"php/sql/PHPDoctrineMagicFinder":                 2,
		"php/sql/PHPDoctrineManagerProperty":             1,
		"php/sql/PHPDoctrineORMMethod":                   21,
		"php/sql/PHPDoctrineReceiver":                    5,
		"php/sql/PHPDoctrineRepositoryBase":              2,
		"php/sql/PHPDoctrineStorageMethod":               3,
		"php/path/PHPFileCall":                           6,
		"php/content_effect/PHPUnknownStringEffect":      6,
		"php/content_effect/PHPStringTransform":          12,
		"java/command/JavaCommandMethod":                 1,
		"java/command/JavaInterpreter":                   6,
		"java/path/JavaPathMethod":                       1,
		"java/deserialization/JavaDeserializationMethod": 1,
		"java/outbound/JavaOutboundMethod":               1,
		"java/redirect/JavaRedirectMethod":               1,
		"java/code/JavaCodeMethod":                       2,
		"java/input/JavaRequestMethod":                   74,
		"java/entry/JavaHandlerAnnotation":               11,
		"java/entry/JavaClassAnnotation":                 4,
		"java/entry/JavaServletHandler":                  2,
		"java/input/JavaInputAnnotation":                 4,
		"java/name_resolution/JavaObjectMethod":          9,
		"java/name_resolution/JavaImplicitType":          1,
		"java/logging/JavaLogMethod":                     8,
		"java/logging/JavaLoggerFactory":                 1,
		"java/setting/JavaAnnotationElement":             4,

		"javascript/entry/JSExpressVerb": 10,
		"javascript/entry/JSNextMethod":  7,

		"javascript/input/JSUploadClientField":   2,
		"javascript/input/JSWebAwaitable":        9,
		"javascript/input/JSWebCollectionMethod": 9,

		"javascript/logging/JSLogMethod":    10,
		"javascript/logging/JSLogOption":    11,
		"javascript/logging/JSMorganFormat": 5,

		"javascript/sql/JSSQLMethod": 7,

		"javascript/receiver_write/JSReceiverWrite": 11,

		"javascript/receiver_read/JSReceiverRead": 18,
		"javascript/callback/JSCallback":          26,

		"javascript/control_flow/NodeProcessExit":      1,
		"javascript/control_flow/JSNextNavigationExit": 5,
		"javascript/redirect/JSNextNavigationRedirect": 2,

		"javascript/authorization/JSModelWrite": 6,
		"javascript/nosql/JSDocumentUpdate":     4,

		"javascript/nosql/JSPrismaFilterMethod": 13,
		"javascript/sql/JSPrismaRawMethod":      2,

		"javascript/nosql/JSStorePackage": 1,

		"javascript/account/JSAccountFinder":     4,
		"javascript/authorization/JSModelRead":   4,
		"javascript/sql/JSSequelizeFinderSuffix": 5,

		"javascript/name_resolution/JSBuiltinObject": 7,

		"javascript/language_global/JSSummaryGlobal": 10,
		"javascript/language_global/JSPageGlobal":    32,

		"javascript/independent_result/JSIndependentResult": 53,

		"javascript/code/NodeTemplateEngine":   7,
		"javascript/command/NodeCommandCall":   6,
		"javascript/command/NodeCommandModule": 2,
		"javascript/path/NodeFSCall":           24,
		"javascript/path/NodeFSModule":         4,
		"javascript/path/NodePathOperation":    8,
		"javascript/xss/NodeOutputLibrary":     7,
		"javascript/xss/NodePageCompiler":      3,
		"javascript/xss/NodeUnescapedMarkup":   2,
		"javascript/xss/NodeViewEngine":        4,
		"php/account/PHPDigestCall":            6,
		"php/account/PHPMailMethod":            10,
		"php/account/PHPSecretSource":          9,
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

		"python/control_flow/PythonExitCall": 4,

		"python/client_module/PythonClientModule": 4,

		"python/language_root/PythonLanguageRoot": 14,

		"python/content_effect/PythonDecodeCall": 5,

		"python/receiver_write/PythonReceiverWrite":  10,
		"python/receiver_write/PythonStoredArgument": 3,

		"python/setting/PythonRegexFlag": 10,

		"python/logging/PythonLogMethod": 12,
		"python/logging/PythonLogOption": 3,

		"python/name_resolution/PythonKeepingMark":     5,
		"python/name_resolution/PythonKeepingModule":   4,
		"python/name_resolution/PythonPlainBaseModule": 4,

		"python/entry/PythonHTTPVerb":      7,
		"python/entry/PythonRouteSelector": 9,
		"python/entry/PythonURLPattern":    3,
		"python/entry/PythonURLInclude":    2,

		"python/callback/PythonCallback":       23,
		"python/callback/PythonCallbackMethod": 1,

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

// Only categories with a meaning across families belong here. The readers never consult this set.
var sharedCategories = map[Tag]bool{
	tagCallback:          true,
	tagClientModule:      true,
	tagLanguageRoot:      true,
	tagContentEffect:     true,
	tagControlFlow:       true,
	tagIndependentResult: true,
	tagInput:             true,
	tagEntry:             true,
	tagLanguageGlobal:    true,
	tagNameResolution:    true,
	tagSetting:           true,
	TagNumericResult:     true,
	tagReceiverRead:      true,
	tagReceiverWrite:     true,
}

var sharedCategoryName = regexp.MustCompile("^[a-z]+(_[a-z]+)*$")

func checkDeclaredCategory(language lang.Language, tag Tag, shared bool) error {
	family := FamilyForName(string(tag))
	switch {
	case shared && family != nil:
		return fmt.Errorf("the shared category %q collides with a family", tag)
	case shared && !sharedCategoryName.MatchString(string(tag)):
		return fmt.Errorf("the shared category %q needs lower snake_case", tag)
	case shared:
		return nil
	case family == nil:
		return fmt.Errorf("unknown family or shared category %q", tag)
	case !family.supports(language):
		return fmt.Errorf("the family %q has no adapter for %s", tag, language)
	}
	return nil
}

func TestDeclaredCategories(t *testing.T) {
	for _, tc := range []struct {
		language      lang.Language
		tag           Tag
		shared, valid bool
	}{
		{lang.Python, tagClientModule, true, true},
		{lang.Python, tagClientModule, false, false},
		{lang.Python, tagLanguageRoot, true, true},
		{lang.Python, tagLanguageRoot, false, false},
		{lang.Python, tagControlFlow, true, true},
		{lang.JavaScript, tagReceiverRead, true, true},
		{lang.JavaScript, tagReceiverRead, false, false},
		{lang.JavaScript, tagReceiverWrite, true, true},
		{lang.JavaScript, tagReceiverWrite, false, false},
		{lang.Python, TagCommand, false, true},
		{lang.Python, TagCommand, true, false},
		{lang.Python, "unknown_category", false, false},
		{lang.Python, tagControlFlow, false, false},
		{lang.Java, tagNameResolution, true, true},
		{lang.Java, tagNameResolution, false, false},
		{lang.Java, tagSetting, true, true},
		{lang.Java, tagSetting, false, false},
		{lang.Java, tagEntry, true, true},
		{lang.Java, tagEntry, false, false},
		{lang.Java, tagLogging, false, true},
		{lang.Java, tagLogging, true, false},
		{"unsupported", TagCommand, false, false},
		{lang.Python, "ControlFlow", true, false},
		{lang.Python, "control-flow", true, false},
		{lang.Python, "control__flow", true, false},
		{lang.Python, "_flow", true, false},
		{lang.Python, "flow_", true, false},
		{lang.Python, "", true, false},
	} {
		if err := checkDeclaredCategory(tc.language, tc.tag, tc.shared); (err == nil) != tc.valid {
			t.Errorf("%s tag %q shared %t: got %v, want valid %t", tc.language, tc.tag, tc.shared, err, tc.valid)
		}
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
		if err := checkDeclaredCategory(table.Language, table.Tag, sharedCategories[table.Tag]); err != nil {
			t.Errorf("%s: %v", key, err)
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
