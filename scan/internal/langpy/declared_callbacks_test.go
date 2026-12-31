package langpy

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Exercise every spelling on the original reader, independently of registration.
var callbackNames = strings.Fields(`
 map filter sorted min max iter isinstance callable
 functools.reduce functools.cmp_to_key functools.wraps functools.update_wrapper
 itertools.groupby re.sub re.subn heapq.nlargest heapq.nsmallest
 threading.Thread threading.Timer multiprocessing.Process asyncio.to_thread
 atexit.register signal.signal
`)

var callbackMethods = []string{"sort"}

func checkCallback(t *testing.T, prefix, name, resolved string, want bool) {
	t.Helper()
	s, m, _, _ := pythonWitnessTestFixture(t, prefix+"def f(x):\n    "+name+"(x)\n")
	call := finalNameCalls(t, m.funcs["f"], 1)[0]
	got := pyText(m, call.ChildByFieldName("function"))
	if got != name || s.qualified(m, got) != resolved {
		t.Fatalf("callee %q resolves to %q, want %q resolving to %q", got, s.qualified(m, got), name, resolved)
	}
	if s.languageCallback(m, call) != want {
		t.Errorf("callback for %q, want %t", name, want)
	}
}

func TestPythonCallbackNames(t *testing.T) {
	for _, name := range callbackNames {
		t.Run(name, func(t *testing.T) {
			checkCallback(t, "", name, "", true)
			if mod, attr, ok := strings.Cut(name, "."); ok {
				checkCallback(t, "import "+mod+" as lib\n", "lib."+attr, name, true)
			}
		})
	}
	for _, method := range callbackMethods {
		t.Run("method-"+method, func(t *testing.T) {
			checkCallback(t, "import other\n", "other."+method, "other."+method, true)
			checkCallback(t, "", "items."+method, "", true)
			checkCallback(t, "", method, "", false)
		})
	}
	for _, tc := range []struct {
		label, prefix, name, resolved string
		want                          bool
	}{
		{"direct import", "from functools import reduce as fold\n", "fold", "functools.reduce", true},
		{"resolved miss", "from other import apply as filter\n", "filter", "other.apply", false},
		{"wrong module", "import other\n", "other.reduce", "other.reduce", false},
		{"function shadow", "def map(x): return x\n", "map", "", false},
		{"variable shadow", "map = other\n", "map", "", false},
		{"case", "", "Map", "", false},
		{"longer", "", "mapping", "", false},
		{"attribute case", "", "items.Sort", "", false},
		{"parentheses", "", "(items.sort)", "", false},
		{"attribute plain name", "", "items.sorted", "", false},
	} {
		t.Run(tc.label, func(t *testing.T) { checkCallback(t, tc.prefix, tc.name, tc.resolved, tc.want) })
	}
	s, m, _, _ := pythonWitnessTestFixture(t, "def f(x): return x\n")
	if s.languageCallback(m, nil) {
		t.Error("missing call counted as callback")
	}
}

