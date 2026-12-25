package parse

import sitter "github.com/tree-sitter/go-tree-sitter"

// One function often shows a page in each of its branches, and every branch gives the page its own values. A line of a branch that
// has ended cannot reach the page call of a later one. Asked about such a line, the model often answered that its value arrives, so
// this is decided here.
//
// Only a proven end counts. After everything that MapCode.Steps does not name, the program goes on with the next line, and the model
// is asked.

// Step says how the program goes on from a node.
type Step int

const (
	Leaves   Step = iota + 1 // it leaves the function: return, throw
	Breaks                   // it goes on behind the loop or the switch around it
	Loops                    // what stands in it can run again
	Switches                 // its cases run into each other, and Breaks leaves it
	Tries                    // an error can end the code in it at every place
	Arm                      // it runs instead of the siblings before it: else, a case of match
)

// reaches reports that the program can get from one place to a later one in the same function.
func (c MapCode) reaches(from, to *sitter.Node) bool {
	target := stretchOf(to)
	for n := from; n.Parent() != nil; {
		var end *sitter.Node // the first statement from n on that ends this way
		last := n            // the sibling that has the later place
		for s := n; s != nil && end == nil; s = s.NextNamedSibling() {
			if last = s; stretchOf(s).has(target) {
				break
			}
			if step := c.Steps[s.Kind()]; step == Leaves || step == Breaks {
				end = s
			}
		}
		around := n.Parent()
		switch {
		case end != nil && c.Steps[end.Kind()] == Leaves:
			return c.caught(n, target)
		case end != nil && end.NamedChildCount() > 0: // break outer; break 2;
			return true
		case end != nil:
			for n = around; n.Parent() != nil && c.Steps[n.Kind()] != Loops && c.Steps[n.Kind()] != Switches; {
				n = n.Parent()
			}
			if stretchOf(n).has(target) {
				return c.repeats(n)
			}
			// The next turn looks at what stands behind the loop or the switch.
		case stretchOf(around).has(target):
			condition := around.ChildByFieldName("condition")
			return c.Steps[last.Kind()] != Arm || c.Steps[around.Kind()] == Tries || condition != nil && condition.Id() == n.Id() || c.repeats(around)
		default:
			n = around
		}
	}
	return true
}

// caught reports a try that has a statement but not, in the same part, the later place: an error before the statement leads there.
func (c MapCode) caught(n *sitter.Node, target stretch) bool {
	for n = n.Parent(); n != nil && !stretchOf(n).has(target); n = n.Parent() {
		if c.Steps[n.Kind()] == Tries {
			return true
		}
	}
	return n != nil && c.Steps[n.Kind()] == Tries
}

// repeats reports that a node is a loop or stands in one.
func (c MapCode) repeats(n *sitter.Node) bool {
	for ; n != nil; n = n.Parent() {
		if c.Steps[n.Kind()] == Loops {
			return true
		}
	}
	return false
}

func stretchOf(n *sitter.Node) stretch { return stretch{n.StartByte(), n.EndByte()} }
