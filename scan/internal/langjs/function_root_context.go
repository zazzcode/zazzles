package langjs

import (
	"bytes"
	"cmp"
	"fmt"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// The code around a root is evidence within one budget, whatever its kind: what the root
// inherits from the flow around it (control statements, helpers, the location and the
// registration of an entry around it), the functions and statements around it, the
// statements that hand it, and the statements of the functions around it that name a name
// that it uses. A part that encloses the root is cut to its head; another part stays whole
// when it fits, else its first line. What the budget cuts or leaves out is named in one
// work_limit gap. The root itself is shown whole. 2,100 handlers in one function, or in one
// try in it, each carried that whole function or statement: 4 GB and 963 MB of findings.
const (
	aroundLines = 40
	aroundBytes = 4096
)

// aroundBudget collects the evidence of the code around one root.
type aroundBudget struct {
	x            *rootSearch
	lines, bytes int
	out          []analysis.Evidence
	shown        map[placeKey]bool
	cut, left    []analysis.Span // the parts cut to their first line, and left out
}

// put adds the source from start to end of m as evidence: whole when it fits, else its
// first line, else nothing; the gap names what was cut or left out.
func (b *aroundBudget) put(m *sourceModule, kind string, start, end uint) {
	for end > start && (m.src[end-1] == ' ' || m.src[end-1] == '\t' || m.src[end-1] == '\n' || m.src[end-1] == '\r') {
		end--
	}
	if end <= start || b.shown[placeKey{m.file, int(start), int(end)}] {
		return
	}
	for _, e := range b.out { // already shown in a larger part
		if e.Span.File == m.file && e.Span.StartByte <= int(start) && int(end) <= e.Span.EndByte {
			return
		}
	}
	b.shown[placeKey{m.file, int(start), int(end)}] = true
	whole := analysis.Span{File: m.file, StartByte: int(start), EndByte: int(end), StartLine: b.x.rowOf(m, start) + 1, EndLine: b.x.rowOf(m, end) + 1}
	if b.fits(whole) {
		b.out = append(b.out, m.excerpt(kind, start, end, uint(whole.StartLine-1), uint(whole.EndLine-1)))
		return
	}
	if first := min(end, m.lineEnd(start)); first < end {
		line := analysis.Span{File: m.file, StartByte: int(start), EndByte: int(first), StartLine: whole.StartLine, EndLine: whole.StartLine}
		if b.fits(line) {
			b.out = append(b.out, m.excerpt(kind, start, first, uint(line.StartLine-1), uint(line.EndLine-1)))
			b.cut = append(b.cut, whole)
			return
		}
	}
	b.left = append(b.left, whole)
}

func (b *aroundBudget) fits(at analysis.Span) bool {
	lines, size := at.EndLine-at.StartLine+1, at.EndByte-at.StartByte
	if lines > b.lines || size > b.bytes {
		return false
	}
	b.lines, b.bytes = b.lines-lines, b.bytes-size
	return true
}

// putEvidence adds evidence that the flow gave: of the file of the root, or of another one.
func (b *aroundBudget) putEvidence(e analysis.Evidence) {
	if m := b.x.set.modules[e.Span.File]; m != nil && e.Span.EndByte <= len(m.src) && e.Span.StartByte < e.Span.EndByte {
		b.put(m, e.Kind, uint(e.Span.StartByte), uint(e.Span.EndByte))
		return
	}
	if e.Span.EndLine-e.Span.StartLine+1 <= b.lines && len(e.Text) <= b.bytes {
		b.lines, b.bytes = b.lines-(e.Span.EndLine-e.Span.StartLine+1), b.bytes-len(e.Text)
		b.out = append(b.out, e)
		return
	}
	b.left = append(b.left, e.Span)
}

// aroundPrefix starts the gap of the budget of the code around a root.
var aroundPrefix = fmt.Sprintf("the code around this function is shown within %d lines and %d bytes; ", aroundLines, aroundBytes)

// aroundGap reports the gap of the budget of the code around a root.
func aroundGap(g analysis.Gap) bool {
	return g.Kind == "work_limit" && strings.HasPrefix(g.Detail, aroundPrefix)
}

// gap names what the budget cut or left out.
func (b *aroundBudget) gap(m *sourceModule, fn *sitter.Node) []analysis.Gap {
	if len(b.cut)+len(b.left) == 0 {
		return nil
	}
	places := func(spans []analysis.Span) string {
		var out []string
		for i, at := range spans {
			if i == 3 {
				out = append(out, fmt.Sprintf("and %d more", len(spans)-3))
				break
			}
			out = append(out, fmt.Sprintf("%s:%d", at.File, at.StartLine))
		}
		return strings.Join(out, ", ")
	}
	var parts []string
	if len(b.cut) > 0 {
		parts = append(parts, "cut to its first line: "+places(b.cut))
	}
	if len(b.left) > 0 {
		parts = append(parts, "not shown: "+places(b.left))
	}
	return []analysis.Gap{{Kind: "work_limit", At: parse.Span(m.file, fn),
		Detail: aroundPrefix + strings.Join(parts, "; ")}}
}

// aroundContext is the evidence of the code around the root fn, within one budget, and the
// gap of what the budget cut or left out. inherited is what the flow around it gave;
// handing are the calls of the language that get the root by its name. In this order, the
// nearest first: the heads of the functions and statements that enclose the root, the
// statements that hand it, the statements of the functions around it that write a name that
// the root or the statement that hands it uses, the other statements there that use such a
// name that a function around writes, and what the flow gave that does not enclose the
// root. What the flow gave that encloses the root is shown by its head.
func (x *rootSearch) aroundContext(m *sourceModule, fn *sitter.Node, inherited []analysis.Evidence, handing []originRef) ([]analysis.Evidence, []analysis.Gap) {
	b := &aroundBudget{x: x, lines: aroundLines, bytes: aroundBytes, shown: map[placeKey]bool{}}
	// The way down from the file to the root.
	var path []*sitter.Node
	for n := fn; n != nil; n = n.Parent() {
		path = append(path, n)
	}
	slices.Reverse(path)
	marked := func(n *sitter.Node) bool {
		return aFunction(n) || statementNode(n) || n.Kind() == "switch_case" || n.Kind() == "switch_default"
	}
	var heads [][2]uint
	absorbed := map[int]bool{}
	for i := 1; i < len(path)-1; i++ {
		if marked(path[i]) && !absorbed[i] {
			segments, with := x.headOf(m, path, i, marked)
			heads, absorbed[with] = append(heads, segments...), true
		}
	}
	slices.Reverse(heads) // the nearest first, for the budget
	// The statement that holds the root, as handing statement: its names are wanted too.
	var holder *sitter.Node
	for i := len(path) - 2; i >= 1 && holder == nil; i-- {
		if aFunction(path[i]) {
			break
		}
		if statementNode(path[i]) {
			holder = path[i]
		}
	}
	for _, h := range heads {
		kind := "control_statement"
		if holder != nil && h[0] >= holder.StartByte() && h[1] <= holder.EndByte() {
			kind = "function_reference"
		}
		for _, p := range path[:len(path)-1] {
			if aFunction(p) && h[0] <= p.StartByte() && p.StartByte() < h[1] {
				kind = "invoked_callable" // the head of a function around
			}
		}
		b.put(m, kind, h[0], h[1])
	}
	for _, call := range handing {
		if stmt := statementAround(call.n); stmt != nil {
			b.put(call.m, "function_reference", stmt.StartByte(), stmt.EndByte())
		}
	}
	// The statements of the functions around that name a name that is used.
	wanted := map[string]bool{}
	own := map[string]bool{"this": true}
	for _, p := range parameterPatterns(fn) {
		for _, name := range patternNames(p, m.src) {
			own[name] = true
		}
	}
	for _, name := range x.namesIn(m, fn) {
		wanted[name] = !own[name]
	}
	if holder != nil {
		for _, name := range x.ownNames(m, holder, fn) {
			wanted[name] = wanted[name] || !own[name]
		}
	}
	// First the statements that write a wanted name (a declaration or an assignment), then
	// the other uses of a name that a function around writes, the nearest to the root first:
	// a name that no function around writes (exec, logger, console) needs no statement.
	written := map[string]bool{}
	for _, n := range path[:len(path)-1] { // a statement that holds the root: const get = (p) => ...
		if statementNode(n) {
			for _, name := range x.writtenNames(m, n) {
				written[name] = true
			}
		}
	}
	var naming [][]*sitter.Node // by function around, the nearest first
	for p := functionAround(fn); p != nil; p = functionAround(p) {
		for _, pattern := range parameterPatterns(p) {
			for _, name := range patternNames(pattern, m.src) {
				written[name] = true
			}
		}
		stmts := x.namingStatements(m, p, fn, wanted)
		slices.SortStableFunc(stmts, func(a, c *sitter.Node) int { return cmp.Compare(distance(a, fn), distance(c, fn)) })
		for _, stmt := range stmts {
			for _, name := range x.writtenNames(m, stmt) {
				written[name] = true
			}
		}
		naming = append(naming, stmts)
	}
	for _, stmts := range naming {
		for _, stmt := range stmts {
			if slices.ContainsFunc(x.writtenNames(m, stmt), func(name string) bool { return wanted[name] }) {
				b.put(m, "invoked_callable", stmt.StartByte(), stmt.EndByte())
			}
		}
	}
	for _, stmts := range naming {
		for _, stmt := range stmts {
			if slices.ContainsFunc(x.ownNames(m, stmt, nil), func(name string) bool { return wanted[name] && written[name] }) &&
				!slices.ContainsFunc(x.writtenNames(m, stmt), func(name string) bool { return wanted[name] }) {
				b.put(m, "invoked_callable", stmt.StartByte(), stmt.EndByte())
			}
		}
	}
	for _, e := range inherited {
		if e.Span.File == m.file && uint(e.Span.StartByte) <= fn.StartByte() && fn.EndByte() <= uint(e.Span.EndByte) {
			continue // it encloses the root: its head is shown above
		}
		b.putEvidence(e)
	}
	slices.SortStableFunc(b.out, func(a, c analysis.Evidence) int {
		return cmp.Or(cmp.Compare(a.Span.File, c.Span.File), cmp.Compare(a.Span.StartByte, c.Span.StartByte))
	})
	return b.out, b.gap(m, fn)
}

// headOf is the head of path[i], a function or a statement that encloses the root at the
// end of path: a function up to its body, a statement up to its block, or up to the next
// function or statement on the way, with what follows a function on its line, as the
// arguments after a callback. A clause on the way (catch, else, case) adds its own head. A
// function that starts on the first line of the statement is part of its head
// (const handle = async (req) => {, export function setup(opts) {): with is its index.
func (x *rootSearch) headOf(m *sourceModule, path []*sitter.Node, i int, marked func(*sitter.Node) bool) (out [][2]uint, with int) {
	headEnd := func(k int) uint { // of the function path[k], up to its body
		if body := path[k].ChildByFieldName("body"); body != nil && k+1 < len(path) && sameNode(path[k+1], body) {
			if body.Kind() == "statement_block" {
				return body.StartByte() + 1 // with its {
			}
			return body.StartByte()
		}
		return path[k+1].StartByte() // a function in a default value
	}
	n := path[i]
	if aFunction(n) {
		return [][2]uint{{n.StartByte(), headEnd(i)}}, -1
	}
	start := n.StartByte()
	for k := i + 1; k < len(path); k++ {
		c := path[k]
		switch {
		case marked(c) || k == len(path)-1:
			end, with := c.StartByte(), -1
			if aFunction(c) && k < len(path)-1 && x.rowOf(m, start) == x.rowOf(m, c.StartByte()) {
				end, with = headEnd(k), k
			}
			out = append(out, [2]uint{start, end})
			if aFunction(c) { // the rest of its line: the arguments after a callback
				if tail := min(n.EndByte(), m.lineEnd(c.EndByte())); tail > c.EndByte() && strings.Trim(string(m.src[c.EndByte():tail]), " \t\r),;}") != "" {
					out = append(out, [2]uint{c.EndByte(), tail})
				}
			}
			return out, with
		case blockNode(c):
			return append(out, [2]uint{start, c.StartByte() + 1}), -1
		case clauseNode(c):
			out = append(out, [2]uint{start, min(m.lineEnd(start), c.StartByte())})
			start = c.StartByte()
		}
	}
	return out, -1
}

// statementNode reports a statement or a declaration.
func statementNode(n *sitter.Node) bool {
	kind := n.Kind()
	return kind != "statement_block" && (strings.HasSuffix(kind, "_statement") || strings.HasSuffix(kind, "declaration"))
}

func blockNode(n *sitter.Node) bool {
	switch n.Kind() {
	case "statement_block", "class_body", "switch_body", "object", "array":
		return true
	}
	return false
}

func clauseNode(n *sitter.Node) bool {
	switch n.Kind() {
	case "catch_clause", "finally_clause", "else_clause", "switch_case", "switch_default":
		return true
	}
	return false
}

// statementAround is the statement that holds n.
func statementAround(n *sitter.Node) *sitter.Node {
	for ; n != nil; n = n.Parent() {
		if statementNode(n) {
			return n
		}
		if aFunction(n) {
			return nil
		}
	}
	return nil
}

// namingStatements are the statements of the function p, outside of the functions in it
// and of those that enclose the root fn, that name a wanted name in their own code: one
// closed rule for a declaration, a later assignment or any other use. A statement that
// writes a wanted name is taken, also in a function that it declares (function setMode(m)
// { mode = m; }). Another statement that hands a function written in it to a call is left
// out: it is the place of another root, as the other 2,099 handlers of
// bus.on('e1', (m) => ...) beside the root.
func (x *rootSearch) namingStatements(m *sourceModule, p, fn *sitter.Node, wanted map[string]bool) []*sitter.Node {
	var out []*sitter.Node
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		for i := uint(0); i < n.NamedChildCount(); i++ {
			c := n.NamedChild(i)
			switch {
			case c.StartByte() <= fn.StartByte() && fn.EndByte() <= c.EndByte():
				if !aFunction(c) {
					walk(c) // it encloses the root: the statements in it are of p too
				}
			case statementNode(c) && slices.ContainsFunc(x.writtenNames(m, c), func(name string) bool { return wanted[name] }):
				out = append(out, c) // it writes a wanted name, also in a function that it declares
			case statementNode(c) && !x.handsFunction(c) && slices.ContainsFunc(x.ownNames(m, c, nil), func(name string) bool { return wanted[name] }):
				out = append(out, c)
			}
		}
	}
	if body := p.ChildByFieldName("body"); body != nil {
		walk(body)
	}
	return out
}

