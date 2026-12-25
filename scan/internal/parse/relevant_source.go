package parse

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"slices"
	"sort"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// RelevantSourceStatementLimit is the largest number of statements that one call
// of RelevantSource selects.
const RelevantSourceStatementLimit = 64

// SourceFile is a parsed file from which RelevantSource selects.
type SourceFile struct {
	Root     *sitter.Node
	Src      []byte
	Bindings *Bindings
	// Name reports whether a node of this kind, at this field of its parent, is the
	// name of a value: not the member in a.member and not the name of an argument.
	Name func(kind, parent, field string) bool
	// Reads reports a place that only reads a name although Bindings keeps it,
	// because its table does not know the form. A form that is missing here can
	// only select more.
	Reads func(parent, field string) bool
	// WritesOuter reports a binding inside a function that writes a name of an
	// enclosing scope, as an assignment under a global statement does. Its
	// statement is taken with the file-level bindings of the name. nil: none.
	WritesOuter func(name string, x Binding) bool
	// External reports a function of the file, by the range of its statement,
	// that something outside the file uses by name, as an import of it by
	// another file of the project. Such a function stays. nil: none.
	External func(from, to uint) bool
	// Comments are the comments of the file. With them a block carries its text
	// for the model with the comment prose blanked, as other evidence does.
	Comments []SourceComment
	// Hash is the digest of Src, when the caller has it.
	Hash string
}

// RelevantClosure returns the least source that a place depends on by name in its
// own file: the top-level statement that holds the place, the top-level statements
// that bind the names it reads at file level, and so on for those. It is what is
// added to the excerpt around a place when RelevantSource has no selection. A name with several such
// bindings brings each of them: which one holds is not decided here. A name that
// is for sure local where it is read brings nothing.
//
// The blocks are whole lines in file order, as SQLTextSourceExcerptKind evidence.
// One of them holds the place. ok is false when there is no selection, and the
// caller keeps what it has: the file did not parse without errors, no top-level
// statement holds the place, the selected lines exceed
// SQLTextExcerptWholeFileLimit bytes in all, or there are more than
// RelevantSourceStatementLimit statements.
func RelevantClosure(f SourceFile, sp analysis.Span) (blocks []analysis.Evidence, ok bool) {
	if f.Root == nil || f.Root.HasError() || sp.StartByte < 0 || sp.EndByte <= sp.StartByte {
		return nil, false
	}
	first := topLevelStatement(f.Root, uint(sp.StartByte))
	if first == nil || first.EndByte() < uint(sp.EndByte) {
		return nil, false
	}
	selected, seen := []*sitter.Node{first}, map[uint]bool{first.StartByte(): true}
	var lines [][2]int
	total := 0
	for i := 0; i < len(selected); i++ {
		from, to := f.wholeLines(selected[i])
		if total += to - from; total > SQLTextExcerptWholeFileLimit {
			return nil, false
		}
		lines = append(lines, [2]int{from, to})
		for _, at := range f.fileBindingsReadIn(selected[i]) {
			if s := topLevelStatement(f.Root, at); s != nil && !seen[s.StartByte()] {
				seen[s.StartByte()] = true
				selected = append(selected, s)
			}
		}
		if len(selected) > RelevantSourceStatementLimit {
			return nil, false
		}
	}
	return f.blocks(sp.File, lines), true
}

// blocks builds the excerpts of line ranges: in file order, with ranges that
// overlap, touch or have only blank lines between them joined.
func (f SourceFile) blocks(file string, lines [][2]int) (blocks []analysis.Evidence) {
	slices.SortFunc(lines, func(a, b [2]int) int { return a[0] - b[0] })
	merged := lines[:1]
	for _, l := range lines[1:] {
		last := &merged[len(merged)-1]
		if l[0] <= last[1] || len(bytes.TrimSpace(f.Src[last[1]:l[0]])) == 0 {
			last[1] = max(last[1], l[1])
		} else {
			merged = append(merged, l)
		}
	}
	hash := f.Hash
	if hash == "" {
		hash = fmt.Sprintf("%x", sha256.Sum256(f.Src))
	}
	line, counted := 1, 0
	for _, l := range merged {
		line += bytes.Count(f.Src[counted:l[0]], []byte("\n"))
		end := line + bytes.Count(f.Src[l[0]:l[1]], []byte("\n"))
		blocks = append(blocks, analysis.Evidence{Kind: SQLTextSourceExcerptKind, Text: string(f.Src[l[0]:l[1]]), SHA256: hash, ModelText: f.modelText(l[0], l[1]),
			Span: analysis.Span{File: file, StartLine: line, EndLine: end, StartByte: l[0], EndByte: l[1]}})
		line, counted = end, l[1]
	}
	return blocks
}

