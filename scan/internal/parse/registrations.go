package parse

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"slices"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// This file is the neutral part of step 06, registered functions
// (.zazz/specifications/report-shared-code-middleware/06-middleware.md, section 4). It
// selects, from the collection of value uses of one language (ValueUses), the lines that
// hand a function of the project to other code, and ties each line to the entries that it
// can run for. It reads no code and names no framework, queue or library: each language
// reader has already mapped its grammar to the sites and facts of the collection.
//
// For now the rows are only listed (Registrations.Lines) for the free measurement of the
// contract's section 7; no report carries them.

// The ties of a row (section 4, "Tie a line to entries in two ways, and no third").
const (
	// TieOwnLine: the line is an own line of the tied entries: the registration of an entry,
	// a mark on its handler or on the handler's class, or, for a function entry, a line
	// that hands its function over.
	TieOwnLine = "own line"
	// TieSameObject: the line is a call on an object, or a mark through it, on which the
	// tied entries are registered or handed over.
	TieSameObject = "same object"
	// TieNone: the line is tied to no entry.
	TieNone = "none"
)

// The limits of a row (section 4, "Say what was not read").
const (
	LimitConditional      = "conditional"
	LimitObjectUnresolved = "object_unresolved"
	LimitLinesLeftOut     = "lines_left_out"
	LimitFilesUnread      = "files_unread"
)

// The budgets of section 4 ("Keep budgets and show every cut"); the free measurement sets them.
const (
	maxLinesPerDefinition = 64
	maxUntiedPerFile      = 64
	maxPackageLines       = 8
)

// RegistrationRow is one line that hands a function of the project to other code.
type RegistrationRow struct {
	// Definition is the function, method, class or inline function handed over, and
	// DefinitionKind says which. A row always has one: a value that names no definition is
	// a count on its object (RegistrationObject.UnresolvedValues), not a row.
	Definition     *analysis.Span
	DefinitionKind string
	// Site is the site of the use (SiteValue, SiteMark, SiteBase, SiteInline, SiteText), or
	// SiteReader for a row that an existing reader supplies.
	Site string
	Line analysis.Span
	// Value is the value itself, as the use has it (ValueUse.Value): the name, the call or
	// the inline function. Empty for a mark or a base.
	Value analysis.Span
	// ResultHanded says that the result of a call of the definition is handed over.
	ResultHanded bool
	// Object is the receiver, ObjectAt the binding the reader resolves it to. A receiver
	// that is a name of a package, and a line with no receiver, have no object.
	Object   string
	ObjectAt *analysis.Span
	Tie      string
	// Tied are the indexes of the tied entries in the report's entries.
	Tied   []int
	Limits []string
	// LinesLeftOut counts the lines of the same definition after the budget.
	LinesLeftOut int
	// TopLevel says that the line is in no function, method or inline function that the
	// collection knows; the free measurement counts rows at top level and inside bodies apart.
	TopLevel bool
	// Untied says that the row would be saved untied, by the rules of an untied row: a
	// selection that removes its last tied entry keeps it, untied, only then. OwnFunction
	// says that its definition holds the function of a function entry, which ties it to no
	// function entry: its saved object tie is then not_function_entries.
	Untied, OwnFunction bool
	// ReaderEntries and Placement are what an existing reader passes on, last
	// (registrations_readers.go of a language): the entries that it records the line for,
	// beyond the own lines of Tied, and the placement with the source reader. Empty without
	// the readers.
	ReaderEntries []int
	Placement     *analysis.RegistrationPlacement
}

// RegistrationObject is an object on which lines hand functions over.
type RegistrationObject struct {
	Name string
	At   analysis.Span
	// Entries are the indexes of the entries with a registration of their own that are
	// registered on the object.
	Entries []int
	// FunctionEntries are the indexes of the function entries whose function a line hands
	// to the object: their own lines name it too. A row of a function entry is not tied to
	// them (two function entries are never tied to each other).
	FunctionEntries []int
	// HandedTo are the lines that hand this object, with its entries, to another object.
	HandedTo []HandedObject
	// PackageValues counts the values of a package handed to the object; PackageLines are
	// the first lines.
	PackageValues int
	PackageLines  []analysis.Span
	// UnresolvedValues counts the values handed to the object that name no definition and
	// no package (parse.CallValueUnresolved): a count, not a row (06, the owner's revision
	// of 2026-12-21).
	UnresolvedValues int
}

// HandedObject is one line that hands an object to another object (To, its binding).
type HandedObject struct {
	To, Line analysis.Span
}

// Registrations is what the collector gives for one language.
type Registrations struct {
	Rows    []RegistrationRow
	Objects []RegistrationObject
	// UntiedLeftOut counts the untied rows after the budget of a file.
	UntiedLeftOut int
	// UntiedWithoutObject counts the untied candidates without a positive sign: no object
	// of the project (a parameter counts only when a call hands it one) and no full name
	// in text. They are not saved (06, the owner's revision of 2026-12-21).
	UntiedWithoutObject int
	// CollectedCandidates are the candidates for the judge as the collector keeps them
	// (06c, registration_candidates.go), in source order, before any budget. They are not
	// yet what the judged phase asks: the readers place after the collection, and
	// SavedRegistrations then leaves out a line that a reader placed and one that fails the
	// location rule (savedCandidates). The judged phase reads only
	// analysis.RegisteredFunctions.Candidates.
	CollectedCandidates []RegistrationCandidate
	// Part, Unclear and TextName count the uses that give no row by 328 A's limits
	// (HandedPart, LimitUnclear, LimitTextName), for the free measurement.
	Part     int
	Unclear  int
	TextName int
}