// distance is the number of bytes between a statement and the root fn.
func distance(stmt, fn *sitter.Node) uint {
	if stmt.EndByte() <= fn.StartByte() {
		return fn.StartByte() - stmt.EndByte()
	}
	return stmt.StartByte() - fn.EndByte()
}

// writtenNames lists, once for a statement, the names that its own code writes: those that
// it declares (const allow = ..., let mode, function run() {}) or assigns (mode = ...,
// ({ a } = o), n++), not in the functions in it but in the one that it declares
// (function setMode(m) { mode = m; }).
func (x *rootSearch) writtenNames(m *sourceModule, stmt *sitter.Node) []string {
	if names, ok := x.stmtWrites[stmt.Id()]; ok {
		return names
	}
	var names []string
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		switch n.Kind() {
		case "variable_declarator":
			names = append(names, patternNames(n.ChildByFieldName("name"), m.src)...)
		case "assignment_expression", "augmented_assignment_expression":
			names = append(names, assignedNames(n.ChildByFieldName("left"), m.src)...)
		case "update_expression":
			names = append(names, assignedNames(n.ChildByFieldName("argument"), m.src)...)
		case "function_declaration", "generator_function_declaration", "class_declaration":
			if id := n.ChildByFieldName("name"); id != nil {
				names = append(names, id.Utf8Text(m.src))
			}
		}
		if aFunction(n) && !sameNode(n, stmt) {
			return
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(stmt)
	x.stmtWrites[stmt.Id()] = names
	return names
}

// assignedNames are the names that the left side of an assignment writes: a name, or the
// names in a pattern; not a member (o.mode = ...).
func assignedNames(left *sitter.Node, src []byte) []string {
	if left == nil {
		return nil
	}
	switch left.Kind() {
	case "parenthesized_expression":
		return assignedNames(left.NamedChild(0), src)
	case "identifier", "object_pattern", "array_pattern":
		return patternNames(left, src)
	}
	return nil
}

// ownNames lists, once for a node, the names in its own code: not in the functions in it,
// nor in skip. A declaration of a function or a class names itself.
func (x *rootSearch) ownNames(m *sourceModule, n, skip *sitter.Node) []string {
	if skip == nil {
		if names, ok := x.stmtNames[n.Id()]; ok {
			return names
		}
	}
	seen := map[string]bool{}
	var names []string
	var walk func(c *sitter.Node)
	walk = func(c *sitter.Node) {
		if skip != nil && sameNode(c, skip) {
			return
		}
		if aFunction(c) || strings.HasPrefix(c.Kind(), "class") {
			if id := c.ChildByFieldName("name"); id != nil && !seen[id.Utf8Text(m.src)] {
				seen[id.Utf8Text(m.src)] = true
				names = append(names, id.Utf8Text(m.src))
			}
			if aFunction(c) {
				return
			}
		}
		switch c.Kind() {
		case "identifier", "shorthand_property_identifier", "shorthand_property_identifier_pattern":
			if text := c.Utf8Text(m.src); !seen[text] {
				seen[text] = true
				names = append(names, text)
			}
		}
		for i := uint(0); i < c.NamedChildCount(); i++ {
			walk(c.NamedChild(i))
		}
	}
	walk(n)
	if skip == nil {
		x.stmtNames[n.Id()] = names
	}
	return names
}

// handsFunction reports, once for a statement, a function written as an argument of a
// call in its own code.
func (x *rootSearch) handsFunction(stmt *sitter.Node) bool {
	if known, ok := x.handsFn[stmt.Id()]; ok {
		return known
	}
	found := false
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		for i := uint(0); i < n.NamedChildCount() && !found; i++ {
			c := n.NamedChild(i)
			if aFunction(c) {
				found = n.Kind() == "arguments"
				continue
			}
			walk(c)
		}
	}
	walk(stmt)
	x.handsFn[stmt.Id()] = found
	return found
}