// modelText is the text of a block for the model: the source with comment
// prose blanked, or nothing when it is the source itself.
func (f SourceFile) modelText(from, to int) string {
	if len(f.Comments) == 0 {
		return ""
	}
	if text := ModelSource(f.Src, uint(from), uint(to), f.Comments); text != string(f.Src[from:to]) {
		return text
	}
	return ""
}

// RelevantSource returns the source of a file for a record with a place in it:
// the file without what the place cannot depend on. Two kinds of top-level
// statement are left out, and nothing else:
//
//   - a statement that is one function and nothing more, when no statement that
//     stays reads its name. A function that only such a function calls goes with
//     it. A definition that is exported, decorated or assigned stays: something
//     outside the file, or the thing it is registered on, can call it.
//   - a statement that is another entry and nothing more (other), such as the
//     registration of another route, when no statement that stays reads a name
//     that it binds or writes.
//
// Everything else at file level stays, read or not: imports, assignments, calls
// that register or set something, classes. What such a statement does to the
// request or to an object of the record is not decided here. Comments between
// statements are left out.
//
// ok is false when there is no selection: the file did not parse without errors,
// no top-level statement holds the place, or what stays exceeds
// SQLTextExcerptWholeFileLimit bytes. The caller then keeps the excerpt around
// the place and adds RelevantClosure.
func RelevantSource(f SourceFile, sp analysis.Span, other func(from, to int) bool) (blocks []analysis.Evidence, ok bool) {
	if f.Root == nil || f.Root.HasError() || sp.StartByte < 0 || sp.EndByte <= sp.StartByte {
		return nil, false
	}
	own := topLevelStatement(f.Root, uint(sp.StartByte))
	if own == nil || own.EndByte() < uint(sp.EndByte) {
		return nil, false
	}
	// waiting holds the statements that stay only when something that stays reads
	// a name that they bind or write, by the place of the statement.
	waiting, stays := map[uint]*sitter.Node{}, []*sitter.Node{}
	for i := uint(0); i < f.Root.NamedChildCount(); i++ {
		s := f.Root.NamedChild(i)
		from, to := s.StartByte(), s.EndByte()
		switch {
		case from == own.StartByte():
			stays = append(stays, s)
		case s.Kind() == "comment" || len(bytes.Trim(f.Src[from:to], "; \t\r\n")) == 0:
		case other != nil && other(int(from), int(to)):
			waiting[from] = s
		case f.Bindings.function(from, to) && (f.External == nil || !f.External(from, to)):
			waiting[from] = s
		default:
			stays = append(stays, s)
		}
	}
	var lines [][2]int
	total := 0
	for i := 0; i < len(stays); i++ {
		from, to := f.wholeLines(stays[i])
		if total += to - from; total > SQLTextExcerptWholeFileLimit {
			return nil, false
		}
		lines = append(lines, [2]int{from, to})
		if len(waiting) == 0 {
			continue
		}
		for _, at := range f.fileBindingsReadIn(stays[i]) {
			if s := topLevelStatement(f.Root, at); s != nil && waiting[s.StartByte()] != nil {
				delete(waiting, s.StartByte())
				stays = append(stays, s)
			}
		}
	}
	return f.blocks(sp.File, lines), true
}

// topLevelStatement returns the named child of the root that holds a byte.
func topLevelStatement(root *sitter.Node, at uint) *sitter.Node {
	if n := root.FirstNamedChildForByte(at); n != nil && n.StartByte() <= at && at < n.EndByte() {
		return n
	}
	return nil
}

// wholeLines returns the byte range of the lines of a node, without the last line
// break.
func (f SourceFile) wholeLines(n *sitter.Node) (from, to int) {
	from, to = int(n.StartByte()), int(n.EndByte())
	for to > from && f.Src[to-1] == '\n' {
		to--
	}
	from = bytes.LastIndexByte(f.Src[:from], '\n') + 1
	if i := bytes.IndexByte(f.Src[to:], '\n'); i >= 0 {
		return from, to + i
	}
	return from, len(f.Src)
}

// fileBindingsReadIn returns the places of the file-level bindings of the names
// that a top-level statement reads.
func (f SourceFile) fileBindingsReadIn(statement *sitter.Node) []uint {
	type bindings struct {
		file  []uint
		local []Binding // in the statement
	}
	var out []uint
	names, taken := map[string]bindings{}, map[string]bool{}
	read := func(name string, at uint) {
		if taken[name] {
			return
		}
		b, known := names[name]
		if !known {
			for _, x := range f.Bindings.All(name) {
				if f.Reads(x.Parent.Kind(), x.Field) {
					continue
				}
				if f.Bindings.atFileLevel(x) || f.WritesOuter != nil && f.WritesOuter(name, x) {
					b.file = append(b.file, x.At)
				} else if statement.StartByte() <= x.At && x.At < statement.EndByte() {
					b.local = append(b.local, x)
				}
			}
			names[name] = b
		}
		if len(b.file) > 0 && !surelyLocal(b.local, at) {
			taken[name] = true
			out = append(out, b.file...)
		}
	}
	f.names(statement, read)
	return out
}

