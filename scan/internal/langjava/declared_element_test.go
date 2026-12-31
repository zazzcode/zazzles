package langjava

import (
	"strings"
	"testing"

	java "github.com/tree-sitter/tree-sitter-java/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// The query fallback distinguishes an absent argument from a competing
// pair or an unread value. Other callers can drop all three alike.
type elementCase struct {
	name, args       string
	selected, absent bool
}

func elementCases(alias, foreign, other, literal string) []elementCase {
	a, v := alias+"="+literal, "value="+literal
	f, o := foreign+"=\"blue\"", other+"=\"gold\""
	cases := []elementCase{
		{"implicit", literal, true, false}, {"default", v, true, false}, {"alias", a, true, false},
		{"empty", "", false, true}, {"unknown", "other=" + literal, false, true},
		{"case", strings.ToUpper(alias[:1]) + a[1:], false, true}, {"capital", "Value=" + literal, false, true},
		{"repeat", a + ", " + a, false, false}, {"repeatDefault", v + ", " + v, false, false},
		{"aliasFirst", a + ", value=other", false, false}, {"aliasLast", "value=other, " + a, false, false},
		{"unread", alias + "=other", false, false}, {"comment", alias + " /* key */ = " + literal, true, false},
	}
	for i, x := range []string{f, o} {
		name := []string{foreign, other}[i]
		cases = append(cases,
			elementCase{name, x, false, true},
			elementCase{name + "Before", x + ", " + a, true, false},
			elementCase{name + "After", a + ", " + x, true, false},
			elementCase{name + "BeforeDefault", x + ", " + v, true, false},
			elementCase{name + "AfterDefault", v + ", " + x, true, false})
	}
	return cases
}

// TestJavaElementPaths exercises the two mapping sites separately. An
// unread class prefix can suppress an otherwise readable method.
func TestJavaElementPaths(t *testing.T) {
	const method = " public void amber() {} }"
	const rest = "@custom.web.RestController "
	const get = "@custom.web.Get(\"/tile\")"
	for _, tc := range elementCases("path", "name", "urlPatterns", "\"/blue\"") {
		t.Run(tc.name, func(t *testing.T) {
			call := "(" + tc.args + ")"
			mark := "@custom.web.Get" + call
			check := func(text, path, origin string) {
				t.Helper()
				if !tc.selected {
					checkJavaEntry(t, text, "", "", "", "")
					return
				}
				checkJavaEntry(t, text, "amber", "GET", path, origin)
			}
			check(rest+"class C { "+mark+method, "/blue", mark)
			check(rest+"@custom.web.RequestMapping"+call+" class C { "+get+method, "/blue/tile", get)
			controller := "@custom.web.Controller" + call + " class C { " + get + method
			// With no arguments this mark contributes no prefix at all.
			if tc.args == "" {
				checkJavaEntry(t, controller, "amber", "GET", "/tile", get)
			} else {
				check(controller, "/blue/tile", get)
			}
		})
	}
	for _, mark := range []string{"@custom.web.RestController(path=\"/ignored\")", "@other.web.Controller(path=\"/ignored\")"} {
		checkJavaEntry(t, mark+" class C { "+get+method, "amber", "GET", "/tile", get)
	}
}

// TestJavaElementServlet checks both mapping failure and successful
// dispatch, including the package boundary in each type name.
func TestJavaElementServlet(t *testing.T) {
	const member = " public void doGet(HttpServletRequest item, HttpServletResponse res) {} }"
	cases := elementCases("urlPatterns", "path", "name", "\"/blue\"")
	cases = append(cases, elementCase{"root", "urlPatterns=\"/\"", false, false})
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mark := "@WebServlet(" + tc.args + ")"
			text := servletImports("custom.web") + mark + " class C extends Base {" + member
			r := httpReport(t, text)
			routes, gaps, err := Routes(inventory(t, text))
			if err != nil {
				t.Fatal(err)
			}
			span := registrationSpan(t, text, mark)
			if !tc.selected {
				if len(routes)+len(r.Entries)+len(r.InvocationContexts) != 0 {
					t.Fatal(routes, r.Entries)
				}
				for _, list := range [][]analysis.Gap{gaps, r.Gaps} {
					if len(list) != 1 || list[0].At != span || list[0].Kind != "java_servlet_unread" || !strings.HasPrefix(list[0].Detail, "Java servlet mapping is not read") {
						t.Fatal(list)
					}
				}
				return
			}
			if len(gaps)+len(r.Gaps) != 0 || len(routes) != 1 || len(r.Entries) != 1 || len(r.InvocationContexts) != 1 || len(r.InvocationContexts[0].Inputs) != 1 {
				t.Fatalf("routes %v, gaps %v %v, entries %v", routes, gaps, r.Gaps, r.Entries)
			}
			route, e, u := routes[0], r.Entries[0], r.InvocationContexts[0].Inputs[0]
			if route.Method != "GET" || route.PathPattern != "/blue" || route.Handler.Name != "doGet" || route.Registration != span || e.HTTP == nil || e.HTTP.Path != "/blue" || e.Location.Span != span || u.Role != "http.request" || u.Parameter != "item" {
				t.Fatal(route, e, u)
			}
		})
	}
}

func elementClass(t testing.TB, text string) *class {
	t.Helper()
	parser, err := parse.OpenParser(java.Language())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(parser.Close)
	s := source{raw: []byte(text), imports: map[string]importBinding{}}
	s.file.Span.File = "C.java"
	tree := parser.Parse(s.raw, nil)
	if tree == nil {
		t.Fatal("missing tree")
	}
	t.Cleanup(tree.Close)
	s.root = tree.RootNode()
	if s.root.HasError() {
		t.Fatal(s.root.ToSexp())
	}
	for _, n := range parse.Children(s.root) {
		s.declare(n)
	}
	return &class{src: &s, node: s.root.NamedChild(s.root.NamedChildCount() - 1)}
}

