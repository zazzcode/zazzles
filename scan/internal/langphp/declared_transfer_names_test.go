package langphp

import (
	"slices"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// Locate the written expression independently of the reader's span lookup.
func transferExpression(t testing.TB, m *phpModule, text string) *sitter.Node {
	t.Helper()
	var found *sitter.Node
	phpWalk(m.tree.RootNode(), func(n *sitter.Node) {
		if phpText(m, n) == text {
			found = n
		}
	})
	if found == nil {
		t.Fatalf("missing %q in %s", text, m.file)
	}
	return found
}

// TestPHPTransferNames pins each spelling and its evidence independently of the table.
func TestPHPTransferNames(t *testing.T) {
	for _, tc := range []struct {
		name, before, expression, other string
		hit, binds                      bool
	}{
		{"base64_decode", "", "base64_decode($v)", "", true, true},
		{"urldecode", "", "urldecode($v)", "", true, true},
		{"rawurldecode", "", "rawurldecode($v)", "", true, true},
		{"hex2bin", "", "hex2bin($v)", "", true, true},
		{"gzuncompress", "", "gzuncompress($v)", "", true, true},
		{"gzinflate", "", "gzinflate($v)", "", true, true},
		{"gzdecode", "", "gzdecode($v)", "", true, true},
		{"stripslashes", "", "stripslashes($v)", "", true, true},
		{"trim", "", "trim($v)", "", true, true},
		{"case", "", "GzDeCoDe($v)", "", true, true},
		{"rooted", "namespace N; function trim() {}", "\\TrIm($v)", "", true, false},
		{"empty", "", "urldecode()", "", true, true},
		{"multiple", "", "trim($v, $w)", "", true, true},
		{"named", "", "hex2bin(value: $v)", "", true, true},
		{"spread", "", "gzinflate(...$v)", "", true, true},
		{"namespace", "namespace N;", "trim($v)", "", true, true},
		{"qualified", "", "N\\trim($v)", "", false, false},
		{"local", "namespace N; function TRIM() {}", "trim($v)", "", false, true},
		{"import", "namespace N; use function A\\f as Trim;", "trim($v)", "", false, true},
		{"otherFile", "namespace N;", "trim($v)", "namespace N; function trim() {}", false, true},
		{"miss", "", "trimmed($v)", "", false, false},
		{"neighbor", "", "ltrim($v)", "", false, false},
		{"member", "", "$x->trim($v)", "", false, false},
		{"static", "", "X::trim($v)", "", false, false},
		{"dynamic", "", "$trim($v)", "", false, false},
		{"cast", "", "(string) $v", "", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"main.php": "<?php " + tc.before + "\n" + tc.expression + ";"}
			if tc.other != "" {
				files["other.php"] = "<?php " + tc.other
			}
			s, err := newPHPSet(phpFixture(t, files))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(s.close)
			m := s.modules["main.php"]
			n := transferExpression(t, m, tc.expression)
			gap := analysis.Gap{At: m.evidence("call", n).Span}
			flow := &phpFlow{set: s}
			var want analysis.Evidence
			if tc.hit {
				want = m.evidence("content_preserving_transfer", n)
			}
			got, ok := flow.phpDeserializationTransfer(gap)
			if ok != tc.hit || got != want {
				t.Errorf("got %+v, %t, want %+v, %t", got, ok, want, tc.hit)
			}
			if bound := s.functions != nil; bound != tc.binds {
				t.Errorf("built function bindings = %t, want %t", bound, tc.binds)
			}
		})
	}
}

// TestPHPTransferAvailability guards against building bindings for unavailable calls or misses.
func TestPHPTransferAvailability(t *testing.T) {
	s, m, _, _, _ := phpWitnessHarness(t, "function f($a,$b) { return trim($a); }")
	call := transferExpression(t, m, "trim($a)")
	span := m.evidence("call", call).Span
	missing, partial := span, span
	missing.File = "absent.php"
	partial.EndByte--
	for _, tc := range []struct {
		name string
		at   analysis.Span
	}{
		{"module", missing},
		{"partial", partial},
		{"callee", m.evidence("name", phpCallee(call)).Span},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &phpFlow{set: s, module: m}
			got, ok := f.phpDeserializationTransfer(analysis.Gap{At: tc.at})
			if ok || got != (analysis.Evidence{}) || s.functions != nil {
				t.Fatalf("unexpected transfer %+v, hit %t, bindings %+v", got, ok, s.functions)
			}
		})
	}
}

// TestPHPTransferOrder uses out-of-order gaps to catch reordered evidence or lost coverage.
func TestPHPTransferOrder(t *testing.T) {
	const operand = "trim($a) . other($a) . GzDecode($b)"
	const call = "unserialize(" + operand + ")"
	s, m, outside, _, _ := phpWitnessHarness(t, "function f($a,$b) { return "+call+"; }")
	f := newPHPWitnessFlow(s, m)
	node := transferExpression(t, m, call)
	arg := transferExpression(t, m, operand)
	v := phpValue{deps: []phpDep{{dep: analysis.Dependency{Source: m.evidence("input_source", arg)}}}}
	// Visit in a different order from the source. The middle miss touches the dependency.
	for _, text := range []string{"GzDecode($b)", "other($a)", "trim($a)"} {
		n := transferExpression(t, m, text)
		v.gaps = append(v.gaps, analysis.Gap{Kind: "php_call_unresolved", At: m.evidence("call", n).Span})
	}
	// The outside call is also a miss but does not touch this dependency.
	v.gaps = append(v.gaps, analysis.Gap{Kind: "php_call_unresolved", At: m.evidence("call", outside).Span})
	f.recordDeserialization(node, phpCallee(node), arg, nil, v, analysis.DeserializationFacts{ContractID: analysispacks.PHPUnserialize}, false)
	if len(f.report.Uses) != 1 || f.report.Uses[0].Completeness == nil {
		t.Fatalf("unexpected uses %+v", f.report.Uses)
	}
	c := f.report.Uses[0].Completeness
	want := []analysis.Evidence{
		m.evidence("content_preserving_transfer", transferExpression(t, m, "GzDecode($b)")),
		m.evidence("content_preserving_transfer", transferExpression(t, m, "trim($a)")),
	}
	if !slices.Equal(c.Evidence["transformation"], want) ||
		!slices.Equal(c.Coverage, []analysis.Gap{v.gaps[0], v.gaps[2]}) ||
		!slices.Equal(c.Blockers, v.gaps[1:2]) {
		t.Fatalf("transfers %+v, coverage %+v, blockers %+v", c.Evidence["transformation"], c.Coverage, c.Blockers)
	}
}
