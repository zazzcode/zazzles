package parse

import (
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// SQLBindings records all declarations found by one lexical lookup.
// Ambiguous means multiple candidates are included. Incomplete means the
// selection cannot replace the original excerpts.
type SQLBindings struct {
	Local                 []*sitter.Node
	Imported              []analysis.Span
	Ambiguous, Incomplete bool
}

// SQLSourceFile provides one parsed module. The reader owns scope,
// shadowing and import syntax. Evidence masks comment prose.
type SQLSourceFile struct {
	Root           *sitter.Node
	TrailingBranch func(*sitter.Node) bool
	Evidence       func(string, *sitter.Node) analysis.Evidence
	Bindings       func(*sitter.Node) SQLBindings
}

// SQLInvocationSources records active calls from the entry towards the sink.
// The selection supplements the original evidence. On an incomplete walk no
// partial selection can displace the original context.
func SQLInvocationSources(use *analysis.CandidateUse, calls []analysis.Evidence, refs []analysis.Span, file func(string) SQLSourceFile) {
	if len(calls) == 0 {
		return
	}
	use.Context = slices.Clip(use.Context)
	walk := sqlSourceWalk{file: file, seen: map[uintptr]bool{}, remaining: 4096}
	for _, call := range calls {
		call.Kind = "sql_invocation"
		use.Context = append(use.Context, call)
	}
	walk.add(use.Sink.Span)
	walk.stopAtOperation(use.Sink.Span)
	for _, call := range calls {
		walk.add(call.Span)
	}
	for _, d := range use.Dependencies {
		walk.add(d.Source.Span)
		for _, t := range d.Transfers {
			if t.Span.File != "" && t.Span.EndByte > t.Span.StartByte {
				walk.add(t.Span)
			}
		}
	}
	for _, ref := range refs {
		walk.add(ref)
	}
	for i := 0; i < len(walk.blocks) && !walk.limited; i++ {
		block := walk.blocks[i]
		walk.follow(block.file, block.node)
	}
	if walk.limited || walk.ambiguous {
		detail := "Several declarations may supply a name in this operation."
		if walk.limited {
			detail = "Could not select all source blocks for this invocation."
		}
		gap := analysis.Gap{Kind: "sql_source_unresolved", At: use.Sink.Span, Detail: detail}
		use.Gaps = append(slices.Clip(use.Gaps), gap)
		if c := use.Completeness; c != nil {
			c.Blockers = append(slices.Clip(c.Blockers), gap)
		}
	}
	if !walk.limited {
		if walk.stop != nil {
			use.Context = append(use.Context, walk.file(use.Sink.Span.File).Evidence("sql_source_end", walk.stop))
		}
		for _, block := range walk.blocks {
			use.Context = append(use.Context, block.file.Evidence("sql_source", block.node))
		}
	}
}

type sqlSourceBlock struct {
	file SQLSourceFile
	node *sitter.Node
}

type sqlSourceWalk struct {
	file               func(string) SQLSourceFile
	blocks             []sqlSourceBlock
	stop, skip         *sitter.Node
	sinkFile           string
	seen               map[uintptr]bool
	remaining          int
	limited, ambiguous bool
}

func (w *sqlSourceWalk) add(span analysis.Span) {
	if w.limited {
		return
	}
	m := w.file(span.File)
	if m.Root == nil || span.StartByte < 0 || span.EndByte <= span.StartByte || span.EndByte > int(m.Root.EndByte()) {
		w.limited = true
		return
	}
	if w.skip != nil && span.File == w.sinkFile && span.StartByte >= int(w.skip.StartByte()) && span.EndByte <= int(w.skip.Parent().EndByte()) {
		w.stop, w.skip = nil, nil
	}
	w.enqueue(m, m.Root.NamedDescendantForByteRange(uint(span.StartByte), uint(span.EndByte)))
}

// Preserve the enclosing statement, including any conditions, registration
// and decorators. Never use the module itself as a statement.
func (w *sqlSourceWalk) enqueue(m SQLSourceFile, n *sitter.Node) {
	for n != nil && n.Id() != m.Root.Id() {
		parent := n.Parent()
		if parent != nil && parent.Id() == m.Root.Id() {
			key := n.Id()
			if w.seen[key] {
				return
			}
			if len(w.blocks) >= 64 {
				w.limited = true
				return
			}
			w.seen[key] = true
			w.blocks = append(w.blocks, sqlSourceBlock{m, n})
			return
		}
		n = parent
	}
	w.limited = true
}

func (w *sqlSourceWalk) follow(m SQLSourceFile, n *sitter.Node) {
	if w.skip != nil && n.StartByte() >= w.skip.StartByte() && n.Parent() != nil && n.Parent().Id() == w.skip.Parent().Id() {
		return
	}
	if w.remaining <= 0 {
		w.limited = true
		return
	}
	w.remaining--
	deps := m.Bindings(n)
	if deps.Incomplete {
		w.limited = true
		return
	}
	w.ambiguous = w.ambiguous || deps.Ambiguous
	for _, sp := range deps.Imported {
		w.add(sp)
		if w.limited {
			return
		}
	}
	for _, decl := range deps.Local {
		w.enqueue(m, decl)
		if w.limited {
			return
		}
	}
	cursor := n.Walk()
	children := n.NamedChildren(cursor)
	cursor.Close()
	for i := range children {
		w.follow(m, &children[i])
		if w.limited {
			return
		}
	}
}

// The reader can identify a trailing branch and its suffix. Keep the
// enclosing conditions and preceding statements. A required span inside
// that suffix cancels this cut before dependency selection starts.
func (w *sqlSourceWalk) stopAtOperation(sp analysis.Span) {
	if w.limited {
		return
	}
	m := w.file(sp.File)
	if m.TrailingBranch == nil {
		return
	}
	for n := NodeAt(m.Root, sp.StartByte, sp.EndByte); n != nil; n = n.Parent() {
		next := n.NextNamedSibling()
		if next != nil && m.TrailingBranch(next) {
			w.stop, w.skip, w.sinkFile = n, next, sp.File
			return
		}
	}
}
