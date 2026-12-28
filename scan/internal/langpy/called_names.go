package langpy

import (
	"bytes"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// calledFunction returns the function of a call, for (go)(w) the name in the parentheses.
func calledFunction(call *sitter.Node) *sitter.Node {
	fn := call.ChildByFieldName("function")
	if name := unwrapped(fn); dottedNames(name) {
		return name
	}
	return fn
}

// called returns the function of a call for this walk: the first one takes no name out of
// parentheses.
func (f *pythonFlow) called(call *sitter.Node) *sitter.Node {
	fn := calledFunction(call)
	if was := call.ChildByFieldName("function"); fn != nil && was != nil && fn.Id() != was.Id() && !f.secondOnly() {
		return was
	}
	return fn
}

// In [*go(w)], {*go(w)} and (*go(w), 1) the grammar takes *go for the function of the call, and no
// reader finds a definition or an operation under this name. So such a file is parsed once more
// with a space for the star: every place keeps its offset, and a reader that asks for the text gets
// it from the file itself. Only the second walk and the search for dangerous calls read this tree.
// Every other reader has the tree of the grammar.

// withoutStar returns the call without the star before its function, or the call itself.
func (m *pythonModule) withoutStar(call *sitter.Node) *sitter.Node {
	if plain := m.starred[call.EndByte()]; plain != nil {
		return plain
	}
	return call
}

// readStarred parses the file again when a call has a star before its function.
func (m *pythonModule) readStarred(parser *sitter.Parser) {
	src, ends := []byte(nil), map[uint]bool{}
	pyWalk(m.tree.RootNode(), func(n *sitter.Node) {
		if n.Kind() != "call" {
			return
		}
		first := n.ChildByFieldName("function")
		for first != nil && (first.Kind() == "attribute" || first.Kind() == "subscript") {
			first = first.NamedChild(0)
		}
		if first == nil || first.Kind() != "list_splat" {
			return
		}
		for p := n.Parent(); p != nil; p = p.Parent() {
			if p.Kind() == "expression_statement" && p.StartByte() == first.StartByte() {
				return // a space at the start of a statement would change its block
			}
		}
		if src == nil {
			src = bytes.Clone(m.src)
		}
		src[first.StartByte()] = ' '
		ends[n.EndByte()] = true // no two calls end at one place
	})
	if src == nil {
		return
	}
	m.plainTree = parser.Parse(src, nil)
	if m.plainTree == nil || m.plainTree.RootNode().HasError() {
		return
	}
	m.starred = map[uint]*sitter.Node{}
	pyWalk(m.plainTree.RootNode(), func(n *sitter.Node) {
		if n.Kind() == "call" && ends[n.EndByte()] {
			m.starred[n.EndByte()] = n
		}
	})
}

func (m *pythonModule) close() {
	m.tree.Close()
	if m.plainTree != nil {
		m.plainTree.Close()
	}
}
