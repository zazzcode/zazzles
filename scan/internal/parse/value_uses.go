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
	// SiteText: a quoted text that spells the full name of the definition exactly: the
	// dotted module path of its file and its name in Python, its namespaced name in PHP
	// (step 06, the third case). JavaScript has no full name of a definition.
	SiteText = "text"
	// SiteReader: the function comes from an existing reader, with no line that hands it
	// over (registrations_readers.go of a language); no use of the collection has it.
	SiteReader = "reader"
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
	// UnreadOutOfScope: the collection does not read the file, because the project's own
	// configuration leaves it out and --entry does not name it. Such a file is no part of
	// the project that the scan reports on, so it is no part of the collection either, in
	// a whole scan and in a scan of one entry alike. It says a lot about an entry that
	// --entry names in such a file: the rest of that code lies beside it.
	UnreadOutOfScope = "out_of_scope"
	// UnreadTestWithoutEntry: a file of tests in which the report of this scan has no entry
	// (ValueScope). What a test hands over or calls says nothing about the application,
	// and the walk of the uses leaves it out for the same reason. It says a lot about an
	// entry or a definition that itself lies in a file of tests: the rest of that code (the
	// handler's own file, the file that mounts or registers) is in such files.
	//
	// A file with one of these two reasons is listed so that nothing disappears silently.
	// Whether it is a file in which a use is hidden depends on whose use is asked for: a
	// consumer reads FilesHidingUsesOf, never the length of FilesUnread.
	UnreadTestWithoutEntry = "test_without_entry"
)

// ValueScope is the one rule for the files that a collection reads, the same in every
// language: the files that this scan's report takes as the application. These are every
// file that the walk of the uses reads, and every file in which the report has an entry,
// the file that --entry names included. A file of tests in which the report has no entry
// is not read; it is listed with UnreadTestWithoutEntry. The rule follows the report and
// not a path: which file is a file of tests is the decision that the walk of the uses of
// each language already makes, and the scope adds only "the report has an entry here".
type ValueScope struct {
	entries map[string]bool
}

// ScopeOfReport takes the files in which the report has an entry, and the file that
// --entry names (empty in a whole scan).
func ScopeOfReport(r *analysis.AnalysisReport, entry string) ValueScope {
	s := ValueScope{entries: map[string]bool{}}
	if entry != "" {
		s.entries[entry] = true
	}
	if r != nil {
		for _, e := range r.Entries {
			s.entries[e.Location.Span.File] = true
		}
	}
	return s
}

// HasEntry reports a file in which the report has an entry.
func (s ValueScope) HasEntry(file string) bool {
	return s.entries[file]
}

// Reads reports whether the collection reads a file. test says that the walk of the uses
// leaves the file out as a file of tests.
func (s ValueScope) Reads(file string, test bool) bool {
	return !test || s.entries[file]
}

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
	// The facts below were added for step 06 (registered functions); the same walk sets
	// them, by the rule of each field, and they change no report.
	//
	// Value is the value itself: the name, the call or the inline function. Empty for a mark
	// or a base, which has no value of its own.
	Value analysis.Span
	// Conditional says that Line stands in a branch, a loop or an exception handler: an
	// ancestor between Line and the next function body, or the top of the file, that the
	// grammar calls a conditional, a loop or an exception handler. A short-circuit or a
	// ternary inside Line is no branch of the line.
	Conditional bool
	// ReceiverPackage says that the leftmost name of Receiver is an import from outside the
	// project: a name of a package, such as the decorator in @guarded(AdminGuard). Such a
	// receiver is no object of the project.
	ReceiverPackage bool
	// MarkObject says that a mark (SiteMark) reads a member of its leftmost name, and that
	// the name is bound to an object of the project, not to a definition: bus in
	// @bus.before, pipe in @pipe.on_fail(404). Only such a mark hands the definition to an
	// object. A mark that is a name or a call of one (@any_owner, @Shared()), and a member
	// of a package, a module or a class (@auth.require), is the decorator itself: its own
	// name, when it names a definition of the project, is a value that the mark gets (06,
	// the owner's revision of 2026-12-21).
	MarkObject bool
	// MarkSubject says that a value that a mark gets (HandedMark) is what the mark is or is
	// about: the mark's own name or call (any_owner in @any_owner, limit(5) in @limit(5)), or
	// a value standing by itself as a positional argument of the mark (AuthGuard in
	// @guarded(AuthGuard), Guard::class in #[AsTask(Guard::class)]). A function written in
	// the mark, a value under a keyword or a name (sender=Model, model: Item::class) and a
	// value inside another value (a list, an object literal, a function written there) are
	// not (06, the owner's revision of 2026-12-21, round 2).
	MarkSubject bool
	// Within is the innermost function, method or inline function whose body holds Line;
	// empty when none does (top level, a class body, a mark on a definition).
	Within analysis.Span
}

