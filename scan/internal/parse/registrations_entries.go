package parse

import (
	"slices"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// browserEntryKind is the ingress kind of code that runs in the browser: it runs for no
// request of the server.
const browserEntryKind = "browser"

// registrationEntry is what the collector knows of one entry.
type registrationEntry struct {
	index    int
	handlers []analysis.Span
	// own says that the entry has a registration of its own: a registration whose origin
	// lies outside its handler (a route, a resolver) or in a mark on its handler (a mark that
	// registers; the text of a definition holds its marks in some languages). A function
	// entry has none (its kind says so; its origin is the function itself), and neither
	// has a file that a server opens by its path (its origin is the file, its handler).
	own     bool
	origins []analysis.Span
	marks   []analysis.Span // the marks on its handler and on the handler's class (a function entry: on its function or class)
	// after are the marks that the language applies after the mark that registers the
	// entry (RegistrationFacts.MarksWrapUpward): they are no own lines of the entry.
	after    []analysis.Span
	handedAt []analysis.Span // a function entry: the lines that hand its function over
	objects  map[analysis.Span]bool
}

// withFilesUnread gives the limits of a row with files_unread when FilesHidingUsesOf, asked
// with the file of its definition and the files of its tied entries, gives a file,
// sorted and each once.
func withFilesUnread(row RegistrationRow, r *analysis.AnalysisReport, uses *ValueUses) []string {
	limits := slices.Clone(row.Limits)
	files := []string{}
	if row.Definition != nil {
		files = append(files, row.Definition.File)
	}
	for _, e := range row.Tied {
		files = append(files, r.Entries[e].Location.Span.File)
	}
	if len(uses.FilesHidingUsesOf(files...)) > 0 {
		limits = append(limits, LimitFilesUnread)
	}
	slices.Sort(limits)
	return slices.Compact(limits)
}

// registrationEntries reads the handlers and the registration origins of each entry from
// the neutral rows of the report, and the marks on the handlers from the collection.
func registrationEntries(r *analysis.AnalysisReport, uses *ValueUses) []registrationEntry {
	byID := map[string]int{}
	for i, e := range r.Entries {
		byID[e.ID] = i
	}
	callables := map[string]analysis.Span{}
	for _, c := range r.Callables {
		callables[c.ID] = c.Definition.Span
	}
	out := make([]registrationEntry, len(r.Entries))
	for i := range out {
		out[i] = registrationEntry{index: i, objects: map[analysis.Span]bool{}}
	}
	for _, b := range r.DispatchBindings {
		if i, ok := byID[b.EntryID]; ok {
			if at, ok := callables[b.CallableID]; ok && !slices.Contains(out[i].handlers, at) {
				out[i].handlers = append(out[i].handlers, at)
			}
		}
	}
	for _, g := range r.Registrations {
		if i, ok := byID[g.EntryID]; ok && g.Origin.Span.File != "" {
			out[i].origins = append(out[i].origins, g.Origin.Span)
		}
	}
	marks := map[analysis.Span][]analysis.Span{} // by the definition that they stand on
	for _, u := range uses.Uses {
		if u.Site == SiteMark {
			marks[u.Definition] = append(marks[u.Definition], u.Line)
		}
	}
	for i := range out {
		e := &out[i]
		inMark := func(o analysis.Span) bool {
			return slices.ContainsFunc(e.handlers, func(h analysis.Span) bool { return insideAny(o, marks[h]) })
		}
		for _, o := range e.origins {
			if r.Entries[i].Kind != analysis.FunctionEntryKind && (!insideAny(o, e.handlers) || inMark(o)) {
				e.own = true
			}
		}
		if !e.own {
			e.origins = nil
		}
	}
	return out
}

// withBases returns the collection in which a class of the project named in a class
// header (a base, a mixin or an interface: a value at the line of a SiteBase use, which
// nothing gets) is a value that the header gets as a mark gets one. Its row is the row of
// the base, an own line of the entries whose handler the class holds, like a mark on the
// handler's class; the class itself gives no row for its header.
// The collection itself is not changed. bases are the indexes of the uses
// so read: a class header is no candidate for the judge.
func withBases(uses *ValueUses) (view *ValueUses, bases map[int]bool) {
	headers := map[analysis.Span]bool{}
	for _, u := range uses.Uses {
		if u.Site == SiteBase {
			headers[u.Line] = true
		}
	}
	clone := *uses
	clone.Uses = slices.Clone(uses.Uses)
	bases = map[int]bool{}
	for i, u := range clone.Uses {
		if u.Site == SiteValue && u.HandedTo == "" && u.Receiver == "" && headers[u.Line] {
			clone.Uses[i].HandedTo = HandedMark
			clone.Uses[i].MarkSubject = true // the base is what the header is about
			bases[i] = true
		}
	}
	return &clone, bases
}

// readEntry reads, from the collection, the own lines and the objects of an entry. The
// object of an entry with a registration of its own is the receiver of the uses whose value
// stands in its registration (own), outside its handlers; the object of a function entry
// is the receiver of the lines that hand its function over. With upward, a mark on the
// same definition above the mark that holds the entry's registration is applied after it
// (e.after).
func readEntry(e *registrationEntry, uses *ValueUses, upward bool) {
	type mark struct{ line, on analysis.Span }
	var marks []mark
	defer func() {
		if !upward {
			return
		}
		for _, m := range marks {
			if !slices.ContainsFunc(e.origins, func(o analysis.Span) bool { return within(o, m.line) }) {
				continue // not the mark that registers the entry
			}
			for _, n := range marks {
				if n.on == m.on && n.line.File == m.line.File && n.line.EndByte <= m.line.StartByte && !slices.Contains(e.after, n.line) {
					e.after = append(e.after, n.line)
				}
			}
		}
	}()
	for _, u := range uses.Uses {
		if e.own {
			if (u.Site == SiteMark || u.Site == SiteBase) && marksHandler(u.Definition, e.handlers) {
				e.marks = append(e.marks, u.Line)
				marks = append(marks, mark{u.Line, u.Definition})
			}
			if u.ReceiverAt != nil && !insideAny(u.Line, e.handlers) && slices.ContainsFunc(e.origins, func(o analysis.Span) bool { return ownAt(placeOf(u), o) != ownNone }) {
				e.objects[*u.ReceiverAt] = true
			}
			continue
		}
		if handsOver(u) && holdsAny(u.Definition, e.handlers) {
			e.handedAt = append(e.handedAt, u.Line)
			if u.Site == SiteMark || u.Site == SiteBase {
				e.marks = append(e.marks, u.Line) // the mark's target holds the function
			}
			if u.ReceiverAt != nil {
				e.objects[*u.ReceiverAt] = true
			}
		}
	}
}

// marksHandler reports a mark whose target holds a handler: a mark on the handler, or on
// the class that holds it.
func marksHandler(definition analysis.Span, handlers []analysis.Span) bool {
	return holdsAny(definition, handlers)
}

// dropped applies the span rule: no row from inside an entry with a
// registration of its own, except the marks on its handler and on its class, and no row
// for the entry itself. A line that stands inside a mark (new Wrap(Guard) as its argument)
// is the mark's, also in a language whose definitions hold their marks. marks are the
// lines of all marks (markLines).
func dropped(u ValueUse, entries []registrationEntry, holding map[analysis.Span][]analysis.Span, marks []analysis.Span) bool {
	mark := isMark(u) || insideAny(u.Line, marks)
	for _, e := range entries {
		if !e.own {
			continue
		}
		for _, h := range e.handlers {
			if within(h, u.Definition) {
				return true // the handler, or the class or object that holds it
			}
			if within(u.Line, h) && !insideAny(u.Line, e.marks) {
				return true // inside the handler
			}
			for _, c := range holding[h] {
				if within(u.Line, c) && !mark {
					return true // inside a class whose methods are entries: its marks only
				}
			}
		}
	}
	return false
}

// markLines gives the lines of the marks on the definitions of the project.
func markLines(uses *ValueUses) []analysis.Span {
	var out []analysis.Span
	seen := map[analysis.Span]bool{}
	for _, u := range uses.Uses {
		if u.Site == SiteMark && !seen[u.Line] {
			seen[u.Line] = true
			out = append(out, u.Line)
		}
	}
	return out
}

// classesHolding gives, for each handler of an entry of its own, the classes that hold it:
// read once for a scan, not again for each use.
func classesHolding(entries []registrationEntry, classes []analysis.Span) map[analysis.Span][]analysis.Span {
	out := map[analysis.Span][]analysis.Span{}
	for _, e := range entries {
		if !e.own {
			continue
		}
		for _, h := range e.handlers {
			if _, done := out[h]; done {
				continue
			}
			out[h] = nil
			for _, c := range classes {
				if within(h, c) {
					out[h] = append(out[h], c)
				}
			}
		}
	}
	return out
}

// functionEntryOf returns the function entry whose function the definition is, or holds.
func functionEntryOf(definition analysis.Span, entries []registrationEntry) *registrationEntry {
	for i := range entries {
		if !entries[i].own && len(entries[i].handedAt) > 0 && holdsAny(definition, entries[i].handlers) {
			return &entries[i]
		}
	}
	return nil
}

// objectOf returns the object of a line and its limits: no object for a receiver of a
// package or no receiver; object_unresolved for a name of the project with no binding.
func objectOf(receiver string, at *analysis.Span, pkg, conditional bool) (string, *analysis.Span, []string) {
	var limits []string
	if conditional {
		limits = append(limits, LimitConditional)
	}
	switch {
	case receiver == "" || pkg:
		return "", nil, limits
	case at == nil:
		return receiver, nil, append(limits, LimitObjectUnresolved)
	}
	return receiver, at, limits
}

// classSpans returns the classes that the collection knows.
func classSpans(uses *ValueUses) []analysis.Span {
	var out []analysis.Span
	for _, u := range uses.Uses {
		if u.DefinitionKind == ValueClass && !slices.Contains(out, u.Definition) {
			out = append(out, u.Definition)
		}
	}
	return out
}

// within reports that a span lies inside another, or is it.
func within(inner, outer analysis.Span) bool {
	return inner.File == outer.File && inner.StartByte >= outer.StartByte && inner.EndByte <= outer.EndByte
}

// insideAny reports that a span lies inside one of the spans.
func insideAny(s analysis.Span, spans []analysis.Span) bool {
	return slices.ContainsFunc(spans, func(o analysis.Span) bool { return within(s, o) })
}

// holdsAny reports that a definition is one of the spans, or holds it.
func holdsAny(definition analysis.Span, spans []analysis.Span) bool {
	return slices.ContainsFunc(spans, func(h analysis.Span) bool { return within(h, definition) })
}

// isMark reports a use whose line is a mark: a mark on the definition, or a value that a
// mark holds.
func isMark(u ValueUse) bool {
	return u.Site == SiteMark || u.HandedTo == HandedMark
}
