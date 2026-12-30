package langphp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestSymfonyInputMethods pins the existing method behavior independently
// of the declarations. Two names have different meanings on two receivers.
func TestSymfonyInputMethods(t *testing.T) {
	s, m, n, _, _ := phpWitnessHarness(t, "function f($a,$b){}")
	f := newPHPWitnessFlow(s, m)
	args := []phpValue{{constant: true, literals: []phpLiteral{{text: "field"}}}}
	evidence := m.evidence("receiver", n)
	request := phpValue{binding: "symfony_request"}
	bag := phpValue{binding: "symfony_bag", driver: "query"}
	upload := phpValue{binding: "symfony_upload", driver: "attachment", evidence: []analysis.Evidence{evidence}}
	for _, tc := range []struct {
		receiver                                              phpValue
		methods, origin, container, key, transfer, protection string
	}{
		{request, "getContent", "http.body", "body", "", "", "raw"},
		{request, "get", "http.path_query_or_form", "any", "field", "", "raw"},
		{request, "getUri getRequestUri getPathInfo getQueryString getSchemeAndHttpHost", "http.url", "url", "method", "", "raw"},
		{request, "getHost getClientIp getClientIps", "http.headers", "headers", "method", "", "raw"},
		{bag, "get getString all has", "http.query", "query", "field", "", "raw"},
		{bag, "getInt getDigits", "http.query", "query", "field", "typed_conversion", "numeric"},
		{bag, "getBoolean", "http.query", "query", "field", "typed_conversion", "non_content"},
		{bag, "getAlpha getAlnum getEnum", "http.query", "query", "field", "typed_conversion", "raw"},
		{upload, "getClientOriginalName getClientOriginalExtension", "http.upload_filename", "files", "attachment", "", "raw"},
		{upload, "getClientMimeType", "http.upload_content_type", "files", "attachment", "", "raw"},
		{upload, "getContent", "http.upload_content", "files", "attachment", "", "raw"},
		{upload, "getMimeType guessExtension", "http.upload_content", "files", "attachment", "content_derived", "raw"},
	} {
		for _, method := range strings.Fields(tc.methods) {
			t.Run(tc.receiver.binding+"/"+method, func(t *testing.T) {
				s.inputs = nil
				v, ok := f.requestCall(n, tc.receiver, method, args)
				if !ok || len(v.deps) != 1 {
					t.Fatalf("handled %v, dependencies %d", ok, len(v.deps))
				}
				d := v.deps[0]
				in := s.inputs[f.invocation.ID][d.dep.Source]
				key := tc.key
				if key == "method" {
					key = method
				}
				if in.origin != tc.origin || in.container != tc.container || d.container != tc.container || in.key != key || d.key != key || d.protection != tc.protection {
					t.Errorf("input %+v, dependency %q %q %q", in, d.container, d.key, d.protection)
				}
				moves := d.dep.Transfers
				if tc.transfer == "" && len(moves) != 0 || tc.transfer != "" && (len(moves) != 1 || moves[0].Kind != tc.transfer) {
					t.Errorf("transfers %+v", moves)
				}
			})
		}
	}
	if v, ok := f.requestCall(n, request, "getPayload", args); !ok || v.binding != "symfony_bag" || v.driver != "body" {
		t.Error("getPayload did not return a body bag")
	}
	if v, ok := f.requestCall(n, request, "toArray", args); !ok || v.binding != "symfony_body_array" || len(v.deps) != 0 || len(v.wholeBag) != 1 || s.inputs[f.invocation.ID][v.wholeBag[0].dep.Source].origin != "http.body" {
		t.Error("toArray lost its separate body input")
	}
	for _, method := range []string{"getMethod", "isMethod"} {
		if v, ok := f.requestCall(n, request, method, args); !ok || !v.unknown || len(v.deps) != 0 {
			t.Errorf("%s must return an unknown value", method)
		}
	}
	for _, method := range []string{"getRealPath", "getPathname"} {
		if v, ok := f.requestCall(n, upload, method, args); !ok || len(v.deps) != 0 || len(v.evidence) != 1 || v.evidence[0] != evidence {
			t.Errorf("%s must retain receiver evidence", method)
		}
	}
	checkSymfonyBagMethods(t, f, n, args)
	for _, miss := range []struct {
		receiver phpValue
		method   string
	}{
		{request, "getInt"},
		{request, "GET"},
		{request, "getMimeType"},
		{upload, "get"},
		{phpValue{binding: "symfony_bag", driver: "other"}, "getContent"},
		{bag, "getContent"},
		{phpValue{}, "get"},
		{request, "getClientIP"},
	} {
		if _, ok := f.requestCall(n, miss.receiver, miss.method, args); ok {
			t.Errorf("unexpected match for %s.%s", miss.receiver.binding, miss.method)
		}
	}
	scope := twigScope{flow: f, call: n}
	for _, method := range []bool{true, false} {
		v := scope.property(bag, "get", args, method, evidence)
		if method && (len(v.deps) != 1 || v.deps[0].dep.Source.Text != "Twig request query field field") || !method && len(v.deps) != 0 {
			t.Errorf("Twig get as method %v, got %d dependencies", method, len(v.deps))
		}
	}
}

