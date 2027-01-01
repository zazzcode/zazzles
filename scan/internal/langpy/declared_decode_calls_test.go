package langpy

import (
	"maps"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// Keep this list independent of both the registered rows and the live index.
const decoderMembers = "unquote unquote_plus unquote_to_bytes parse_qs parse_qsl"

func decoderCall(t testing.TB, imports, expr string) (*pythonFlow, *sitter.Node) {
	t.Helper()
	s := pythonHTTPVerbSet(t, imports+"\ndef f(part, extra):\n    return "+expr+"\n")
	m := s.modules["app.py"]
	call := finalNameCalls(t, m.funcs["f"], 1)[0]
	return pythonWitnessTestFlow(s, m, new(int)), call
}

func TestPythonDecodeIndex(t *testing.T) {
	want := map[string]bool{}
	for _, member := range strings.Fields(decoderMembers) {
		want["urllib.parse."+member] = true
	}
	if len(want) != 5 || !maps.Equal(pyDecodeCalls, want) {
		t.Fatalf("decoder index %v, want %v", pyDecodeCalls, want)
	}
}

func TestPythonDecodeArguments(t *testing.T) {
	for _, member := range strings.Fields(decoderMembers) {
		t.Run(member, func(t *testing.T) {
			// The transfer uses all arguments, independent of the library's signature.
			f, call := decoderCall(t, "import urllib.parse as u", "u."+member+"(part, key=extra)")
			before := []string{"", "raw", "unknown", "encoded"}
			for i, protection := range before {
				name := "part"
				if i >= 2 {
					name = "extra"
				}
				v := f.env[name]
				v.deps = append(v.deps, pythonDep{key: name, protection: protection})
				f.env[name] = v
			}
			got := f.eval(call)
			if len(got.deps) != 4 || len(got.gaps) != 0 {
				t.Fatalf("got %d dependencies, gaps %v", len(got.deps), got.gaps)
			}
			for i, want := range []string{"", "raw", "unknown", "unknown"} {
				name := []string{"part", "part", "extra", "extra"}[i]
				dep := got.deps[i]
				steps := dep.dep.Transfers
				if dep.key != name || dep.protection != want || len(steps) != 2 ||
					steps[0].Kind != "value_reference" || steps[0].Text != name ||
					steps[1].Kind != "call_argument_dependency" || steps[1].Text != pyText(f.module, call) {
					t.Errorf("dependency %d got %+v, want %s with protection %q and the reference then call", i, dep, name, want)
				}
				if src := f.env[name].deps[i%2]; src.protection != before[i] || len(src.dep.Transfers) != 0 {
					t.Errorf("source %s changed at %d", name, i)
				}
			}
		})
	}
}

func TestPythonDecodeBinding(t *testing.T) {
	for _, tc := range []struct {
		name, imports, expr string
		hit                 bool
	}{
		{"import", "from urllib.parse import unquote as read", "read(part)", true},
		{"missing", "", "urllib.parse.unquote(part)", false},
		{"case", "import urllib.parse", "urllib.parse.Unquote(part)", false},
		{"near", "import urllib.parse", "urllib.parse.parse_qslx(part)", false},
		{"member", "import urllib.parse", "urllib.parse.quote(part)", false},
		{"other", "from kit import parse_qs", "parse_qs(part)", false},
		{"local", "def unquote(x): return x", "unquote(part)", false},
		{"shadow", "from urllib.parse import unquote as part", "part(extra)", false},
		{"empty", "import urllib.parse", "urllib.parse.parse_qsl()", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, call := decoderCall(t, tc.imports, tc.expr)
			f.env["part"] = pythonValue{deps: []pythonDep{{protection: "raw"}}}
			if _, ok := f.decodeCall(call); ok != tc.hit {
				t.Errorf("decode %s got %v, want %v", tc.expr, ok, tc.hit)
			}
			if _, ok := f.decodeCall(call.ChildByFieldName("function")); ok {
				t.Error("accepted node with no function field")
			}
		})
	}
}

// The first probe sees parentheses. Only the second walk takes the name out
// for the independent comparison in call. A direct hit would bypass it.
func TestPythonDecodeFallback(t *testing.T) {
	for _, member := range strings.Fields(decoderMembers) {
		t.Run(member, func(t *testing.T) {
			f, call := decoderCall(t, "from urllib.parse import "+member+" as read", "(read)(part)")
			f.route.second = true
			f.env["part"] = pythonValue{deps: []pythonDep{{protection: "raw"}}}
			if _, ok := f.decodeCall(call); ok {
				t.Fatal("raw decoder accepted parenthesized name")
			}
			got := f.eval(call)
			want := "unknown"
			if member == "parse_qs" {
				want = "raw"
			}
			if len(got.deps) != 1 || got.deps[0].protection != want || len(got.gaps) != 1 || got.gaps[0].Kind != "python_call_unresolved" {
				t.Errorf("got dependencies %v gaps %v, want %s and unresolved call", got.deps, got.gaps, want)
			}
		})
	}
}
