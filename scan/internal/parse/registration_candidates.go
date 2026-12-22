package parse

import (
	"path"
	"slices"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// This file gives step 06c, the candidates for the judge
// (.zazz/specifications/report-shared-code-middleware/06c-judge-candidates.md). The
// collector of 06 selects every line that hands a function of the project to other code;
// the positive sign of 06 (positive) decides which untied lines a scan without the
// decision model saves. The judged phase asks the model about every such line instead:
// the candidates are the selected lines outside the entries' own code, tied by their object
// only or untied, before the positive sign. Each carries the sets of entries that the model
// may choose from, from the collector's facts only, and two facts about its file that drop
// nothing: its importers, and whether the reader took it as a file of tests. They stay in
// memory (analysis.RegisteredFunctions.Candidates) and change no output.

// RegistrationCandidate is one candidate of a language, before its locations are checked
// (SavedRegistrations gives the analysis form).
type RegistrationCandidate struct {
	// Row is the line as the collector reads it: its tie is TieSameObject or TieNone, never
	// TieOwnLine (an own line is proven and never asked).
	Row RegistrationRow
	// Functions are the indexes of the function entries whose function the definition is
	// or holds: they stand in none of its sets.
	Functions []int
	Sets      []EntrySet
	// Importers is the importer fact of the file of the line (fileImporters).
	Importers analysis.FileImporters
	// InTestFile says that the reader took the file of the line as a file of tests
	// (ValueUses.TestFile): a fact for the decision model that drops nothing.
	InTestFile bool
}

// EntrySet is one set of recorded entries of one kind (analysis.EntrySet), by index.
type EntrySet struct {
	By string
	// Object is the binding of the object of an EntrySetObject or EntrySetNamedObject set.
	Object *analysis.Span
	// Path is the folder of an EntrySetFolder set, "." for the scan root.
	Path    string
	Kind    string
	Entries []int
}

// candidateFacts are what the candidates read beside the rows: the entries, the objects
// and the importers of files, built once for a language.
type candidateFacts struct {
	r       *analysis.AnalysisReport
	entries []registrationEntry
	objects map[analysis.Span]*RegistrationObject
	// into are the objects handed to each object: every call outside the entries' own code
	// that hands one object of the project to another (CallValueObject), whether the object
	// handed over has entries of its own or not. 06 saves a handed_to link only for an
	// object with entries of its own; the chain of a candidate needs the steps between,
	// too, and is built here in memory. It changes no saved link.
	into map[analysis.Span][]analysis.Span
	// test is the reader's own decision that a file is a file of tests.
	test func(file string) bool
	// lineFolders are, for each object, the folders of the registration lines of its
	// entries: its own entries' origins, its function entries' hand-over lines.
	lineFolders map[analysis.Span]map[string]bool
	// folders keeps the members of each folder (folderMembers).
	folders   map[string][]int
	importers fileImporters
}

func newCandidateFacts(r *analysis.AnalysisReport, entries []registrationEntry, objects map[analysis.Span]*RegistrationObject, uses *ValueUses, inside []analysis.Span,
	importers fileImporters) *candidateFacts {
	f := &candidateFacts{r: r, entries: entries, objects: objects, into: map[analysis.Span][]analysis.Span{}, lineFolders: map[analysis.Span]map[string]bool{},
		folders: map[string][]int{}, importers: importers, test: uses.TestFile}
	for _, v := range uses.Values {
		if v.Kind != CallValueObject || v.Object == nil || v.ReceiverAt == nil || insideAny(v.Line, inside) {
			continue // code inside an entry is the trace's, as in 06
		}
		if !slices.Contains(f.into[*v.ReceiverAt], *v.Object) {
			f.into[*v.ReceiverAt] = append(f.into[*v.ReceiverAt], *v.Object)
		}
	}
	for at, o := range objects {
		folders := map[string]bool{}
		for _, i := range slices.Concat(o.Entries, o.FunctionEntries) {
			for _, line := range slices.Concat(entries[i].origins, entries[i].handedAt) {
				folders[path.Dir(line.File)] = true
			}
		}
		f.lineFolders[at] = folders
	}
	for at := range f.into {
		slices.SortFunc(f.into[at], compareSpan)
	}
	return f
}

// member reports an entry that a set holds (06c section 4): an entry with a registration
// of its own, and a function entry whose function a line or a mark hands over; never a
// browser entry, which runs for no request.
func (f *candidateFacts) member(i int) bool {
	e := f.entries[i]
	return (e.own || len(e.handedAt) > 0) && f.r.Entries[i].Kind != browserEntryKind
}

// candidate gives the candidate of a row, with its sets. definition is the definition of
// its use; the function entries that it is or holds stand in none of its sets.
func (f *candidateFacts) candidate(row RegistrationRow, definition analysis.Span) RegistrationCandidate {
	c := RegistrationCandidate{Row: row, Importers: f.importers.of(row.Line.File), InTestFile: f.test(row.Line.File)}
	for _, e := range f.entries {
		if !e.own && len(e.handedAt) > 0 && holdsAny(definition, e.handlers) {
			c.Functions = append(c.Functions, e.index)
		}
	}
	var sets []EntrySet
	add := func(by string, object *analysis.Span, folder string, members []int) {
		members = slices.DeleteFunc(slices.Clone(members), func(i int) bool { return !f.member(i) || slices.Contains(c.Functions, i) })
		slices.Sort(members)
		members = slices.Compact(members)
		kinds := map[string][]int{}
		for _, i := range members {
			kinds[f.r.Entries[i].Kind] = append(kinds[f.r.Entries[i].Kind], i)
		}
		names := make([]string, 0, len(kinds))
		for kind := range kinds {
			names = append(names, kind)
		}
		slices.Sort(names)
		for _, kind := range names {
			if slices.ContainsFunc(sets, func(s EntrySet) bool { return slices.Equal(s.Entries, kinds[kind]) }) {
				continue // the same entries as a set before it
			}
			sets = append(sets, EntrySet{By: by, Object: object, Path: folder, Kind: kind, Entries: kinds[kind]})
		}
	}
	// 1. The object: its entries and those of the objects handed to it, to the end. An
	// object on the way that has no entry of its own passes on those below it.
	if at := row.ObjectAt; at != nil {
		var members []int
		seen := map[analysis.Span]bool{*at: true}
		queue := []analysis.Span{*at}
		for len(queue) > 0 {
			o := queue[0]
			queue = queue[1:]
			if obj := f.objects[o]; obj != nil {
				members = append(members, slices.Concat(obj.Entries, obj.FunctionEntries)...)
			}
			for _, from := range f.into[o] {
				if !seen[from] {
					seen[from] = true
					queue = append(queue, from)
				}
			}
		}
		add(analysis.EntrySetObject, at, "", members)
	}
	// 2. The other objects that the registration lines of entries in the line's folder name.
	folder := path.Dir(row.Line.File)
	var named []analysis.Span
	for at := range f.objects {
		if (row.ObjectAt == nil || at != *row.ObjectAt) && f.lineFolders[at][folder] {
			named = append(named, at)
		}
	}
	slices.SortFunc(named, compareSpan)
	for _, at := range named {
		o := f.objects[at]
		add(analysis.EntrySetNamedObject, &at, "", slices.Concat(o.Entries, o.FunctionEntries))
	}
	// 3. The folders, from the line's folder up to the scan root.
	for dir := folder; ; dir = path.Dir(dir) {
		add(analysis.EntrySetFolder, nil, dir, f.folderMembers(dir))
		if dir == "." || dir == "/" || dir == "" {
			break
		}
	}
	c.Sets = sets
	return c
}

// folderMembers are the entries whose file lies in the folder, "." for every entry.
func (f *candidateFacts) folderMembers(dir string) []int {
	if members, ok := f.folders[dir]; ok {
		return members
	}
	members := []int{}
	for i, e := range f.r.Entries {
		if dir == "." || inFolder(e.Location.Span.File, dir) {
			members = append(members, i)
		}
	}
	f.folders[dir] = members
	return members
}

// inFolder reports a file that lies in the folder or below it.
func inFolder(file, dir string) bool {
	return len(file) > len(dir) && file[:len(dir)] == dir && file[len(dir)] == '/'
}

// fileImporters gives the importer fact of a candidate (06c section 4): the files that the
// language reader saw importing a file (RegistrationFacts.Importers), with those of them
// that the reader took as files of tests (ValueUses.TestFile). It is a fact for the
// decision model and drops nothing: a reader does not see every way a file is loaded (a
// path built when the program runs, a name in text or in settings, a start script), so
// "only files of tests import it" cannot prove in Go that a file is no part of the
// application.
type fileImporters struct {
	test      func(file string) bool
	importers func(file string) []string
	// unread says that the reader left a file of the language unread whose imports it
	// therefore did not see.
	unread bool
	memo   map[string]analysis.FileImporters
}

func (s *fileImporters) of(file string) analysis.FileImporters {
	if v, ok := s.memo[file]; ok {
		return v
	}
	v := analysis.FileImporters{Files: []string{}, Tests: []string{}, FilesUnread: s.unread}
	if s.importers != nil {
		v.Files = append(v.Files, s.importers(file)...)
		slices.Sort(v.Files)
		v.Files = slices.Compact(v.Files)
		for _, from := range v.Files {
			if s.test(from) {
				v.Tests = append(v.Tests, from)
			}
		}
	}
	if s.memo == nil {
		s.memo = map[string]analysis.FileImporters{}
	}
	s.memo[file] = v
	return v
}
