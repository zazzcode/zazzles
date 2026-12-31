package langphp

import (
	"slices"
	"strings"
	"testing"
)

func invocationClass(t *testing.T, source string) (*phpSet, *phpClassDecl) {
	t.Helper()
	s, err := newPHPSet(phpFixture(t, map[string]string{
		"main.php": "<?php " + source,
		"base.php": "<?php class Ancestor { function __invoke() {} }",
		"a.php":    "<?php trait First { function handle() {} }",
		"b.php":    "<?php trait Second { function handle() {} }",
	}))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.close)
	classes := s.classIndex().byName["sample"]
	if len(classes) != 1 {
		t.Fatalf("want one Sample in %s", source)
	}
	return s, classes[0]
}

// Check the original receiver separately from the file and exact method node.
func checkInvocation(t *testing.T, got *phpFunction, receiver *phpClassDecl, module *phpModule, text string) {
	t.Helper()
	if text == "" {
		if got != nil {
			t.Fatalf("unexpected %s", got.name())
		}
		return
	}
	if got == nil || got.class != receiver || got.module != module || got.fn == nil {
		t.Fatalf("want %q in %s, receiver %p, got %+v", text, module.file, receiver, got)
	}
	if actual := phpText(module, got.fn); actual != text || int(got.fn.StartByte()) != strings.Index(string(module.src), text) {
		t.Fatalf("got %q at %d, want first %q", actual, got.fn.StartByte(), text)
	}
}

var invocationExamples = []string{"__invoke", "handle", "process"}

func TestInvocationPriority(t *testing.T) {
	for _, name := range invocationExamples {
		t.Run(name, func(t *testing.T) {
			method := "function " + name + "() {}"
			s, d := invocationClass(t, "class Sample { "+method+" }")
			checkInvocation(t, s.invoked(d), d, d.module, method)
		})
	}
	for _, tc := range []struct{ name, methods, want string }{
		{"empty", "", ""},
		{"other", "function invoke() {} function handler() {} function processes() {}", ""},
		{"firstMiddle", "function handle() {} function __invoke() {}", "function __invoke() {}"},
		{"firstLast", "function process() {} function __invoke() {}", "function __invoke() {}"},
		{"middleLast", "function process() {} function handle() {}", "function handle() {}"},
		{"all", "function process() {} function handle() {} function __invoke() {}", "function __invoke() {}"},
		{"fold", "function PrOCeSS() {} function HANDLE() {} function __INVOKE() {}", "function __INVOKE() {}"},
		{"duplicate", "function Handle() {return 1;} function handle() {return 2;}", "function Handle() {return 1;}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, d := invocationClass(t, "class Sample { "+tc.methods+" }")
			checkInvocation(t, s.invoked(d), d, d.module, tc.want)
		})
	}
	t.Run("nil", func(t *testing.T) {
		if new(phpSet).invoked(nil) != nil {
			t.Fatal("nil class selected a method")
		}
	})
}

func TestInvocationSource(t *testing.T) {
	for _, tc := range []struct{ name, class, file, want string }{
		{"ancestorFirst", "class Sample extends Ancestor { function handle() {} }", "base.php", "function __invoke() {}"},
		{"ownFirst", "class Sample extends Ancestor { function __invoke() {} }", "main.php", "function __invoke() {}"},
		{"traitBeforeLast", "class Sample { use First; function process() {} }", "a.php", "function handle() {}"},
		{"traitOrder", "class Sample { use Second, First; }", "b.php", "function handle() {}"},
		{"ownBeforeTrait", "class Sample { use First; function handle() {} }", "main.php", "function handle() {}"},
		{"unresolved", "class Sample extends Ancestor { use Unknown; function handle() {} }", "main.php", "function handle() {}"},
		{"resolvedSibling", "class Sample extends Ancestor { use Unknown, First; }", "a.php", "function handle() {}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, d := invocationClass(t, tc.class)
			checkInvocation(t, s.invoked(d), d, s.modules[tc.file], tc.want)
		})
	}
}

func TestInvocationReference(t *testing.T) {
	for _, tc := range []struct {
		name, expr, want string
		global           bool
	}{
		{"new", "new Sample()", "function handle() {}", false},
		{"bare", "'Sample'", "function handle() {}", false},
		{"explicit", "'Sample::process'", "function process() {}", false},
		{"array", "[Sample::class, 'process']", "function process() {}", false},
		{"named", "'Sample'", "function Sample() {}", true},
		{"object", "new Sample()", "function handle() {}", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "class Sample { function process() {} function handle() {} } "
			if tc.global {
				source += "function Sample() {} "
			}
			s, d := invocationClass(t, source+tc.expr+";")
			m := d.module
			root := m.tree.RootNode()
			expr := root.NamedChild(root.NamedChildCount() - 1).NamedChild(0)
			if phpText(m, expr) != tc.expr {
				t.Fatal(tc.expr)
			}
			if tc.want == "function Sample() {}" {
				d = nil
			}
			checkInvocation(t, s.functionOf(m, expr, 0), d, m, tc.want)
		})
	}
}

func TestInvocationRoutes(t *testing.T) {
	type route struct{ path, verb, attribute, file, method string }
	for _, tc := range []struct {
		name, source string
		want         []route
	}{
		{"unmarked", "class Sample { function handle() {} }", nil},
		{"missing", "#[Get('/one')] class Sample {}", nil},
		{"trait", "#[Get('/one')] class Sample { use First; function process() {} }",
			[]route{{"/one", "GET", "Get('/one')", "a.php", "function handle() {}"}}},
		{"private", "#[Post('/two')] class Sample { private function process() {} }",
			[]route{{"/two", "POST", "Post('/two')", "main.php", "private function process() {}"}}},
		{"marked", "#[Get('/top')] class Sample { function __invoke() {} #[Post('/a')] public function z() {} #[Get('/b')] public function a() {} }",
			[]route{{"/top/a", "POST", "Post('/a')", "main.php", "#[Post('/a')] public function z() {}"},
				{"/top/b", "GET", "Get('/b')", "main.php", "#[Get('/b')] public function a() {}"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, d := invocationClass(t, tc.source)
			reader := routeReader{set: s, module: d.module}
			got := reader.marked(d.node)
			if len(got) != len(tc.want) {
				t.Fatalf("got %d routes, want %d", len(got), len(tc.want))
			}
			for i, w := range tc.want {
				r := got[i]
				if r.module != d.module || phpText(r.module, r.at) != w.attribute || r.path != w.path || !slices.Equal(r.methods, []string{w.verb}) {
					t.Fatalf("route %d = %+v, want %+v", i, r, w)
				}
				checkInvocation(t, &r.handler, d, s.modules[w.file], w.method)
			}
		})
	}
}
