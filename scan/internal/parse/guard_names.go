package parse

import (
	"math"
	"sort"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Callables tells which callable holds a place in source. A reader builds one
// from its parsed files. A place outside every callable, or in a file that was
// not parsed, is held by the whole file.
type Callables func(place analysis.Span) analysis.Span

// WholeFile is the holder of a place that no callable holds.
func WholeFile(file string) analysis.Span {
	return analysis.Span{File: file, EndByte: math.MaxInt}
}

// CallableIndex holds the callables of one parsed file. It is built with one
// walk of the tree, so finding the holder of a place does not depend on how deep
// the place lies.
type CallableIndex struct {
	file   string
	spans  []analysis.Span // in source order: a callable stands before those inside it
	parent []int           // the callable around each one, or -1
}

// NewCallableIndex lists the callables of a parsed file.
func NewCallableIndex(file string, root *sitter.Node, callable func(*sitter.Node) bool) *CallableIndex {
	x := &CallableIndex{file: file}
	cursor := root.Walk()
	defer cursor.Close()
	// The callables around the node of the cursor, innermost last, each with the depth of its node.
	type opened struct{ callable, depth int }
	open, depth := []opened{{-1, -1}}, 0
	visit := func() {
		// A keyword can have the kind of its node: only the named node is the callable.
		if n := cursor.Node(); n.IsNamed() && callable(n) {
			x.spans = append(x.spans, Span(file, n))
			x.parent = append(x.parent, open[len(open)-1].callable)
			open = append(open, opened{len(x.spans) - 1, depth})
		}
	}
	visit()
	for {
		if cursor.GotoFirstChild() {
			depth++
			visit()
			continue
		}
		for {
			if open[len(open)-1].depth == depth {
				open = open[:len(open)-1]
			}
			if cursor.GotoNextSibling() {
				visit()
				break
			}
			if !cursor.GotoParent() {
				return x
			}
			depth--
		}
	}
}

// At returns the innermost callable that holds a place, or the whole file. A
// place that is itself a callable is held from outside: its definition binds a
// name where it stands.
func (x *CallableIndex) At(place analysis.Span) analysis.Span {
	// The last callable that starts at or before the place is the holder, or lies inside it.
	at := sort.Search(len(x.spans), func(i int) bool { return x.spans[i].StartByte > place.StartByte }) - 1
	for ; at >= 0; at = x.parent[at] {
		if c := x.spans[at]; place.EndByte <= c.EndByte && (c.StartByte < place.StartByte || place.EndByte < c.EndByte) {
			return c
		}
	}
	return WholeFile(x.file)
}

// holds reports that a place lies inside a holder.
func holds(holder, place analysis.Span) bool {
	return holder.File == place.File && holder.StartByte <= place.StartByte && place.EndByte <= holder.EndByte
}

// NamesAt lists the names that stand for dependency d at a place: the variables
// that d binds in the callable that holds the place, or in a callable around
// it, and the expressions that read it from a request, a field or an element.
// A variable of another callable says nothing at this place.
func (in Callables) NamesAt(d analysis.Dependency, place analysis.Span) []string {
	return depNames(d, func(bound analysis.Evidence) bool { return holds(in(bound.Span), place) })
}

// ScopeNames are the names that stand for one dependency inside one scope.
type ScopeNames struct {
	Scope analysis.Span
	Names []string
}

// namesFor lists the names that stand for dependency d in the text of a
// condition: those of its own callables and those derived in a scope around it.
func (in Callables) namesFor(d analysis.Dependency, derived []ScopeNames, condition analysis.Span) []string {
	names := in.NamesAt(d, condition)
	for _, scope := range derived {
		if holds(scope.Scope, condition) {
			names = append(names, scope.Names...)
		}
	}
	return names
}