// RegistrationFacts are what a language gives the collector beside its collection.
type RegistrationFacts struct {
	// Called says whether the project calls a definition. A call inside line, the row's own
	// line, does not count: there the call of a factory whose result is handed over is the
	// registration itself. It is asked only for a definition with an untied row; nil: never.
	Called func(definition, line analysis.Span) bool
	// Unit returns the manifest unit of a file: the folder of the nearest manifest of the
	// language. nil: the project is one unit.
	Unit func(file string) string
	// Name gives the display label of a definition, a class included, or nil when its
	// syntax gives none (an inline function); Digest gives the SHA-256 of a file that the
	// language read. Both are asked only by SavedRegistrations.
	Name   func(definition analysis.Span) *string
	Digest func(file string) (string, bool)
	// Readers passes on what the existing readers of the language know, after the
	// collector and before SavedRegistrations: placements, further tied entries and rows
	// of the site SiteReader. nil: none.
	Readers func(r *analysis.AnalysisReport, g *Registrations)
	// MarksWrapUpward says that the language applies the marks of a definition from the
	// one nearest to it upward, each to what the mark below it returns (Python). A mark
	// written above the mark that registers an entry then wraps the function after it was
	// registered: it does not run for that entry and is no own line of it (review pass 1).
	MarksWrapUpward bool
	// Importers gives the files of the language that import a file, by the reader's own
	// module resolution (06c, the importer fact of a candidate). nil: none is known.
	Importers func(file string) []string
}

// browserEntryKind is the ingress kind of code that runs in the browser: it runs for no
// request of the server (06, "Save a line only when it can matter").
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

