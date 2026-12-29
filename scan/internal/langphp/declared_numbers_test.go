package langphp

import (
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Pin the original subsets independently of the tables and the combined index.
func TestPHPDeclaredNumbers(t *testing.T) {
	for _, tc := range []struct {
		name                              string
		conversion, witness, plain, count bool
	}{
		{"intval", true, true, true, false},
		{"floatval", true, true, false, false},
		{"doubleval", true, true, false, false},
		{"count", false, false, false, true},
		{"sizeof", false, false, false, false},
		{"strlen", false, true, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, call, v := declaredBuiltinCall(t, tc.name)
			if len(v.deps) != 1 {
				t.Fatalf("dependencies %v", v.deps)
			}
			d := v.deps[0]
			protection, transfer, class := "non_content", "non_content", ""
			if tc.conversion {
				protection, transfer, class = "numeric", "numeric_conversion", analysis.CommandValueNumber
			}
			if d.protection != protection || d.numeric != class || len(d.dep.Transfers) != 1 || d.dep.Transfers[0].Kind != transfer {
				t.Errorf("want %q, %q, %q, got %+v", protection, class, transfer, d)
			}
			if tc.conversion && d.numericAt.Kind != transfer {
				t.Errorf("conversion evidence %v", d.numericAt)
			}
			ok, min, max := phpWitnessBuiltin(tc.name)
			wantArgs := 0
			if tc.witness {
				wantArgs = 1
			}
			if ok != tc.witness || min != wantArgs || max != wantArgs || phpWitnessSinkFamily(tc.name) != "" {
				t.Errorf("summary %v, arguments %d..%d", ok, min, max)
			}
			if got := f.visiblyHarmless(call, parse.ConfigurationPaths{}); got != !tc.conversion {
				t.Errorf("logging classification %v", got)
			}
			kind, operand, ok := f.operandValue(call, "")
			if phpPlainCalls[tc.name] != tc.plain || ok != tc.plain || ok && (kind != "number" || operand != call) {
				t.Errorf("plain %v, operand %q, matched %v", phpPlainCalls[tc.name], kind, ok)
			}
			if positive, ok := resultTest(f.module, call, "$a"); positive != tc.count || ok != tc.count {
				t.Errorf("count test %v, matched %v", positive, ok)
			}
			if yes, no := f.branchProtection(call); len(yes) != 0 || len(no) != 0 {
				t.Errorf("unexpected guards %v / %v", yes, no)
			}
		})
	}
}

func TestPHPDeclaredNumberArguments(t *testing.T) {
	for _, tc := range []struct {
		expr, local, protection string
		deps                    int
		countTest, log          bool
	}{
		{"intval($a,$b)", "", "numeric", 1, false, false},
		{"count($a,$b)", "", "non_content", 2, false, true},
		{"intval()", "", "", 0, false, false},
		{"strlen()", "", "", 0, false, true},
		{"\\intval($a)", "", "numeric", 1, false, false},
		{"\\count($a)", "", "non_content", 1, false, true},
		{"intval($a)", "function intval($x){return $x;}", "raw", 1, false, false},
		{"count($a)", "function count($x){return $x;}", "non_content", 1, true, false},
	} {
		t.Run(tc.expr+tc.local, func(t *testing.T) {
			s, m, _, target, args := phpWitnessHarness(t, tc.local+"function f($a,$b){return "+tc.expr+";}")
			f := newPHPWitnessFlow(s, m)
			var call *sitter.Node
			phpWalk(target.fn, func(n *sitter.Node) {
				if n.Kind() == "function_call_expression" {
					call = n
				}
			})
			if call == nil {
				t.Fatal("missing fixture call")
			}
			nodes := phpArgs(call)
			var all phpValue
			for _, v := range args[:len(nodes)] {
				all = phpCombine(all, v)
			}
			got := f.callValues(call, nodes, args[:len(nodes)], all)
			if len(got.deps) != tc.deps {
				t.Fatalf("dependencies %+v", got.deps)
			}
			for i, d := range got.deps {
				if d.protection != tc.protection || d.dep.Source.Span.StartByte != args[i].deps[0].dep.Source.Span.StartByte {
					t.Errorf("argument %d, got %+v", i, d)
				}
			}
			if _, _, ok := f.operandValue(call, ""); ok {
				t.Error("unexpected unary native operand")
			}
			if _, ok := resultTest(m, call, "$a"); ok != tc.countTest {
				t.Errorf("count result %v", ok)
			}
			if got := f.visiblyHarmless(call, parse.ConfigurationPaths{}); got != tc.log {
				t.Errorf("logging classification %v", got)
			}
		})
	}
}

func TestPHPDeclaredNumberCase(t *testing.T) {
	for _, name := range []string{"INTVAL", "COUNT", "STRLEN", "some_count"} {
		f, call, v := declaredBuiltinCall(t, name)
		if len(v.deps) != 1 || v.deps[0].numeric != "" || v.deps[0].protection == "non_content" {
			t.Errorf("%s received a builtin result %+v", name, v)
		}
		if ok, _, _ := phpWitnessBuiltin(name); ok {
			t.Errorf("unexpected helper %s", name)
		}
		if got := f.visiblyHarmless(call, parse.ConfigurationPaths{}); got != (name == "COUNT" || name == "STRLEN") {
			t.Errorf("%s logging %v", name, got)
		}
		if _, ok := resultTest(f.module, call, "$a"); ok != (name == "COUNT") {
			t.Errorf("%s count result %v", name, ok)
		}
		if _, _, ok := f.operandValue(call, ""); ok {
			t.Errorf("unexpected plain operand %s", name)
		}
	}
}

func TestPHPDeclaredNumberTwig(t *testing.T) {
	for _, tc := range []struct {
		name string
		want bool
	}{
		{"intval", true}, {"floatval", false}, {"doubleval", false},
		{"count", true}, {"sizeof", false}, {"strlen", true},
		{"\\STRLEN", true}, {"mb_strlen", true}, {"other_count", false},
	} {
		f, call, _ := declaredBuiltinCall(t, tc.name)
		if got := f.textReader(call).textFunction(call); got != tc.want {
			t.Errorf("%s in Twig text set %v, want %v", tc.name, got, tc.want)
		}
	}
}
