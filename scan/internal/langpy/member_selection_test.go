package langpy

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

const selectionStore = `import sqlite3
db = sqlite3.connect('items.db')
def pair(a, b):
    return {'left': b, 'right': a}
def read(a, b, key):
    value = pair(a, b)[key]
    db.execute('SELECT id FROM items WHERE id = ' + str(value))
`

const selectionOther = `def pair(a, b):
    return {'left': a, 'right': b}
`

func selectionApp(one, two string) string {
	return fmt.Sprintf(`from flask import Flask, request
from store import read
app = Flask(__name__)
@app.get('/one')
def one():
    read(request.args.get('front'), request.args.get('rear'), %s)
    return 'ok'
@app.get('/two')
def two():
    read(request.args.get('upper'), request.args.get('lower'), %s)
    return 'ok'
`, one, two)
}

func TestPythonSelection(t *testing.T) {
	const renamed = `import sqlite3
db = sqlite3.connect('items.db')
def pack(z, w):
    return {"blue": z, "gold": w}
def read(x, y, pick):
    item = pack(y, x)[pick]
    db.execute('SELECT id FROM items WHERE id = ' + str(item))
`
	for _, tc := range []struct {
		name, store, first, second, projection string
		fields, outer, inner                   [2]string
	}{
		{"B3a", selectionStore, "'left'", "'right'", "value = pair(a, b)[key]", [2]string{"rear", "upper"}, [2]string{"b", "a"}, [2]string{"b", "a"}},
		{"B3b", selectionStore, "'right'", "'left'", "value = pair(a, b)[key]", [2]string{"front", "lower"}, [2]string{"a", "b"}, [2]string{"a", "b"}},
		{"renamed", renamed, `"blue"`, "'gold'", "item = pack(y, x)[pick]", [2]string{"rear", "upper"}, [2]string{"y", "x"}, [2]string{"z", "w"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := selectionApp(tc.first, tc.second)
			files := map[string]string{
				"app.py":   app,
				"store.py": tc.store,
				"other.py": selectionOther,
			}
			got := sqlTextAnalyze(t, pythonFixture(t, files))
			uses := got[7]
			if len(got) != 1 || len(uses) != 2 || uses[0].EntryID == uses[1].EntryID {
				t.Fatalf("want two distinct callers at line 7, got %+v", got)
			}
			for _, u := range uses {
				if u.EntryFacts == nil || u.EntryFacts.HTTP == nil {
					t.Fatalf("missing HTTP entry for %s", u.ID)
				}
				route := u.EntryFacts.HTTP.Path
				i := slices.Index([]string{"/one", "/two"}, route)
				if i < 0 {
					t.Fatalf("unexpected route %s", route)
				}
				if len(u.Dependencies) != 1 || sqlTextModelID(u) != analysispacks.SQLTextContract || u.Sink.Span.File != "store.py" || len(u.ControlEdges) != 0 {
					t.Errorf("%s: got %d dependencies, model %s, sink %v, controls %v", route, len(u.Dependencies), sqlTextModelID(u), u.Sink.Span, u.ControlEdges)
					continue
				}
				d := u.Dependencies[0]
				field := tc.fields[i]
				read := "request.args.get('" + field + "')"
				at := strings.Index(app, read)
				source := analysis.Span{File: "app.py", StartLine: 6 + 4*i, EndLine: 6 + 4*i, StartByte: at, EndByte: at + len("request.args")}
				if d.Source.Span != source || d.SinkSlot != "sql_text" {
					t.Errorf("%s: source %v slot %s, want %v in sql_text", route, d.Source.Span, d.SinkSlot, source)
				}
				_, subscript, _ := strings.Cut(tc.projection, " = ")
				call, _, _ := strings.Cut(subscript, "[")
				var steps []string
				for _, e := range d.Transfers {
					switch e.Kind {
					case "argument_to_parameter", "helper_return", "field_projection", "assignment", "numeric_conversion":
						steps = append(steps, e.Kind+" "+e.Text)
					}
				}
				want := []string{
					"field_projection " + read,
					"field_projection " + field,
					"argument_to_parameter " + tc.outer[i],
					"argument_to_parameter " + tc.inner[i],
					"helper_return " + call,
					"field_projection " + subscript,
					"assignment " + tc.projection,
				}
				if !slices.Equal(steps, want) {
					t.Errorf("%s: got %q, want %q", route, steps, want)
				}
			}
		})
	}
}

