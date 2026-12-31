package langjs

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// guardLang returns the guard engine adapter for a JavaScript or TypeScript module.
func (m *sourceModule) guardLang() parse.GuardLang {
	return parse.GuardLang{
		Src:      m.src,
		Blocks:   map[string]bool{"statement_block": true, "program": true},
		Function: func(n *sitter.Node) bool { return isFunction(n) || n.Kind() == "function_declaration" },
		Exits:    m.jsAlwaysExits,
		Binding: func(n *sitter.Node) (*sitter.Node, *sitter.Node) {
			if n.Kind() != "variable_declarator" {
				return nil, nil
			}
			id, v := n.ChildByFieldName("name"), n.ChildByFieldName("value")
			if id == nil || id.Kind() != "identifier" {
				return nil, nil
			}
			return id, v
		},
		Writes: func(n *sitter.Node) []*sitter.Node {
			switch n.Kind() {
			case "assignment_expression", "augmented_assignment_expression":
				if left := n.ChildByFieldName("left"); left != nil {
					return []*sitter.Node{left}
				}
			}
			return nil
		},
	}
}

// jsAlwaysExits reports a statement that cannot fall through: a return, a
// throw, a process.exit call on the Node global, a block containing one, or an
// if/else whose every branch exits.
func (m *sourceModule) jsAlwaysExits(n *sitter.Node) bool {
	if n == nil {
		return false
	}
	switch n.Kind() {
	case "return_statement", "throw_statement":
		return true
	case "expression_statement":
		return n.NamedChildCount() == 1 && m.nodeProcessExit(n.NamedChild(0))
	case "statement_block":
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if m.jsAlwaysExits(n.NamedChild(i)) {
				return true
			}
		}
	case "if_statement":
		alt := n.ChildByFieldName("alternative")
		if alt != nil && alt.NamedChildCount() > 0 {
			return m.jsAlwaysExits(n.ChildByFieldName("consequence")) && m.jsAlwaysExits(alt.NamedChild(alt.NamedChildCount()-1))
		}
	}
	return false
}

// nodeProcessExit recognizes process.exit(...) when `process` is the Node
// global rather than a local, parameter or module-level binding.
func (m *sourceModule) nodeProcessExit(call *sitter.Node) bool {
	if call.Kind() != "call_expression" {
		return false
	}
	fn := call.ChildByFieldName("function")
	if fn == nil || fn.Kind() != "member_expression" {
		return false
	}
	obj, prop := fn.ChildByFieldName("object"), fn.ChildByFieldName("property")
	if obj == nil || prop == nil || obj.Kind() != "identifier" || obj.Utf8Text(m.src) != analysispacks.NodeProcess {
		return false
	}
	if _, ok := analysispacks.NodeProcessExits.Get(prop.Utf8Text(m.src)); !ok {
		return false
	}
	_, imported := m.imports[analysispacks.NodeProcess]
	return !imported && topVariable(m, analysispacks.NodeProcess) == nil && !shadowed(call, analysispacks.NodeProcess, m.src)
}

// jsHelperCallSites lists the calls to a locally declared helper made from the
// supplied handler bodies of the same module, or from the function of a function entry,
// excluding the helper itself.
func jsHelperCallSites(m *sourceModule, context []analysis.Evidence, helper *sitter.Node) []*sitter.Node {
	name := localFunctionName(m, helper)
	if name == "" {
		return nil
	}
	var sites []*sitter.Node
	bodies := []analysis.Span{m.claimBody}
	for _, e := range context {
		if e.Kind == "handler" || e.Kind == "path_handler" {
			bodies = append(bodies, e.Span)
		}
	}
	for _, at := range bodies {
		if at.File != m.file {
			continue
		}
		if body := parse.NodeAt(m.tree.RootNode(), at.StartByte, at.EndByte); body != nil {
			walkCalls(body, func(c *sitter.Node) {
				if fn := c.ChildByFieldName("function"); fn != nil && fn.Kind() == "identifier" && fn.Utf8Text(m.src) == name && !(c.StartByte() >= helper.StartByte() && c.EndByte() <= helper.EndByte()) {
					sites = append(sites, c)
				}
			})
		}
	}
	return sites
}
