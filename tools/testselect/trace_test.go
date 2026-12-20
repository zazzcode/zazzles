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