// What a value on a call is, when it names no definition of the project (CallValue).
const (
	// CallValueObject: a name that the reader resolves to one binding of the project, which
	// a use of this collection has as its receiver: an object handed to the object of the
	// call, as ordersRouter in app.use('/orders', ordersRouter).
	CallValueObject = "object"
	// CallValuePackage: the leftmost name of the value is an import from outside the
	// project, as cors in app.use(cors()).
	CallValuePackage = "package"
	// CallValueUnresolved: any other value that is no literal of the grammar: a parameter, a
	// spread, an element, a computed value.
	CallValueUnresolved = "unresolved"
)

// HoldsUse reports whether a collected use starts in value's half-open byte
// range and ends at or before its end. The spans in held must come from
// value's file and be sorted by StartByte.
func HoldsUse(held []analysis.Span, value analysis.Span) bool {
	i, _ := slices.BinarySearchFunc(held, value.StartByte, func(h analysis.Span, start int) int { return h.StartByte - start })
	for ; i < len(held) && held[i].StartByte < value.EndByte; i++ {
		if held[i].EndByte <= value.EndByte {
			return true
		}
	}
	return false
}

// CallValue is one direct argument of a call made on an object that the collection knows
// (the receiver binding of one of its uses) that names no definition of the project, or
// an object of that kind handed to a call on another binding of the project. One rule,
// with no list of kinds of arguments: a literal of the grammar and a value that holds a
// use of the collection give none, a name of such an object is CallValueObject, a value
// whose leftmost name is an import from outside the project is CallValuePackage, and
// anything else is CallValueUnresolved. Added for step 06. An object of that kind passed
// to a parameter of a function of the project is CallValueObject too, with the parameter
// as its receiver (06, the owner's revision of 2026-12-21: one step, like a mount).
type CallValue struct {
	Kind string
	// Value is the argument; Line is the call.
	Value, Line analysis.Span
	// Receiver is the object of the call, ReceiverAt its binding (never nil).
	Receiver   string
	ReceiverAt *analysis.Span
	// Object is the binding of the name handed over (CallValueObject only).
	Object *analysis.Span
	// Conditional is the rule of ValueUse.Conditional for Line.
	Conditional bool
}

// ValueUses is the collection of one language reader.
type ValueUses struct {
	Uses []ValueUse
	// Values are the values on calls that name no definition of the project (CallValue),
	// in the order of Sort.
	Values []CallValue
	// Parameters are the receiver bindings that are a parameter of a function, one binding
	// inside its body (06, the owner's revision of 2026-12-21). Such an object is an object
	// of the project only when a call of the project hands one over to it (a CallValue of
	// kind CallValueObject at that binding).
	Parameters map[analysis.Span]bool
	// FilesUnread are the files that the walk did not read, each with its reason in
	// UnreadWhy (UnreadSyntax, UnreadFailed, UnreadLoad, UnreadOutOfScope,
	// UnreadTestWithoutEntry). A use in a file with one of the first three reasons is not
	// seen. A file out of scope is no part of the collection. A test without an entry is
	// no part of the application, and a part of the code around an entry or a definition
	// in a file of tests (FilesHidingUsesOf).
	FilesUnread []string
	UnreadWhy   map[string]string
	seen        map[valueKey]int
	// kinds are the files that are left unread by design unless the report has an entry
	// in them, read or not, under the reason that such a file gets when it is not read:
	// the files that the reader took as files of tests (InScope), and the files that the
	// project's own configuration leaves out (OutOfScope).
	kinds map[string]map[string]bool
}