func TestPythonSelectionFallback(t *testing.T) {
	const args = "request.args.get('x'), request.args.get('y'), 'left'"
	const both = "x y"
	for _, tc := range []struct {
		name, old, replacement, call, want string
	}{
		{"same field twice", "", "", "request.args.get('x'), request.args.get('x'), 'left'", "x x"},
		{"mixed form", "", "", "request.args.get('x'), request.form.get('y'), 'left'", both},
		{"mixed headers", "", "", "request.args.get('x'), request.headers.get('y'), 'left'", both},
		{"mixed cookies", "", "", "request.args.get('x'), request.cookies.get('y'), 'left'", both},
		{"dynamic", "", "", "request.args.get('x'), request.args.get('y'), request.args.get('k')", both},
		{"missing", "", "", "request.args.get('x'), request.args.get('y')", both},
		{"absent", "", "", "request.args.get('x'), request.args.get('y'), 'other'", both},
		// The existing empty-key lookup resolves to the empty member.
		{"empty key", "'right'", "''", args, "x"},
		{"empty selector", "", "", "request.args.get('x'), request.args.get('y'), ''", both},
		{"bytes", "", "", "request.args.get('x'), request.args.get('y'), b'left'", both},
		{"escape", "", "", `request.args.get('x'), request.args.get('y'), '\x6ceft'`, both},
		{"reassigned", "    value =", "    key = 'right'\n    value =", args, both},
		{"branch", "    value =", "    if a:\n        key = 'right'\n    value =", args, both},
		{"alias", "    value = pair(a, b)[key]", "    data = pair(a, b)\n    value = data[key]", args, both},
		{"duplicate", "'right'", "'left'", args, both},
		{"escaped key", "'right'", `'\x6ceft'`, args, both},
		{"numeric key", "'right'", "1", args, both},
		{"unpack", "'right': a", "'right': a, **{'left': a}", args, both},
		{"computed value", "'right': a", "'right': str(a)", args, both},
		{"returns", "    return {", "    if a:\n        return {'left': a, 'right': b}\n    return {", args, "x x y y"},
		{"decorated helper", "def pair", "@wrap\ndef pair", args, both},
		{"decorated caller", "def read", "@wrap\ndef read", args, both},
		{"other module", "def pair(a, b):\n    return {'left': b, 'right': a}", "from other import pair", args, both},
		{"trailing comma", "[key]", "[key,]", args, both},
		{"multiple subscripts", "[key]", "[key, key]", args, both},
		{"conditional key", "", "", "request.args.get('x'), request.args.get('y'), 'left' if flag else 'right'", both},
		{"identity through local", "return {'left': b, 'right': a}", "data = {'left': b, 'right': a}\n    return data", args, both},
		{"duplicate definition", "def pair(a, b):", "def pair(a, b):\n    return {'left': a, 'right': b}\ndef pair(a, b):", args, both},
		{"variadic", "def pair(a, b)", "def pair(a, b, *rest)", args, both},
		{"splat", "value = pair(a, b)", "value = pair(*(a, b))", args, both},
		{"keyword", "", "", "request.args.get('x'), request.args.get('y'), key='left'", both},
		{"converted sibling", "", "", "int(request.args.get('x')), request.args.get('y'), 'left'", "x:int y"},
		{"converted member", "", "", "request.args.get('x'), int(request.args.get('y')), 'left'", "x y:int"},
		{"constant member", "", "", "request.args.get('x'), 'literal', 'left'", "x"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := strings.Replace(selectionStore, tc.old, tc.replacement, 1)
			app := sqlTextHead + "    read(" + tc.call + ")\n"
			files := map[string]string{
				"app.py":   "from store import read\n" + app,
				"store.py": store,
				"other.py": selectionOther,
			}
			uses := sqlTextAnalyze(t, pythonFixture(t, files))
			var got []string
			var entries []string
			for _, line := range uses {
				for _, u := range line {
					entries = append(entries, u.EntryKind)
					if u.EntryKind != "http" {
						continue
					}
					for _, d := range u.Dependencies {
						if d.SinkSlot != "sql_text" || len(d.Transfers) < 2 || d.Transfers[1].Kind != "field_projection" {
							t.Fatalf("unexpected dependency %+v", d)
						}
						field := d.Transfers[1].Text
						for _, step := range d.Transfers {
							if step.Kind == "numeric_conversion" {
								field += ":int"
							}
						}
						got = append(got, field)
					}
				}
			}
			slices.Sort(entries)
			wantEntries := "http"
			if tc.name == "decorated caller" {
				wantEntries = "function http"
			}
			if strings.Join(entries, " ") != wantEntries {
				t.Errorf("entries %v, want %s", entries, wantEntries)
			}
			slices.Sort(got)
			if strings.Join(got, " ") != tc.want {
				t.Errorf("got %v, want %s", got, tc.want)
			}
		})
	}
}

