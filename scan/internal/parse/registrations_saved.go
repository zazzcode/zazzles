package parse

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"slices"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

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
	// Candidate is a candidate for the judge, as the judged phase reads it.
	Candidate *analysis.RegistrationCandidate
	Scan      *Registrations
	// Entries are the labels of the tied entries of a row, or of the entries of an object:
	// the method and path of an HTTP entry, else the name, else the identifier.
	Entries []string
}

// Listing returns the rows, the objects, the candidates for the judge and the counts
// of the scan, one by one, for the free measurement.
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
// them, with their IDs, and sets them on the report. A row
// names its object by ID and, when it ties by its own lines, those entries; a row tied by
// the same object names no entry, as the object's roster holds them, function entries
// included, and states by its object tie which of them it is tied to. A location in a file
// without a digest, or whose path fails the readers' path rule (analysis.SafeInputPath),
// is not saved, whatever source gave it: the readers could not check it. A row or object
// with such a site, definition or binding gives nothing, and a line handing an object over
// or a package line is left out. None is counted: no count is for a line the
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
		// the object tie states: the reader's entries are not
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

// savedCandidates gives the candidates in the form the judged phase reads them,
// with entry IDs and the digests of their locations. The location rule of the saved rows
// holds for them: a candidate whose site, definition or object is in a file without a
// digest, or whose path fails the readers' path rule, is left out, as the row it could
// become could not be saved; a named object or a folder so placed gives no set. A line
// that an existing reader placed is settled and is left out too: the reader
// already knows the order.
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

// objectTie is the object tie of a row tied by the same object: the value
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
