package parse

import (
	"bytes"
	"fmt"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// SQLTextNotShown begins the one line that stands, once for a file, for its
// statements that no excerpt holds in full: the top-level ones, and those of a function
// that is sent in part (SourceFile.open). Their names and "]" follow. It is no code
// and no comment in any language, so it is the same in each of them.
const SQLTextNotShown = "[not shown in full in this file: "

// SQLTextNamesLimit is how many bytes of names that line gets, beside
// SQLTextExcerptWholeFileLimit for the source. About 150 names fit.
const SQLTextNamesLimit = 2000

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