// CollectRegistrations selects and ties the registration rows of one language report.
// facts are what the language adds that the collection does not hold.
func CollectRegistrations(r *analysis.AnalysisReport, uses *ValueUses, facts RegistrationFacts) Registrations {
	var out Registrations
	if r == nil || uses == nil {
		return out
	}
	uses, bases := withBases(uses)
	entries := registrationEntries(r, uses)
	classes := classSpans(uses)
	for i := range entries {
		readEntry(&entries[i], uses, facts.MarksWrapUpward)
	}
	holding := classesHolding(entries, classes)
	copies := classMarkCopies(uses)
	marks := markLines(uses)

	// The objects and their entries with a registration of their own.
	objects := map[analysis.Span]*RegistrationObject{}
	object := func(name string, at analysis.Span) *RegistrationObject {
		o := objects[at]
		if o == nil {
			o = &RegistrationObject{Name: name, At: at}
			objects[at] = o
		}
		return o
	}
	for _, u := range uses.Uses {
		if u.ReceiverAt == nil {
			continue
		}
		for _, e := range entries {
			switch {
			case e.own && e.objects[*u.ReceiverAt]:
				o := object(u.Receiver, *u.ReceiverAt)
				if !slices.Contains(o.Entries, e.index) {
					o.Entries = append(o.Entries, e.index)
				}
			case !e.own && len(e.handedAt) > 0 && e.objects[*u.ReceiverAt]:
				o := object(u.Receiver, *u.ReceiverAt)
				if !slices.Contains(o.FunctionEntries, e.index) {
					o.FunctionEntries = append(o.FunctionEntries, e.index)
				}
			}
		}
	}

	var inside []analysis.Span // the handlers of the entries with a registration of their own
	for _, e := range entries {
		if e.own {
			inside = append(inside, e.handlers...)
		}
	}
	// parameters says, for each parameter binding (V6), whether a call of the project hands
	// it an object of the project: only then is it a positive sign of an untied row.
	parameters := map[analysis.Span]bool{}
	for at := range uses.Parameters {
		parameters[at] = false
	}
	// linked are the objects handed to an object with entries (a handed_to link): such an
	// object is a positive sign even when it is the name bound at the row's own line.
	linked := map[analysis.Span]bool{}
	for _, v := range uses.Values {
		if v.Kind != CallValueObject || v.ReceiverAt == nil || insideAny(v.Line, inside) {
			continue
		}
		if uses.Parameters[*v.ReceiverAt] {
			parameters[*v.ReceiverAt] = true
		}
		if o := objects[*v.ReceiverAt]; v.Object != nil && o != nil && len(o.Entries) > 0 {
			linked[*v.Object] = true
		}
	}
	units := unitsOf(r, facts.Unit)

	var rows []RegistrationRow
	// pending are the candidates for the judge (06c), with the definitions of their uses:
	// every row below that is tied by its object only or untied, before the positive sign.
	// A base in a class header is none, and neither is a function written in a mark on a
	// line without an object of the project (the type thunk of 06, which is untied and
	// counted). A function in a mark that is a call on an object of the project is a line on
	// that object like any other. Nothing is left out as test support: that the reader took
	// the line's file as a file of tests, and which files import it, are facts on the
	// candidate (RegistrationCandidate.InTestFile, fileImporters).
	type pendingCandidate struct {
		row        RegistrationRow
		definition analysis.Span
	}
	var pending []pendingCandidate
	candidate := func(i int, u ValueUse, row RegistrationRow) {
		thunk := u.Site == SiteInline && u.HandedTo == HandedMark && row.ObjectAt == nil
		if !bases[i] && !thunk {
			pending = append(pending, pendingCandidate{row, u.Definition})
		}
	}
	registered := func(at *analysis.Span) bool {
		return at != nil && objects[*at] != nil && len(objects[*at].Entries) > 0
	}
	for i, u := range uses.Uses {
		if !selected(u, &out, registered(u.ReceiverAt)) {
			continue
		}
		if u.Site == SiteMark && !u.MarkObject || u.Site == SiteBase {
			continue // a mark of a package or a decorator of the project, or a base: its values give the rows
		}
		if copies.of(u) || dropped(u, entries, holding, marks) {
			continue
		}
		row := RegistrationRow{Definition: &u.Definition, DefinitionKind: u.DefinitionKind, Site: u.Site, Line: u.Line, Value: u.Value, ResultHanded: u.ResultHanded,
			TopLevel: u.Within.File == ""}
		row.Object, row.ObjectAt, row.Limits = objectOf(u.Receiver, u.ReceiverAt, u.ReceiverPackage, u.Conditional)
		fn := functionEntryOf(u.Definition, entries)
		row.OwnFunction = fn != nil
		row.Tie, row.Tied = ties(placeOf(u), row.ObjectAt, fn, entries)
		if row.Tie != TieNone {
			if !browserOnly(r, row.Tied) {
				row.Untied = keepUntied(row, fn, facts.Called) && !units.browserOnly(row.Line.File) && positive(row, u.Within, parameters, linked)
				rows = append(rows, row)
				if row.Tie == TieSameObject {
					candidate(i, u, row)
				}
			}
			continue
		}
		if !keepUntied(row, fn, facts.Called) || units.browserOnly(row.Line.File) {
			continue
		}
		candidate(i, u, row) // the positive sign below decides only what a scan without the model saves
		// A member of a registered object is a reason to retain the
		// handover, but gives no route or object tie of its own.
		if !registered(u.OwnerAt) && !positive(row, u.Within, parameters, linked) {
			out.UntiedWithoutObject++
			continue
		}
		row.Untied = true
		rows = append(rows, row)
	}

	for _, v := range uses.Values {
		if insideAny(v.Line, inside) {
			continue // code inside an entry gives no row and no count: the trace reads it
		}
		switch v.Kind {
		case CallValueObject:
			// One link between objects: an object with entries handed to another object. An
			// object handed to a call on itself (app.add_middleware(m, original_app=app)) is
			// no link.
			if v.Object != nil && v.ReceiverAt != nil && *v.Object != *v.ReceiverAt && objects[*v.Object] != nil && len(objects[*v.Object].Entries) > 0 {
				o := objects[*v.Object]
				link := HandedObject{To: *v.ReceiverAt, Line: v.Line}
				if !slices.Contains(o.HandedTo, link) {
					o.HandedTo = append(o.HandedTo, link)
					object(v.Receiver, *v.ReceiverAt) // the object it is handed to has a row of its own
				}
			}
		case CallValuePackage:
			if v.ReceiverAt != nil {
				o := object(v.Receiver, *v.ReceiverAt)
				if !analysis.SafeInputPath(v.Line.File) {
					continue // rule 4 could save no such line, so the value counts nowhere
				}
				o.PackageValues++
				if len(o.PackageLines) < maxPackageLines {
					o.PackageLines = append(o.PackageLines, v.Line)
				}
			}
		case CallValueUnresolved:
			// A value that names no definition, on an object with entries: a count.
			if v.ReceiverAt != nil && objects[*v.ReceiverAt] != nil && len(objects[*v.ReceiverAt].Entries) > 0 {
				objects[*v.ReceiverAt].UnresolvedValues++
			}
		}
	}

	// The candidates read the objects before the saved rows add theirs, so that a
	// candidate changes no object.
	if len(pending) > 0 {
		cf := newCandidateFacts(r, entries, objects, uses, inside, fileImporters{test: uses.TestFile, importers: facts.Importers, unread: uses.unreadFiles()})
		for _, p := range pending {
			c := cf.candidate(p.row, p.definition)
			c.Row.Limits = withFilesUnread(c.Row, r, uses)
			out.CollectedCandidates = append(out.CollectedCandidates, c)
		}
	}

	out.Rows = budget(rows, &out)
	for i := range out.Rows {
		row := &out.Rows[i]
		if row.ObjectAt != nil {
			object(row.Object, *row.ObjectAt) // one roster for each object that a row names
		}
		row.Limits = withFilesUnread(*row, r, uses)
	}
	for _, o := range objects {
		slices.Sort(o.Entries)
		slices.Sort(o.FunctionEntries)
		slices.SortFunc(o.HandedTo, func(a, b HandedObject) int { return cmp.Or(compareSpan(a.To, b.To), compareSpan(a.Line, b.Line)) })
		out.Objects = append(out.Objects, *o)
	}
	slices.SortFunc(out.Objects, func(a, b RegistrationObject) int { return compareSpan(a.At, b.At) })
	return out
}

// withFilesUnread gives the limits of a row with files_unread when FilesHidingUsesOf, asked
// with the file of its definition and the files of its tied entries, gives a file (06
// section 4), sorted and each once.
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
// handler's class; the class itself gives no row for its header (06, the owner's revision
// of 2026-12-21). The collection itself is not changed. bases are the indexes of the uses
// so read: a class header is no candidate for the judge (06c).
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