func checkSymfonyBagMethods(t *testing.T, f *phpFlow, n *sitter.Node, args []phpValue) {
	t.Helper()
	for _, driver := range []string{"query", "request", "body", "attributes", "cookies", "headers", "files", "server", "other"} {
		bag := phpValue{binding: "symfony_bag", driver: driver}
		for _, method := range strings.Fields("all has get getString getInt getBoolean getDigits getAlpha getAlnum getEnum") {
			want := driver != "files"
			switch method {
			case "all":
				want = driver != "server" && driver != "files" && driver != "other"
			case "has":
				want = driver == "query"
			case "get":
				want = true
			}
			if _, ok := f.requestCall(n, bag, method, args); ok != want {
				t.Errorf("%s.%s handled %v, want %v", driver, method, ok, want)
			}
		}
	}
}

func TestSymfonyInputComparisons(t *testing.T) {
	for _, tc := range []struct {
		expr         string
		match, known bool
	}{
		{"$a->isMethod('post')", true, true},
		{"$a->getMethod() === 'POST'", true, true},
		{"'GET' != $a->getMethod()", true, true},
		{"$a->getMethod() == 'GET'", false, true},
		{"$b->getMethod() === 'POST'", false, false},
		{"$a->getMethod(1) === 'POST'", false, false},
	} {
		s, m, _, target, _ := phpWitnessHarness(t, "function f($a,$b){"+tc.expr+";}")
		f := newPHPWitnessFlow(s, m)
		f.symfony = &symfonyProject{}
		f.entry.HTTP = &analysis.HTTPEntryMetadata{Method: "POST"}
		f.env["a"] = phpValue{binding: "symfony_request"}
		var expr *sitter.Node
		phpWalk(target.fn, func(n *sitter.Node) {
			if phpText(m, n) == tc.expr {
				expr = n
			}
		})
		if expr == nil {
			t.Fatalf("missing expression %s", tc.expr)
		}
		if match, known := f.symfonyMethodCondition(expr); match != tc.match || known != tc.known {
			t.Errorf("%s returned %v, %v", tc.expr, match, known)
		}
	}
	for _, tc := range []struct {
		call, kind   string
		stored, side bool
	}{
		{"GetClientIp()", analysis.AddressFrameworkIP, false, false},
		{"getClientIPs()", analysis.AddressFrameworkIP, false, false},
		{"GeT('REMOTE_ADDR')", analysis.AddressPeer, true, true},
		{"get('unrelated')", "", true, true},
		{"getString('REMOTE_ADDR')", "", true, false},
		{"getTitle()", "", true, false},
	} {
		s, m, _, target, _ := phpWitnessHarness(t, "function f($a,$b){$a->"+tc.call+";}")
		f := newPHPWitnessFlow(s, m)
		var call *sitter.Node
		phpWalk(target.fn, func(n *sitter.Node) {
			if n.Kind() == "member_call_expression" {
				call = n
			}
		})
		if call == nil {
			t.Fatalf("missing call %s", tc.call)
		}
		expected := tc.kind
		kind, ok := f.addressExpr(call)
		if ok != (tc.kind != "") || kind != expected || f.storedGetter(call) != tc.stored || f.requestSide(call) != tc.side {
			t.Errorf("%s gave %s, %v, stored %v, request %v", tc.call, kind, ok, f.storedGetter(call), f.requestSide(call))
		}
	}
}

