package parse

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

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

// sourcePlace is a place of a record whose file is sent. A needed place is in the
// request in any case: the operation (rank 0), and what no other evidence that is
// sent shows (rank 1). kind is that of the evidence when it is one of sqlTextPlaceKinds.
type sourcePlace struct {
	span analysis.Span
	rank int
	kind string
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
// order: along the call path, then by name, and last the files that hold nothing but
// definitions, so that they never take the place of a check. The names have their own
// limit so that they never take the place of source. A file that is cut, or that gives no statements,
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
	for _, e := range use.Context {
		if SQLTextEvidenceKinds[e.Kind] || sqlTextPlaceKinds[e.Kind] {
			add(e.Span, 2, e.Kind)
		}
	}
	order = append(order, slices.Sorted(maps.Keys(places))...)
	for _, sp := range definitions {
		need(sp)
	}
	order = append(order, slices.Sorted(maps.Keys(places))...) // what only the definitions add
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

// SQLTextCovered reports evidence that the judge sends and that holds a place.
func SQLTextCovered(context []analysis.Evidence, sp analysis.Span) bool {
	return slices.ContainsFunc(context, func(e analysis.Evidence) bool {
		return SQLTextEvidenceKinds[e.Kind] && e.Span.File == sp.File && e.Span.StartByte <= sp.StartByte && e.Span.EndByte >= sp.EndByte
	})
}