func TestPythonCallbackUses(t *testing.T) {
	for _, tc := range []struct {
		label, expression        string
		callback, module, inline bool
	}{
		{"argument", "map(worker,items)", true, false, false},
		{"keyword", "sorted(items,key=worker)", true, false, false},
		{"method", "items.sort(key=worker)", true, false, false},
		{"unknown", "other(worker,items)", false, false, false},
		{"unknown keyword", "other(items,key=worker)", false, false, false},
		{"outside call", "worker", false, false, false},
		{"module", "map(worker,items)", true, true, false},
		{"module unknown", "other(worker,items)", false, true, false},
		{"inline", "map(lambda x:x,items)", true, false, true},
		{"inline unknown", "other(lambda x:x,items)", false, false, true},
	} {
		t.Run(tc.label, func(t *testing.T) {
			src := "def worker(x): return x\n"
			if !tc.module {
				src += "def f(items):\n    "
			}
			s, err := newPythonSet(pythonFixture(t, map[string]string{"main.py": src + tc.expression + "\n"}))
			if err != nil {
				t.Fatal(err)
			}
			defer s.close()
			m := s.modules["main.py"]
			n := m.tree.RootNode().NamedChild(1).NamedChild(0)
			if !tc.module {
				n = pyBody(m.funcs["f"]).NamedChild(0).NamedChild(0)
			}
			if pyText(m, n) != tc.expression {
				t.Fatalf("expression %q", pyText(m, n))
			}
			def := m.funcs["worker"]
			if tc.inline {
				def = n.ChildByFieldName("arguments").NamedChild(0)
			} else {
				g := s.functionUses()
				key := pythonDefinition{m, def}.key()
				u := g.uses[key]
				moduleCall := tc.callback && tc.module
				if u == nil || u.language != tc.callback || u.module != moduleCall || u.moduleOpen != moduleCall {
					t.Fatalf("worker use %+v", u)
				}
				var callers []string
				var callbacks []analysis.Span
				var handed, calls []analysis.Evidence
				switch {
				case !tc.callback:
					handed = []analysis.Evidence{m.evidence("function_reference", n)}
				case tc.module:
					calls = []analysis.Evidence{m.evidence("function_call", n)}
				default:
					fn := m.funcs["f"]
					callers = []string{pythonDefinition{m, fn}.key()}
					callbacks = []analysis.Span{parse.Span(m.file, fn)}
				}
				if !slices.Equal(g.callers[key], callers) || !slices.Equal(g.callbacks[key], callbacks) || !slices.Equal(u.calls, calls) || !slices.Equal(u.handed, handed) {
					t.Errorf("callers %v, callbacks %v, calls %v, handed %v", g.callers[key], g.callbacks[key], u.calls, u.handed)
				}
			}
			_, v, err := s.withValueUses("", nil)
			if err != nil {
				t.Fatal(err)
			}
			if !s.values.read || len(v.FilesUnread) != 0 {
				t.Fatal("missing collection", v.FilesUnread)
			}
			if tc.callback {
				if len(v.Uses) != 0 {
					t.Errorf("unexpected use %v", v.Uses)
				}
				return
			}
			kind, site, handed := parse.ValueFunction, parse.SiteValue, parse.HandedCall
			if tc.inline {
				kind, site = parse.ValueInline, parse.SiteInline
			}
			if tc.expression == "worker" {
				handed = ""
			}
			if len(v.Uses) != 1 {
				t.Fatalf("got %v, want one use", v.Uses)
			}
			got := v.Uses[0]
			if got.DefinitionKind != kind || got.Site != site || got.HandedTo != handed || got.Definition != parse.Span(m.file, def) || got.Line != parse.Span(m.file, n) {
				t.Errorf("wrong use %+v", got)
			}
		})
	}
}

func BenchmarkPythonCallback(b *testing.B) {
	root := b.TempDir()
	src := `import functools as lib
import other
def worker(x): return x
def f(items):
    map(worker,items)
    lib.reduce(worker,items)
    items.sort(key=worker)
    sorted(items,key=worker)
    unknown(worker,items)
    other.reduce(worker,items)
    items.copy(worker)
    sort(worker)
`
	if err := os.WriteFile(filepath.Join(root, "app.py"), []byte(src), 0600); err != nil {
		b.Fatal(err)
	}
	s, err := newPythonSet(root)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(s.close)
	m := s.modules["app.py"]
	calls := finalNameCalls(b, m.funcs["f"], 8)
	for i, n := range calls {
		if s.languageCallback(m, n) != (i < 4) {
			b.Fatalf("unexpected decision for %s", pyText(m, n))
		}
	}
	key := pythonDefinition{m, m.funcs["worker"]}.key()
	g := s.functionUses()
	// The missed qualified call also records its import.
	want := []analysis.Evidence{
		m.evidence("function_reference", calls[4]),
		m.evidence("function_reference", calls[5]),
		m.evidence("package_import", m.imports["other"].node),
		m.evidence("function_reference", calls[6]),
		m.evidence("function_reference", calls[7]),
	}
	if len(g.callbacks[key]) != 4 || !slices.Equal(g.uses[key].handed, want) {
		b.Fatalf("got %d callbacks and %v handed", len(g.callbacks[key]), g.uses[key].handed)
	}
	b.Run("Call", func(b *testing.B) {
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			s.languageCallback(m, calls[i])
			i = (i + 1) % len(calls)
		}
	})
	b.Run("Graph", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			s.functionUses()
		}
	})
}
