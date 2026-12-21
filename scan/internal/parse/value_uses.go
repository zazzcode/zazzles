package parse

import (
	"cmp"
	"slices"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// This file holds the neutral shape of one collection: every place where a definition of
// the project stands as a value or carries a mark (issue 328, part 2; contract
// .zazz/specifications/scan/328-form-route-uses.md). Each language reader fills it in the
// walk that finds the uses of its functions. A place is collected by one definition closed
// by three exclusions: the definition itself, an import or export of it, and a call of it.
// Go collects the places. It never decides which of them matter: that is the consumer's,
// which also counts what its budget cuts. Nothing here names a framework.

// What a used definition is.
const (
	ValueFunction = "function"
	ValueMethod   = "method"
	ValueClass    = "class"
	ValueInline   = "inline" // a function written where it is used: a closure, a lambda
)

// How a definition stands at its line.
const (
	// SiteValue: its name, or a call of it whose result is handed over, stands as a value.
	SiteValue = "value"
	// SiteMark: a decorator or attribute on the definition or on its class.
	SiteMark = "mark"
	// SiteBase: a base class or interface in the header of the definition or of its class.
	SiteBase = "base"
	// SiteInline: an inline function, at the place where it is written.
	SiteInline = "inline"
)

// The limits of one use.
const (
	// LimitReceiverUnresolved: the use has a receiver that the reader does not resolve to a
	// binding of the project.
	LimitReceiverUnresolved = "receiver_unresolved"
	// LimitUnclear: the object of a method is not known, so the place is kept for every
	// method of that name.
	LimitUnclear = "unclear"
)

// ValueUse is one place where a definition stands as a value or carries a mark.
type ValueUse struct {
	// Definition is the function, method, class or inline function, and DefinitionKind
	// says which (ValueFunction, ValueMethod, ValueClass, ValueInline).
	Definition     analysis.Span
	DefinitionKind string
	// Site says how the definition stands at Line (SiteValue, SiteMark, SiteBase, SiteInline).
	Site string
	// Line is the call that gets the value, also through a list or object there; else the
	// statement that holds it; the mark; or the class header.
	Line analysis.Span
	// ResultHanded says that the value is the result of a call of the definition, as in
	// app.use(limit(10)).
	ResultHanded bool
	// Receiver is the object that gets the value: the object of the call, the leftmost name
	// of a mark, or the name that the result of a call on a name of no definition is bound
	// to. Empty when there is none. ReceiverAt is the binding the reader resolves it to.
	Receiver   string
	ReceiverAt *analysis.Span
	// Limits are the limits of this use (LimitReceiverUnresolved, LimitUnclear).
	Limits []string
}

// ValueUses is the collection of one language reader.
type ValueUses struct {
	Uses []ValueUse
	// FilesUnread are the files of the project that the walk did not read, such as one with
	// syntax errors. A use in them is not seen.
	FilesUnread []string
	seen        map[valueKey]bool
}

type valueKey struct {
	definition, line analysis.Span
	site             string
	result           bool
}

// Add keeps a use once. A use with a receiver that has no binding gets
// LimitReceiverUnresolved.
func (v *ValueUses) Add(u ValueUse) {
	key := valueKey{u.Definition, u.Line, u.Site, u.ResultHanded}
	if v.seen == nil {
		v.seen = map[valueKey]bool{}
	}
	if v.seen[key] {
		return
	}
	v.seen[key] = true
	if u.Receiver != "" && u.ReceiverAt == nil && !slices.Contains(u.Limits, LimitReceiverUnresolved) {
		u.Limits = append(slices.Clone(u.Limits), LimitReceiverUnresolved)
	}
	v.Uses = append(v.Uses, u)
}

// Unread notes a file that the walk did not read, once.
func (v *ValueUses) Unread(file string) {
	if !slices.Contains(v.FilesUnread, file) {
		v.FilesUnread = append(v.FilesUnread, file)
	}
}

// Sort orders the uses by definition, then by line and site, and the unread files by name,
// so that the collection is the same scan after scan.
func (v *ValueUses) Sort() {
	slices.SortFunc(v.Uses, func(a, b ValueUse) int {
		return cmp.Or(compareSpan(a.Definition, b.Definition), compareSpan(a.Line, b.Line), cmp.Compare(a.Site, b.Site), compareBool(a.ResultHanded, b.ResultHanded))
	})
	slices.Sort(v.FilesUnread)
}

// Of returns the uses of one definition, in the order of the collection.
func (v *ValueUses) Of(definition analysis.Span) []ValueUse {
	var out []ValueUse
	for _, u := range v.Uses {
		if u.Definition == definition {
			out = append(out, u)
		}
	}
	return out
}

func compareSpan(a, b analysis.Span) int {
	return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.StartByte, b.StartByte), cmp.Compare(a.EndByte, b.EndByte))
}

func compareBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return 1
	}
	return -1
}
