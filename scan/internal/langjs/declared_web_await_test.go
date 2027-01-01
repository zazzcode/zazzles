package langjs

import (
	"reflect"
	"slices"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// These are written calls. The reader supplies the receiver kind independently
// of the local name. An empty origin with a next kind is an earlier match.
var webAwaitExamples = []struct {
	name, call, origin, typ, next string
}{
	{"json", "req.json()", "http.body", "unknown", ""},
	{"text", "req.text()", "http.body", "string", ""},
	{"buffer", "req.arrayBuffer()", "http.body", "unknown", ""},
	{"blob", "req.blob()", "http.body", "unknown", ""},
	{"bytes", "req.bytes()", "http.body", "unknown", ""},
	{"form", "req.formData()", "", "", "formData"},
	{"fileBuffer", "file.arrayBuffer()", "http.upload_content", "unknown", ""},
	{"fileText", "file.text()", "http.upload_content", "unknown", ""},
	{"fileBytes", "file.bytes()", "http.upload_content", "unknown", ""},
	{"alias", "copy.text(1)", "http.body", "string", ""},
	{"clone", "req.clone()", "", "", "request"},
	{"stream", "file.stream()", "", "", ""},
	{"slice", "file.slice()", "", "", ""},
	{"wrong", "file.json()", "", "", ""},
	{"case", "req.Text()", "", "", ""},
	{"suffix", "req.texts()", "", "", ""},
	{"computed", "req['text']()", "", "", ""},
	{"other", "res.text()", "", "", ""},
	{"local", "request.json()", "", "", ""},
}

func webAwaitCall(t testing.TB, call string) (*flow, *sitter.Node) {
	t.Helper()
	f, n := webCollectionCall(t, "const old = seed\nawait "+call, call)
	if n.Parent().Kind() != "await_expression" {
		t.Fatalf("unexpected parent of %q", call)
	}
	f.env = map[string]value{"file": {web: "formEntry"}, "copy": {web: "request"}, "res": {web: "fetchedResponse"}}
	return f, n
}

func TestJSWebAwaitValue(t *testing.T) {
	for _, c := range webAwaitExamples {
		t.Run(c.name, func(t *testing.T) {
			f, n := webAwaitCall(t, c.call)
			v, ok := f.webValue(n.Parent())
			if c.origin == "" && c.next == "" {
				if ok || !reflect.DeepEqual(v, value{}) ||
					f.work != 0 || len(f.facts.inputs) != 0 || f.set.next != nil {
					t.Errorf("miss handled %t, work %d, inputs %v", ok, f.work, f.facts.inputs)
				}
				return
			}
			if !ok || f.work != 1 || v.web != c.next || len(v.gaps) != 0 {
				t.Fatalf("handled %t, work %d, kind %q, gaps %+v", ok, f.work, v.web, v.gaps)
			}
			if c.origin == "" {
				if len(v.deps) != 0 || len(f.facts.inputs) != 0 || f.set.next != nil {
					t.Error("early match created a source")
				}
				return
			}
			source := webCollectionEvidence(t, f, "input_source", c.call)
			step := webCollectionEvidence(t, f, "await_request_read", "await "+c.call)
			origin, found := f.set.webOriginFor(source)
			if !found || origin != (webOrigin{c.origin, c.typ, ""}) || len(f.set.next.origins) != 1 ||
				len(f.facts.inputs) != 1 || f.facts.inputs[c.call] != source {
				t.Errorf("origin %+v, found %t, inputs %+v", origin, found, f.facts.inputs)
			}
			if len(v.deps) != 1 || v.deps[0].Source != source || !slices.Equal(v.deps[0].Transfers, []analysis.Evidence{step}) {
				t.Errorf("dependencies %+v, want %+v then %+v", v.deps, source, step)
			}
		})
	}
}

// Invoke the second consumer even when webValue would have returned first.
// Generic calls with a blanked await token have the call itself as the span.
func TestJSWebAwaitTransfer(t *testing.T) {
	for _, c := range webAwaitExamples {
		for _, bare := range []bool{false, true} {
			name := "await_"
			if bare {
				name = "call_"
			}
			t.Run(name+c.name, func(t *testing.T) {
				f, n := webAwaitCall(t, c.call)
				span := c.call
				if !bare {
					n = n.Parent()
					span = "await " + span
				}
				kind := "await_request_read"
				if c.origin == "" && c.next == "" {
					kind = "await"
				}
				checkWebAwaitTransfer(t, f, n, value{web: "formDataPromise"}, kind, span)
			})
		}
	}
}

func checkWebAwaitTransfer(t *testing.T, f *flow, n *sitter.Node, v value, kind, span string) {
	t.Helper()
	seed := webCollectionEvidence(t, f, "input_source", "seed")
	prev := webCollectionEvidence(t, f, "assignment", "old")
	gap := analysis.Gap{Kind: "prior", At: seed.Span}
	v.deps = []analysis.Dependency{{Source: seed, Transfers: []analysis.Evidence{prev}}}
	v.gaps = []analysis.Gap{gap}
	got := f.awaited(n, v)
	next := webCollectionEvidence(t, f, kind, span)
	gaps := []analysis.Gap{gap}
	if kind == "await" {
		gaps = append(gaps, analysis.Gap{Kind: "async_response_unresolved", Detail: "await response/continuation semantics not modeled", At: next.Span})
	}
	if len(got.deps) != 1 || got.deps[0].Source != seed ||
		!slices.Equal(got.deps[0].Transfers, []analysis.Evidence{prev, next}) || !slices.Equal(got.gaps, gaps) {
		t.Errorf("dependencies %+v gaps %+v, want %+v then %+v and %+v", got.deps, got.gaps, prev, next, gaps)
	}
	if got.web != v.web || got.model != v.model || got.apiPath != v.apiPath ||
		f.work != 0 || len(f.facts.inputs) != 0 || f.set.next != nil {
		t.Error("changed the supplied value or evaluated the child")
	}
}

func TestJSWebAwaitPriority(t *testing.T) {
	for _, name := range []string{"api", "database", "disabled", "shadow", "limit"} {
		t.Run(name, func(t *testing.T) {
			f, n := webAwaitCall(t, "req.text()")
			v, kind := value{}, "await"
			switch name {
			case "api":
				f.client = &clientContext{}
				v.apiPath, v.model, kind = "/one", "prisma:item", "await_response"
			case "database":
				v.model, kind = "prisma:item", "await_database_row"
			case "disabled":
				f.web = nil
			case "shadow":
				f.env["req"] = value{}
			case "limit":
				src := webCollectionEvidence(t, f, "input_source", "seed")
				v.deps = []analysis.Dependency{{Source: src, Transfers: make([]analysis.Evidence, 64)}}
				got := f.awaited(n, v)
				at := webCollectionEvidence(t, f, "await_request_read", "req.text()").Span
				want := analysis.Gap{Kind: "transfer_limit", Detail: "dependency exceeds 64 transfer steps", At: at}
				if !reflect.DeepEqual(got.deps, v.deps) || !slices.Equal(got.gaps, []analysis.Gap{want}) {
					t.Errorf("limit changed, gaps %+v", got.gaps)
				}
				return
			}
			checkWebAwaitTransfer(t, f, n, v, kind, "req.text()")
		})
	}
}

func TestJSWebAwaitEarly(t *testing.T) {
	for _, c := range []struct {
		name, prefix, call, suffix string
		want                       bool
	}{
		{"import", "import {headers as h} from 'next/headers'\n", "h()", "", true},
		{"shadow", "import {headers as h} from 'next/headers'\nfunction a(h){return ", "h()", "}", false},
		{"async", "async function read(){return 1}\n", "read()", "", true},
		{"sync", "function read(){return 1}\n", "read()", "", false},
		{"wrapped", "", "(req as Request).json()", "", true},
		{"collection", "", "req.headers.get('a')", "", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			f, n := webCollectionCall(t, c.prefix+c.call+c.suffix, c.call)
			if got := f.webAwaitable(n); got != c.want {
				t.Errorf("awaitable %t, want %t", got, c.want)
			}
		})
	}
}

