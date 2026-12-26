package parse

import (
	"slices"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// relevantSourceStatementLimit is the largest number of statements that one call
// of RelevantClosure selects.
const relevantSourceStatementLimit = 64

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
// relevantSourceStatementLimit statements.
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
	selected := f.index.follow([]int{first}, 0, map[int]bool{first: true}, relevantSourceStatementLimit)
	for _, i := range selected {
		l := f.wholeLines(f.index.all[i])
		total += l.to - l.from
		lines = append(lines, l)
	}
	if len(selected) > relevantSourceStatementLimit || total > SQLTextExcerptWholeFileLimit {
		return nil, false
	}
	return f.blocks(sp.File, lines), true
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