func elementMethod(c *class) *method {
	c.http = readController(c)
	member := c.node.ChildByFieldName("body").NamedChild(0)
	return &method{class: c, node: member, body: member.ChildByFieldName("body")}
}

const elementStart = "@custom.web.RestController class C { @custom.web.Get(\"/tile\") public void amber("

// TestJavaElementFields holds one parameter and its route constant while
// changing the key. Only an absent query key falls back to the parameter.
func TestJavaElementFields(t *testing.T) {
	for _, tc := range elementCases("name", "path", "urlPatterns", "\"tone\"") {
		t.Run(tc.name, func(t *testing.T) {
			for _, role := range []string{"RequestParam", "QueryValue", "Header", "RequestHeader"} {
				field := "@custom.web." + role + "(" + tc.args + ") String item"
				part, key := "http.header", ""
				if role == "RequestParam" || role == "QueryValue" {
					part = "http.query"
					if tc.absent {
						key = "item"
					}
				}
				if tc.selected {
					key = "tone"
				}
				if key == "" {
					checkElementField(t, field, field, "item", "", "", "")
					continue
				}
				checkElementField(t, field, "", "", part, "item", key)
			}
		})
	}
}

// TestJavaElementExchange keeps one input and one gap. The declaration
// and the saved gap must trade places when two equal-width keys switch.
func TestJavaElementExchange(t *testing.T) {
	const first = "@custom.web.Header(name=\"tone\") String amber"
	const last = "@custom.web.Header(name=\"hue\") String birch"
	reject := func(s string) string { return strings.Replace(s, "name=", "path=", 1) }
	checkElementField(t, first+", "+reject(last), reject(last), "birch", "http.header", "amber", "tone")
	checkElementField(t, reject(first)+", "+last, reject(first), "amber", "http.header", "birch", "hue")
}

func checkElementField(t *testing.T, fields, unread, hidden, role, name, key string) {
	t.Helper()
	text := elementStart + fields + ") {} }"
	m := elementMethod(elementClass(t, text))
	h, ok := httpInputs(m, "custom.web")
	if !ok {
		t.Fatal(fields)
	}
	r := httpReport(t, text)
	routes, gaps, err := Routes(inventory(t, text))
	if err != nil || len(gaps) != 0 || len(routes) != 1 || routes[0].PathPattern != "/tile" || routes[0].Method != "GET" || routes[0].Handler.Name != "amber" || len(r.Entries) != 1 || len(r.InvocationContexts) != 1 {
		t.Fatal(fields, err, routes, gaps, r.Entries)
	}
	want := 0
	if hidden != "" {
		want = 1
	}
	if len(h.hidden) != want || want == 1 && !h.hidden[hidden] {
		t.Fatal(fields, h.hidden)
	}
	for _, list := range [][]analysis.Gap{h.gaps, r.Gaps} {
		if len(list) != want || want == 1 && (list[0].At != registrationSpan(t, text, unread) || list[0].Kind != "java_http_parameter_unread" || list[0].Detail != "Java HTTP parameter of type String is not read as request text.") {
			t.Fatal(fields, list)
		}
	}
	want = 0
	if name != "" {
		want = 1
	}
	for _, inputs := range [][]analysis.InputBinding{h.inputs, r.InvocationContexts[0].Inputs} {
		if len(inputs) != want {
			t.Fatal(fields, inputs)
		}
		if want == 1 {
			u := inputs[0]
			checkJavaParameter(t, u.Role, u.Parameter, u.Projection, role, name, key)
		}
	}
}

// TestJavaElementValue separates no match, a competing pair, and a
// selected expression that is not a string literal.
func TestJavaElementValue(t *testing.T) {
	for _, keys := range [][3]string{{"name", "path", "urlPatterns"}, {"path", "name", "urlPatterns"}, {"urlPatterns", "path", "name"}} {
		alias := elementAlias(keys[0])
		for _, tc := range elementCases(keys[0], keys[1], keys[2], "\"tone\"") {
			t.Run(keys[0]+"/"+tc.name, func(t *testing.T) {
				text := "@custom.web.Mark(" + tc.args + ") class C {}"
				c := elementClass(t, text)
				marks := httpAnnotations(modifiersOf(c.node))
				if len(marks) != 1 {
					t.Fatal(text)
				}
				value, ok := annotationValue(c.src, marks[0], alias)
				if tc.absent {
					if !ok || value != nil {
						t.Fatal(text, value, ok)
					}
					return
				}
				token, kind := "\"tone\"", "string_literal"
				if tc.name == "unread" {
					token, kind = "other", "identifier"
				} else if !tc.selected {
					if ok || value != nil {
						t.Fatal(text, value, ok)
					}
					return
				}
				start := strings.Index(text, token)
				if start < 0 || !ok || value == nil || value.Kind() != kind || c.src.text(value) != token || int(value.StartByte()) != start || int(value.EndByte()) != start+len(token) {
					t.Fatalf("expected %s at %d in %s, got %v %t", token, start, text, value, ok)
				}
			})
		}
	}
}

// The caller determines the admissible alias. Keep this test mapping
// independent of the lookup so a misplaced key is observable.
func elementAlias(key string) analysispacks.JavaAnnotationElement {
	switch key {
	case "name":
		return analysispacks.JavaNameElement
	case "path":
		return analysispacks.JavaPathElement
	case "urlPatterns":
		return analysispacks.JavaServletElement
	}
	panic("unexpected test alias " + key)
}
