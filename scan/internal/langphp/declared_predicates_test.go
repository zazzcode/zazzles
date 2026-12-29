package langphp

import (
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Use the original reader as the reference. The consumer sets differ even
// though all six calls return the same kind of value.
func TestPHPDeclaredPredicates(t *testing.T) {
	for _, tc := range []struct {
		name                string
		log, presence, twig bool
	}{
		{"is_uploaded_file", false, false, false},
		{"is_file", false, false, false},
		{"file_exists", false, false, false},
		{"is_dir", false, false, false},
		{"array_key_exists", true, true, false},
		{"in_array", true, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, call, value := declaredBuiltinCall(t, tc.name)
			if len(value.deps) != 1 || value.deps[0].protection != "non_content" {
				t.Fatalf("unexpected predicate result %+v", value)
			}
			if got := value.deps[0].dep.Transfers; len(got) != 1 || got[0].Kind != "non_content" {
				t.Errorf("unexpected transfers %+v", got)
			}
			if yes, no := f.branchProtection(call); len(yes) != 0 || len(no) != 0 {
				t.Errorf("unexpected unary guards %v / %v", yes, no)
			}
			if ok, _, _ := phpWitnessBuiltin(tc.name); ok {
				t.Error("unexpected helper summary")
			}
			if got := f.visiblyHarmless(call, parse.ConfigurationPaths{}); got != tc.log {
				t.Errorf("log classification %v, want %v", got, tc.log)
			}
			if got := phpPresenceOnly(f.module, call); got != tc.presence {
				t.Errorf("presence only %v, want %v", got, tc.presence)
			}
			if got := f.textReader(call).textFunction(call); got != tc.twig {
				t.Errorf("Twig text classification %v, want %v", got, tc.twig)
			}
		})
	}
}

func TestPHPDeclaredMembership(t *testing.T) {
	for _, tc := range []struct {
		expr, guard string
		literal     bool
	}{
		{"in_array($a, ['a','b'])", "component", true},
		{"in_array ($a, ['a','b'], true)", "", true},
		{"IN_ARRAY($a, ['a','b'])", "", false},
		{"\\in_array($a, ['a','b'])", "", true},
		{"other_in_array($a, ['a','b'])", "", false},
		{"array_key_exists($a, ['a','b'])", "", false},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			s, m, _, target, _ := phpWitnessHarness(t, "function f($a,$b){return "+tc.expr+";}")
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
			yes, no := f.branchProtection(call)
			if yes[phpVarName(m, phpArgs(call)[0])] != tc.guard || len(no) != 0 {
				t.Errorf("guards %v / %v, want %q on the true branch", yes, no, tc.guard)
			}
			if got := phpLiteralTest.MatchString(tc.expr); got != tc.literal {
				t.Errorf("literal test %v, want %v", got, tc.literal)
			}
		})
	}
}
