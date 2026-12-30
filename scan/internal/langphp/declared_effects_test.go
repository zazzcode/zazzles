package langphp

import (
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The ordinary and summary readers have different bounds for some names.
func TestPHPDeclaredEffectBounds(t *testing.T) {
	for _, tc := range []struct {
		name                             string
		min, max, summaryMin, summaryMax int
		twig                             bool
	}{
		{"array_shift", 1, 1, 0, 0, false},
		{"json_decode", 1, 4, 1, 4, false},
		{"base64_decode", 1, 2, 1, 1, false},
		{"base64_encode", 1, 1, 1, 1, false},
		{"addslashes", 1, 1, 1, 1, true},
		{"strrpos", 2, 3, 2, 3, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ok, min, max := phpWitnessBuiltin(tc.name)
			if ok != (tc.summaryMin > 0) || min != tc.summaryMin || max != tc.summaryMax {
				t.Errorf("summary %v accepts %d to %d arguments", ok, min, max)
			}
			f, call, _ := declaredBuiltinCall(t, tc.name)
			if got := f.textReader(call).textFunction(call); got != tc.twig {
				t.Errorf("Twig text %v", got)
			}
			for i := 0; i <= tc.max+1; i++ {
				positional := []string{"$a", "$b", "$a", "$b", "$a"}[:i]
				checkContentCall(t, tc.name+"("+strings.Join(positional, ",")+")", i, tc.min <= i && i <= tc.max)
			}
		})
	}
}

func TestPHPDeclaredEffectSpelling(t *testing.T) {
	for _, tc := range []struct {
		name           string
		ordinary, twig bool
	}{
		{"\\base64_decode", true, false},
		{"\\ADDSLASHES", false, true},
		{"BASE64_ENCODE", false, false},
		{"other\\json_decode", false, false},
		{"another_decode", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkContentCall(t, tc.name+"($a)", 1, tc.ordinary)
			f, call, _ := declaredBuiltinCall(t, tc.name)
			if got := f.textReader(call).textFunction(call); got != tc.twig {
				t.Errorf("Twig text %v", got)
			}
			if ok, _, _ := phpWitnessBuiltin(tc.name); ok {
				t.Error("unexpected bare helper")
			}
		})
	}
}

// Give each argument distinct source evidence, even for a repeated variable.
func checkContentCall(t *testing.T, expr string, count int, modeled bool) {
	t.Helper()
	s, m, _, target, _ := phpWitnessHarness(t, "function f($a,$b){return "+expr+";}")
	f := newPHPWitnessFlow(s, m)
	var call *sitter.Node
	phpWalk(target.fn, func(n *sitter.Node) {
		if n.Kind() == "function_call_expression" {
			call = n
		}
	})
	if call == nil {
		t.Fatalf("no call in %s", expr)
	}
	nodes := phpArgs(call)
	if len(nodes) != count {
		t.Fatalf("%s got %d arguments", expr, len(nodes))
	}
	var values []phpValue
	var all phpValue
	for _, node := range nodes {
		source := analysis.Dependency{Source: m.evidence("input_source", node)}
		v := phpValue{deps: []phpDep{{dep: source, protection: "raw"}}}
		values = append(values, v)
		all = phpCombine(all, v)
	}
	got := f.callValues(call, nodes, values, all)
	if len(got.deps) != count {
		t.Fatalf("%s got dependencies %+v", expr, got.deps)
	}
	for i, d := range got.deps {
		tr := d.dep.Transfers
		if d.protection != "unknown" || d.dep.Source.Span.StartByte != values[i].deps[0].dep.Source.Span.StartByte ||
			len(tr) != 1 || tr[0].Kind != "call_argument_dependency" || tr[0].Text != expr {
			t.Errorf("%s argument %d got %+v", expr, i, d)
		}
	}
	if modeled || count == 0 {
		if len(got.gaps) != 0 {
			t.Errorf("%s unexpected gaps %+v", expr, got.gaps)
		}
	} else if len(got.gaps) != 1 || got.gaps[0].Kind != "php_call_unresolved" {
		t.Errorf("%s expected the unresolved fallback, got %+v", expr, got.gaps)
	}
}

func BenchmarkPHPContentSummary(b *testing.B) {
	names := [...]string{"json_decode", "base64_decode", "base64_encode", "addslashes", "array_shift", "strrpos", "BASE64_DECODE", "other"}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		phpWitnessBuiltin(names[i%len(names)])
	}
}
