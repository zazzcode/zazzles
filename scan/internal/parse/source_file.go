package parse

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"
	"unicode"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// This file reads a parsed file as its top-level statements and the names that each one
// reads and binds. A language package fills in SourceFile. Which statements are sent is
// decided in source_slice.go.

// SourceFile is a parsed file from which slice selects.
type SourceFile struct {
	Root     *sitter.Node
	Src      []byte
	Bindings *Bindings
	// Name reports whether a node, at this field of a parent of this kind, is the
	// name of a value: not the member in a.member and not the name of an argument.
	Name func(n *sitter.Node, parent, field string) bool
	// Reads reports a binding that gives the file no name: a place that only reads
	// one although Bindings keeps it, because its table does not know the form, or a
	// member of a class. A form that is missing here can only select more.
	Reads func(x Binding) bool
	// WritesOuter reports a binding inside a function that writes a name of an
	// enclosing scope, as an assignment under a global statement does. Its
	// statement is taken with the file-level bindings of the name. nil: none.
	WritesOuter func(name string, x Binding) bool
	// Defines reports a top-level statement that only gives something a name, in
	// the file or for other files: an import, a function, a class, an assignment to
	// a name, an export. It calls nothing when the file is loaded. It can be left out
	// when nothing reads the name. A form that is missing here stays whole. nil: none.
	Defines func(statement *sitter.Node) bool
	// Functions are the node kinds of a function, and Block is the kind of the node
	// that holds the statements of one. Without them no function is sent in part.
	Functions map[string]bool
	Block     string
	// Entries are the statements that are an entry.
	Entries []EntryStatement
	// Comments are the comments of the file. With them a block carries its text
	// for the model with the comment prose blanked, as other evidence does.
	Comments []SourceComment
	// Hash is the digest of Src, when the caller has it.
	Hash string
	// index is what Indexed read. It does not depend on Entries.
	index *sourceIndex
}

// sourceIndex holds the top-level statements of a file without its comments. After
// open it has the statements of a function in place of the function.
type sourceIndex struct {
	all []sourceStatement // in file order, none in another
	// binders are the statements that bind or write a name.
	binders map[string][]int
	// locals are the bindings of a name that are not of the file.
	locals map[string][]Binding
	// opened keeps what open made of this index, by the start of the block.
	opened sync.Map
	// first has the first line of each statement that binds no name (firstLines).
	first     []string
	firstOnce sync.Once
}

type sourceStatement struct {
	node     *sitter.Node
	from, to uint
	// names are the names that the statement reads, binds or writes: those of the
	// file and, for a statement of an opened function, those of the function.
	names []string
	// binds are the names of the file, or of the opened function, that the statement
	// gives a value.
	binds   []string
	defines bool
	// block is the start of the block of the opened function that the statement is
	// in, and 0 at file level.
	block uint
	// opens is that start for the first lines of the opened function.
	opens uint
}

// Indexed returns the file with its statements read, so that each record of the
// file does not read them again.
func (f SourceFile) Indexed() SourceFile {
	x := &sourceIndex{binders: map[string][]int{}, locals: map[string][]Binding{}}
	f.index = x
	if f.Hash == "" {
		f.Hash = fmt.Sprintf("%x", sha256.Sum256(f.Src))
	}
	if f.Root == nil {
		return f
	}
	x.all = f.statements(f.Root, 0)
	for i := range x.all {
		s := &x.all[i]
		f.names(s.node, func(name string, at uint) {
			if _, known := x.locals[name]; !known {
				x.locals[name] = f.bindersOf(name)
			}
			if !slices.Contains(s.names, name) && x.ofFile(name, at, *s) {
				s.names = append(s.names, name)
			}
		})
	}
	return f
}

// statements returns the statements of a file or of a block.
func (f SourceFile) statements(parent *sitter.Node, block uint) (all []sourceStatement) {
	cursor := parent.Walk()
	defer cursor.Close()
	for _, n := range parent.NamedChildren(cursor) {
		from, to := n.StartByte(), n.EndByte()
		if !f.isComment(from, to) && len(bytes.Trim(f.Src[from:to], "; \t\r\n")) > 0 {
			all = append(all, sourceStatement{node: &n, from: from, to: to, block: block, defines: f.Defines != nil && f.Defines(&n)})
		}
	}
	return all
}

// ofFile reports whether a name that the top-level statement s has at a place can be
// a name of the file.
func (x *sourceIndex) ofFile(name string, at uint, s sourceStatement) bool {
	if len(x.binders[name]) == 0 {
		return false
	}
	local := x.locals[name]
	first := sort.Search(len(local), func(i int) bool { return local[i].At >= s.from })
	last := sort.Search(len(local), func(i int) bool { return local[i].At >= s.to })
	return !surelyLocal(local[first:last], at)
}

// writesFile reports a binding that gives a name of the file a value.
func (f SourceFile) writesFile(name string, x Binding) bool {
	return f.Bindings.atFileLevel(x) || f.WritesOuter != nil && f.WritesOuter(name, x)
}

// bindersOf notes the statements that bind or write a name at file level, and
// returns its other bindings.
func (f SourceFile) bindersOf(name string) (local []Binding) {
	for _, x := range f.Bindings.All(name) {
		switch {
		case f.Reads(x):
		case f.writesFile(name, x):
			f.index.bind(name, name, x.At, f.Bindings.atFileLevel(x))
		default:
			local = append(local, x)
		}
	}
	return local
}

// bind notes that the statement at a place binds or writes name, which binders has
// as key. own says that it is a name of the level of the statement.
func (x *sourceIndex) bind(key, name string, at uint, own bool) {
	i := x.at(at)
	if i < 0 {
		return
	}
	if !slices.Contains(x.binders[key], i) {
		x.binders[key] = append(x.binders[key], i)
	}
	if s := &x.all[i]; own && !slices.Contains(s.binds, name) {
		s.binds = append(s.binds, name)
	}
}

// isComment reports a statement that is a comment, such as a docstring.
func (f SourceFile) isComment(from, to uint) bool {
	i := sort.Search(len(f.Comments), func(i int) bool { return f.Comments[i].end >= to })
	return i < len(f.Comments) && f.Comments[i].start <= from
}

// at returns the statement that holds a byte, or -1.
func (x *sourceIndex) at(at uint) int {
	i := sort.Search(len(x.all), func(i int) bool { return x.all[i].to > at })
	if i < len(x.all) && x.all[i].from <= at {
		return i
	}
	return -1
}

// names visits the names that a node reads or binds, by the adapter's Name. A type in
// quotes, 'List[Item]', has several.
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
			if f.Name(n, parent, cursor.FieldName()) {
				for _, name := range strings.FieldsFunc(n.Utf8Text(f.Src), func(r rune) bool { return r != '_' && r != '$' && !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
					visit(name, n.StartByte())
				}
			}
			walk(kind)
		}
		cursor.GotoParent()
	}
	walk(n.Kind())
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
