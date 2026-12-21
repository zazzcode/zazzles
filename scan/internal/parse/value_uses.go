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

// What gets a value at its line.
const (
	// HandedCall: the nearest call around the value holds it in its arguments, at any depth
	// of expression up to the next function body. Line is that call.
	HandedCall = "call"
	// HandedMark: a decorator or attribute holds the value in its arguments, or the
	// definition carries it (SiteMark). Line is that mark.
	HandedMark = "mark"
	// HandedPart: the nearest call or mark around the value holds something that the code
	// takes from it, not the value itself: a member, an element, or the result of a call
	// on it, as the class in bus.add('/u', Users.as_view()). Line is that call or mark,
	// and the receiver is its receiver. Whether what is taken stands for the definition is
	// the consumer's to decide.
	HandedPart = "part"
)

// Handed reports that a call or a mark gets the value itself.
func Handed(to string) bool {
	return to == HandedCall || to == HandedMark
}

// The limits of one use.
const (
	// LimitReceiverUnresolved: the use has a receiver that the reader does not resolve to a
	// binding of the project.
	LimitReceiverUnresolved = "receiver_unresolved"
	// LimitUnclear: the object of a method is not known, so the place is kept for every
	// method of that name.
	LimitUnclear = "unclear"
	// LimitTextName: the place is a text that equals the name of a function. Nothing in the
	// code says that the text is used as a function.
	LimitTextName = "text_name"
)

// Why a file was not read.
const (
	// UnreadSyntax: the file has syntax errors, so the walk skips it.
	UnreadSyntax = "syntax_error"
	// UnreadFailed: the collection failed in the file. The scan itself read it.
	UnreadFailed = "collection_failed"
	// UnreadLoad: the file could not be opened, or is over the size limit.
	UnreadLoad = "not_loaded"
	// UnreadOutOfScope: no reader of the scan reads the file, because the project's own
	// configuration leaves it out. The rule follows the report and not a path: a file in
	// which the report has or can have an entry is read by the collection, a file of
	// tests and the file named by --entry included. A file out of scope is no part of the
	// project that the scan reports on, so it is no part of the collection either, in a
	// whole scan and in a scan of one entry alike. It is listed so that nothing
	// disappears silently. It is not a file in which a use is hidden: a consumer reads
	// FilesHidingUses, never the length of FilesUnread.
	UnreadOutOfScope = "out_of_scope"
)

// ValueUse is one place where a definition stands as a value or carries a mark.
type ValueUse struct {
	// Definition is the function, method, class or inline function, and DefinitionKind
	// says which (ValueFunction, ValueMethod, ValueClass, ValueInline).
	Definition     analysis.Span
	DefinitionKind string
	// Site says how the definition stands at Line (SiteValue, SiteMark, SiteBase, SiteInline).
	Site string
	// HandedTo says what gets the value: a call (HandedCall), a mark (HandedMark), a call or
	// a mark that gets a part of it (HandedPart), or nothing (empty: the name stands in a
	// statement or in a class header). A consumer that looks
	// for the lines that hand a definition to other code selects by it and reads no code.
	HandedTo string
	// Line is the call or the mark that gets the value or a part of it (HandedTo); else the
	// statement that holds it, or the class header.
	Line analysis.Span
	// ResultHanded says that the value is the result of a call of the definition, as in
	// app.use(limit(10)).
	ResultHanded bool
	// Receiver is the object that gets the value: the object of the call, the leftmost name
	// of a mark, or the name that the result of a call on a name of no definition is bound
	// to. Empty when there is none. ReceiverAt is the binding the reader resolves it to.
	Receiver   string
	ReceiverAt *analysis.Span
	// Limits are the limits of this use (LimitReceiverUnresolved, LimitUnclear, LimitTextName).
	Limits []string
}

// ValueUses is the collection of one language reader.
type ValueUses struct {
	Uses []ValueUse
	// FilesUnread are the files that the walk did not read, each with its reason in
	// UnreadWhy (UnreadSyntax, UnreadFailed, UnreadLoad, UnreadOutOfScope). A use in a file
	// with one of the first three reasons is not seen (FilesHidingUses). A file that is out
	// of scope is no part of the collection.
	FilesUnread []string
	UnreadWhy   map[string]string
	seen        map[valueKey]int
}

type valueKey struct {
	definition, line analysis.Span
	site, handed     string
	result           bool
}

// Add keeps a use once. A use with a receiver that has no binding gets
// LimitReceiverUnresolved. When one place is found twice, a limit stays only when both
// readings have it, so that the result does not depend on the order of the walk.
func (v *ValueUses) Add(u ValueUse) {
	key := valueKey{u.Definition, u.Line, u.Site, u.HandedTo, u.ResultHanded}
	if v.seen == nil {
		v.seen = map[valueKey]int{}
	}
	if u.Receiver != "" && u.ReceiverAt == nil && !slices.Contains(u.Limits, LimitReceiverUnresolved) {
		u.Limits = append(slices.Clone(u.Limits), LimitReceiverUnresolved)
	}
	if i, ok := v.seen[key]; ok {
		kept := &v.Uses[i]
		kept.Limits = slices.DeleteFunc(slices.Clone(kept.Limits), func(l string) bool { return !slices.Contains(u.Limits, l) })
		if len(kept.Limits) == 0 {
			kept.Limits = nil
		}
		return
	}
	v.seen[key] = len(v.Uses)
	v.Uses = append(v.Uses, u)
}

// Unread notes a file that the walk did not read, once, with the first reason.
func (v *ValueUses) Unread(file, why string) {
	if slices.Contains(v.FilesUnread, file) {
		return
	}
	v.FilesUnread = append(v.FilesUnread, file)
	if v.UnreadWhy == nil {
		v.UnreadWhy = map[string]string{}
	}
	v.UnreadWhy[file] = why
}

// FilesHidingUses returns the unread files in which a use may be hidden: every file of
// FilesUnread but those that the scan leaves out by design (UnreadOutOfScope). It is the
// one place that says which unread file is a limit of the uses.
func (v *ValueUses) FilesHidingUses() []string {
	var out []string
	for _, file := range v.FilesUnread {
		if v.UnreadWhy[file] != UnreadOutOfScope {
			out = append(out, file)
		}
	}
	return out
}

// Recover is deferred by the hooks of the collection in the walks of the readers: a
// failure of the collection leaves the file unread and never stops the walk it runs in.
func (v *ValueUses) Recover(file string) {
	if recover() != nil {
		v.Unread(file, UnreadFailed)
	}
}

// Sort orders the uses by definition, then by line and site, and the unread files by name,
// so that the collection is the same scan after scan.
func (v *ValueUses) Sort() {
	slices.SortFunc(v.Uses, func(a, b ValueUse) int {
		return cmp.Or(compareSpan(a.Definition, b.Definition), compareSpan(a.Line, b.Line), cmp.Compare(a.Site, b.Site), cmp.Compare(a.HandedTo, b.HandedTo), compareBool(a.ResultHanded, b.ResultHanded))
	})
	slices.Sort(v.FilesUnread)
	v.seen = make(map[valueKey]int, len(v.Uses))
	for i, u := range v.Uses {
		v.seen[valueKey{u.Definition, u.Line, u.Site, u.HandedTo, u.ResultHanded}] = i
	}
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
