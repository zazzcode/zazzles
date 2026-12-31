package main

import (
	"slices"
	"testing"
)

// TestScanTestsTracesReadsToTests: each path a package's tests read maps to the
// tests that can reach a literal naming it, through the helpers, variables and
// methods those tests mention. A read no particular test can be shown to own maps
// to nil, so a change under it runs the whole package.
func TestScanTestsTracesReadsToTests(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"docs/body.md": "", "docs/helper.md": "", "docs/var.md": "", "docs/method.md": "", "docs/shared.md": "",
		"docs/example.md": "", "docs/init.md": "", "docs/main.md": "", "docs/unused.md": "", "docs/blank.md": "",
		"docs/bench.md": "", "docs/mixed.md": "", "docs/cached.md": "", "docs/initstate.md": "",
		"pkg/a_test.go": `package pkg

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) { setup(); os.Exit(m.Run()) }

func setup() { _, _ = os.ReadFile("../docs/main.md") }

func init() { _, _ = os.ReadFile("../docs/init.md") }

var _ = os.Getenv("../docs/blank.md")

const shared = "../docs/shared.md"

var pages = []string{"../docs/var.md"}

type suite struct{}

func (suite) load() { _, _ = os.ReadFile("../docs/method.md") }

func readHelper() { _, _ = os.ReadFile("../docs/helper.md") }

func unused() { _, _ = os.ReadFile("../docs/unused.md") }

func TestBody(t *testing.T) { _, _ = os.ReadFile("../docs/body.md"); _ = shared }

func TestHelper(t *testing.T) { readHelper() }

func TestVar(t *testing.T) { for range pages {} }

func TestMethod(t *testing.T) { var s suite; s.load() }

func BenchmarkOnly(b *testing.B) { _, _ = os.ReadFile("../docs/bench.md") }

func TestMixed(t *testing.T) { _, _ = os.ReadFile("../docs/mixed.md") }

func TestNothing(t *testing.T) {}
`,
		"pkg/b_test.go": `package pkg_test

import (
	"os"
	"testing"
)

func ExampleRead() { _, _ = os.ReadFile("../docs/example.md") }

func TestShared(t *testing.T) { _ = shared }

func helperInit() { _, _ = os.ReadFile("../docs/mixed.md") }

func init() { helperInit(); state = loadState() }

var state string

func loadState() string { _, _ = os.ReadFile("../docs/initstate.md"); return "" }

func TestState(t *testing.T) { _ = state; _ = loadState }

var cache []byte

func fill() { cache, _ = os.ReadFile("../docs/cached.md") }

func TestFills(t *testing.T) { fill() }

func TestUsesCache(t *testing.T) { _ = cache }
`,
	} {
		writeFile(t, dir, name, content)
	}
	p := &pkg{Dir: "pkg"}
	if err := scanTests(dir, p, []string{"a_test.go", "b_test.go"}); err != nil {
		t.Fatal(err)
	}
	if want := []string{"ExampleRead", "TestBody", "TestFills", "TestHelper", "TestMethod", "TestMixed", "TestNothing", "TestShared", "TestState", "TestUsesCache", "TestVar"}; !slices.Equal(p.Tests, want) {
		t.Errorf("tests %q, want %q", p.Tests, want)
	}
	for read, want := range map[string][]string{
		"docs/body.md":    {"TestBody"},
		"docs/helper.md":  {"TestHelper"},
		"docs/var.md":     {"TestVar"},
		"docs/method.md":  {"TestMethod"},
		"docs/shared.md":  {"TestBody", "TestShared"},
		"docs/example.md": {"ExampleRead"},
		// Every test depends on what TestMain, init or a blank variable read;
		// nothing a test runs reaches an unused helper or a benchmark.
		"docs/main.md": nil, "docs/init.md": nil, "docs/blank.md": nil, "docs/unused.md": nil, "docs/bench.md": nil,
		// One literal a test reaches and one only init reaches: the whole package.
		"docs/mixed.md": nil,
		// init stores what it reads for tests to use, though a test also reaches the reader.
		"docs/initstate.md": nil,
		// A helper stores what it reads in a variable another test reads.
		"docs/cached.md": {"TestFills", "TestUsesCache"},
	} {
		got, ok := p.ReadTests[read]
		if !ok || !slices.Equal(got, want) || (want == nil) != (got == nil) {
			t.Errorf("tests reading %s: %q (recorded %v), want %q", read, got, ok, want)
		}
	}
	if len(p.ReadTests) != len(p.Reads) {
		t.Errorf("every read needs a trace: reads %q, traces %v", p.Reads, p.ReadTests)
	}
}

