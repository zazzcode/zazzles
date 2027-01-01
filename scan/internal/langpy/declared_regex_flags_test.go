package langpy

import (
	"reflect"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

const regexFlagPrefix = "import re\nimport re as rx\nfrom re import search as find\nimport other\ndef f(x):\n    return "

func regexFlagCall(t testing.TB, expr string) (*pythonFlow, *sitter.Node) {
	t.Helper()
	s := pythonHTTPVerbSet(t, regexFlagPrefix+expr+"\n")
	m := s.modules["app.py"]
	return pythonWitnessTestFlow(s, m, new(int)), finalNameCalls(t, m.funcs["f"], 1)[0]
}

func checkRegexFlags(t *testing.T, v pythonValue, expr, flags string) {
	t.Helper()
	r := v.regex
	if r == nil {
		t.Fatalf("expected match with flags %q", flags)
	}
	if r.flags != flags || r.pattern != "a" || r.text != "r'a'" {
		t.Fatalf("pattern %q from %q, flags %q, want %q", r.pattern, r.text, r.flags, flags)
	}
	want := analysis.Span{File: "app.py", StartLine: 6, EndLine: 6, StartByte: len(regexFlagPrefix), EndByte: len(regexFlagPrefix) + len(expr)}
	if r.call.Kind != "regex_match" || r.call.Text != expr || r.call.Span != want {
		t.Fatalf("got %+v, want %q at %+v", r.call, expr, want)
	}
}

func TestPythonRegexFlags(t *testing.T) {
	for _, tc := range []struct {
		name, expr, flags string
		match             bool
	}{
		{"none", "re.search(r'a', x)", "", true},
		{"I", "re.match(r'a', x, re.I)", "i", true},
		{"IGNORECASE", "re.match(r'a', x, re.IGNORECASE)", "i", true},
		{"X", "re.search(r'a', x, re.X)", "x", true},
		{"VERBOSE", "re.search(r'a', x, re.VERBOSE)", "x", true},
		{"A", "re.fullmatch(r'a', x, re.A)", "a", true},
		{"ASCII", "re.fullmatch(r'a', x, re.ASCII)", "a", true},
		{"S", "re.match(r'a', x, re.S)", "s", true},
		{"DOTALL", "re.match(r'a', x, re.DOTALL)", "s", true},
		{"M", "re.search(r'a', x, re.M)", "m", true},
		{"MULTILINE", "re.search(r'a', x, re.MULTILINE)", "m", true},
		{"order", "re.match(r'a', x, re.M| re.I |re.IGNORECASE\t| re.M)", "miim", true},
		{"reverse", "re.match(r'a', x, re.S | re.X | re.A | re.I)", "sxai", true},
		{"callee", "find(r'a', x, re.I)", "i", true},
		{"module", "rx.search(r'a', x, re.I)", "i", true},
		{"keyword", "re.match(r'a', x, flags=re.I)", "", true},
		{"otherKeyword", "re.match(r'a', x, mode=re.X)", "", true},
		{"both", "re.match(r'a', x, re.S, flags=re.I)", "s", true},
		{"alias", "rx.match(r'a', x, rx.I)", "", false},
		{"bare", "re.match(r'a', x, I)", "", false},
		{"case", "re.match(r'a', x, re.i)", "", false},
		{"prefix", "re.match(r'a', x, re.IGNORE)", "", false},
		{"suffix", "re.match(r'a', x, re.I2)", "", false},
		{"wrapped", "re.match(r'a', x, (re.I))", "", false},
		{"inside", "re.match(r'a', x, re . I)", "", false},
		{"first", "re.match(r'a', x, other.I | re.I)", "", false},
		{"middle", "re.match(r'a', x, re.I | other.I | re.S)", "", false},
		{"last", "re.match(r'a', x, re.I | other.I)", "", false},
		{"wrongCall", "other.match(r'a', x, re.I)", "", false},
		{"short", "re.match(r'a')", "", false},
		{"long", "re.match(r'a', x, re.I, re.M)", "", false},
		{"dynamic", "re.match(pattern, x, re.I)", "", false},
		{"unread", "re.match(f'a', x, re.I)", "", false},
		{"namedSubject", "re.match(r'a', string=x, flags=re.I)", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, call := regexFlagCall(t, tc.expr)
			v := f.call(call)
			if (v.regex != nil) != tc.match {
				t.Fatalf("got match %v, want %v", v.regex, tc.match)
			}
			if tc.match {
				checkRegexFlags(t, v, tc.expr, tc.flags)
			}
		})
	}
}

// The caller separates keywords. Supply every node directly here to exercise
// the helper's own keyword checks without changing what the caller passes.
func TestPythonRegexFlagArguments(t *testing.T) {
	for _, tc := range []struct {
		name, args, flags string
		match             bool
	}{
		{"positional", "x, re.X | re.X", "xx", true},
		{"flags", "x, flags=re.VERBOSE | re.I", "xi", true},
		{"other", "x, flag=re.I", "", false},
		{"miss", "x, flags=re.I | rx.S", "", false},
		{"subject", "string=x, flags=re.M", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			expr := "re.search(r'a', " + tc.args + ")"
			f, call := regexFlagCall(t, expr)
			args := call.ChildByFieldName("arguments")
			nodes := []*sitter.Node{args.NamedChild(0), args.NamedChild(1), args.NamedChild(2)}
			subject := pythonValue{literal: "old", constant: true, fields: map[string]pythonValue{"key": {}}, finite: &pythonFiniteValue{}, deps: []pythonDep{{key: "subject"}}}
			v, ok := f.regexMatch(call, "re.search", nodes, []pythonValue{{}, subject, {}})
			if ok != tc.match {
				t.Fatalf("match %t, want %t", ok, tc.match)
			}
			if !ok {
				if !reflect.DeepEqual(v, pythonValue{}) {
					t.Fatalf("partial result on a miss: %+v", v)
				}
				return
			}
			checkRegexFlags(t, v, expr, tc.flags)
			if v.literal != "" || v.constant || v.fields != nil || v.finite != nil {
				t.Fatal("kept subject facts on the match")
			}
			if len(v.deps) != 1 || v.deps[0].key != "subject" || !reflect.DeepEqual(v.deps[0].dep.Transfers, []analysis.Evidence{v.regex.call}) {
				t.Fatalf("wrong subject transfer: %+v", v.deps)
			}
		})
	}
}
