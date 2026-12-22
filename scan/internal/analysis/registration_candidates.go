package analysis

import (
	"cmp"
	"slices"
	"strings"
)

// This file holds the candidates for the judge of step 06c
// (.zazz/specifications/report-shared-code-middleware/06c-judge-candidates.md): the lines
// that hand a function of the project to other code and that only the decision model can
// place, kept in memory for the judged phase. A candidate is no saved row: it is never
// written, never read back and changes no output. A scan without the decision model
// saves what the positive sign of 06 keeps (RegisteredFunctions.Registrations), as
// before.

// The kinds of a set of entries (06c section 4): the same values as PlacementGroup.By.
const (
	// EntrySetObject: the entries on the candidate's object and on the objects handed to
	// it, followed to the end.
	EntrySetObject = "object"
	// EntrySetNamedObject: the entries on another object that the registration lines of
	// entries in the candidate's folder name.
	EntrySetNamedObject = "named_object"
	// EntrySetFolder: the entries in a folder that holds the candidate's line, up to the
	// scan root ("." in Path).
	EntrySetFolder = "folder"
)

// RegistrationCandidate is one line that hands a function of the project to other code
// and that the code does not tie to entries by its own line: tied by its object only, or
// untied. The judged phase asks the decision model about it (06c); its answer, not Go,
// places the function. Locations carry their file digests. The list of these on the report
// is the one list called "the candidates": the collector, then the reader placement and
// the location rule (parse.SavedRegistrations), have left out what is none.
type RegistrationCandidate struct {
	SiteKind   string
	Site       Location
	Definition Location
	// Name is the display name of the definition, or nil.
	Name         *string
	ResultHanded bool
	// Object is the name of the object the line hands the function to, ObjectID its ID
	// (ObjectID of its binding); empty and nil when the line has none.
	Object   string
	ObjectID *string
	// SameObject are the entries that the line is tied to by its object (06 section 4):
	// registration, not running. Empty for an untied line.
	SameObject []string
	Limits     []string
	// FunctionEntries are the function entries whose function the definition is or holds:
	// they stand in none of its sets.
	FunctionEntries []string
	// Sets are the sets of entries that the model may choose from, in the order of 06c
	// section 4: the object's set, the sets of other named objects, the folder sets from
	// the nearest folder up. Each holds entries of one kind; none is empty, and no two hold
	// the same entries.
	Sets []EntrySet
	// Importers is the importer fact of the file of the line.
	Importers FileImporters
	// InTestFile says that the language reader took the file of the line as a file of
	// tests. It is a fact that the judged phase gives the decision model, never a rule: Go
	// drops no candidate on it (owner, 2026-12-22). A reader takes a file as a file of
	// tests by its path name, so the fact is true of the name and does not prove that the
	// application does not run the file.
	InTestFile bool
}

// FileImporters is what the language reader saw of the files that import the file of a
// candidate's line (06c section 4). It is a fact that the judged phase gives the decision
// model, never a rule: Go drops no candidate on it. A reader does not see every way a file
// is loaded (a path built when the program runs, a name in text or in settings, a start
// script of a manifest), so neither an empty list nor a list of tests alone proves that
// the application does not load the file.
type FileImporters struct {
	// Files are the importing files that the reader saw, sorted; never nil.
	Files []string
	// Tests are those of Files that the reader took as files of tests; never nil.
	Tests []string
	// FilesUnread says that the reader left a file of the language unread (a syntax error,
	// a failed read): the imports of that file are not in Files.
	FilesUnread bool
}

// OnlyTests reports that the reader saw at least one importer and that every importer it
// saw is a file of tests. It says nothing about the importers that the reader did not see.
func (f FileImporters) OnlyTests() bool {
	return len(f.Files) > 0 && len(f.Tests) == len(f.Files)
}

// Clone copies the fact with its lists, never nil.
func (f FileImporters) Clone() FileImporters {
	return FileImporters{Files: append([]string{}, f.Files...), Tests: append([]string{}, f.Tests...), FilesUnread: f.FilesUnread}
}

// EntrySet is one set of recorded entries of one kind, from saved facts only (06c section
// 4). By, ObjectID and Kind name the PlacementGroup of an answer that chooses the set:
// ObjectID only for EntrySetNamedObject. Path, only for EntrySetFolder, is the folder that
// the set was built from; which path a chosen placement saves (08 section 4 saves the
// deepest common folder of the group's entries) is settled by the rewrite of 08.
type EntrySet struct {
	By       string
	ObjectID *string
	Path     *string
	Kind     string
	EntryIDs []string
}

// canonicalCandidates sorts the candidates in source order: by site, site kind,
// definition, the result handed over and object.
func (g *RegisteredFunctions) canonicalCandidates() {
	object := func(id *string) string {
		if id == nil {
			return ""
		}
		return *id
	}
	handed := func(v bool) int {
		if v {
			return 1
		}
		return 0
	}
	slices.SortStableFunc(g.Candidates, func(a, b RegistrationCandidate) int {
		return cmp.Or(compareSpans(a.Site.Span, b.Site.Span), strings.Compare(a.SiteKind, b.SiteKind), compareSpans(a.Definition.Span, b.Definition.Span),
			cmp.Compare(handed(a.ResultHanded), handed(b.ResultHanded)), strings.Compare(object(a.ObjectID), object(b.ObjectID)))
	})
}

// selectCandidates keeps the entries of the selection on the candidates (06 section 4,
// "Selection", for the candidates of 06c): their ties by the object and their sets lose
// the entries outside it, and a set left empty, or equal to a set before it, goes. A
// candidate stays: an untied line is still asked.
func (g *RegisteredFunctions) selectCandidates(keep map[string]bool) {
	drop := func(ids []string) []string {
		out := slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return !keep[id] })
		if out == nil {
			out = []string{}
		}
		return out
	}
	for i := range g.Candidates {
		c := &g.Candidates[i]
		c.SameObject = drop(c.SameObject)
		c.FunctionEntries = drop(c.FunctionEntries)
		sets := c.Sets[:0]
		for _, s := range c.Sets {
			s.EntryIDs = drop(s.EntryIDs)
			if len(s.EntryIDs) == 0 || slices.ContainsFunc(sets, func(o EntrySet) bool { return slices.Equal(o.EntryIDs, s.EntryIDs) }) {
				continue
			}
			sets = append(sets, s)
		}
		c.Sets = sets
	}
}

// CandidateFunctions counts the distinct definitions of the candidates: the unit that the
// model is asked about (06c section 4).
func (g *RegisteredFunctions) CandidateFunctions() int {
	if g == nil {
		return 0
	}
	seen := map[Span]bool{}
	for _, c := range g.Candidates {
		seen[c.Definition.Span] = true
	}
	return len(seen)
}
