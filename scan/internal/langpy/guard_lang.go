package langpy

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
)

// pyAlwaysExits reports a block that cannot fall through: a return, a raise, an
// abort call or an if/else whose every branch exits.
func (f *pythonFlow) pyAlwaysExits(n *sitter.Node) bool {
	if n == nil {
		return false
	}
	switch n.Kind() {
	case "return_statement", "raise_statement":
		return true
	case "expression_statement":
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if c := n.NamedChild(i); c.Kind() == "call" && pythonExitCalls[f.qualified(pyText(f.module, c.ChildByFieldName("function")))] {
				return true
			}
		}
	case "block":
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if f.pyAlwaysExits(n.NamedChild(i)) {
				return true
			}
		}
	case "if_statement":
		elifs, last := pyAlternatives(n)
		for _, clause := range append([]*sitter.Node{n}, elifs...) {
			if !f.pyAlwaysExits(clause.ChildByFieldName("consequence")) {
				return false
			}
		}
		return last != nil && f.pyAlwaysExits(pyBody(last))
	}
	return false
}

// pyHelperCallSites lists the calls to a local helper made from the route
// handler of the same module.
func (f *pythonFlow) pyHelperCallSites(helper *sitter.Node) []*sitter.Node {
	m := f.module
	if helper == nil || f.route.fn == nil || helper.StartByte() == f.route.fn.StartByte() || f.route.module != m {
		return nil
	}
	id := helper.ChildByFieldName("name")
	if id == nil {
		return nil
	}
	name := pyText(m, id)
	var sites []*sitter.Node
	pyWalk(f.route.fn, func(n *sitter.Node) {
		if n.Kind() == "call" {
			if fn := n.ChildByFieldName("function"); fn != nil && fn.Kind() == "identifier" && pyText(m, fn) == name {
				sites = append(sites, n)
			}
		}
	})
	return sites
}