// rowOf is the row (from 0) of a place in m.
func (x *rootSearch) rowOf(m *sourceModule, at uint) int {
	starts, ok := x.lineStarts[m]
	if !ok {
		starts = []uint{0}
		for i, c := range m.src {
			if c == '\n' {
				starts = append(starts, uint(i+1))
			}
		}
		x.lineStarts[m] = starts
	}
	row, _ := slices.BinarySearch(starts, at+1)
	return row - 1
}

// lineEnd is the end of the line in which at stands.
func (m *sourceModule) lineEnd(at uint) uint {
	if i := bytes.IndexByte(m.src[at:], '\n'); i >= 0 {
		return at + uint(i)
	}
	return uint(len(m.src))
}

// excerpt is the evidence of the source from start to end, on the lines (rows from 0) of
// both.
func (m *sourceModule) excerpt(kind string, start, end, startRow, endRow uint) analysis.Evidence {
	if !m.commentsReady {
		m.comments = parse.SourceComments(m.tree.RootNode(), m.src, false)
		m.commentsReady = true
	}
	return analysis.Evidence{Kind: kind, Text: string(m.src[start:end]), ModelText: parse.ModelSource(m.src, start, end, m.comments), SHA256: m.hash,
		Span: analysis.Span{File: m.file, StartByte: int(start), EndByte: int(end), StartLine: int(startRow) + 1, EndLine: int(endRow) + 1}}
}