// The other argument is still an input. Its validation must remain visible
// even though it no longer belongs to the operation's dependency list.
func TestPythonSelectionValidation(t *testing.T) {
	app := selectionApp("'left'", "'right'")
	root := pythonFixture(t, map[string]string{"app.py": app, "store.py": selectionStore})
	r, err := Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"/one": "front", "/two": "lower"}
	for _, u := range r.Uses {
		if u.Kind != "input_validation_candidate" {
			continue
		}
		route := u.EntryFacts.HTTP.Path
		field, ok := want[route]
		if !ok || len(u.Dependencies) != 1 || u.Sink.Span != u.Dependencies[0].Source.Span || u.Sink.Span.StartByte != strings.Index(app, "request.args.get('"+field+"')") {
			t.Fatalf("unexpected validation at %s: %+v", route, u)
		}
		if !slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool {
			return g.Kind == "input_validation_unresolved" && strings.Contains(g.Detail, "args."+field)
		}) {
			t.Errorf("%s: validation uncertainty for %s missing from %v", route, field, u.Gaps)
		}
		delete(want, route)
	}
	if len(want) > 0 {
		t.Errorf("missing separate validation for %v", want)
	}
}

// Keep the aggregate whenever the rest of the call can still affect a
// sibling input. In particular, a later read replaces the input inventory
// entry and a call before use can attach a gap to that sibling.
func TestPythonSelectionScope(t *testing.T) {
	const original = "    read(request.args.get('x'), request.args.get('y'), 'left')"
	const projection = "    value = pair(a, b)[key]"
	for _, tc := range []struct{ name, statement, assignment string }{
		{"direct", original, projection},
		{"later read", original + "\n    later = request.args.get('x')", projection},
		{"later call", original + "\n    print(request.args.get('x'))", projection},
		{"unresolved check", original, projection + "\n    validate(a)"},
		{"guard", original, projection + "\n    if not a:\n        return"},
		{"unpacking", original, "    value, spare = pair(a, b)[key]"},
		{"annotation", original, "    value: str = pair(a, b)[key]"},
		{"branch", "    if flag:\n    " + original, projection},
		{"list", strings.Replace(original, "request.args.get('x')", "[request.args.get('x')]", 1), projection},
		{"tuple", strings.Replace(original, "request.args.get('x')", "(request.args.get('x'),)", 1), projection},
		{"default", strings.Replace(original, "get('x')", "get('x', 'other')", 1), projection},
		{"mutated function", original, projection},
		{"indirect", "    forward(request.args.get('x'), request.args.get('y'), 'left')", projection},
		{"escaped helper", original, projection},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := "from store import read\n" + sqlTextHead + tc.statement + "\n    return 'ok'\n"
			store := strings.Replace(selectionStore, projection, tc.assignment, 1)
			switch tc.name {
			case "unresolved check":
				store = "from vendor import validate\n" + store
			case "mutated function":
				store += "\nfrom other import pair as alt\npair.__code__ = alt.__code__\n"
			case "indirect":
				app += "\ndef forward(a, b, key):\n    (a := b)\n    read(a, b, 'right')\n"
			case "escaped helper":
				store += "\nregister(pair)\n"
			}
			got := sqlTextAnalyze(t, pythonFixture(t, map[string]string{"app.py": app, "store.py": store, "other.py": selectionOther}))
			var sources []int
			var blocked bool
			for _, uses := range got {
				for _, u := range uses {
					if u.EntryKind != "http" {
						continue
					}
					for _, d := range u.Dependencies {
						sources = append(sources, d.Source.Span.StartByte)
					}
					blocked = blocked || slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool {
						return g.Kind == "input_helper_unresolved" && g.At.File == "store.py" && g.At.StartByte == strings.Index(store, "validate(a)")
					})
				}
			}
			slices.Sort(sources)
			want := []int{strings.Index(app, "request.args.get('x'"), strings.Index(app, "request.args.get('y'")}
			if tc.name == "direct" {
				want = want[1:]
			}
			if !slices.Equal(sources, want) {
				t.Errorf("source offsets %v, want %v", sources, want)
			}
			if tc.name == "unresolved check" && !blocked {
				t.Error("lost the unresolved input helper gap")
			}
		})
	}
}

