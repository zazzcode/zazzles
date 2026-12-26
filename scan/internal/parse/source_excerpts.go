package parse

import (
	"bytes"
	"cmp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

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