// names visits the names that a node reads or binds, by the adapter's Name.
func (f SourceFile) names(n *sitter.Node, visit func(name string, at uint)) {
	cursor := n.Walk()
	defer cursor.Close()
	var walk func(parent string)
	walk = func(parent string) {
		if !cursor.GotoFirstChild() {
			return
		}
		for more := true; more; more = cursor.GotoNextSibling() {
			n := cursor.Node()
			if !n.IsNamed() {
				continue
			}
			kind := n.Kind()
			if f.Name(kind, parent, cursor.FieldName()) {
				visit(n.Utf8Text(f.Src), n.StartByte())
			}
			walk(kind)
		}
		cursor.GotoParent()
	}
	walk(n.Kind())
}

// function reports a byte range that is one function of the file.
func (b *Bindings) function(from, to uint) bool {
	i := sort.Search(len(b.functions), func(i int) bool { return b.functions[i][0] >= from })
	return i < len(b.functions) && b.functions[i] == [2]uint{from, to}
}

// atFileLevel reports a binding outside every function. The name of an outermost
// function is one.
func (b *Bindings) atFileLevel(x Binding) bool {
	i := sort.Search(len(b.functions), func(i int) bool { return b.functions[i][1] > x.At })
	if i == len(b.functions) || x.At < b.functions[i][0] {
		return true
	}
	return !x.inner && x.Parent.StartByte() == b.functions[i][0] && x.Parent.EndByte() == b.functions[i][1]
}

// surelyLocal reports whether a name read at a place is a name of the function
// around it: a binding there says so and no other one, such as a local import or a
// global statement, leaves it open. A binding says nothing about its own value: in
// def f(db=db) the second db is another one.
func surelyLocal(local []Binding, at uint) bool {
	sure := false
	for _, x := range local {
		if at < x.From || at >= x.To {
			continue
		}
		if !x.inner {
			return false
		}
		from, to := x.Parent.StartByte(), x.Parent.EndByte()
		own := at != x.At && from <= at && at < to && (from != x.From || to != x.To)
		sure = sure || !own
	}
	return sure
}

// MergeSourceExcerpts joins the source excerpts of a record that overlap, touch
// or have only blank lines between them in one file, so that no line is sent
// twice. The joined excerpt stands where the first of them stood. source returns
// a file, or false to leave its excerpts as they are.
func MergeSourceExcerpts(context []analysis.Evidence, source func(file string) (SourceFile, bool)) []analysis.Evidence {
	type key struct{ file, sha string }
	byFile := map[key][]int{}
	for i, e := range context {
		if e.Kind == SQLTextSourceExcerptKind {
			k := key{e.Span.File, e.SHA256}
			byFile[k] = append(byFile[k], i)
		}
	}
	drop := map[int]bool{}
	for k, at := range byFile {
		f, ok := source(k.file)
		src := f.Src
		if len(at) < 2 || !ok {
			continue
		}
		order := slices.Clone(at)
		slices.SortFunc(order, func(a, b int) int { return context[a].Span.StartByte - context[b].Span.StartByte })
		group := []int{order[0]}
		flush := func() {
			if len(group) < 2 {
				return
			}
			first, from, to, line := slices.Min(group), len(src), 0, 0
			for _, i := range group {
				sp := context[i].Span
				if sp.StartByte < from {
					from, line = sp.StartByte, sp.StartLine
				}
				to = max(to, sp.EndByte)
				drop[i] = i != first
			}
			e := context[first]
			e.Text, e.ModelText = string(src[from:to]), f.modelText(from, to)
			e.Span = analysis.Span{File: k.file, StartLine: line, EndLine: line + bytes.Count(src[from:to], []byte("\n")), StartByte: from, EndByte: to}
			context[first] = e
		}
		end := context[order[0]].Span.EndByte
		for _, i := range order[1:] {
			sp := context[i].Span
			if sp.EndByte > len(src) || end > len(src) {
				group = nil
				break
			}
			if sp.StartByte <= end || len(bytes.TrimSpace(src[end:sp.StartByte])) == 0 {
				group, end = append(group, i), max(end, sp.EndByte)
				continue
			}
			flush()
			group, end = []int{i}, sp.EndByte
		}
		flush()
	}
	if len(drop) == 0 {
		return context
	}
	out := context[:0:0]
	for i, e := range context {
		if !drop[i] {
			out = append(out, e)
		}
	}
	return out
}