func TestPythonSelectionLaterRead(t *testing.T) {
	const repeat = "request.args.get('x')"
	const query = "db.execute('SELECT name FROM items WHERE id = ' + str(" + repeat + "))"
	for _, later := range []string{"\n    later = " + repeat, "\n    " + query, ", " + repeat, ", " + query} {
		app := "from store import read\n" + sqlTextHead + "    read(request.args.get('x'), request.args.get('y'), 'left')" + later + "\n"
		root := pythonFixture(t, map[string]string{"app.py": app, "store.py": selectionStore})
		report, err := Analyze(root, "")
		if err != nil {
			t.Fatal(err)
		}
		locations := map[int]string{}
		for _, u := range report.Uses {
			for _, dep := range u.Dependencies {
				locations[dep.Source.Span.StartByte] = u.Kind
			}
			if u.Kind == "input_validation_candidate" && !slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool {
				return g.Kind == "input_validation_unresolved" && g.At.StartByte == strings.LastIndex(app, "request.args.get('x')")
			}) {
				t.Errorf("missing later validation gap: %+v", u.Gaps)
			}
		}
		last := "sql_query_candidate"
		if !strings.HasSuffix(later, query) {
			last = "input_validation_candidate"
		}
		if len(locations) != 3 || locations[strings.Index(app, "request.args.get('x')")] != "sql_query_candidate" ||
			locations[strings.Index(app, "request.args.get('y')")] != "sql_query_candidate" ||
			locations[strings.LastIndex(app, "request.args.get('x')")] != last {
			t.Errorf("%s: wrong source ownership %v", later, locations)
		}
	}
}

func TestPythonSelectionOtherModules(t *testing.T) {
	for _, tc := range []struct{ name, change string }{
		{"qualified", "import store\nstore.pair.__code__ = alt.__code__"},
		{"alias", "from store import pair as routed\nrouted.__code__ = alt.__code__"},
		{"escape", "from store import pair\nconfigure(pair)"},
		{"outer", "from store import read\nconfigure(read)"},
		{"alias through namespace", "import store as catalog\nconfigure(catalog)"},
		{"unread syntax", "from store import pair\nunknown = "},
		{"normalized name", "from store import pair\nｐair = alt"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"app.py": "import setup\n" + selectionApp("'left'", "'right'"), "store.py": selectionStore,
				"other.py": selectionOther, "setup.py": "from other import pair as alt\n" + tc.change + "\n"}
			uses := sqlTextAnalyze(t, pythonFixture(t, files))[7]
			want := 2
			if tc.name == "outer" {
				want++
			} // passing read to configure also creates a function entry
			if len(uses) != want {
				t.Fatalf("got %d uses, want %d", len(uses), want)
			}
			for _, u := range uses {
				if len(u.Dependencies) != 2 {
					t.Errorf("%s: lost a possible source", u.ID)
				}
			}
		})
	}
}

func TestPythonSelectionImport(t *testing.T) {
	const wrapper = "def read(a, b, key):\n    from store import read\n    read(b, a, key)\n"
	const forward = "from store import read\n"
	for _, tc := range []struct {
		name, module string
		extra        map[string]string
	}{
		{"re-export", "bridge", map[string]string{"bridge.py": forward}},
		{"shadowed re-export", "bridge", map[string]string{"bridge.py": forward, "bridge/__init__.py": wrapper}},
		{"package", "store", map[string]string{"store/__init__.py": wrapper}},
		{"second root", "store", map[string]string{"src/store.py": wrapper}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := tc.extra
			files["store.py"] = selectionStore
			files["app.py"] = strings.Replace(selectionApp("'left'", "'right'"), "from store", "from "+tc.module, 1)
			uses := sqlTextAnalyze(t, pythonFixture(t, files))[7]
			if len(uses) != 2 {
				t.Fatalf("want both callers, got %d", len(uses))
			}
			for _, u := range uses {
				if len(u.Dependencies) != 2 {
					t.Errorf("%s: ambiguous import lost a possible source", u.ID)
				}
			}
		})
	}
}

func TestPythonSelectionOtherOperations(t *testing.T) {
	store := "import logging\n" + strings.Replace(selectionStore, "db.execute('SELECT id FROM items WHERE id = ' + str(value))", "logging.info(value)", 1)
	app := "from store import read\n" + sqlTextHead + "    read(request.args.get('password'), request.args.get('y'), 'left')\n"
	report, err := Analyze(pythonFixture(t, map[string]string{"app.py": app, "store.py": store}), "")
	if err != nil {
		t.Fatal(err)
	}
	var logged, validated int
	for _, u := range report.Uses {
		switch u.Kind {
		case "log_sink_candidate":
			logged++
			if !slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == "log_destination_unresolved" }) {
				t.Errorf("lost log limit %v", u.Gaps)
			}
		case "input_validation_candidate":
			validated++
		}
	}
	if logged != 1 || validated != 2 {
		t.Errorf("got %d log records and %d validation records", logged, validated)
	}
}