// selected reports a use that the collector reads (section 4): a use that a call or a mark
// gets, a use assigned to a field of an object (no handing, a receiver), a base or a mark
// on the definition, and a full name in text. A use handed in part, and a use with the
// limit unclear or text_name, give no row and are counted.
func selected(u ValueUse, out *Registrations, registered bool) bool {
	switch {
	case u.HandedTo == HandedPart:
		out.Part++
		return false
	case slices.Contains(u.Limits, LimitUnclear):
		out.Unclear++
		return false
	case slices.Contains(u.Limits, LimitTextName) && !(registered && u.HandedTo == HandedCall):
		out.TextName++
		return false
	}
	return handsOver(u) || u.Site == SiteText
}

// handsOver reports a use that hands the definition to other code.
func handsOver(u ValueUse) bool {
	return Handed(u.HandedTo) || u.Site == SiteMark || u.Site == SiteBase || u.HandedTo == "" && u.Receiver != ""
}

// dropped applies the span rule of section 4: no row from inside an entry with a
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
// read once for a scan, not again for each use (06.P).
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

// place is what the ties read of a row: its line, its value (empty for a mark or a base on
// the definition), the function whose body holds the line (within), whether the line is a
// mark, the definition that a mark or a base on the definition is written on (marked), and
// whether a value in a mark is what the mark is about (subject).
type place struct {
	line, value, within analysis.Span
	mark                bool
	marked              *analysis.Span
	// subject says that a value that a mark gets is what the mark is or is about
	// (ValueUse.MarkSubject).
	subject bool
}

func placeOf(u ValueUse) place {
	p := place{line: u.Line, value: u.Value, within: u.Within, mark: isMark(u), subject: u.MarkSubject}
	if u.Site == SiteMark || u.Site == SiteBase {
		p.marked = &u.Definition
	}
	return p
}

// ties ties a line to entries. fn is the function entry that the row hands over, if any:
// it is tied only to entries with a registration of their own. A line that is an entry's
// registration ties by its own line only, and only to the entries with the smallest origin
// that holds its value (own). A mark or a base on a definition ties at a mark line, or at a
// function entry's handed-over line, only when the definition holds the entry's handler. At
// a mark that hands a function entry over, a value written in the mark ties only when it is
// what the mark is about (subject) and the mark's target holds the entry's function (marks).
func ties(at place, object *analysis.Span, fn *registrationEntry, entries []registrationEntry) (string, []int) {
	var own, same []int
	// The origins by which an entry has the line as its own: those that hold the value
	// when there are any, else those that the line holds.
	origin, best := map[int]analysis.Span{}, ownNone
	for _, e := range entries {
		if !e.own {
			continue
		}
		for _, o := range e.origins {
			switch how := ownAt(at, o); {
			case how > best:
				origin, best = map[int]analysis.Span{e.index: o}, how
			case how == best && how != ownNone:
				origin[e.index] = o
			}
		}
	}
	registration := best != ownNone
	smallest := func(i int) bool {
		o, ok := origin[i]
		if !ok {
			return false
		}
		for _, other := range origin {
			if other != o && within(other, o) {
				return false // a smaller origin holds the value: another segment of a chain
			}
		}
		return true
	}
	holds := func(e registrationEntry) bool { return at.marked == nil || holdsAny(*at.marked, e.handlers) }
	for _, e := range entries {
		if fn != nil && !e.own {
			continue // two function entries are never tied to each other, nor one to itself
		}
		switch {
		case e.own && smallest(e.index):
			own = append(own, e.index)
		case e.own && slices.Contains(e.marks, at.line) && !slices.Contains(e.after, at.line) && holds(e):
			own = append(own, e.index)
		case !e.own && slices.Contains(e.handedAt, at.line) && holds(e) && (!at.mark || at.marked != nil || at.subject && slices.Contains(e.marks, at.line)):
			own = append(own, e.index)
		case !registration && object != nil && e.objects[*object]:
			same = append(same, e.index)
		}
	}
	switch {
	case len(own) > 0:
		// An own line ties by its own lines only: the saved row names them, and its object
		// tie is none (design 2.4).
		return TieOwnLine, own
	case len(same) > 0:
		return TieSameObject, same
	}
	return TieNone, nil
}

// How a place is an own line of a registration (ownAt), from the weakest.
const (
	ownNone = iota
	// ownLine: the line holds the origin; a reader can record a part of the call, or of a
	// mark that registers, as the origin.
	ownLine
	// ownValue: the value stands in the origin itself.
	ownValue
)

// ownAt says how a place is an own line of a registration whose origin is o. A mark is one
// when it holds the origin (a mark that registers): a reader can record a whole class as
// the origin of each of its routes, and a mark on one method is no own line of the route
// of another; such a mark ties through the marks whose target holds the handler
// (registrationEntry.marks). Any other place is one when its value stands in the origin,
// not inside a function written there, or when its line holds the origin. The value of a
// use in the body of an inline function of the registration is that function's, not the
// registration's; and of the segments of a chain that its line holds, the value stands in
// one (ties keeps the strongest).
func ownAt(at place, o analysis.Span) int {
	if at.mark {
		if within(o, at.line) {
			return ownLine
		}
		return ownNone
	}
	value := at.value
	if value.File == "" {
		value = at.line
	}
	switch {
	case within(value, o) && !(at.within.File != "" && within(at.within, o)):
		return ownValue
	case within(o, at.line):
		return ownLine
	}
	return ownNone
}

