package langpy

import (
	"bytes"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// parsePython parses a file. In [*go(w)], {*go(w)} and (*go(w), 1) the grammar takes *go for the
// function of the call, and in (go)(w) the function is (go). No reader finds a definition or an
// operation under these names. So such marks are parsed once more as spaces: every place keeps
// its offset, and a reader that asks for the text gets it from the file itself.
func parsePython(parser *sitter.Parser, src []byte) *sitter.Tree {
	tree := parser.Parse(src, nil)
	// [*(go)(w)] needs two rounds, the first for the parentheses.
	for plain, round := src, 0; tree != nil && round < 2; round++ {
		if plain = plainCalls(tree, plain); plain == nil {
			break
		}
		again := parser.Parse(plain, nil)
		if again == nil {
			break
		}
		if again.RootNode().HasError() && !tree.RootNode().HasError() {
			again.Close()
			break
		}
		tree.Close()
		tree = again
	}
	return tree
}

// plainCalls returns the source with a space for each mark around the function of a call, or nil
// when there is none.
func plainCalls(tree *sitter.Tree, src []byte) []byte {
	var plain []byte
	blank := func(from, to uint) {
		if plain == nil {
			plain = bytes.Clone(src)
		}
		for i := from; i < to; i++ {
			plain[i] = ' '
		}
	}
	pyWalk(tree.RootNode(), func(n *sitter.Node) {
		if n.Kind() != "call" {
			return
		}
		fn := n.ChildByFieldName("function")
		first := fn
		for first != nil && (first.Kind() == "attribute" || first.Kind() == "subscript") {
			first = first.NamedChild(0)
		}
		if first != nil && first.Kind() == "list_splat" {
			blank(first.StartByte(), first.NamedChild(0).StartByte())
		}
		// A line break in the parentheses would end the statement without them.
		if name := unwrapped(fn); name != nil && name.Id() != fn.Id() && dottedNames(name) && !bytes.Contains(src[fn.StartByte():fn.EndByte()], []byte("\n")) {
			blank(fn.StartByte(), name.StartByte())
			blank(name.EndByte(), fn.EndByte())
		}
	})
	return plain
}
