package parse

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"unicode"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// RelevantSourceStatementLimit is the largest number of statements that one call
// of RelevantClosure selects.
const RelevantSourceStatementLimit = 64

// SQLTextNotShown begins the one line that stands, once for a file, for its
// statements that no excerpt holds in full: the top-level ones, and those of a function
// that is sent in part (SourceFile.open). Their names and "]" follow. It is no code
// and no comment in any language, so it is the same in each of them.
const SQLTextNotShown = "[not shown in full in this file: "

// SQLTextNamesLimit is how many bytes of names that line gets, beside
// SQLTextExcerptWholeFileLimit for the source. About 150 names fit.
const SQLTextNamesLimit = 2000

// SQLTextEvidenceKinds are the context kinds the judge sends for a SQL text record.
var SQLTextEvidenceKinds = map[string]bool{"handler": true, "invoked_callable": true, "helper_definition": true, "selected_callable": true,
	"validation_schema": true, "validation_control": true, "condition_helper": true, "referenced_definition": true, SQLTextSourceExcerptKind: true}

// sqlTextPlaceKinds are context kinds that the judge does not send by themselves:
// they reach the request as the source of their file.
var sqlTextPlaceKinds = map[string]bool{"middleware_handler": true, "middleware_registration": true, "http_hook": true,
	"router_mount": true, "mount_binding": true, "route_registration": true, "registration": true, "function_reference": true}

// sqlTextMountKinds are the places that lead a request to the handler of a record: what
// mounts its router, what registers its route, and, for a function with no route that the
// scanner reads, what hands that function to other code (function_reference). Each names
// the router or the handler of the record, or is a route before it in the same file. A
// function_reference can be a call that does not run the handler, such as log(entry).
var sqlTextMountKinds = map[string]bool{"router_mount": true, "mount_binding": true, "route_registration": true, "registration": true, "function_reference": true}

// EntryRoute is what the reader of an entry states about the requests that reach
// it. Path is "" unless the source has it as literal text, and Method is "" or
// "ALL" when it is not limited. Router names the router of a path whose prefix was
// not read: two such paths can be compared only when they are on the same one.
type EntryRoute struct{ Method, Path, Router string }

// EntryStatement is the byte range of a top-level statement that is an entry, such
// as a route with its handler, and nothing more. A statement with several routes
// has one for each.
type EntryStatement struct {
	From, To int
	EntryRoute
}

// pathParameter is a path segment that takes any one segment of a request: :id,
// <id>, <int:id>, {id}. A converter that is not listed can take a slash too.
var pathParameter = regexp.MustCompile(`^(:\w+|<((string|str|int|float|uuid|slug):)?\w+>|\{\w+(:(str|int|float|uuid))?\})$`)

// apart reports that no request reaches both entries: the methods differ, or the
// paths have another number of segments or another literal one at the same place.
// Whatever is not known counts as reached.
func (a EntryRoute) apart(b EntryRoute) bool {
	limited := func(method string) bool { return method != "" && method != "ALL" }
	if limited(a.Method) && limited(b.Method) && a.Method != b.Method {
		return true
	}
	if a.Router != b.Router || a.Path == "" || b.Path == "" {
		return false
	}
	// Frameworks differ on case and on a slash at the end, so neither makes two
	// paths differ here.
	split := func(path string) []string { return strings.Split(strings.ToLower(strings.Trim(path, "/")), "/") }
	as, bs := split(a.Path), split(b.Path)
	// Any other sign that a framework reads as a pattern can take any path.
	open := func(segment string) bool {
		return strings.ContainsAny(segment, "*:<>{}()[]?+|^$\\%#") && !pathParameter.MatchString(segment)
	}
	if slices.ContainsFunc(as, open) || slices.ContainsFunc(bs, open) {
		return false
	}
	return !slices.EqualFunc(as, bs, func(a, b string) bool {
		return a == b || pathParameter.MatchString(a) || pathParameter.MatchString(b)
	})
}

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

// RelevantClosure returns the least source that a place depends on by name in its
// own file: the top-level statement that holds the place, the top-level statements
// that bind the names it reads at file level, and so on for those. It is what is
// added to the lines around a place when slice has no selection. A name with
// several such bindings brings each of them: which one holds is not decided here. A name that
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
	if f.index == nil {
		f = f.Indexed()
	}
	first := f.index.at(uint(sp.StartByte))
	if first < 0 || f.index.all[first].to < uint(sp.EndByte) {
		return nil, false
	}
	var lines []sourceLines
	total := 0
	selected := f.index.follow([]int{first}, 0, map[int]bool{first: true}, RelevantSourceStatementLimit)
	for _, i := range selected {
		l := f.wholeLines(f.index.all[i])
		total += l.to - l.from
		lines = append(lines, l)
	}
	if len(selected) > RelevantSourceStatementLimit || total > SQLTextExcerptWholeFileLimit {
		return nil, false
	}
	return f.blocks(sp.File, lines), true
}

