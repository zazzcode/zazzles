package parse

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// RelevantSourceStatementLimit is the largest number of statements that one call
// of RelevantClosure selects.
const RelevantSourceStatementLimit = 64

// SQLTextBodyLeftOut stands in the text for the model after the first lines of
// a statement whose rest was left out. It is no code and no comment in any
// language, so it is the same in each of them and survives comment masking.
const SQLTextBodyLeftOut = "[body left out]"

// SQLTextEvidenceKinds are the context kinds the judge sends for a SQL text record.
var SQLTextEvidenceKinds = map[string]bool{"handler": true, "invoked_callable": true, "helper_definition": true, "selected_callable": true,
	"validation_schema": true, "validation_control": true, "condition_helper": true, "referenced_definition": true, SQLTextSourceExcerptKind: true}

// sqlTextPlaceKinds are context kinds that the judge does not send by themselves:
// they reach the request as the source of their file.
var sqlTextPlaceKinds = map[string]bool{"middleware_handler": true, "middleware_registration": true, "http_hook": true}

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
	// Entries are the byte ranges of the top-level statements that are an entry,
	// such as a route with its handler, and nothing more.
	Entries [][2]int
	// Comments are the comments of the file. With them a block carries its text
	// for the model with the comment prose blanked, as other evidence does.
	Comments []SourceComment
	// Hash is the digest of Src, when the caller has it.
	Hash string
}

