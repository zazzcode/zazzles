package langphp

import (
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// Pin the bare names independently of the table and the startup indexes.
func TestPHPDeclaredStringCallNames(t *testing.T) {
	for _, tc := range []struct {
		name           string
		ordinary, text bool
	}{
		{"preg_replace", true, false},
		{"stristr", true, false},
		{"stripos", true, false},
		{"strpos", true, false},
		{"strstr", true, false},
		{"substr", true, true},
		{"\\substr", true, true},
		{"SUBSTR", false, true},
		{"other\\substr", false, false},
		{"substring", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, call, v := declaredBuiltinCall(t, tc.name)
			if len(v.deps) != 1 || v.deps[0].protection != "unknown" || len(v.deps[0].dep.Transfers) != 1 {
				t.Fatalf("dependencies %+v", v.deps)
			}
			kind := "call_argument_dependency"
			if tc.ordinary {
				kind = "string_transform"
			}
			if e := v.deps[0].dep.Transfers[0]; e.Kind != kind || e.Text != tc.name+"($a)" {
				t.Errorf("transfer %+v", e)
			}
			if got := f.textReader(call).textFunction(call); got != tc.text {
				t.Errorf("text function %v", got)
			}
			if ok, min, max := phpWitnessBuiltin(tc.name); ok || min != 0 || max != 0 {
				t.Errorf("unexpected summary %v, bounds %d to %d", ok, min, max)
			}
		})
	}
}

func TestPHPDeclaredStringCallArguments(t *testing.T) {
	for _, tc := range []struct {
		expr, local string
		count       int
	}{
		{"substr()", "", 0},
		{"substr($a,$b)", "", 2},
		{"strstr($a)", "function strstr($x){return 'local';}", 0},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			s, m, _, target, args := phpWitnessHarness(t, tc.local+"function f($a,$b){return "+tc.expr+";}")
			var call *sitter.Node
			phpWalk(target.fn, func(n *sitter.Node) {
				if n.Kind() == "function_call_expression" {
					call = n
				}
			})
			if call == nil {
				t.Fatal("missing call")
			}
			nodes := phpArgs(call)
			var all phpValue
			for _, v := range args[:len(nodes)] {
				all = phpCombine(all, v)
			}
			got := newPHPWitnessFlow(s, m).callValues(call, nodes, args[:len(nodes)], all)
			if len(got.deps) != tc.count || len(got.gaps) != 0 {
				t.Fatalf("dependencies %+v, gaps %+v", got.deps, got.gaps)
			}
			for i, d := range got.deps {
				tr := d.dep.Transfers
				if d.protection != "unknown" || d.dep.Source.Span != args[i].deps[0].dep.Source.Span ||
					len(tr) != 1 || tr[0].Kind != "string_transform" || tr[0].Text != tc.expr {
					t.Errorf("argument %d got %+v", i, d)
				}
			}
		})
	}
}

func BenchmarkPHPStringCallText(b *testing.B) {
	names := [...]string{"preg_replace", "stristr", "stripos", "strpos", "strstr", "substr", "SUBSTR", "substring"}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		_ = phpTextFunctions[names[i%len(names)]]
	}
}