// follow adds to list each statement that binds or writes a name that one of its
// statements from i on reads, and so on, until there are more than limit. The nearest
// come first. seen has what is selected already.
func (x *sourceIndex) follow(list []int, i int, seen map[int]bool, limit int) []int {
	for ; i < len(list) && len(list) <= limit; i++ {
		for _, name := range x.all[list[i]].names {
			for _, b := range x.binders[name] {
				if !seen[b] {
					seen[b] = true
					list = append(list, b)
				}
			}
		}
	}
	return list
}

// sourceLines is a byte range of whole lines.
type sourceLines struct{ from, to int }

// blocks builds the excerpts of line ranges: in file order, with ranges that
// overlap, touch or have only blank lines between them joined.
func (f SourceFile) blocks(file string, lines []sourceLines) (blocks []analysis.Evidence) {
	if len(lines) == 0 {
		return nil
	}
	lines = slices.Clone(lines)
	slices.SortFunc(lines, func(a, b sourceLines) int { return cmp.Or(a.from-b.from, a.to-b.to) })
	merged := lines[:1]
	for _, l := range lines[1:] {
		last := &merged[len(merged)-1]
		if l.from > last.to && len(bytes.TrimSpace(f.Src[last.to:l.from])) > 0 {
			merged = append(merged, l)
			continue
		}
		last.to = max(last.to, l.to)
	}
	line, counted := 1, 0
	for _, l := range merged {
		line += bytes.Count(f.Src[counted:l.from], []byte("\n"))
		end := line + bytes.Count(f.Src[l.from:l.to], []byte("\n"))
		blocks = append(blocks, analysis.Evidence{Kind: SQLTextSourceExcerptKind, Text: string(f.Src[l.from:l.to]), SHA256: f.Hash, ModelText: f.modelText(l.from, l.to),
			Span: analysis.Span{File: file, StartLine: line, EndLine: end, StartByte: l.from, EndByte: l.to}})
		line, counted = end, l.to
	}
	return blocks
}

// sent is what the model gets of a byte range.
func (f SourceFile) sent(from, to int) string {
	return sentText(analysis.Evidence{Text: string(f.Src[from:to]), ModelText: f.modelText(from, to)})
}

// sentText is what the model gets of an excerpt.
func sentText(e analysis.Evidence) string {
	if e.ModelText != "" {
		return e.ModelText
	}
	return e.Text
}

// sentBytes is about what the excerpts take in a request. Each one has a file, a
// line and quotes around it, which count for more than the text when it is short.
func sentBytes(blocks []analysis.Evidence) (n int) {
	for _, b := range blocks {
		n += len(sentText(b)) + len(b.Span.File) + 60
	}
	return n
}

