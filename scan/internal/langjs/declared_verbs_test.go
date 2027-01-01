package langjs

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Keep these examples independent of the rows. Two spellings give
// DELETE, but the reader preserves the original call and its location.
var expressVerbExamples = []struct{ name, method string }{
	{"get", "GET"}, {"post", "POST"}, {"put", "PUT"}, {"patch", "PATCH"},
	{"delete", "DELETE"}, {"del", "DELETE"}, {"head", "HEAD"},
	{"options", "OPTIONS"}, {"all", "ALL"}, {"use", "USE"},
}

func expressVerbCall(t testing.TB, source, text string) (*flow, *sitter.Node) {
	t.Helper()
	f := independentModule(t, "calls.js", source)
	m := f.module
	call := findCall(m.tree.RootNode(), m.src, "call_expression", text)
	if call == nil || call.Utf8Text(m.src) != text || strings.Count(source, text) != 1 {
		t.Fatalf("want one call %q", text)
	}
	return f, call
}

func TestExpressVerbInventory(t *testing.T) {
	for _, v := range expressVerbExamples {
		t.Run(v.name, func(t *testing.T) {
			text := "app." + v.name + "('/p', h)"
			f, call := expressVerbCall(t, text, text)
			m := f.module
			reg, ok := readRegistration(m.src, call)
			if !ok || reg.verb.Utf8Text(m.src) != v.name || reg.receiver.Utf8Text(m.src) != "app" ||
				reg.first != 1 || reg.chained || reg.route != nil {
				t.Fatalf("registration %q = %+v, %t", text, reg, ok)
			}
			check := func(verified bool) {
				routes, gaps := routesFromCall(m.file, m.src, call, nil, verified)
				if !verified && (v.name == "head" || v.name == "options") {
					if len(routes) != 0 || len(gaps) != 0 {
						t.Errorf("unverified %s = %+v, %+v", text, routes, gaps)
					}
					return
				}
				if len(routes) != 1 || len(gaps) != 1 {
					t.Fatalf("verified %t: %+v, %+v", verified, routes, gaps)
				}
				got := routes[0]
				span := analysis.Span{File: "calls.js", StartLine: 1, EndLine: 1, EndByte: len(text)}
				if got.ID != "route:calls.js:0:"+v.method+":/p" || got.Method != v.method ||
					got.PathPattern != "/p" || got.Framework != "express" || got.Registration != span {
					t.Errorf("verified %t: route %+v", verified, got)
				}
				span.EndByte = len("app." + v.name)
				if len(got.Steps) != 2 || got.Steps[0].Kind != "registration" ||
					got.Steps[0].Symbol.Name != "app."+v.name || got.Steps[0].Symbol.Span != span {
					t.Fatalf("steps %+v", got.Steps)
				}
				span.StartByte, span.EndByte = len(text)-2, len(text)-1
				if got.Steps[1].Kind != "handler" || got.Handler != got.Steps[1].Symbol ||
					got.Handler.Name != "h" || got.Handler.Span != span ||
					gaps[0] != (analysis.Gap{Kind: "unresolved_handler", Detail: "h", At: span}) {
					t.Errorf("handler %+v, gaps %+v", got.Handler, gaps)
				}
			}
			check(true)
			check(false)
		})
	}
	for _, text := range []string{
		"app.GET('/p',h)", "app.trace('/p',h)", "app.other('/p',h)", "get('/p',h)", "app['get']('/p',h)",
	} {
		f, call := expressVerbCall(t, text, text)
		m := f.module
		if _, ok := readRegistration(m.src, call); ok {
			t.Errorf("read %s as a direct registration", text)
		}
		if routes, gaps := routesFromCall(m.file, m.src, call, nil, true); len(routes)+len(gaps) != 0 {
			t.Errorf("%s: %+v, %+v", text, routes, gaps)
		}
	}
}

func TestExpressVerbReceivers(t *testing.T) {
	check := func(t *testing.T, link, want string) {
		t.Helper()
		text := link + ".post('/end',h)"
		f, call := expressVerbCall(t, text, text)
		m := f.module
		reg, ok := readRegistration(m.src, call)
		if !ok || reg.receiver.Utf8Text(m.src) != want || reg.chained != (link != want) {
			t.Fatalf("%s: want receiver %q, got %+v", text, want, reg)
		}
	}
	for _, v := range expressVerbExamples {
		t.Run(v.name, func(t *testing.T) {
			check(t, "app."+v.name+"('/p',h)", "app")
			link := "app." + v.name + "(gate)"
			want := link
			if v.name == "use" {
				want = "app"
			}
			check(t, link, want)
		})
	}
	for _, link := range []string{"app.GET('/p',h)", "app.other('/p',h)", "app.get('setting')", "make()"} {
		check(t, link+".use(gate)", link)
	}
}

func TestExpressVerbChains(t *testing.T) {
	text := "app.route('/p').all(a).del(b).delete(c).post(d).del(e)"
	f, call := expressVerbCall(t, text, text)
	m := f.module
	reg, ok := readRegistration(m.src, call)
	if !ok || reg.route == nil || reg.first != 0 || reg.path.Utf8Text(m.src) != "'/p'" {
		t.Fatalf("chain = %+v", reg)
	}
	var earlier []string
	for _, link := range reg.earlier(m.src) {
		earlier = append(earlier, m.registrationEvidence("call", link).Text)
	}
	if !slices.Equal(earlier, []string{"all(a)", "del(b)"}) {
		t.Errorf("earlier handlers %q", earlier)
	}
	routes, gaps := routesFromCall(m.file, m.src, call, nil, true)
	at := strings.LastIndex(text, "del(e)")
	if len(routes) != 1 || len(gaps) != 1 || routes[0].ID != fmt.Sprintf("route:calls.js:%d:DELETE:/p", at) ||
		routes[0].Handler.Name != "e" || len(routes[0].Steps) != 2 || routes[0].Steps[0].Symbol.Name != "route.del" {
		t.Fatalf("chain routes %+v, gaps %+v", routes, gaps)
	}
	ev := m.registrationEvidence("call", reg)
	if ev.Text != "del(e)" || ev.Span.StartByte != at || ev.Span.EndByte != len(text) {
		t.Errorf("evidence %+v", ev)
	}
	for _, last := range []string{"post('/other',h)", "use(gate)"} {
		direct := "app.route('/p')." + last
		f, call := expressVerbCall(t, direct, direct)
		got, ok := readRegistration(f.module.src, call)
		if !ok || got.route != nil || got.first != 1 || got.receiver.Utf8Text(f.module.src) != "app.route('/p')" {
			t.Errorf("%s = %+v", direct, got)
		}
	}
}