// markCopies are the marks and bases that the collection keeps on each method of a class
// as well as on the class (a mark on the class): such a mark gives a row of the class only,
// and a method keeps only its own marks.
type markCopies map[analysis.Span][]analysis.Span

func classMarkCopies(uses *ValueUses) markCopies {
	out := markCopies{}
	for _, u := range uses.Uses {
		if (u.Site == SiteMark || u.Site == SiteBase) && u.DefinitionKind == ValueClass {
			out[u.Line] = append(out[u.Line], u.Definition)
		}
	}
	return out
}

// of reports a mark or a base on a definition that is the mark of a class holding it.
func (c markCopies) of(u ValueUse) bool {
	if u.Site != SiteMark && u.Site != SiteBase || u.DefinitionKind == ValueClass {
		return false
	}
	return slices.ContainsFunc(c[u.Line], func(class analysis.Span) bool { return class != u.Definition && within(u.Definition, class) })
}

// browserOnly reports a tie to browser entries only.
func browserOnly(r *analysis.AnalysisReport, tied []int) bool {
	for _, e := range tied {
		if r.Entries[e].Kind != browserEntryKind {
			return false
		}
	}
	return len(tied) > 0
}

// manifestUnits says, by manifest unit, whether the unit has a browser entry and whether it
// has another entry.
type manifestUnits struct {
	unit           func(string) string
	browser, other map[string]bool
}

func unitsOf(r *analysis.AnalysisReport, unit func(string) string) manifestUnits {
	if unit == nil {
		unit = func(string) string { return "" }
	}
	u := manifestUnits{unit: unit, browser: map[string]bool{}, other: map[string]bool{}}
	for _, e := range r.Entries {
		at := unit(e.Location.Span.File)
		if e.Kind == browserEntryKind {
			u.browser[at] = true
		} else {
			u.other[at] = true
		}
	}
	return u
}

// browserOnly reports a file whose manifest unit has entries, all of them browser entries:
// an untied line there runs for no request.
func (u manifestUnits) browserOnly(file string) bool {
	at := u.unit(file)
	return u.browser[at] && !u.other[at]
}

// positive applies the positive sign of an untied row: its object is an object of the
// project (a parameter only when a call of the project hands it one: parameters), or its
// value is a full name in text. The name that the result of the call at the row's own line
// is bound to is no sign (06 revision, round 2): const server = make(handler) says only
// that handler is handed to the call, unless that object is handed to an object with
// entries (linked). fn is the function whose body holds the line.
func positive(row RegistrationRow, fn analysis.Span, parameters, linked map[analysis.Span]bool) bool {
	if row.Site == SiteText {
		return true
	}
	if row.ObjectAt == nil || boundAtLine(*row.ObjectAt, row.Line, fn) && !linked[*row.ObjectAt] {
		return false
	}
	if handed, parameter := parameters[*row.ObjectAt]; parameter {
		return handed
	}
	return true
}

// boundAtLine reports an object whose binding is written in the statement of the line:
// the binding holds the line, or the line holds it. A binding that holds the function
// around the line (a class that is its own receiver) is a definition, not such a binding.
func boundAtLine(object, line, fn analysis.Span) bool {
	if fn.File != "" && within(fn, object) {
		return false
	}
	return within(line, object) || within(object, line)
}

// keepUntied applies "Save a line only when it can matter": an untied line of a function
// entry when it names an object, any other when the project never calls the definition.
func keepUntied(row RegistrationRow, fn *registrationEntry, called func(definition, line analysis.Span) bool) bool {
	if fn != nil {
		return row.Object != ""
	}
	return called == nil || !called(*row.Definition, row.Line)
}

// budget applies the budgets of one language after every narrowing (06 revision V9): at
// most maxLinesPerDefinition rows for one definition and maxUntiedPerFile untied rows for
// one file, taken in this order: tied rows first, then untied rows with an object, then full
// names in text, each in source order. It counts the cuts and gives the kept rows in source
// order. The budget of the scan holds for the languages together: the scan applies it once,
// after they are merged (analysis.AnalysisReport.BudgetRegistered).
func budget(rows []RegistrationRow, out *Registrations) []RegistrationRow {
	rank := func(row RegistrationRow) int {
		switch {
		case row.Tie != TieNone:
			return 0
		case row.ObjectAt != nil:
			return 1
		}
		return 2
	}
	slices.SortStableFunc(rows, func(a, b RegistrationRow) int {
		return cmp.Or(rank(a)-rank(b), compareSpan(a.Line, b.Line), compareDefinition(a.Definition, b.Definition))
	})
	kept := rows[:0]
	perDefinition := map[analysis.Span]int{}
	perFile := map[string]int{}
	last := map[analysis.Span]int{}
	for _, row := range rows {
		if row.Definition != nil {
			d := *row.Definition
			if perDefinition[d] >= maxLinesPerDefinition {
				kept[last[d]].LinesLeftOut++
				continue
			}
		}
		if row.Tie == TieNone {
			if perFile[row.Line.File] >= maxUntiedPerFile {
				out.UntiedLeftOut++
				continue
			}
			perFile[row.Line.File]++
		}
		if row.Definition != nil {
			perDefinition[*row.Definition]++
			last[*row.Definition] = len(kept)
		}
		kept = append(kept, row)
	}
	for i := range kept {
		if kept[i].LinesLeftOut > 0 {
			kept[i].Limits = append(kept[i].Limits, LimitLinesLeftOut)
		}
	}
	slices.SortStableFunc(kept, func(a, b RegistrationRow) int {
		return cmp.Or(compareSpan(a.Line, b.Line), compareDefinition(a.Definition, b.Definition))
	})
	return kept
}