// TestScanTestsTracesMethodsThroughReceiverTypes: a method can run with no mention
// of its name, through an interface another package calls or by reflection. Every
// test that mentions the method's receiver type therefore reaches what it reads.
func TestScanTestsTracesMethodsThroughReceiverTypes(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"docs/stringer.md": "", "docs/suite.md": "", "docs/pointer.md": "", "docs/generic.md": "", "docs/embedded.md": "",
		"pkg/a_test.go": `package pkg

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

// fmt calls String; no test names it.
type doc struct{}

func (doc) String() string { b, _ := os.ReadFile("../docs/stringer.md"); return string(b) }

func TestThroughStringer(t *testing.T) { _ = fmt.Sprint(doc{}) }

func TestUnrelated(t *testing.T) { var b strings.Builder; _ = b.String() }

// TestSuite runs CheckDoc by reflection; TestDirect calls the helper it uses.
func readDoc() string { b, _ := os.ReadFile("../docs/suite.md"); return string(b) }

type suite struct{}

func (suite) CheckDoc(t *testing.T) { _ = readDoc() }

func TestSuite(t *testing.T) {
	v := reflect.ValueOf(suite{})
	for i := 0; i < v.NumMethod(); i++ {
		v.Method(i).Call([]reflect.Value{reflect.ValueOf(t)})
	}
}

func TestDirect(t *testing.T) { _ = readDoc() }

type fixture struct{}

func (f *fixture) Open() { _, _ = os.ReadFile("../docs/pointer.md") }

func TestPointer(t *testing.T) { open(&fixture{}) }

type box[T any] struct{ v T }

func (b *box[T]) Load() { _, _ = os.ReadFile("../docs/generic.md") }

func TestGeneric(t *testing.T) { open(&box[int]{}) }

// A type that embeds another carries its methods.
type base struct{}

func (base) Read() { _, _ = os.ReadFile("../docs/embedded.md") }

type outer struct{ base }

func TestEmbedded(t *testing.T) { open(outer{}) }

func open(any) {}

func TestNothing(t *testing.T) {}
`,
	} {
		writeFile(t, dir, name, content)
	}
	p := &pkg{Dir: "pkg"}
	if err := scanTests(dir, p, []string{"a_test.go"}); err != nil {
		t.Fatal(err)
	}
	for read, want := range map[string][]string{
		// TestUnrelated names a String method of another type: one test more.
		"docs/stringer.md": {"TestThroughStringer", "TestUnrelated"},
		"docs/suite.md":    {"TestDirect", "TestSuite"},
		"docs/pointer.md":  {"TestPointer"},
		"docs/generic.md":  {"TestGeneric"},
		"docs/embedded.md": {"TestEmbedded"},
	} {
		if got := p.ReadTests[read]; !slices.Equal(got, want) {
			t.Errorf("tests reading %s: %q, want %q", read, got, want)
		}
	}
}

// TestScanTestsIgnoresLocalAssignMatchingHelperFunc: assigning to a local
// variable whose name matches a package-level helper function cannot mutate
// that function, so it must not taint unrelated tests or TestMain/init.
func TestScanTestsIgnoresLocalAssignMatchingHelperFunc(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "docs/guide.md", "# Guide\n")
	writeFile(t, dir, "pkg/a_test.go", `package pkg

import (
	"os"
	"testing"
)

func text(s string) string { return s }

func init() { _ = text("init") }

func TestReadsGuide(t *testing.T) {
	_, _ = os.ReadFile("../docs/guide.md")
	text := "local"
	text = text + "!"
	_ = text
}

func TestUnrelated(t *testing.T) { _ = text("other") }
`)
	p := &pkg{Dir: "pkg"}
	if err := scanTests(dir, p, []string{"a_test.go"}); err != nil {
		t.Fatal(err)
	}
	if want := []string{"TestReadsGuide"}; !slices.Equal(p.ReadTests["docs/guide.md"], want) {
		t.Errorf("tests reading docs/guide.md: %q, want %q", p.ReadTests["docs/guide.md"], want)
	}
}