// AddParameter records a receiver binding that is a parameter (Parameters).
func (v *ValueUses) AddParameter(at analysis.Span) {
	if v.Parameters == nil {
		v.Parameters = map[analysis.Span]bool{}
	}
	v.Parameters[at] = true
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

// InScope is the one call of the scope's rule for a reader. It reports whether the
// collection reads the file, lists a file that the rule leaves unread with
// UnreadTestWithoutEntry, and keeps which files the reader took as files of tests, so
// that FilesHidingUsesOf needs no second decision about that. test is the reader's own
// decision (ValueScope.Reads).
func (v *ValueUses) InScope(s ValueScope, file string, test bool) bool {
	if test {
		v.ofKind(file, UnreadTestWithoutEntry)
	}
	if s.Reads(file, test) {
		return true
	}
	v.Unread(file, UnreadTestWithoutEntry)
	return false
}

// OutOfScope keeps a file that the project's own configuration leaves out, and lists it
// with UnreadOutOfScope unless read: the file that --entry names is read by the report
// and by the collection, and is still a file of that kind for FilesHidingUsesOf.
func (v *ValueUses) OutOfScope(file string, read bool) {
	v.ofKind(file, UnreadOutOfScope)
	if !read {
		v.Unread(file, UnreadOutOfScope)
	}
}

// TestFile reports a file that the language reader took as a file of tests (InScope): the
// reader's own decision, kept once. Step 06c reads it for two facts on a candidate (the
// file of its line, and the importers of that file) and drops nothing by it.
func (v *ValueUses) TestFile(file string) bool {
	return v.kinds[UnreadTestWithoutEntry][file]
}

// unreadFiles reports that the walk left a file unread that is a part of the application
// (UnreadSyntax, UnreadFailed, UnreadLoad): what such a file imports was not seen.
func (v *ValueUses) unreadFiles() bool {
	for _, file := range v.FilesUnread {
		if why := v.UnreadWhy[file]; why != UnreadOutOfScope && why != UnreadTestWithoutEntry {
			return true
		}
	}
	return false
}

func (v *ValueUses) ofKind(file, why string) {
	if v.kinds == nil {
		v.kinds = map[string]map[string]bool{}
	}
	if v.kinds[why] == nil {
		v.kinds[why] = map[string]bool{}
	}
	v.kinds[why][file] = true
}

// FilesHidingUsesOf returns the unread files in which a use may be hidden for one record.
// files are the files of that record: the file of its entry and the file of its
// definition. It is the one place that says which unread file is a limit of the uses, by
// one rule:
//
//   - A file that was not read although it is a part of what the collection reads
//     (UnreadSyntax, UnreadLoad, UnreadFailed) hides a use of anything.
//   - A file that is left unread by design (UnreadTestWithoutEntry, UnreadOutOfScope)
//     hides no use of an entry or a definition outside the files of its kind, and it
//     hides one of an entry or a definition in a file of its kind: only the files of
//     that kind with an entry are read, so the handler's own file, or the file that
//     mounts or registers, can be among the unread ones. The kinds are the files of
//     tests, and the files that the project's own configuration leaves out; a record of
//     a whole scan lies in none of the second kind.
//
// Without a file the answer is the one for the application.
func (v *ValueUses) FilesHidingUsesOf(files ...string) []string {
	var out []string
	for _, file := range v.FilesUnread {
		why := v.UnreadWhy[file]
		if why == UnreadOutOfScope || why == UnreadTestWithoutEntry {
			if kind := v.kinds[why]; !slices.ContainsFunc(files, func(f string) bool { return kind[f] }) {
				continue
			}
		}
		out = append(out, file)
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