// RelevantClosure returns the least source that a place depends on by name in its
// own file: the top-level statement that holds the place, the top-level statements
// that bind the names it reads at file level, and so on for those. It is what is
// added to the lines around a place when RelevantSource has no selection. A name with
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
	first := topLevelStatement(f.Root, uint(sp.StartByte))
	if first == nil || first.EndByte() < uint(sp.EndByte) {
		return nil, false
	}
	selected, seen := []*sitter.Node{first}, map[uint]bool{first.StartByte(): true}
	var lines []sourceLines
	total := 0
	for i := 0; i < len(selected); i++ {
		from, to := f.wholeLines(selected[i])
		if total += to - from; total > SQLTextExcerptWholeFileLimit {
			return nil, false
		}
		lines = append(lines, sourceLines{from: from, to: to})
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

// sourceLines is a byte range of whole lines. cut says that they are the first
// lines of a statement whose rest is left out.
type sourceLines struct {
	from, to int
	cut      bool
}

// blocks builds the excerpts of line ranges: in file order, with ranges that
// overlap, touch or have only blank lines between them joined. Nothing is joined
// over a body that is left out: the lines of a block follow each other in the
// file, and the next block has its own first line.
func (f SourceFile) blocks(file string, lines []sourceLines) (blocks []analysis.Evidence) {
	if len(lines) == 0 {
		return nil
	}
	slices.SortFunc(lines, func(a, b sourceLines) int { return cmp.Or(a.from-b.from, a.to-b.to) })
	merged := lines[:1]
	for _, l := range lines[1:] {
		last := &merged[len(merged)-1]
		if l.from > last.to && (last.cut || len(bytes.TrimSpace(f.Src[last.to:l.from])) > 0) {
			merged = append(merged, l)
			continue
		}
		if l.to >= last.to {
			last.cut = l.cut || l.to == last.to && last.cut
			last.to = l.to
		}
	}
	hash := f.Hash
	if hash == "" {
		hash = fmt.Sprintf("%x", sha256.Sum256(f.Src))
	}
	line, counted := 1, 0
	for _, l := range merged {
		line += bytes.Count(f.Src[counted:l.from], []byte("\n"))
		end := line + bytes.Count(f.Src[l.from:l.to], []byte("\n"))
		e := analysis.Evidence{Kind: SQLTextSourceExcerptKind, Text: string(f.Src[l.from:l.to]), SHA256: hash, ModelText: f.modelText(l.from, l.to),
			Span: analysis.Span{File: file, StartLine: line, EndLine: end, StartByte: l.from, EndByte: l.to}}
		if l.cut {
			e.ModelText = strings.TrimRight(sentText(e), " \t\r") + " " + SQLTextBodyLeftOut
		}
		blocks = append(blocks, e)
		line, counted = end, l.to
	}
	return blocks
}

// sentText is what the model gets of an excerpt.
func sentText(e analysis.Evidence) string {
	if e.ModelText != "" {
		return e.ModelText
	}
	return e.Text
}

func sentBytes(blocks []analysis.Evidence) (n int) {
	for _, b := range blocks {
		n += len(sentText(b))
	}
	return n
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

// RelevantSource returns the source of a file for a record with places in it. A
// file of at most limit bytes comes whole. Of a larger one two kinds of top-level
// statement are cut to their first lines (firstLines), and nothing else:
//
//   - a statement that is one function and nothing more, when no statement that
//     stays reads its name. A definition that is exported, decorated or assigned
//     stays.
//   - a statement that is another entry and nothing more (Entries), when no
//     statement that stays reads a name that it binds or writes.
//
// A cut statement can matter all the same: another file can call the function,
// or it can register a check. That is not decided here. The first lines and
// SQLTextBodyLeftOut show the model that it is there.
//
// Everything else at file level stays, read or not. Comments between statements
// are left out of a larger file.
//
// ok is false when there is no selection: the file is larger and did not parse
// without errors, no top-level statement holds a place, or the result exceeds
// limit bytes.
func RelevantSource(f SourceFile, file string, places []analysis.Span, limit int) (blocks []analysis.Evidence, ok bool) {
	if len(f.Src) <= limit {
		return f.blocks(file, []sourceLines{{to: len(f.Src)}}), true
	}
	if f.Root == nil || f.Root.HasError() {
		return nil, false
	}
	// waiting holds the statements that stay only when something that stays reads
	// a name that they bind or write, by the place of the statement.
	waiting, stays := map[uint]*sitter.Node{}, []*sitter.Node{}
	held := make([]bool, len(places))
	for i := uint(0); i < f.Root.NamedChildCount(); i++ {
		s := f.Root.NamedChild(i)
		from, to := s.StartByte(), s.EndByte()
		own := false
		for i, p := range places {
			if p.StartByte < int(to) && int(from) < p.EndByte {
				own, held[i] = true, true
			}
		}
		switch {
		case own:
			stays = append(stays, s)
		case s.Kind() == "comment" || len(bytes.Trim(f.Src[from:to], "; \t\r\n")) == 0:
		case slices.Contains(f.Entries, [2]int{int(from), int(to)}) || f.Bindings.function(from, to):
			waiting[from] = s
		default:
			stays = append(stays, s)
		}
	}
	if slices.Contains(held, false) {
		return nil, false
	}
	var lines []sourceLines
	total := 0
	for i := 0; i < len(stays); i++ {
		from, to := f.wholeLines(stays[i])
		if total += to - from; total > limit {
			return nil, false
		}
		lines = append(lines, sourceLines{from: from, to: to})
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
	for _, s := range waiting {
		lines = append(lines, f.firstLines(s))
	}
	blocks = f.blocks(file, lines)
	return blocks, sentBytes(blocks) <= limit
}

// firstLines returns the lines of a statement down to the one on which its last
// outermost function begins: the def line under its decorators, the registration
// of a route down to its handler. A statement with no function gives its first
// line. A statement that ends there is not cut.
func (f SourceFile) firstLines(n *sitter.Node) sourceLines {
	at := n.StartByte()
	functions := f.Bindings.functions
	if i := sort.Search(len(functions), func(i int) bool { return functions[i][0] >= n.EndByte() }); i > 0 && functions[i-1][0] > at {
		at = functions[i-1][0]
	}
	from, to := f.wholeLines(n)
	if i := bytes.IndexByte(f.Src[at:to], '\n'); i >= 0 {
		return sourceLines{from, int(at) + i, true}
	}
	return sourceLines{from: from, to: to}
}

// sourcePlace is a place of a record whose file is sent. A needed place is in the
// request in any case: the operation (rank 0), and what no other evidence that is
// sent shows (rank 1).
type sourcePlace struct {
	span analysis.Span
	rank int
}

// sourceAround is what is sent of a file with no selection: the lines around each
// needed place, and what the places depend on by name (RelevantClosure) while that
// fits limit bytes.
func (f SourceFile) sourceAround(file string, places []sourcePlace, limit int) []analysis.Evidence {
	var lines []sourceLines
	seen, total := map[sourceLines]bool{}, 0
	for _, p := range places {
		if p.rank < 2 {
			_, from, to := sqlTextWindow(f.Src, p.span)
			lines = append(lines, sourceLines{from: from, to: to})
		}
		blocks, _ := RelevantClosure(f, p.span)
		var more []sourceLines
		size := 0
		for _, b := range blocks {
			if l := (sourceLines{from: b.Span.StartByte, to: b.Span.EndByte}); !seen[l] {
				more, size = append(more, l), size+l.to-l.from
			}
		}
		if total+size > limit {
			continue
		}
		total += size
		for _, l := range more {
			seen[l] = true
		}
		lines = append(lines, more...)
	}
	return f.blocks(file, lines)
}

// AttachSQLTextSource adds to a SQL text record the source that the judge sends,
// which reads no file: that of the file of the operation, and of each file with a
// source, a transfer, a call of the path, a definition that the text was read
// through (definitions), or other evidence of the record. file returns a parsed
// file of the project.
//
// The file of the operation gets SQLTextExcerptWholeFileLimit bytes, and all other
// files together get as many, in this order: along the call path, then by name. A
// file for which that is too little gets less, and a gap returned here says so:
// the caller adds it to the coverage of the record.
func AttachSQLTextSource(use *analysis.CandidateUse, definitions []analysis.Span, file func(name string) (SourceFile, bool)) (gaps []analysis.Gap) {
	places := map[string][]sourcePlace{}
	add := func(sp analysis.Span, rank int) {
		if sp.File != "" && sp.EndByte > sp.StartByte && !slices.Contains(places[sp.File], sourcePlace{sp, rank}) {
			places[sp.File] = append(places[sp.File], sourcePlace{sp, rank})
		}
	}
	need := func(sp analysis.Span) {
		if !SQLTextCovered(use.Context, sp) {
			add(sp, 1)
		}
	}
	add(use.Sink.Span, 0)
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
			add(e.Span, 2)
		}
	}
	order = append(order, slices.Sorted(maps.Keys(places))...)
	left := SQLTextExcerptWholeFileLimit // for the other files
	for i, name := range order {
		f, ok := file(name)
		if !ok || len(places[name]) == 0 || slices.Contains(order[:i], name) {
			continue
		}
		at := places[name]
		slices.SortFunc(at, func(a, b sourcePlace) int {
			return cmp.Or(a.rank-b.rank, a.span.StartByte-b.span.StartByte, a.span.EndByte-b.span.EndByte)
		})
		limit := SQLTextExcerptWholeFileLimit
		if i > 0 {
			limit = max(left, 0)
		}
		spans := make([]analysis.Span, 0, len(at))
		for _, p := range at {
			spans = append(spans, p.span)
		}
		blocks, ok := RelevantSource(f, name, spans, limit)
		if !ok {
			blocks = f.sourceAround(name, at, limit)
		}
		if i > 0 {
			left -= sentBytes(blocks)
		}
		use.Context = append(use.Context, blocks...)
		if !ok || limit < len(f.Src) && len(f.Src) <= SQLTextExcerptWholeFileLimit {
			gaps = append(gaps, analysis.Gap{Kind: "evidence_omitted_for_size", At: at[0].span, Detail: fmt.Sprintf(
				"The source of %s was not sent whole: its excerpts hold %d of %d bytes. The file of the operation gets %d bytes, and all other files of the record together get as many. Code of this file that is not in an excerpt is neither absent nor safe.",
				name, sentBytes(blocks), len(f.Src), SQLTextExcerptWholeFileLimit)})
		}
	}
	return gaps
}

// SQLTextCovered reports evidence that the judge sends and that holds a place.
func SQLTextCovered(context []analysis.Evidence, sp analysis.Span) bool {
	return slices.ContainsFunc(context, func(e analysis.Evidence) bool {
		return SQLTextEvidenceKinds[e.Kind] && e.Span.File == sp.File && e.Span.StartByte <= sp.StartByte && e.Span.EndByte >= sp.EndByte
	})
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
