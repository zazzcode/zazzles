package langphp

import (
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The key reader accepts a third argument and folds the function name.
// Check it separately from the two-argument rule in branchProtection.
func TestPHPDeclaredKeyMembership(t *testing.T) {
	for _, tc := range []struct {
		test string
		want bool
	}{
		{"in_array($key, ['title', 'date'])", true},
		{"in_array($key, ['title', 'date'], true)", true},
		{"\\IN_ARRAY($key, ['title'], true)", true},
		{"in_array($key, $keys, true)", false},
		{"other_in_array($key, ['title'])", false},
	} {
		t.Run(tc.test, func(t *testing.T) {
			src := "function f($key,$keys){if (" + tc.test + ") { $record->$key = 'value'; }}"
			s, m, _, target, _ := phpWitnessHarness(t, src)
			var write *sitter.Node
			phpWalk(target.fn, func(n *sitter.Node) {
				if n.Kind() == "assignment_expression" {
					write = n
				}
			})
			if write == nil {
				t.Fatal("missing property write")
			}
			got := newPHPWitnessFlow(s, m).keyConditionGuards(write)
			if !tc.want {
				if len(got) != 0 {
					t.Errorf("unexpected key guards %+v", got)
				}
				return
			}
			if len(got) != 1 || got[0].Kind != analysis.KeyAllowList || got[0].Text != tc.test {
				t.Errorf("want a key allow list at %q, got %+v", tc.test, got)
			}
		})
	}
}