func TestJSWebAwaitEval(t *testing.T) {
	for _, call := range []string{"req.text()", "file.text()", "file.stream()"} {
		t.Run(call, func(t *testing.T) {
			f, n := webAwaitCall(t, call)
			v := f.eval(n.Parent())
			kind := "await_request_read"
			var gaps []analysis.Gap
			if call == "file.stream()" {
				kind = "await"
				at := webCollectionEvidence(t, f, kind, "await "+call).Span
				gaps = []analysis.Gap{{Kind: "async_response_unresolved", Detail: "await response/continuation semantics not modeled", At: at}}
			}
			step := webCollectionEvidence(t, f, kind, "await "+call)
			source := webCollectionEvidence(t, f, "input_source", call)
			if f.work != 2 || len(v.deps) != 1 || v.deps[0].Source != source ||
				!slices.Equal(v.deps[0].Transfers, []analysis.Evidence{step}) || !slices.Equal(v.gaps, gaps) {
				t.Errorf("work %d, dependencies %+v, gaps %+v", f.work, v.deps, v.gaps)
			}
		})
	}
}

func TestJSWebAwaitWrapper(t *testing.T) {
	f, n := webCollectionCall(t, "const old = seed\nawait (req.text())", "req.text()")
	outer := n.Parent().Parent()
	if outer.Kind() != "await_expression" {
		t.Fatalf("expected an await, got %s", outer.Kind())
	}
	checkWebAwaitTransfer(t, f, outer, value{}, "await_request_read", "await (req.text())")
	v, ok := f.webValue(outer)
	if !ok || len(v.deps) != 1 || f.work != 2 {
		t.Fatalf("handled %t dependencies %d work %d", ok, len(v.deps), f.work)
	}
	wrap := webCollectionEvidence(t, f, "expression", "(req.text())")
	step := webCollectionEvidence(t, f, "await_request_read", "await (req.text())")
	if !slices.Equal(v.deps[0].Transfers, []analysis.Evidence{wrap, step}) {
		t.Errorf("transfers %+v", v.deps[0].Transfers)
	}
}
