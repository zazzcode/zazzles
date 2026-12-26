package parse

import (
	"slices"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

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
		// tie is none.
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
// is bound to is no sign: const server = make(handler) says only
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