func compareDefinition(a, b *analysis.Span) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return -1
	case b == nil:
		return 1
	}
	return compareSpan(*a, *b)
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

// FullName is a definition of the project that a full name in text names: the dotted
// module path and name in Python, the namespaced name in PHP.
type FullName struct {
	At   analysis.Span
	Kind string // ValueFunction, ValueMethod or ValueClass
}

// AddFullNameLines adds a use of the site SiteText for each line of a file that is no
// program (a configuration or deployment file of the inventory) that spells a full name of
// the table exactly (analysis.FindFullNames). Such a line has no receiver. It returns the
// SHA-256 of each file that it read, for the saved lines. It reads only the files whose
// paths pass the walk's path rule (analysis.SafeInputPath), as the walk does for its own
// records: the readers of rule 4 refuse a location in any other file.
func AddFullNameLines(uses *ValueUses, table map[string]FullName, inv Inventory) map[string]string {
	digests := map[string]string{}
	if len(table) == 0 {
		return digests
	}
	names := make([]string, 0, len(table))
	for name := range table {
		names = append(names, name)
	}
	slices.Sort(names)
	paths := slices.DeleteFunc(slices.Concat(inv.Config, inv.Deploy), func(path string) bool { return !analysis.SafeInputPath(path) })
	for _, l := range analysis.FindFullNames(names, paths, func(path string) ([]byte, error) {
		data, err := inv.Inputs.ReadFile(filepath.Join(inv.Root, filepath.FromSlash(path)), "source")
		if err == nil {
			sum := sha256.Sum256(data)
			digests[path] = hex.EncodeToString(sum[:])
		}
		return data, err
	}) {
		d := table[l.Name]
		uses.Add(ValueUse{Definition: d.At, DefinitionKind: d.Kind, Site: SiteText, Line: l.Line, Value: l.Line})
	}
	uses.Sort()
	return digests
}

// RegistrationListing is one line of the listing that the free measurement reads.
type RegistrationListing struct {
	Language string
	// Row, Object, Candidate or Scan is set.
	Row    *RegistrationRow
	Object *RegistrationObject
	// Candidate is a candidate for the judge (06c), as the judged phase reads it.
	Candidate *analysis.RegistrationCandidate
	Scan      *Registrations
	// Entries are the labels of the tied entries of a row, or of the entries of an object:
	// the method and path of an HTTP entry, else the name, else the identifier.
	Entries []string
}

// Listing returns the rows, the objects, the candidates for the judge (06c) and the counts
// of the scan, one by one, for the free measurement of section 7.
func (g Registrations) Listing(language string, r *analysis.AnalysisReport) []RegistrationListing {
	var out []RegistrationListing
	labels := func(indexes []int) []string {
		var l []string
		for _, i := range indexes {
			l = append(l, EntryLabel(r.Entries[i]))
		}
		return l
	}
	for i := range g.Rows {
		out = append(out, RegistrationListing{Language: language, Row: &g.Rows[i], Entries: labels(g.Rows[i].Tied)})
	}
	for i := range g.Objects {
		out = append(out, RegistrationListing{Language: language, Object: &g.Objects[i], Entries: labels(g.Objects[i].Entries)})
	}
	if r.Registered != nil {
		byID := map[string]int{}
		for i, e := range r.Entries {
			byID[e.ID] = i
		}
		for i := range r.Registered.Candidates {
			c := &r.Registered.Candidates[i]
			var tied []int
			for _, id := range c.SameObject {
				tied = append(tied, byID[id])
			}
			out = append(out, RegistrationListing{Language: language, Candidate: c, Entries: labels(tied)})
		}
	}
	counts := Registrations{UntiedLeftOut: g.UntiedLeftOut, UntiedWithoutObject: g.UntiedWithoutObject, Part: g.Part, Unclear: g.Unclear, TextName: g.TextName}
	return append(out, RegistrationListing{Language: language, Scan: &counts})
}

// EntryLabel names an entry in the listing: the path of an HTTP entry, else its name,
// else its identifier.
func EntryLabel(e analysis.EntryPoint) string {
	switch {
	case e.HTTP != nil && e.HTTP.Path != "":
		return e.HTTP.Path
	case e.Name != "":
		return e.Name
	}
	return e.ID
}

