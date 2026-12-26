package parse

import (
	"cmp"
	"slices"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The collector selects, from the value uses of one language (ValueUses),
// the lines that hand a function of the project to other code and ties each line
// to the entries that it can run for. It reads no code and names no framework,
// queue or library: each language reader maps its grammar to the collected facts.

// The ties of a row.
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

// The limits of a row.
const (
	LimitConditional      = "conditional"
	LimitObjectUnresolved = "object_unresolved"
	LimitLinesLeftOut     = "lines_left_out"
	LimitFilesUnread      = "files_unread"
)

// Each budget limits how many lines the collector retains.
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
	// no package (parse.CallValueUnresolved): a count, not a row.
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
	// in text. They are not saved.
	UntiedWithoutObject int
	// CollectedCandidates are the candidates for the judge as the collector keeps them
	// (registration_candidates.go), in source order, before any budget. They are not
	// yet what the judged phase asks: the readers place after the collection, and
	// SavedRegistrations then leaves out a line that a reader placed and one that fails the
	// location rule (savedCandidates). The judged phase reads only
	// analysis.RegisteredFunctions.Candidates.
	CollectedCandidates []RegistrationCandidate
	// Part, Unclear and TextName count the uses that give no row by these limits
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
	// registered: it does not run for that entry and is no own line of it.
	MarksWrapUpward bool
	// Importers gives the files of the language that import a file, by the reader's own
	// module resolution. nil: none is known.
	Importers func(file string) []string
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
	// parameters says, for each parameter binding, whether a call of the project hands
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
	// pending are the candidates for the judge, with the definitions of their uses:
	// every row below that is tied by its object only or untied, before the positive sign.
	// A base in a class header is none, and neither is a function written in a mark on a
	// line without an object of the project (a type thunk, which is untied and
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
	for i, u := range uses.Uses {
		if !selected(u, &out) {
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
		if !positive(row, u.Within, parameters, linked) {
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

// selected reports a use that the collector reads: a use that a call or a mark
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

// keepUntied applies "Save a line only when it can matter": an untied line of a function
// entry when it names an object, any other when the project never calls the definition.
func keepUntied(row RegistrationRow, fn *registrationEntry, called func(definition, line analysis.Span) bool) bool {
	if fn != nil {
		return row.Object != ""
	}
	return called == nil || !called(*row.Definition, row.Line)
}

// budget applies the budgets of one language after every narrowing: at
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
