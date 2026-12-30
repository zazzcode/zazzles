package langphp

import (
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Each column comes from a different reader on the original branch.
func TestPHPDeclaredStringNames(t *testing.T) {
	for _, tc := range []struct {
		name                                     string
		ordinary, summary, text, plain, transfer bool
	}{
		{"strtoupper", true, true, true, false, false},
		{"strtolower", true, true, true, false, false},
		{"trim", true, true, true, true, true},
		{"ltrim", true, true, true, false, false},
		{"rtrim", true, true, true, false, false},
		{"ucfirst", true, true, true, false, false},
		{"ucwords", true, true, true, false, false},
		{"strrev", true, true, false, false, false},
		{"number_format", true, false, true, false, false},
		{"nl2br", true, true, true, false, false},
		{"stripslashes", true, true, false, true, true},
		{"strip_whitespace", true, false, false, false, false},
		{"\\trim", true, false, true, false, true},
		{"TRIM", false, false, true, false, true},
		{"other\\trim", false, false, false, false, false},
		{"trimmed", false, false, false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, call, value := declaredBuiltinCall(t, tc.name)
			if len(value.deps) != 1 || len(value.deps[0].dep.Transfers) != 1 {
				t.Fatalf("unexpected dependencies %+v", value.deps)
			}
			d := value.deps[0]
			kind, protection := "call_argument_dependency", "unknown"
			if tc.ordinary {
				kind, protection = "string_transform", "raw"
			}
			if tr := d.dep.Transfers[0]; tr.Kind != kind || tr.Text != tc.name+"($a)" || d.protection != protection {
				t.Errorf("call result %+v", d)
			}
			bound := 0
			if tc.summary {
				bound = 1
			}
			if ok, min, max := phpWitnessBuiltin(tc.name); ok != tc.summary || min != bound || max != bound {
				t.Errorf("summary %v with %d to %d arguments", ok, min, max)
			}
			if got := f.textReader(call).textFunction(call); got != tc.text {
				t.Errorf("text function %v", got)
			}
			if got := phpPlainCalls[tc.name]; got != tc.plain {
				t.Errorf("plain function %v", got)
			}
			gap := analysis.Gap{At: f.module.evidence("call", call).Span}
			if e, got := f.phpDeserializationTransfer(gap); got != tc.transfer || got && e.Kind != "content_preserving_transfer" {
				t.Errorf("transfer %v with evidence %+v", got, e)
			}
		})
	}
}

func TestPHPDeclaredStringArguments(t *testing.T) {
	for _, tc := range []struct {
		expr, local string
		count       int
	}{
		{"trim()", "", 0},
		{"trim($a,$b)", "", 2},
		{"trim($a)", "function trim($x){return 'local';}", 0},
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
				if d.protection != []string{"raw", "unknown"}[i] || d.dep.Source.Span != args[i].deps[0].dep.Source.Span ||
					len(tr) != 1 || tr[0].Kind != "string_transform" || tr[0].Text != tc.expr {
					t.Errorf("argument %d got %+v", i, d)
				}
			}
		})
	}
}

func BenchmarkPHPStringNames(b *testing.B) {
	names := [...]string{"strtoupper", "strtolower", "trim", "ltrim", "rtrim", "ucfirst", "ucwords", "strrev", "number_format", "nl2br", "stripslashes", "strip_whitespace", "TRIM", "trimmed"}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		phpWitnessBuiltin(names[i%len(names)])
	}
}