// SavedRegistrations gives the rows and objects of one language in the form rule 4 saves
// them (design 2.4), with their IDs (design 2.5), and sets them on the report. A row
// names its object by ID and, when it ties by its own lines, those entries; a row tied by
// the same object names no entry, as the object's roster holds them, function entries
// included, and states by its object tie which of them it is tied to. A location in a file
// without a digest, or whose path fails the readers' path rule (analysis.SafeInputPath),
// is not saved, whatever source gave it: the readers could not check it. A row or object
// with such a site, definition or binding gives nothing, and a line handing an object over
// or a package line is left out. None is counted: no count of the contract is for a line the
// readers could not check, so a package line left out leaves the object's total too, and the
// object keeps its rows. The collector counts no package value whose line fails the path
// rule; when no line of the first ones is left, the total is 0, as the readers refuse a
// total without a line.
func SavedRegistrations(r *analysis.AnalysisReport, g Registrations, facts RegistrationFacts) {
	if r == nil {
		return
	}
	digest := func(file string) (string, bool) {
		if facts.Digest == nil || !analysis.SafeInputPath(file) {
			return "", false
		}
		return facts.Digest(file)
	}
	name := func(at analysis.Span) *string {
		if facts.Name == nil {
			return nil
		}
		if n := facts.Name(at); n != nil && analysis.ValidFunctionLabel(*n) {
			return n
		}
		return nil
	}
	ids := func(indexes []int) []string {
		out := make([]string, 0, len(indexes))
		for _, i := range indexes {
			out = append(out, r.Entries[i].ID)
		}
		return out
	}
	saved := &analysis.RegisteredFunctions{UntiedLeftOut: g.UntiedLeftOut, UntiedWithoutObject: g.UntiedWithoutObject}
	objectIDs := map[analysis.Span]string{}
	rosters := map[analysis.Span][]int{}
	for _, o := range g.Objects {
		sha, ok := digest(o.At.File)
		if !ok {
			continue
		}
		lines, total := []analysis.Location{}, o.PackageValues
		for _, l := range o.PackageLines {
			if sha, ok := digest(l.File); ok {
				lines = append(lines, analysis.Location{Span: l, SHA256: sha})
			} else {
				total--
			}
		}
		if len(lines) == 0 {
			total = 0 // the readers refuse package values without a line
		}
		id := analysis.ObjectID(o.At, sha)
		objectIDs[o.At] = id
		var label *string
		if analysis.ValidFunctionLabel(o.Name) {
			label = &o.Name
		}
		row := analysis.RegistrationObject{ID: id, Label: label, Binding: analysis.Location{Span: o.At, SHA256: sha}, EntryIDs: ids(slices.Concat(o.Entries, o.FunctionEntries)),
			PackageValues: analysis.PackageValues{Total: total, Lines: lines}, UnresolvedValues: o.UnresolvedValues}
		rosters[o.At] = slices.Concat(o.Entries, o.FunctionEntries)
		saved.Objects = append(saved.Objects, row)
	}
	for _, o := range g.Objects {
		from, known := objectIDs[o.At]
		for _, h := range o.HandedTo {
			to, target := objectIDs[h.To]
			sha, ok := digest(h.Line.File)
			if !known || !target || !ok {
				continue
			}
			i := slices.IndexFunc(saved.Objects, func(x analysis.RegistrationObject) bool { return x.ID == from })
			saved.Objects[i].HandedTo = append(saved.Objects[i].HandedTo, analysis.ObjectHandedTo{ObjectID: to, Line: analysis.Location{Span: h.Line, SHA256: sha}})
		}
	}
	for _, row := range g.Rows {
		kind := analysis.RegistrationSiteValue
		switch row.Site {
		case SiteInline:
			kind = analysis.RegistrationSiteInline
		case SiteText:
			kind = analysis.RegistrationSiteText
		case SiteReader:
			kind = analysis.RegistrationSiteReader
		}
		sha, ok := digest(row.Line.File)
		if !ok {
			continue
		}
		out := analysis.Registration{SiteKind: kind, Site: analysis.Location{Span: row.Line, SHA256: sha}, ObjectTie: analysis.ObjectTieNone, EntryIDs: []string{},
			Limits: slices.Clone(row.Limits), LinesLeftOut: row.LinesLeftOut}
		if row.Definition == nil {
			continue // no rule gives such a row (a value that names no definition is a count)
		}
		definitionSHA, ok := digest(row.Definition.File)
		if !ok {
			continue
		}
		definition := row.Definition
		out.Name, out.ResultHanded = name(*row.Definition), row.ResultHanded
		out.Definition = analysis.Location{Span: *row.Definition, SHA256: definitionSHA}
		if row.ObjectAt != nil {
			id, known := objectIDs[*row.ObjectAt]
			if !known {
				continue
			}
			out.ObjectID = &id
			if row.Tie == TieSameObject {
				out.ObjectTie = objectTie(r, row.Tied, rosters[*row.ObjectAt])
			}
		}
		// entry_ids are the proven entries of the line: its own lines and the entries that an
		// existing reader records it for. A tie by the same object stays on the object, which
		// the object tie states (06, the Owner bar and D-B): the reader's entries are not
		// mixed with the object's.
		own := []int{}
		if row.Tie == TieOwnLine {
			own = row.Tied
		}
		out.EntryIDs = ids(slices.Concat(own, row.ReaderEntries))
		out.Placement = row.Placement
		out.ID = analysis.RegistrationID(kind, row.Line, sha, definition, row.ResultHanded, out.ObjectID)
		out.SetUntied(row.Untied)
		saved.Registrations = append(saved.Registrations, out)
	}
	saved.Candidates = savedCandidates(g, digest, name, ids)
	saved.Canonical()
	r.Registered = saved
}

