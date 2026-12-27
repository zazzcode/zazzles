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

// parsePython parses a file. In [*go(w)], {*go(w)} and (*go(w), 1) the grammar takes *go for the
// function of the call, and no reader finds a definition or an operation under this name. So
// the star is parsed once more as a space: every place keeps its offset, and a reader that asks
// for the text gets it from the file itself.
func parsePython(parser *sitter.Parser, src []byte) *sitter.Tree {
	tree := parser.Parse(src, nil)
	if tree == nil {
		return nil
	}
	plain := withoutStars(tree, src)
	if plain == nil {
		return tree
	}
	again := parser.Parse(plain, nil)
	if again == nil {
		return tree
	}
	if again.RootNode().HasError() && !tree.RootNode().HasError() {
		again.Close()
		return tree
	}
	tree.Close()
	return again
}

// withoutStars returns the source with a space for each star before the function of a call, or
// nil when there is none.
func withoutStars(tree *sitter.Tree, src []byte) []byte {
	var plain []byte
	pyWalk(tree.RootNode(), func(n *sitter.Node) {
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
		if plain == nil {
			plain = bytes.Clone(src)
		}
		plain[first.StartByte()] = ' '
	})
	return plain
}
