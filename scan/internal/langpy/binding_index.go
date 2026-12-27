package langpy

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// pythonBindingIndex is a module's binding write index for receiver typing
// (step 1D). Like the JS index it is name-based and module-wide, so a name
// reused in two functions counts as written twice and stays untyped.
type pythonBindingIndex struct {
	writes      map[string]int  // assignment-like writes per identifier
	lists       map[string]bool // the single write is a list literal
	aliased     map[string]bool // the whole right side of an assignment, or global/nonlocal
	attributes  map[string]bool // attribute names inside an assignment target, of any object
	dynamic     bool            // exec, eval, globals, locals, vars or setattr is called
	dynamicKeys map[string]bool // literal namespace keys written, or "" for an unrestricted call
}

func (m *pythonModule) bindingIndex() *pythonBindingIndex {
	if m.bindings == nil {
		m.bindings = buildPythonBindingIndex(m)
	}
	return m.bindings
}

func buildPythonBindingIndex(m *pythonModule) *pythonBindingIndex {
	idx := &pythonBindingIndex{writes: map[string]int{}, lists: map[string]bool{}, aliased: map[string]bool{}, attributes: map[string]bool{}}
	pyWalk(m.tree.RootNode(), func(n *sitter.Node) {
		switch n.Kind() {
		case "assignment", "augmented_assignment":
			if left := pyField(n, "left"); left != nil && !declaresOnly(n) {
				idx.addTargets(m, left, n.Kind() == "assignment" && pyField(n, "right") != nil && pyField(n, "right").Kind() == "list")
			}
			if right := pyField(n, "right"); right != nil && right.Kind() == "identifier" {
				idx.aliased[pyText(m, right)] = true
			}
		case "for_statement", "for_in_clause":
			if left := pyField(n, "left"); left != nil {
				idx.addTargets(m, left, false)
			}
		case "as_pattern", "with_item", "named_expression", "except_clause":
			idx.addPatternNames(m, n)
		case "global_statement", "nonlocal_statement":
			for i := uint(0); i < n.NamedChildCount(); i++ {
				idx.aliased[pyText(m, n.NamedChild(i))] = true
			}
		case "call":
			switch pyText(m, pyField(n, "function")) {
			case "exec", "eval", "globals", "locals", "vars", "setattr":
				idx.dynamic = true
				if idx.dynamicKeys == nil {
					idx.dynamicKeys = map[string]bool{}
				}
				key := ""
				switch pyText(m, pyField(n, "function")) {
				case "globals", "locals", "vars":
					base := n
					for p := base.Parent(); p != nil && p.Kind() == "parenthesized_expression"; p = p.Parent() {
						base = p
					}
					p := base.Parent()
					if p != nil && p.Kind() == "comparison_operator" && sameNode(base, p.NamedChild(1)) {
						switch pyText(m, pyField(p, "operators")) {
						case "in", "not in":
							return // Membership only reads the namespace.
						}
					}
					if p != nil && p.Kind() == "attribute" && sameNode(base, pyField(p, "object")) {
						if c := p.Parent(); c != nil && c.Kind() == "call" && sameNode(p, pyField(c, "function")) {
							switch pyText(m, pyField(p, "attribute")) {
							case "get", "keys", "items", "values", "copy", "__getitem__", "__contains__":
								return
							}
						}
					}
					if p != nil && p.Kind() == "subscript" && sameNode(base, pyField(p, "value")) {
						if !pyStoreTarget(p) {
							return // Reading a key does not change its binding.
						}
						key, _ = pyLiteral(m, pyField(p, "subscript"))
						// pyLiteral gives source spelling. An escape may name a
						// different key. Treat that write like any unknown key.
						if strings.Contains(key, "\\") {
							key = ""
						}
					}
				}
				idx.dynamicKeys[key] = true
			}
		}
	})
	return idx
}

func (idx *pythonBindingIndex) addTargets(m *pythonModule, left *sitter.Node, list bool) {
	if left.Kind() == "identifier" {
		name := pyText(m, left)
		idx.writes[name]++
		idx.lists[name] = list && idx.writes[name] == 1
		return
	}
	// Tuple, list, attribute and subscript targets: every identifier inside counts as written.
	pyWalk(left, func(n *sitter.Node) {
		if n.Kind() == "identifier" {
			idx.writes[pyText(m, n)] += 2
		}
		if n.Kind() == "attribute" {
			idx.attributes[pyText(m, pyField(n, "attribute"))] = true
		}
	})
}

func (idx *pythonBindingIndex) addPatternNames(m *pythonModule, n *sitter.Node) {
	pyWalk(n, func(c *sitter.Node) {
		if c.Kind() == "identifier" && c.Parent() != nil && c.Parent().Kind() != "call" && c.Parent().Kind() != "attribute" {
			idx.writes[pyText(m, c)] += 2
		}
	})
}

// list reports whether name is a module-stable local list: written exactly once,
// from a list literal, never aliased, in a module without dynamic writes.
func (idx *pythonBindingIndex) list(name string) bool {
	return !idx.dynamic && idx.writes[name] == 1 && idx.lists[name] && !idx.aliased[name]
}
