package langjs

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func webCollectionCall(t testing.TB, source, call string) (*flow, *sitter.Node) {
	t.Helper()
	f := independentModule(t, "calls.ts", source)
	f.request, f.web, f.facts = "req", &webState{}, newInputFacts()
	var found *sitter.Node
	walkKinds(f.module.tree.RootNode(), map[string]bool{"call_expression": true}, func(n *sitter.Node) {
		if n.Utf8Text(f.module.src) == call {
			found = n
		}
	})
	if found == nil {
		t.Fatalf("missing call %q in %q", call, source)
	}
	return f, found
}

func webCollectionEvidence(t testing.TB, f *flow, kind, text string) analysis.Evidence {
	t.Helper()
	src := string(f.module.src)
	start := strings.Index(src, text)
	if start < 0 {
		t.Fatalf("missing expected text %q in %q", text, src)
	}
	line := strings.Count(src[:start], "\n") + 1
	span := analysis.Span{File: "calls.ts", StartLine: line, EndLine: line, StartByte: start, EndByte: start + len(text)}
	return analysis.Evidence{Kind: kind, Text: text, Span: span, SHA256: f.module.hash}
}

func checkWebCollectionSource(t *testing.T, f *flow, call string, v value, want webOrigin, next, fragment string, unresolved bool, origins int) {
	t.Helper()
	src := webCollectionEvidence(t, f, "input_source", call)
	if v.web != next || len(v.deps) != 1 || v.deps[0].Source != src {
		t.Fatalf("want %q and source %+v, got %q and %+v", next, src, v.web, v.deps)
	}
	o, ok := f.set.webOriginFor(src)
	if !ok || o != want || len(f.set.next.origins) != origins || len(f.facts.inputs) != 1 || f.facts.inputs[call] != src {
		t.Errorf("origin %+v, present %t, want %+v and one input, got %+v", o, ok, want, f.facts.inputs)
	}
	var transfers []analysis.Evidence
	if fragment != "" {
		transfers = append(transfers, webCollectionEvidence(t, f, "field_projection", fragment))
	}
	var gaps []analysis.Gap
	if unresolved {
		gaps = append(gaps, analysis.Gap{Kind: "input_key_unresolved", Detail: "request read key is not a literal", At: src.Span})
	}
	if !slices.Equal(v.deps[0].Transfers, transfers) || !slices.Equal(v.gaps, gaps) {
		t.Errorf("transfers %+v, gaps %+v, want %+v and %+v", v.deps[0].Transfers, v.gaps, transfers, gaps)
	}
}

// The reader accepts the same nine names on all four collections, including
// combinations that a particular platform may not implement.
func TestJSWebCollections(t *testing.T) {
	for _, c := range []struct{ name, receiver, origin, single, next, key string }{
		{"query", "req.nextUrl.searchParams", "http.query", "string", "", "MiX"},
		{"headers", "req.headers", "http.headers", "string", "", "mix"},
		{"cookies", "req.cookies", "http.cookies", "object", "cookie", "MiX"},
		{"form", "(await req.formData())", "http.body", "unknown", "formEntry", "MiX"},
	} {
		for _, method := range []string{"get", "getAll", "has", "keys", "values", "entries", "toString", "forEach", "getSetCookie"} {
			t.Run(c.name+"_"+method, func(t *testing.T) {
				call := c.receiver + "." + method + "('MiX', other)"
				f, n := webCollectionCall(t, call, call)
				v, ok := f.webValue(n)
				if !ok {
					t.Fatalf("unhandled %s", call)
				}
				switch method {
				case "has":
					if !reflect.DeepEqual(v, value{}) || len(f.facts.inputs) != 0 || f.set.next != nil {
						t.Errorf("membership produced a value or recorded an input for %s", call)
					}
				case "get", "getAll":
					typ := c.single
					if method == "getAll" {
						typ = "array"
					}
					checkWebCollectionSource(t, f, call, v, webOrigin{c.origin, typ, c.key}, c.next, "MiX", false, 1)
				default:
					checkWebCollectionSource(t, f, call, v, webOrigin{c.origin, "object", ""}, "", "", false, 1)
				}
			})
		}
	}
}

