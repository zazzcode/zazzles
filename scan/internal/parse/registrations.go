package parse

import (
	"cmp"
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
	// LimitDefinitionUnresolved stays in the closed list; 06 no longer sets it, as a value
	// that names no definition is a count on its object (RegistrationObject.UnresolvedValues).
	LimitDefinitionUnresolved = "definition_unresolved"
	LimitLinesLeftOut         = "lines_left_out"
	LimitFilesUnread          = "files_unread"
)

// The budgets of section 4 ("Keep budgets and show every cut"); the free measurement sets them.
const (
	maxLinesPerDefinition = 64
	maxUntiedRows         = 512
	maxUntiedPerFile      = 64
	maxPackageLines       = 8
)

// RegistrationRow is one line that hands a function of the project to other code.
type RegistrationRow struct {
	// Definition is the function, method, class or inline function handed over, and
	// DefinitionKind says which. Both are empty for a value that names no definition
	// (LimitDefinitionUnresolved).
	Definition     *analysis.Span
	DefinitionKind string
	// Site is the site of the use (SiteValue, SiteMark, SiteBase, SiteInline, SiteText).
	Site string
	Line analysis.Span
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
}

// RegistrationObject is an object on which lines hand functions over.
type RegistrationObject struct {
	Name string
	At   analysis.Span
	// Entries are the indexes of the entries with a registration of their own that are
	// registered on the object.
	Entries []int
	// HandedTo are the objects that this object, with its entries, is handed to.
	HandedTo []analysis.Span
	// PackageValues counts the values of a package handed to the object; PackageLines are
	// the first lines.
	PackageValues int
	PackageLines  []analysis.Span
	// UnresolvedValues counts the values handed to the object that name no definition and
	// no package (parse.CallValueUnresolved): a count, not a row (06, the owner's revision
	// of 2026-12-21).
	UnresolvedValues int
}

// Registrations is what the collector gives for one language.
type Registrations struct {
	Rows    []RegistrationRow
	Objects []RegistrationObject
	// UntiedLeftOut counts the untied rows after the budget of the scan.
	UntiedLeftOut int
	// UntiedWithoutObject counts the untied candidates without a positive sign: no object
	// of the project (a parameter counts only when a call hands it one) and no full name
	// in text. They are not saved (06, the owner's revision of 2026-12-21).
	UntiedWithoutObject int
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
}

// browserEntryKind is the ingress kind of code that runs in the browser: it runs for no
// request of the server (06, "Save a line only when it can matter").
const browserEntryKind = "browser"