// savedCandidates gives the candidates of 06c in the form the judged phase reads them,
// with entry IDs and the digests of their locations. The location rule of the saved rows
// holds for them: a candidate whose site, definition or object is in a file without a
// digest, or whose path fails the readers' path rule, is left out, as the row it could
// become could not be saved; a named object or a folder so placed gives no set. A line
// that an existing reader placed is settled and is left out too (08 section 4: the reader
// already knows the order).
func savedCandidates(g Registrations, digest func(string) (string, bool), name func(analysis.Span) *string, ids func([]int) []string) []analysis.RegistrationCandidate {
	type key struct{ line, definition analysis.Span }
	placed := map[key]bool{}
	for _, row := range g.Rows {
		if row.Placement != nil && row.Definition != nil {
			placed[key{row.Line, *row.Definition}] = true
		}
	}
	objectID := func(at *analysis.Span) (*string, bool) {
		if at == nil {
			return nil, true
		}
		sha, ok := digest(at.File)
		if !ok {
			return nil, false
		}
		id := analysis.ObjectID(*at, sha)
		return &id, true
	}
	out := []analysis.RegistrationCandidate{}
	for _, c := range g.CollectedCandidates {
		row := c.Row
		if row.Definition == nil || placed[key{row.Line, *row.Definition}] {
			continue
		}
		siteSHA, ok := digest(row.Line.File)
		definitionSHA, defined := digest(row.Definition.File)
		object, known := objectID(row.ObjectAt)
		if !ok || !defined || !known {
			continue
		}
		kind := analysis.RegistrationSiteValue
		switch row.Site {
		case SiteInline:
			kind = analysis.RegistrationSiteInline
		case SiteText:
			kind = analysis.RegistrationSiteText
		}
		saved := analysis.RegistrationCandidate{SiteKind: kind, Site: analysis.Location{Span: row.Line, SHA256: siteSHA},
			Definition: analysis.Location{Span: *row.Definition, SHA256: definitionSHA}, Name: name(*row.Definition), ResultHanded: row.ResultHanded,
			Object: row.Object, ObjectID: object, SameObject: []string{}, Limits: slices.Clone(row.Limits), FunctionEntries: ids(c.Functions), Sets: []analysis.EntrySet{}, Importers: c.Importers.Clone(), InTestFile: c.InTestFile}
		if row.Tie == TieSameObject {
			saved.SameObject = ids(row.Tied)
		}
		if saved.Limits == nil {
			saved.Limits = []string{}
		}
		for _, set := range c.Sets {
			s := analysis.EntrySet{By: set.By, Kind: set.Kind, EntryIDs: ids(set.Entries)}
			switch set.By {
			case analysis.EntrySetNamedObject:
				id, ok := objectID(set.Object)
				if !ok {
					continue
				}
				s.ObjectID = id
			case analysis.EntrySetFolder:
				if set.Path != "." && !analysis.SafeInputPath(set.Path) {
					continue
				}
				folder := set.Path
				s.Path = &folder
			}
			saved.Sets = append(saved.Sets, s)
		}
		out = append(out, saved)
	}
	return out
}

// objectTie is the object tie of a row tied by the same object (design 2.4): the value
// whose rule, read on the object's roster, gives exactly the entries that the collector
// tied. A row of a function entry is tied to the roster less its function entries (two
// function entries are never tied to each other). A tie that neither rule gives exactly is
// not saved: a reader would read entries that the collector did not tie.
func objectTie(r *analysis.AnalysisReport, tied, roster []int) string {
	set := func(indexes []int) []int {
		out := slices.Clone(indexes)
		slices.Sort(out)
		return slices.Compact(out)
	}
	want := set(tied)
	if slices.Equal(set(roster), want) {
		return analysis.ObjectTieAll
	}
	others := slices.DeleteFunc(slices.Clone(roster), func(i int) bool { return r.Entries[i].Kind == analysis.FunctionEntryKind })
	if slices.Equal(set(others), want) {
		return analysis.ObjectTieNotFunctions
	}
	return analysis.ObjectTieNone
}

// DefinitionLabel is the display label of the definition that spans exactly at, in the
// parsed file src whose bytes are text: the label of a callable as the functions table
// gives it (EnclosingCallable, a returned callable included), else the name that the
// grammar writes under the field "name" of the node (a class). nil for none, as for an
// inline function without a name, and for a label that cannot be saved.
func DefinitionLabel(src FunctionSource, text []byte, at analysis.Span) *string {
	if src.Root == nil || at.EndByte > int(src.Root.EndByte()) || at.StartByte < 0 || at.EndByte <= at.StartByte {
		return nil
	}
	n := src.Root.NamedDescendantForByteRange(uint(at.StartByte), uint(at.EndByte))
	for n != nil && (int(n.StartByte()) != at.StartByte || int(n.EndByte()) != at.EndByte) {
		if int(n.StartByte()) < at.StartByte || int(n.EndByte()) > at.EndByte {
			return nil
		}
		n = n.Parent()
	}
	if n == nil {
		return nil
	}
	if src.Label != nil {
		if _, callable := src.Label(n); callable {
			fn, label, ok, _ := EnclosingCallable(src.Root, uint(at.StartByte), uint(at.EndByte), src.Label, src.Decorator)
			if ok && label != "" && fn.StartByte() == n.StartByte() && fn.EndByte() == n.EndByte() {
				return &label
			}
			return nil
		}
	}
	if name := n.ChildByFieldName("name"); name != nil && int(name.EndByte()) <= len(text) {
		label := string(text[name.StartByte():name.EndByte()])
		if analysis.ValidFunctionLabel(label) {
			return &label
		}
	}
	return nil
}