func TestJSWebCollectionKeys(t *testing.T) {
	for _, c := range []struct {
		name, prefix, call, origin, typ, field, fragment string
		unresolved                                       bool
	}{
		{"import", "import {headers as h} from 'next/headers'\n", "h().get('MiX')", "http.headers", "string", "mix", "MiX", false},
		{"url", "", "new URL(req.url).searchParams.get('MiX')", "http.query", "string", "MiX", "MiX", false},
		{"clone", "", "req.clone().headers.get('MiX')", "http.headers", "string", "mix", "MiX", false},
		{"empty", "", "req.headers.get('')", "http.headers", "string", "", "", false},
		{"escaped", "", `req.headers.get('MiX\nB')`, "http.headers", "string", `mix\nb`, "MiX", false},
		{"dynamic", "", "req.cookies.getAll(key, 'MiX')", "http.cookies", "unknown", "", "", true},
		{"missing", "", "(await req.formData()).get()", "http.body", "unknown", "", "", true},
		{"template", "", "req.headers.get(`MiX`)", "http.headers", "unknown", "", "", true},
		{"iterable", "", "req.headers.entries()", "http.headers", "object", "", "", false},
		{"request", "", "req.text()", "http.body", "string", "", "", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			f, n := webCollectionCall(t, c.prefix+c.call, c.call)
			v, ok := f.webValue(n)
			if !ok {
				t.Fatal("call not handled")
			}
			checkWebCollectionSource(t, f, c.call, v, webOrigin{c.origin, c.typ, c.field}, "", c.fragment, c.unresolved, 1)
		})
	}
}

func TestJSWebCollectionMiss(t *testing.T) {
	for _, c := range []struct{ name, prefix, call, suffix string }{
		{"case", "", "req.headers.Get('a')", ""},
		{"suffix", "", "req.headers.getAllKeys('a')", ""},
		{"computed", "", "req.headers['get']('a')", ""},
		{"local", "", "headers.get('a')", ""},
		{"foreign", "import {headers as h} from 'other'\n", "h().get('a')", ""},
		{"shadow", "import {headers as h} from 'next/headers'\nfunction use(h) { return ", "h().get('a')", " }"},
		{"promise", "", "req.formData().get('a')", ""},
		{"request", "", "req.get('a')", ""},
		{"body", "", "req.headers.text()", ""},
		{"file", "", "req.cookies.slice()", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			f, n := webCollectionCall(t, c.prefix+c.call+c.suffix, c.call)
			v, ok := f.webValue(n)
			if ok || !reflect.DeepEqual(v, value{}) || len(f.facts.inputs) != 0 || f.set.next != nil {
				t.Errorf("unexpected result or input for %s", c.call)
			}
		})
	}
}

func TestJSWebCollectionBound(t *testing.T) {
	for _, c := range []struct {
		name, receiver, origin, call, next, transfer, fragment string
		fresh                                                  webOrigin
	}{
		{"same", "cookies", "http.cookies", "bag.getAll('MiX')", "cookie", "request_read", "MiX", webOrigin{}},
		{"different", "headers", "http.query", "bag.get('MiX')", "", "", "MiX", webOrigin{"http.headers", "string", "mix"}},
		{"response", "fetchedResponse", "http.body", "bag.text()", "", "response_body", "", webOrigin{}},
		{"file", "formEntry", "http.body", "bag.slice()", "", "", "", webOrigin{"http.upload_content", "unknown", ""}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f, n := webCollectionCall(t, "const bag = seed\n"+c.call, c.call)
			seed := webCollectionEvidence(t, f, "input_source", "seed")
			prev := webOrigin{c.origin, "object", "old"}
			f.set.recordWebOrigin(seed, prev)
			gap := analysis.Gap{Kind: "prior", At: seed.Span}
			f.env = map[string]value{"bag": {web: c.receiver, deps: []analysis.Dependency{{Source: seed}}, gaps: []analysis.Gap{gap}}}
			v, ok := f.webValue(n)
			if !ok || len(v.deps) != 1 {
				t.Fatalf("handled %t, dependencies %+v", ok, v.deps)
			}
			if o, ok := f.set.webOriginFor(seed); !ok || o != prev {
				t.Errorf("earlier source changed to %+v", o)
			}
			if c.fresh.origin != "" {
				checkWebCollectionSource(t, f, c.call, v, c.fresh, c.next, c.fragment, false, 2)
				return
			}
			steps := []analysis.Evidence{webCollectionEvidence(t, f, c.transfer, c.call)}
			if c.fragment != "" {
				steps = append(steps, webCollectionEvidence(t, f, "field_projection", c.fragment))
			}
			dep := v.deps[0]
			if dep.Source != seed || v.web != c.next || !slices.Equal(dep.Transfers, steps) || !slices.Equal(v.gaps, []analysis.Gap{gap}) ||
				len(f.facts.inputs) != 0 || len(f.set.next.origins) != 1 {
				t.Errorf("expected the original source with %q and %+v, got %q and %+v", c.next, steps, v.web, dep)
			}
		})
	}
}