// registrationEntry is what the collector knows of one entry.
type registrationEntry struct {
	index    int
	handlers []analysis.Span
	// own says that the entry has a registration of its own: a registration whose origin
	// lies outside its handler (a route, a resolver, a mark that registers). A function
	// entry has none (its kind says so; its origin is the function itself), and neither
	// has a file that a server opens by its path (its origin is the file, its handler).
	own      bool
	origins  []analysis.Span
	marks    []analysis.Span // the marks on its handler and on the handler's class (a function entry: on its function or class)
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
	uses = withBases(uses)
	entries := registrationEntries(r)
	classes := classSpans(uses)
	for i := range entries {
		readEntry(&entries[i], uses)
	}
	copies := classMarkCopies(uses)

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
			if e.own && e.objects[*u.ReceiverAt] {
				o := object(u.Receiver, *u.ReceiverAt)
				if !slices.Contains(o.Entries, e.index) {
					o.Entries = append(o.Entries, e.index)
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
	for _, u := range uses.Uses {
		if !selected(u, &out) {
			continue
		}
		if u.Site == SiteMark && !u.MarkObject || u.Site == SiteBase {
			continue // a mark of a package or a decorator of the project, or a base: its values give the rows
		}
		if copies.of(u) || dropped(u, entries, classes) {
			continue
		}
		row := RegistrationRow{Definition: &u.Definition, DefinitionKind: u.DefinitionKind, Site: u.Site, Line: u.Line, ResultHanded: u.ResultHanded,
			TopLevel: u.Within.File == ""}
		row.Object, row.ObjectAt, row.Limits = objectOf(u.Receiver, u.ReceiverAt, u.ReceiverPackage, u.Conditional)
		fn := functionEntryOf(u.Definition, entries)
		row.Tie, row.Tied = ties(placeOf(u), row.ObjectAt, fn, entries)
		if row.Tie != TieNone {
			if !browserOnly(r, row.Tied) {
				rows = append(rows, row)
			}
			continue
		}
		if !keepUntied(row, fn, facts.Called) || units.browserOnly(row.Line.File) {
			continue
		}
		if !positive(row, u.Within, parameters, linked) {
			out.UntiedWithoutObject++
			continue
		}
		rows = append(rows, row)
	}

	for _, v := range uses.Values {
		if insideAny(v.Line, inside) {
			continue // code inside an entry gives no row and no count: the trace reads it
		}
		switch v.Kind {
		case CallValueObject:
			// One link between objects: an object with entries handed to another object.
			if v.Object != nil && v.ReceiverAt != nil && objects[*v.Object] != nil && len(objects[*v.Object].Entries) > 0 {
				o := objects[*v.Object]
				if !slices.Contains(o.HandedTo, *v.ReceiverAt) {
					o.HandedTo = append(o.HandedTo, *v.ReceiverAt)
				}
			}
		case CallValuePackage:
			if v.ReceiverAt != nil {
				o := object(v.Receiver, *v.ReceiverAt)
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

	out.Rows = budget(rows, &out)
	for i := range out.Rows {
		row := &out.Rows[i]
		if row.ObjectAt != nil {
			object(row.Object, *row.ObjectAt) // one roster for each object that a row names
		}
		files := []string{}
		if row.Definition != nil {
			files = append(files, row.Definition.File)
		}
		for _, e := range row.Tied {
			files = append(files, r.Entries[e].Location.Span.File)
		}
		if len(uses.FilesHidingUsesOf(files...)) > 0 {
			row.Limits = append(row.Limits, LimitFilesUnread)
		}
		slices.Sort(row.Limits)
		row.Limits = slices.Compact(row.Limits)
	}
	for _, o := range objects {
		slices.Sort(o.Entries)
		slices.SortFunc(o.HandedTo, compareSpan)
		out.Objects = append(out.Objects, *o)
	}
	slices.SortFunc(out.Objects, func(a, b RegistrationObject) int { return compareSpan(a.At, b.At) })
	return out
}

// registrationEntries reads the handlers and the registration origins of each entry from
// the neutral rows of the report.
func registrationEntries(r *analysis.AnalysisReport) []registrationEntry {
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
	for i := range out {
		e := &out[i]
		for _, o := range e.origins {
			if r.Entries[i].Kind != analysis.FunctionEntryKind && !insideAny(o, e.handlers) {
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
// of 2026-12-21). The collection itself is not changed.
func withBases(uses *ValueUses) *ValueUses {
	headers := map[analysis.Span]bool{}
	for _, u := range uses.Uses {
		if u.Site == SiteBase {
			headers[u.Line] = true
		}
	}
	view := *uses
	view.Uses = slices.Clone(uses.Uses)
	for i, u := range view.Uses {
		if u.Site == SiteValue && u.HandedTo == "" && u.Receiver == "" && headers[u.Line] {
			view.Uses[i].HandedTo = HandedMark
			view.Uses[i].MarkSubject = true // the base is what the header is about
		}
	}
	return &view
}

// readEntry reads, from the collection, the own lines and the objects of an entry. The
// object of an entry with a registration of its own is the receiver of the uses whose value
// stands in its registration (own), outside its handlers; the object of a function entry
// is the receiver of the lines that hand its function over.
func readEntry(e *registrationEntry, uses *ValueUses) {
	for _, u := range uses.Uses {
		if e.own {
			if (u.Site == SiteMark || u.Site == SiteBase) && marksHandler(u.Definition, e.handlers) {
				e.marks = append(e.marks, u.Line)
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
func selected(u ValueUse, out *Registrations) bool {
	switch {
	case u.HandedTo == HandedPart:
		out.Part++
		return false
	case slices.Contains(u.Limits, LimitUnclear):
		out.Unclear++
		return false
	case slices.Contains(u.Limits, LimitTextName):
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
// for the entry itself.
func dropped(u ValueUse, entries []registrationEntry, classes []analysis.Span) bool {
	mark := isMark(u)
	for _, e := range entries {
		if !e.own {
			continue
		}
		for _, h := range e.handlers {
			if within(h, u.Definition) {
				return true // the handler, or the class or object that holds it
			}
			if within(u.Line, h) && !(mark && slices.Contains(e.marks, u.Line)) {
				return true // inside the handler
			}
			for _, c := range classes {
				if within(h, c) && within(u.Line, c) && !mark {
					return true // inside a class whose methods are entries: its marks only
				}
			}
		}
	}
	return false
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
		case e.own && slices.Contains(e.marks, at.line) && holds(e):
			own = append(own, e.index)
		case !e.own && slices.Contains(e.handedAt, at.line) && holds(e) && (!at.mark || at.marked != nil || at.subject && slices.Contains(e.marks, at.line)):
			own = append(own, e.index)
		case !registration && object != nil && e.objects[*object]:
			same = append(same, e.index)
		}
	}
	switch {
	case len(own) > 0:
		return TieOwnLine, slices.Concat(own, same)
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

// budget applies the budgets after every narrowing (06 revision V9): at most
// maxLinesPerDefinition rows for one definition, maxUntiedPerFile untied rows for one file
// and maxUntiedRows untied rows for the scan, taken in this order: tied rows first, then
// untied rows with an object, then full names in text, each in source order. It counts the
// cuts and gives the kept rows in source order.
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
	untied := 0
	for _, row := range rows {
		if row.Definition != nil {
			d := *row.Definition
			if perDefinition[d] >= maxLinesPerDefinition {
				kept[last[d]].LinesLeftOut++
				continue
			}
		}
		if row.Tie == TieNone {
			if perFile[row.Line.File] >= maxUntiedPerFile || untied >= maxUntiedRows {
				out.UntiedLeftOut++
				continue
			}
			perFile[row.Line.File]++
			untied++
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
// the table exactly (analysis.FindFullNames). Such a line has no receiver.
func AddFullNameLines(uses *ValueUses, table map[string]FullName, inv Inventory) {
	if len(table) == 0 {
		return
	}
	names := make([]string, 0, len(table))
	for name := range table {
		names = append(names, name)
	}
	slices.Sort(names)
	paths := slices.Concat(inv.Config, inv.Deploy)
	for _, l := range analysis.FindFullNames(names, paths, func(path string) ([]byte, error) {
		return inv.Inputs.ReadFile(filepath.Join(inv.Root, filepath.FromSlash(path)), "source")
	}) {
		d := table[l.Name]
		uses.Add(ValueUse{Definition: d.At, DefinitionKind: d.Kind, Site: SiteText, Line: l.Line, Value: l.Line})
	}
	uses.Sort()
}

// RegistrationListing is one line of the listing that the free measurement reads.
type RegistrationListing struct {
	Language string
	// Row, Object or Scan is set.
	Row    *RegistrationRow
	Object *RegistrationObject
	Scan   *Registrations
	// Entries are the labels of the tied entries of a row, or of the entries of an object:
	// the method and path of an HTTP entry, else the name, else the identifier.
	Entries []string
}

// Listing returns the rows, the objects and the counts of the scan, one by one, for the
// free measurement of section 7.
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
