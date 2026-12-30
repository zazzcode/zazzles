package langphp

import (
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// Keep the original spelling and membership of each list independent of the rows.
func TestPHPDeclaredMySQLiNames(t *testing.T) {
	for _, tc := range []struct {
		name                             string
		selected, family, summary, plain bool
	}{
		{"mysqli_connect", false, false, false, false},
		{"mysqli_query", true, true, true, false},
		{"mysqli_real_query", true, true, true, false},
		{"mysqli_multi_query", true, true, true, false},
		{"mysqli_prepare", true, true, true, false},
		{"mysqli_real_escape_string", false, false, true, true},
		{"mysqli_fetch_assoc", false, false, false, false},
		{"mysqli_fetch_array", false, false, false, false},
		{"mysqli_fetch_row", false, false, false, false},
		{"mysqli_fetch_object", false, false, false, false},
		{"MYSQLI_QUERY", false, false, false, false},
		{"\\mysqli_prepare", false, false, false, false},
		{"other\\mysqli_query", false, false, false, false},
		{"mysqli_queries", false, false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := phpDangerousNames[tc.name]; got != tc.selected {
				t.Errorf("selection %v", got)
			}
			family := ""
			if tc.family {
				family = "sql"
			}
			if got := phpWitnessSinkFamily(tc.name); got != family {
				t.Errorf("summary family %q", got)
			}
			count := 0
			if tc.summary {
				count = 2
			}
			if ok, min, max := phpWitnessBuiltin(tc.name); ok != tc.summary || min != count || max != count {
				t.Errorf("summary %v, bounds %d to %d", ok, min, max)
			}
			if got := phpPlainCalls[tc.name]; got != tc.plain {
				t.Errorf("plain call %v", got)
			}
		})
	}
	// The shorter method names remain in the startup list.
	for _, name := range []string{"query", "real_query", "multi_query", "prepare"} {
		if !phpDangerousNames[name] {
			t.Errorf("missing %q", name)
		}
	}
}

func TestPHPDeclaredMySQLiArguments(t *testing.T) {
	for _, tc := range []struct {
		expr   string
		second bool
	}{
		{"mysqli_query($a,$b)", true},
		{"mysqli_real_query($a,$b)", true},
		{"mysqli_prepare($a,$b)", true},
		{"MYSQLI_QUERY($a,$b)", true},
		{"mysqli_query($a)", false},
		{"mysqli_multi_query($a,$b)", false},
		{"mysqli_real_escape_string($a,$b)", false},
		{"other\\mysqli_query($a,$b)", false},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			_, m, _, target, _ := phpWitnessHarness(t, "function f($a,$b){return "+tc.expr+";}")
			var call *sitter.Node
			phpWalk(target.fn, func(n *sitter.Node) {
				if n.Kind() == "function_call_expression" {
					call = n
				}
			})
			if call == nil {
				t.Fatal("missing fixture call")
			}
			got := plainSQLCall(m, call)
			if !tc.second {
				if got != nil {
					t.Errorf("unexpected argument %q", phpText(m, got))
				}
			} else if got == nil || got.Id() != phpArgs(call)[1].Id() {
				t.Error("wanted the second argument")
			}
		})
	}
}

func BenchmarkPHPMySQLiNames(b *testing.B) {
	names := [...]string{"mysqli_connect", "mysqli_query", "mysqli_real_query", "mysqli_multi_query", "mysqli_prepare",
		"mysqli_real_escape_string", "mysqli_fetch_assoc", "mysqli_fetch_array", "mysqli_fetch_row", "mysqli_fetch_object", "MYSQLI_QUERY", "mysqli_queries"}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		name := names[i%len(names)]
		_ = phpDangerousNames[name]
		phpWitnessSinkFamily(name)
		phpWitnessBuiltin(name)
	}
}