func TestSymfonyInputUploadMethods(t *testing.T) {
	for _, tc := range []struct {
		method, control, origin string
		projection, extension   bool
	}{
		{"getClientMimeType", analysis.UploadClientDeclaredType, "unknown", false, false},
		{"getMimeType", analysis.UploadContentSniff, "unknown", false, false},
		{"guessExtension", analysis.UploadContentSniff, "content_derived", false, true},
		{"getClientOriginalName", "", "client", true, false},
		{"getClientOriginalExtension", "", "client", false, true},
	} {
		t.Run(tc.method, func(t *testing.T) {
			s, m, _, target, args := phpWitnessHarness(t, "function f($a,$b){$a->"+tc.method+"();$saved;$a->"+tc.method+"();pathinfo($saved, PATHINFO_EXTENSION);}")
			f := newPHPWitnessFlow(s, m)
			f.symfony = &symfonyProject{}
			var direct []*sitter.Node
			var saved, projection *sitter.Node
			phpWalk(target.fn, func(n *sitter.Node) {
				switch n.Kind() {
				case "member_call_expression":
					direct = append(direct, n)
				case "variable_name":
					if saved == nil && phpText(m, n) == "$saved" {
						saved = n
					}
				case "function_call_expression":
					projection = n
				}
			})
			if len(direct) != 2 || saved == nil || projection == nil {
				t.Fatal("missing method, variable or projection")
			}
			file := args[0]
			// The walk also visits $a. Its source must precede both calls
			// without supplying a saved method result of its own.
			file.deps[0].dep.Source = m.evidence("input_source", target.fn)
			file.deps[0].key = "attachment"
			file.deps[0].container = "files"
			file.class = symfonyUploadedFileClass
			f.env["a"] = file
			v, ok := f.requestCall(direct[0], phpValue{binding: "symfony_upload", driver: "attachment"}, tc.method, nil)
			if !ok || len(v.deps) != 1 {
				t.Fatal("upload source missing")
			}
			f.env["saved"] = v
			if facts := f.symfonyUploadFacts(phpValue{}, v); facts.ExtensionOrigin != tc.origin {
				t.Errorf("extension origin %s", facts.ExtensionOrigin)
			}
			if _, ok := f.symfonyUploadNameCall(projection, "pathinfo", phpArgs(projection), []phpValue{v, {}}); ok != tc.projection {
				t.Errorf("pathinfo handled %v", ok)
			}
			if f.symfonyUploadFinalExtension(saved, args[1], saved.StartByte()) {
				t.Error("matched the extension of another upload")
			}
			if got := f.symfonyUploadFinalExtension(saved, v, saved.StartByte()); got != tc.extension {
				t.Errorf("final extension %v", got)
			}
			checkSymfonyUploadControls(t, f, file, args[1], direct[1], saved, tc.control)
		})
	}
}

func checkSymfonyUploadControls(t *testing.T, f *phpFlow, file, other phpValue, direct, saved *sitter.Node, control string) {
	t.Helper()
	check := func(node *sitter.Node, receiver phpValue, want string) {
		t.Helper()
		kinds := map[string]bool{}
		f.symfonyUploadTypeTest(node, true, receiver, phpValue{}, kinds)
		if want == "" && len(kinds) != 0 || want != "" && (len(kinds) != 1 || !kinds[want]) {
			t.Errorf("%s source %q key %q class %q gave %v, want %q", node.Kind(),
				receiver.deps[0].dep.Source.Text, receiver.deps[0].key, f.env["a"].class, kinds, want)
		}
	}
	// A direct method uses the file source. A saved result uses its key.
	for _, tc := range []struct {
		source             analysis.Evidence
		key, direct, saved string
	}{
		{file.deps[0].dep.Source, "attachment", control, control},
		{file.deps[0].dep.Source, "other", control, ""},
		{other.deps[0].dep.Source, "attachment", "", control},
		{other.deps[0].dep.Source, "other", "", ""},
	} {
		receiver := file
		dep := file.deps[0]
		dep.dep.Source, dep.key = tc.source, tc.key
		receiver.deps = []phpDep{dep}
		check(direct, receiver, tc.direct)
		check(saved, receiver, tc.saved)
	}
	file.class = ""
	f.env["a"] = file
	check(direct, file, "")
	check(saved, file, control)
}

func benchmarkSymfonyInput(b *testing.B, enclosing bool) {
	root := b.TempDir()
	if err := os.WriteFile(filepath.Join(root, "index.php"), []byte("<?php $a->getMethod(); $a->getPayload();"), 0600); err != nil {
		b.Fatal(err)
	}
	s, err := newPHPSet(root)
	if err != nil {
		b.Fatal(err)
	}
	defer s.close()
	m := s.modules["index.php"]
	f := newPHPWitnessFlow(s, m)
	receiver := phpValue{binding: "symfony_request"}
	f.env["a"] = receiver
	var calls []*sitter.Node
	phpWalk(m.tree.RootNode(), func(n *sitter.Node) {
		if n.Kind() == "member_call_expression" {
			calls = append(calls, n)
		}
	})
	names := []string{"getMethod", "getPayload"}
	if len(calls) != 2 || !f.methodCall(calls[0], nil, nil).unknown || f.methodCall(calls[1], nil, nil).driver != "body" {
		b.Fatal("request methods did not run")
	}
	b.ReportAllocs()
	if enclosing {
		for i := 0; b.Loop(); i++ {
			f.methodCall(calls[i%2], nil, nil)
		}
	} else {
		for i := 0; b.Loop(); i++ {
			f.requestCall(calls[i%2], receiver, names[i%2], nil)
		}
	}
}

func BenchmarkSymfonyInputDispatch(b *testing.B) { benchmarkSymfonyInput(b, false) }
func BenchmarkSymfonyInputMethod(b *testing.B)   { benchmarkSymfonyInput(b, true) }
