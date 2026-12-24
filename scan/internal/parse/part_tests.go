package parse

import (
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// PartTest is one test that reads only a part of a text: its beginning, its
// end, or whether something occurs in it.
type PartTest struct {
	Value    *sitter.Node // the text that is tested
	Part     *sitter.Node // what it is compared with
	Contains bool         // asks whether the part occurs anywhere
}

// PartTestReader is a language's reader of PartTest: it reports whether a node
// has that form. It reads and never judges.
type PartTestReader func(n *sitter.Node, src []byte) (PartTest, bool)

// ControlNode returns the syntax node of a recorded control and its source.
type ControlNode func(analysis.Evidence) (*sitter.Node, []byte)

// ApplyPartTestRule is the deterministic rule for a check that reads only a
// part of a text (partial-text-checks): such a check accepts any other
// characters, so a guarded shell path whose every control is only such a check
// of its value, beside presence and runtime-type tests, is raw, as it is
// without the check. Any other control keeps the path guarded. shell reports
// whether a path reaches the effective shell-command operand; c's operand path
// summary is refreshed when a path changes.
func ApplyPartTestRule(u *analysis.CandidateUse, c *analysis.Completeness, paths []analysis.CommandPath, shell func(analysis.CommandPath) bool, node ControlNode, read PartTestReader) {
	changed := false
	for i := range paths {
		p := &paths[i]
		if p.Protection != "guarded" || len(p.Controls) == 0 || p.Dependency < 0 || p.Dependency >= len(u.Dependencies) || !shell(*p) {
			continue
		}
		names := CommandDepNames(u.Dependencies[p.Dependency])
		only := !slices.ContainsFunc(p.Controls, func(at int) bool {
			return at < 0 || at >= len(u.Context) || !onlyPartTest(u.Context[at], names, node, read)
		})
		if !only {
			continue
		}
		p.Protection, p.Controls = "raw", nil
		p.Reason = "the only control tests a part of the text (its beginning, its end or whether it contains something), so any other character passes, including shell syntax"
		changed = true
	}
	if changed {
		refreshOperandPathSummary(u, c, paths)
	}
}

// onlyPartTest reports a recorded control that consists only of part tests of
// names, beside presence and runtime-type tests.
func onlyPartTest(e analysis.Evidence, names []string, node ControlNode, read PartTestReader) bool {
	cond, src := node(e)
	if cond == nil {
		return false
	}
	holds := e.Kind != "branch_false_precondition"
	if cond.Kind() == "if_statement" {
		// A terminating guard is recorded as the whole statement: the
		// operation runs when its test is false.
		cond, holds = cond.ChildByFieldName("condition"), false
	}
	found, only := partTests(cond, src, names, holds, read)
	return found && only
}

// partTests walks the logical operators of a condition. found reports a part
// test of names in it, only that nothing else constrains them. holds is the
// outcome of cond under which the operation runs.
func partTests(cond *sitter.Node, src []byte, names []string, holds bool, read PartTestReader) (found, only bool) {
	if cond == nil {
		return false, false
	}
	if cond.Kind() == "parenthesized_expression" && cond.NamedChildCount() == 1 {
		return partTests(cond.NamedChild(0), src, names, holds, read)
	}
	if arg := cond.ChildByFieldName("argument"); arg != nil && (cond.Kind() == "not_operator" || cond.Kind() == "unary_expression" && cond.Child(0).Utf8Text(src) == "!") {
		return partTests(arg, src, names, !holds, read)
	}
	if op := cond.ChildByFieldName("operator"); op != nil && slices.Contains([]string{"&&", "||", "and", "or"}, op.Utf8Text(src)) {
		leftFound, leftOnly := partTests(cond.ChildByFieldName("left"), src, names, holds, read)
		rightFound, rightOnly := partTests(cond.ChildByFieldName("right"), src, names, holds, read)
		return leftFound || rightFound, leftOnly && rightOnly
	}
	if t, ok := read(cond, src); ok && slices.Contains(names, t.Value.Utf8Text(src)) && !MentionsAny(t.Part.Utf8Text(src), names) {
		// Rejecting a text because it contains something is a deny-list, and
		// several of them can cover the shell's characters.
		return true, !t.Contains || holds
	}
	return false, PresenceOnlyCondition(cond.Utf8Text(src), names)
}