// sentAnyway returns the byte ranges of a file that the evidence of a record shows. The
// judge sends them whatever the slice is, so what they hold is not named as left out.
func sentAnyway(file string, context []analysis.Evidence) (ranges []sourceLines) {
	for _, e := range context {
		if sp := e.Span; SQLTextEvidenceKinds[e.Kind] && sp.File == file && sp.EndByte > sp.StartByte && len(e.Text) == sp.EndByte-sp.StartByte {
			ranges = append(ranges, sourceLines{sp.StartByte, sp.EndByte})
		}
	}
	return ranges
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

// runsBefore reports a statement that can run before the request of a record. In an
// opened function only what comes before the last place of sqlTextMountKinds in it can.
// mounts has that one by block.
func (x *sourceIndex) runsBefore(i int, mounts map[uint]int) bool {
	s := x.all[i]
	return s.block == 0 || i < mounts[s.block]
}

// slice returns the source of a file for a record with places in it. The unit is
// the top-level statement, or the statement of a function that opened has taken
// apart. One is sent whole or not at all. Sent are, in this order:
//
//   - the statements with a place, the needed ones first;
//   - those that do not only define something, such as app.use(check), and
//   - the other entries that the request of the record may reach too (EntryRoute.apart),
//     both only when they can run before it (runsBefore).
//
// Directly after each statement comes what binds or writes a name that it reads, and so
// on, before the next statement (after the needed ones together).
//
// The selection is not complete, because other files and frameworks call code that
// the file does not name. So notShown names what is left out.
//
// When that exceeds limit bytes, statements are left
// out from the end of that order until it fits, and cut is true. A statement with a
// needed place is never left out. ok is false when there is no selection: the file did
// not parse without errors, no statement holds a place, or the needed ones alone exceed
// limit.
func (f SourceFile) slice(file string, places []sourcePlace, entry EntryRoute, limit int) (blocks []analysis.Evidence, cut, ok bool) {
	if f.Root == nil || f.Root.HasError() {
		return nil, false, false
	}
	x := f.index
	seen, mounts := map[int]bool{}, map[uint]int{}
	var near, others []int // others are the statements of the places that are not needed
	for _, p := range places {
		held := false
		for i := sort.Search(len(x.all), func(i int) bool { return int(x.all[i].to) > p.span.StartByte }); i < len(x.all) && int(x.all[i].from) < p.span.EndByte; i++ {
			held = true
			if sqlTextMountKinds[p.kind] {
				mounts[x.all[i].block] = max(mounts[x.all[i].block], i)
			}
			if p.rank >= 2 {
				others = append(others, i)
			} else if !seen[i] {
				seen[i] = true
				near = append(near, i)
			}
		}
		if !held {
			return nil, false, false
		}
	}
	needed := len(near)
	near = x.follow(near, 0, seen, len(x.all))
	take := func(i int) { // with what it reads
		if !seen[i] {
			seen[i] = true
			near = x.follow(append(near, i), len(near), seen, len(x.all))
		}
	}
	for _, i := range others {
		take(i)
	}
	reached := map[int]bool{} // the entries, and whether the request may reach them
	for _, e := range f.Entries {
		if i := x.at(uint(e.From)); i >= 0 && x.all[i].from == uint(e.From) && x.all[i].to == uint(e.To) {
			reached[i] = reached[i] || !entry.apart(e.EntryRoute)
		}
	}
	for _, entries := range []bool{false, true} {
		for i := range x.all {
			may, isEntry := reached[i]
			if isEntry == entries && x.runsBefore(i, mounts) && (may || !isEntry && !x.all[i].defines) {
				take(i)
			}
		}
	}
	for {
		var lines []sourceLines
		for _, i := range near {
			lines = append(lines, f.wholeLines(x.all[i]))
		}
		blocks = f.blocks(file, lines)
		over := sentBytes(blocks) - limit
		if over <= 0 {
			return blocks, cut, true
		}
		if len(near) <= needed {
			return nil, true, false
		}
		cut = true
		for over > 0 && len(near) > needed {
			last := f.wholeLines(x.all[near[len(near)-1]])
			near, over = near[:len(near)-1], over-(last.to-last.from)
		}
	}
}

// notShown returns the line that names the statements of a file that neither one of its
// excerpts nor what is sent anyway holds in full: as many names as fit limit bytes, then
// the number of the others. A name that stands for several statements has their number: "app.use( ×3". A
// function that is sent in part is named before its statements that are left out. The
// line has no source text and stands where the last of the statements begins. A statement
// is named by the names it gives the file, by its routes, or by its first line.
func (f SourceFile) notShown(file string, blocks []analysis.Evidence, anyway []sourceLines, limit int) (line analysis.Evidence, ok bool) {
	last, b := -1, 0
	missing, inPart := make([]bool, len(f.index.all)), map[uint]bool{}
	for i, s := range f.index.all {
		at := f.wholeLines(s)
		for b < len(blocks) && blocks[b].Span.EndByte < at.to {
			b++
		}
		missing[i] = (b == len(blocks) || blocks[b].Span.StartByte > at.from) &&
			!slices.ContainsFunc(anyway, func(l sourceLines) bool { return l.from <= int(s.from) && int(s.to) <= l.to })
		inPart[s.block] = inPart[s.block] || missing[i]
	}
	routes := map[uint][]string{} // the entries by the start of their statement
	for _, e := range f.Entries {
		if e.Path != "" {
			routes[uint(e.From)] = append(routes[uint(e.From)], e.Method+" "+e.Path)
		}
	}
	first := f.firstLines()
	var labels []string
	count := map[string]int{} // the statements of a label
	for i, s := range f.index.all {
		if !missing[i] && (s.opens == 0 || !inPart[s.opens]) {
			continue
		}
		last = int(s.from)
		own := s.binds
		if len(own) == 0 {
			own = routes[s.from]
		}
		if len(own) == 0 {
			own = first[i : i+1]
		}
		own = shortLabels(own)
		for j, label := range own {
			if slices.Contains(own[:j], label) {
				continue
			}
			if count[label]++; count[label] == 1 {
				labels = append(labels, label)
			}
		}
	}
	if last < 0 {
		return line, false
	}
	var names []string
	others := 0
	for _, label := range labels {
		name, n := label, count[label]
		if n > 1 {
			name = fmt.Sprintf("%s ×%d", label, n)
		}
		if label == "" || len(name)+2 > limit {
			others += n
			continue
		}
		names, limit = append(names, name), limit-len(name)-2
	}
	if others > 0 {
		names = append(names, fmt.Sprintf("… +%d", others))
	}
	at := 1 + bytes.Count(f.Src[:last], []byte("\n"))
	return analysis.Evidence{Kind: SQLTextSourceExcerptKind, SHA256: f.Hash, ModelText: SQLTextNotShown + strings.Join(names, ", ") + "]",
		Span: analysis.Span{File: file, StartLine: at, EndLine: at, StartByte: last, EndByte: last}}, true
}

// firstLines returns, for each statement that gives the file no name, its first line up
// to a string, so that no text of a string or comment is a name. It is read once for a file.
func (f SourceFile) firstLines() []string {
	x := f.index
	x.firstOnce.Do(func() {
		x.first = make([]string, len(x.all))
		for i, s := range x.all {
			if len(s.binds) == 0 {
				text := f.sent(int(s.from), int(s.to))
				x.first[i] = text[:strings.IndexAny(text+"\n", "\n\"'`")]
			}
		}
	})
	return x.first
}

// shortLabels returns names on one line, of at most 60 characters.
func shortLabels(names []string) []string {
	out := make([]string, len(names))
	for i, name := range names {
		short := []rune(strings.Join(strings.Fields(name), " "))
		out[i] = string(short[:min(len(short), 60)])
	}
	return out
}

// sourcePlace is a place of a record whose file is sent. A needed place is in the
// request in any case: the operation (rank 0), and what no other evidence that is
// sent shows (rank 1). kind is that of the evidence when it is one of sqlTextPlaceKinds.
type sourcePlace struct {
	span analysis.Span
	rank int
	kind string
}

// sourceAround is what is sent of a file with no selection: the lines around each
// needed place, and what each place depends on by name (RelevantClosure) if all that
// fits limit bytes.
func (f SourceFile) sourceAround(file string, places []sourcePlace, limit int) []analysis.Evidence {
	var lines []sourceLines
	for _, p := range places {
		if p.rank < 2 {
			_, from, to := sqlTextWindow(f.Src, p.span)
			lines = append(lines, sourceLines{from, to})
		}
	}
	for _, p := range places {
		more := slices.Clone(lines)
		blocks, _ := RelevantClosure(f, p.span)
		for _, b := range blocks {
			more = append(more, sourceLines{b.Span.StartByte, b.Span.EndByte})
		}
		if sentBytes(f.blocks(file, more)) <= limit {
			lines = more
		}
	}
	return f.blocks(file, lines)
}

// AttachSQLTextSource adds to a SQL text record the source that the judge sends,
// which reads no file: that of the file of the operation, and of each file with a
// source, a transfer, a call of the path, a definition that the text was read
// through (definitions), or other evidence of the record. entry is the route of the
// record, and file returns a parsed file of the project. Of each file the record
// gets a slice (SourceFile.slice) and the names of the rest (notShown). A function that is
// there only because it mounts the router or registers the route gives its part before
// that (opened).
//
// The file of the operation gets SQLTextExcerptWholeFileLimit bytes of source and
// SQLTextNamesLimit bytes of names, and all other files together get as many, in this
// order: along the call path, then by name. The names have their own limit so that
// they never take the place of source. A file that is cut, or that gives no statements,
// has a gap that says so when code of it is left out (shownWhole): the caller adds it to the coverage of the record.
func AttachSQLTextSource(use *analysis.CandidateUse, definitions []analysis.Span, entry EntryRoute, file func(name string) (SourceFile, bool)) (gaps []analysis.Gap) {
	places := map[string][]sourcePlace{}
	add := func(sp analysis.Span, rank int, kind string) {
		if !sqlTextPlaceKinds[kind] {
			kind = ""
		}
		if p := (sourcePlace{sp, rank, kind}); sp.File != "" && sp.EndByte > sp.StartByte && !slices.Contains(places[sp.File], p) {
			places[sp.File] = append(places[sp.File], p)
		}
	}
	need := func(sp analysis.Span) {
		if !SQLTextCovered(use.Context, sp) {
			add(sp, 1, "")
		}
	}
	add(use.Sink.Span, 0, "")
	for _, d := range use.Dependencies {
		need(d.Source.Span)
		for _, t := range d.Transfers {
			need(t.Span)
		}
	}
	order := []string{use.Sink.Span.File}
	for _, call := range use.CallPath {
		need(call.Span)
		order = append(order, call.Span.File)
	}
	for _, sp := range definitions {
		need(sp)
	}
	for _, e := range use.Context {
		if SQLTextEvidenceKinds[e.Kind] || sqlTextPlaceKinds[e.Kind] {
			add(e.Span, 2, e.Kind)
		}
	}
	order = append(order, slices.Sorted(maps.Keys(places))...)
	type budget struct{ source, names int }
	full := budget{SQLTextExcerptWholeFileLimit, SQLTextNamesLimit}
	budgets := [2]budget{full, full} // for the file of the operation, and for the others
	for i, name := range order {
		f, ok := file(name)
		if !ok || len(places[name]) == 0 || slices.Contains(order[:i], name) {
			continue
		}
		at := places[name]
		slices.SortFunc(at, func(a, b sourcePlace) int {
			return cmp.Or(a.rank-b.rank, a.span.StartByte-b.span.StartByte, a.span.EndByte-b.span.EndByte)
		})
		left := &budgets[min(i, 1)]
		if f.index == nil {
			f = f.Indexed()
		}
		f = f.opened(at)
		anyway := sentAnyway(name, use.Context)
		blocks, cut, ok := f.slice(name, at, entry, left.source)
		if !ok {
			blocks = f.sourceAround(name, at, left.source)
		}
		left.source = max(0, left.source-sentBytes(blocks))
		use.Context = append(use.Context, blocks...)
		if line, some := f.notShown(name, blocks, anyway, left.names); some {
			left.names = max(0, left.names-len(line.ModelText))
			use.Context = append(use.Context, line)
		}
		if (cut || !ok) && !f.shownWhole(blocks) {
			detail := fmt.Sprintf("Only a part of %s is in the excerpts: the scanner could not cut the file into statements, so it took the lines around each place.", name)
			if cut {
				detail = fmt.Sprintf("The source of %s was cut to fit: its excerpts take %d bytes and the file has %d. The file of the operation gets %d bytes, and all other files of the record together get as many.",
					name, sentBytes(blocks), len(f.Src), SQLTextExcerptWholeFileLimit)
			}
			gaps = append(gaps, analysis.Gap{Kind: "evidence_omitted_for_size", At: at[0].span,
				Detail: detail + " Code of this file that is not in an excerpt is neither absent nor safe."})
		}
	}
	return gaps
}

// shownWhole reports that blocks, which are in file order, leave out no code of the file:
// each byte outside them is white space or part of a comment (f.Comments, docstrings
// included), whose prose is blanked in what the model gets wherever it stands.
func (f SourceFile) shownWhole(blocks []analysis.Evidence) bool {
	from := 0
	for _, b := range blocks {
		if strings.TrimSpace(f.sent(from, b.Span.StartByte)) != "" {
			return false
		}
		from = b.Span.EndByte
	}
	return strings.TrimSpace(f.sent(from, len(f.Src))) == ""
}

// SQLTextCovered reports evidence that the judge sends and that holds a place.
func SQLTextCovered(context []analysis.Evidence, sp analysis.Span) bool {
	return slices.ContainsFunc(context, func(e analysis.Evidence) bool {
		return SQLTextEvidenceKinds[e.Kind] && e.Span.File == sp.File && e.Span.StartByte <= sp.StartByte && e.Span.EndByte >= sp.EndByte
	})
}

// wholeLines returns the lines of a statement, without the last line break.
func (f SourceFile) wholeLines(s sourceStatement) sourceLines {
	from, to := int(s.from), int(s.to)
	for to > from && f.Src[to-1] == '\n' {
		to--
	}
	from = bytes.LastIndexByte(f.Src[:from], '\n') + 1
	if i := bytes.IndexByte(f.Src[to:], '\n'); i >= 0 {
		return sourceLines{from, to + i}
	}
	return sourceLines{from, len(f.Src)}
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
