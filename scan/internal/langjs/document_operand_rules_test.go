package langjs

import (
	"slices"
	"strings"
	"testing"
)

// Owner rule, 2026-12-15: an observation is (a) what the cited lines contain,
// (b) where a value comes from, when the scanner traced every step and lists
// them, (c) a rule that is true in every program, from the fixed list
// operandRules, or (d) what the statement does not cover. No sentence says
// what this program does as a result. consequenceWords are checked on every
// record operandRecord builds, after the rules of (c) are taken out.
var consequenceWords = []string{
	"stops the request", "still holds", "holds a", "only if", "so when", "unless",
	"can hold", "returns any", "is read as", "matches",
}

func init() {
	operandFactChecks = append(operandFactChecks, checkNoConsequence)
}

func checkNoConsequence(t *testing.T, facts []string) {
	t.Helper()
	for _, f := range facts {
		rest := f
		for _, r := range operandRules {
			rest = strings.ReplaceAll(rest, r, "")
		}
		for _, w := range consequenceWords {
			if strings.Contains(rest, w) {
				t.Errorf("an observation states a consequence outside the fixed rules (%q): %s", w, f)
			}
		}
	}
}

// TestOperandRulesPinned pins the rules of (c): a change to this list is a
// change to what the model is told about every program.
func TestOperandRulesPinned(t *testing.T) {
	want := []string{
		"A field of a JSON request body can hold any JSON value, an object or an array included.",
		"JSON.parse returns any JSON value, an object or an array included.",
		"there a string that begins with $ is read as a field path or variable, not as data; only `$literal` keeps it data.",
		"After a branch without such a statement, the statements that follow run as well, unless a call in the branch throws or ends the process.",
		"After such a block the statements that follow the try statement run as well, unless a call in the block throws or ends the process.",
		"What a reviver returns replaces the parsed value, and MongoDB matches a regular expression object as a pattern.",
		"When that condition is false, the statements that follow the try statement run as well, unless a call in the block throws or ends the process.",
		"When those conditions are false, the statements that follow the try statement run as well, unless a call in the block throws or ends the process.",
	}
	if !slices.Equal(operandRules, want) {
		t.Errorf("operandRules changed:\n%q", operandRules)
	}
}
