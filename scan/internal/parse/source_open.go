package parse

import (
	"bytes"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// opened returns the file with each function opened that has a place of sqlTextMountKinds
// and no other place than those and what runs before a request.
func (f SourceFile) opened(places []sourcePlace) SourceFile {
	if f.Root == nil || f.Root.HasError() {
		return f
	}
	blocks := map[int]*sitter.Node{} // by statement. nil: it stays whole
	for _, p := range places {
		i := f.index.at(uint(p.span.StartByte))
		if !sqlTextPlaceKinds[p.kind] {
			blocks[i] = nil
		} else if sqlTextMountKinds[p.kind] {
			block := f.blockOf(p.span)
			if other, known := blocks[i]; known && (other == nil || block == nil || other.StartByte() != block.StartByte()) {
				block = nil
			}
			blocks[i] = block
		}
	}
	// From the last one, so that the indexes of the others stay right.
	for _, i := range slices.Backward(slices.Sorted(maps.Keys(blocks))) {
		if blocks[i] != nil {
			f.index = f.open(i, blocks[i])
		}
	}
	return f
}

// blockOf returns the block of the outermost function around a place when the place is in
// one of its statements directly. It is nil in a nested block or function, such as a
// condition or a callback, because what follows that can run before it.
func (f SourceFile) blockOf(sp analysis.Span) *sitter.Node {
	n := f.Root.NamedDescendantForByteRange(uint(sp.StartByte), uint(sp.EndByte))
	for n != nil && n.Kind() != f.Block {
		if f.Functions[n.Kind()] {
			return nil // a function that is one expression
		}
		n = n.Parent()
	}
	if n == nil || n.Parent() == nil || !f.Functions[n.Parent().Kind()] {
		return nil
	}
	for around := n.Parent().Parent(); around != nil; around = around.Parent() {
		if f.Functions[around.Kind()] {
			return nil
		}
	}
	return n
}

// open returns the index with the top-level statement i replaced by its parts: its first
// lines up to the block, each statement of the block, and what follows the block if that
// is more than closing signs. Each part brings the first lines and what follows. A name
// of the function has a key of its own, so that it is no name of the file.
func (f SourceFile) open(i int, block *sitter.Node) *sourceIndex {
	x, whole, id := f.index, f.index.all[i], block.StartByte()
	if y, ok := x.opened.Load(id); ok {
		return y.(*sourceIndex)
	}
	key := func(name string) string { return fmt.Sprintf("%s{%d", name, id) }
	head := whole
	head.names, head.opens = nil, id
	head.to = whole.from + uint(len(bytes.TrimRight(f.Src[whole.from:id], " \t\r\n")))
	parts := append([]sourceStatement{head}, f.statements(block, id)...)
	end := whole.to - uint(len(bytes.TrimLeft(f.Src[block.EndByte():whole.to], " \t\r\n")))
	if strings.ContainsFunc(f.sent(int(end), int(whole.to)), func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) {
		parts = append(parts, sourceStatement{from: end, to: whole.to, defines: whole.defines})
	}
	more := len(parts) - 1
	y := &sourceIndex{all: slices.Concat(x.all[:i], parts, x.all[i+1:]), binders: map[string][]int{}, locals: x.locals}
	for name, list := range x.binders {
		for _, b := range list {
			if b != i {
				if b > i {
					b += more
				}
				y.binders[name] = append(y.binders[name], b)
				continue
			}
			for _, w := range f.Bindings.All(name) {
				if whole.from <= w.At && w.At < whole.to && !f.Reads(w) && f.writesFile(name, w) {
					y.bind(name, name, w.At, false)
				}
			}
		}
	}
	for p := i; p <= i+more; p++ {
		y.all[p].names = append(y.all[p].names, key(""))
		if y.all[p].block == 0 {
			y.binders[key("")] = append(y.binders[key("")], p)
		}
	}
	fn, known := block.Parent(), map[string]bool{}
	f.names(whole.node, func(name string, at uint) {
		if !known[name] {
			known[name] = true
			for _, w := range f.Bindings.All(name) {
				if w.At < fn.StartByte() || w.At >= fn.EndByte() || f.Reads(w) {
					continue
				}
				if w.At < id {
					y.bind(key(name), name, w.At, false) // a parameter
					continue
				}
				own := w.To == fn.EndByte() && w.From == fn.StartByte() || w.To == block.EndByte() && w.From == id
				if p := y.at(w.At); p >= 0 && !w.inner && w.Parent.StartByte() == w.From && w.Parent.EndByte() == y.all[p].to {
					own = true // the name of a function or class is in the scope that it makes
				}
				if own || !w.inner || f.writesFile(name, w) {
					y.bind(key(name), name, w.At, own)
				}
			}
		}
		p := y.at(at)
		if p < 0 {
			return
		}
		s := &y.all[p]
		if !slices.Contains(s.names, name) && x.ofFile(name, at, whole) {
			s.names = append(s.names, name)
		}
		if k := key(name); len(y.binders[k]) > 0 && !slices.Contains(s.names, k) {
			s.names = append(s.names, k)
		}
	})
	made, _ := x.opened.LoadOrStore(id, y)
	return made.(*sourceIndex)
}
