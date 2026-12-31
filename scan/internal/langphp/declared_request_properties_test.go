package langphp

import (
	"reflect"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Use the original property spellings and field origins independently of the rows.
var requestPropertyExamples = []struct{ name, container, origin string }{
	{"query", "query", "http.query"},
	{"request", "request", "http.form"},
	{"attributes", "attributes", "http.path"},
	{"cookies", "cookies", "http.cookies"},
	{"headers", "headers", "http.headers"},
	{"files", "files", "http.upload"},
	{"server", "SERVER", "http.headers"},
}

func TestRequestProperties(t *testing.T) {
	fresh := func() phpValue {
		return phpValue{binding: "symfony_request", driver: "old", objectID: 17, class: "Example", unknown: true,
			props: map[string]phpValue{"query": {constant: true}}}
	}
	check := func(t *testing.T, v phpValue, name string, want phpValue, hit bool) {
		t.Helper()
		got, ok := symfonyRequestProperty(v, name)
		if ok != hit || !reflect.DeepEqual(got, want) {
			t.Fatalf("%q on %q returned %v, %#v", name, v.binding, ok, got)
		}
	}
	for _, tc := range requestPropertyExamples {
		t.Run(tc.name, func(t *testing.T) {
			request := fresh()
			check(t, request, tc.name, phpValue{binding: "symfony_bag", driver: tc.name}, true)
			check(t, phpValue{binding: "symfony_request"}, tc.name, phpValue{binding: "symfony_bag", driver: tc.name}, true)
			for _, name := range []string{strings.ToUpper(tc.name), "x" + tc.name, tc.name + "s", " " + tc.name, tc.name + " "} {
				check(t, request, name, phpValue{}, false)
			}
			for _, v := range []phpValue{{}, {class: symfonyRequestClass}, {binding: "symfony_bag"}, {binding: "symfony_response"}, {binding: "symfony_upload"}, {binding: "php_class"}} {
				check(t, v, tc.name, phpValue{}, false)
			}
			if !reflect.DeepEqual(request, fresh()) {
				t.Error("receiver changed")
			}
		})
	}
	for _, name := range []string{"", "body", "get", "getPayload", "$query", "other"} {
		check(t, fresh(), name, phpValue{}, false)
	}
}

func TestRequestPropertyRead(t *testing.T) {
	for _, name := range []string{"query", "request", "attributes", "cookies", "headers", "files", "server", "$query"} {
		t.Run(name, func(t *testing.T) {
			s, m, _, target, _ := phpWitnessHarness(t, "function f($a,$b){ $a->"+name+"; }")
			f := newPHPWitnessFlow(s, m)
			var nodes []*sitter.Node
			phpWalk(target.fn, func(n *sitter.Node) {
				if n.Kind() == "member_access_expression" {
					nodes = append(nodes, n)
				}
			})
			if len(nodes) != 1 || phpText(m, phpField(nodes[0], "name")) != name {
				t.Fatalf("expected one access to %q", name)
			}
			n := nodes[0]
			s.responses = map[int]symfonyResponseState{17: {}}
			v := phpValue{binding: "symfony_request", objectID: 17, classDecl: &phpClassDecl{}, props: map[string]phpValue{name: {binding: "written"}}}
			f.env["a"] = v
			got, ok := f.propertyRead(n)
			if name == "$query" {
				if !ok || !got.unknown || len(got.gaps) != 1 || got.gaps[0].Kind != "php_value_unresolved" || got.binding != "" {
					t.Fatal("lost dynamic property gap")
				}
				return
			}
			if !ok || !reflect.DeepEqual(got, phpValue{binding: "symfony_bag", driver: name}) {
				t.Fatalf("bag %v %#v", ok, got)
			}
			v.binding = ""
			f.env["a"] = v
			if field, ok := f.propertyRead(n); !ok || field.binding != "written" {
				t.Error("written field did not compete")
			}
			delete(f.env, "a")
			if _, ok := f.propertyRead(n); ok {
				t.Error("unbound variable supplied a property")
			}
			if name == "headers" {
				f.env["a"] = phpValue{binding: "symfony_response", objectID: 17}
				if h, ok := f.propertyRead(n); !ok || !reflect.DeepEqual(h, phpValue{binding: "symfony_response_headers", objectID: 17}) {
					t.Error("lost tracked response headers")
				}
				delete(s.responses, 17)
				if _, ok := f.propertyRead(n); ok {
					t.Error("untracked response supplied headers")
				}
			}
		})
	}
}

func TestRequestPropertyTwig(t *testing.T) {
	s, m, n, _, _ := phpWitnessHarness(t, "function f($a,$b){}")
	scope := twigScope{flow: newPHPWitnessFlow(s, m), call: n}
	at := m.evidence("template", phpArgs(n)[0])
	request := scope.property(phpValue{binding: "twig_app"}, "request", nil, false, at)
	if !reflect.DeepEqual(request, phpValue{binding: "symfony_request", class: symfonyRequestClass}) {
		t.Fatal("missing application request")
	}
	for _, tc := range requestPropertyExamples {
		t.Run(tc.name, func(t *testing.T) {
			v := request
			v.fields = map[string]phpValue{tc.name: {binding: "field"}}
			if bag := scope.property(v, tc.name, nil, false, at); !reflect.DeepEqual(bag, phpValue{binding: "symfony_bag", driver: tc.name}) {
				t.Fatalf("bag %#v", bag)
			}
			if field := scope.property(v, tc.name, nil, true, at); field.binding != "field" {
				t.Error("method lost field fallback")
			}
			v.binding = ""
			if field := scope.property(v, tc.name, nil, false, at); field.binding != "field" {
				t.Error("unbound property lost field fallback")
			}
		})
	}
}

func TestRequestPropertyDriver(t *testing.T) {
	s, m, n, _, _ := phpWitnessHarness(t, "function f($a,$b){}")
	f := newPHPWitnessFlow(s, m)
	scope := twigScope{flow: f, call: n}
	at := m.evidence("template", phpArgs(n)[0])
	request := phpValue{binding: "symfony_request"}
	args := []phpValue{{constant: true, literals: []phpLiteral{{text: "HTTP_LABEL"}}}}
	for _, tc := range requestPropertyExamples {
		t.Run(tc.name, func(t *testing.T) {
			bag, ok := symfonyRequestProperty(request, tc.name)
			if !ok {
				t.Fatal("property missed")
			}
			input := phpInputSource{container: tc.container, key: "HTTP_LABEL", origin: tc.origin}
			s.inputs = nil
			got, ok := f.requestCall(n, bag, "get", args)
			if !ok {
				t.Fatal("get missed")
			}
			orig := m.evidence("input_source", n)
			checkRequestField(t, f, got, input, orig, map[analysis.Evidence]phpInputSource{orig: input})
			if tc.name == "query" {
				s.inputs = nil
				checkRequestField(t, f, f.projectValue(bag, "HTTP_LABEL", n), input, orig, map[analysis.Evidence]phpInputSource{orig: input})
			}
			s.inputs = nil
			fromTwig := scope.property(scope.property(request, tc.name, nil, false, at), "get", args, true, at)
			twig := at
			twig.Kind, twig.Text, twig.ModelText = "input_source", "Twig request "+tc.container+" field HTTP_LABEL", at.Text
			checkRequestField(t, f, fromTwig, input, twig, map[analysis.Evidence]phpInputSource{orig: input, twig: input})
		})
	}
	s.inputs = nil
	server, ok := symfonyRequestProperty(request, "server")
	got, handled := f.requestCall(n, server, "get", []phpValue{{constant: true, literals: []phpLiteral{{text: "SERVER_PORT"}}}})
	want := phpValue{evidence: []analysis.Evidence{m.evidence("server_value", n)}}
	if !ok || !handled || !reflect.DeepEqual(got, want) || len(s.inputs) != 0 {
		t.Fatal("server evidence changed")
	}
}

func checkRequestField(t *testing.T, f *phpFlow, v phpValue, input phpInputSource, source analysis.Evidence, want map[analysis.Evidence]phpInputSource) {
	t.Helper()
	if len(f.set.inputs) != 1 || !reflect.DeepEqual(f.set.inputs[f.invocation.ID], want) {
		t.Fatalf("recorded inputs %+v, want %+v", f.set.inputs, want)
	}
	if len(v.deps) != 1 {
		t.Fatalf("dependencies %d", len(v.deps))
	}
	d := v.deps[0]
	if d.dep.Source != source || d.container != input.container || d.key != input.key || d.protection != "raw" || len(d.dep.Transfers) != 0 {
		t.Fatalf("field dependency %+v", d)
	}
	if input.container == "files" {
		if v.binding != "symfony_upload" || v.driver != input.key || v.class != symfonyUploadedFileClass {
			t.Fatal("upload identity changed")
		}
	} else if v.binding != "" || v.driver != "" || v.class != "" {
		t.Fatal("unexpected field binding")
	}
}
