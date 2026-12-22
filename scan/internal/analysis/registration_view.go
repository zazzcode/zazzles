package analysis

import (
	"cmp"
	"slices"
	"strings"
)

// This file is the view of the registered functions of a report (step 07,
// .zazz/specifications/report-shared-code-middleware/07-middleware-report.md, section 2 and 4;
// design 2.4 and 2.5): the saved rows grouped by their definition, the records whose sink
// lies inside each definition, and the entries behind each definition by source. It holds
// no presentation text. The Agent builds the same view on its own from the saved rule
// (agent/internal/codescan/registration_context.go); a shared corpus holds the two equal.
//
// Which entries stand behind a registered definition (07 section 2, the owner's bar):
//   - ties: the rows' entry_ids, the entries of their own lines and those an existing reader
//     records. Counted behind the place.
//   - model: with a saved placement of the source model whose runs is before_the_handler or
//     after_the_handler, the entries of the row's object that its object_tie names for the
//     reach these_entries, or the members of the chosen group for the reach group. Counted
//     behind the place.
//   - a fact: the entries of the row's object that its object_tie names, without such a
//     placement. A count on the object, never an entry behind the place.
//
// Each set is taken less the row's own function entry, and less every function entry when
// the row is that of a function entry: two function entries are never counted behind each
// other.

// Runs values of a placement that put a function before or after the handlers of its entries.
const (
	PlacementRunsBefore = "before_the_handler"
	PlacementRunsAfter  = "after_the_handler"
	// PlacementRunsInsideHandlers is the value of rule 5: handlers call the function in their
	// own code. Only the source model writes it.
	PlacementRunsInsideHandlers = "called_inside_handlers"
	PlacementReachTheseEntries  = "these_entries"
)

// The sources of the entries behind a place, in the order of count_sources (design 2.5).
const (
	CountSourceModel  = "model"
	CountSourceRoster = "roster"
	CountSourceTies   = "ties"
)

// The ways a placement group is chosen (design 2.4).
const (
	PlacementGroupObject      = "object"
	PlacementGroupNamedObject = "named_object"
	PlacementGroupFolder      = "folder"
)

// LimitUntiedLeftOut is the limit of a definition in a scan whose budget cut untied rows: a
// row of it may be among them.
const LimitUntiedLeftOut = "untied_left_out"

// RegistrationView is the registered functions of one report, grouped by definition.
type RegistrationView struct {
	// Definitions are sorted by file, start byte and end byte.
	Definitions []RegisteredDefinition
	// In is, for each finding of the report, the index in Definitions of the smallest
	// registered definition whose span holds the sink of its use, or -1.
	In []int
}

// RegisteredDefinition is one registered definition: a function, method, class or inline
// function that one or more saved rows hand over.
type RegisteredDefinition struct {
	// ID is the fn:v1: ID of the span (FunctionID), also for an inline function.
	ID     string
	Name   *string
	Span   Span
	SHA256 string
	// Rows are the indexes of its rows among the saved rows, in saved order; RowIDs their
	// reg:v1: IDs, sorted.
	Rows   []int
	RowIDs []string
	// OwnLines are the entries of its rows' entry_ids (source ties); Model the entries that a
	// saved model placement settles (source model); Behind the two joined, each once. OnObject
	// are the entries of its objects that the rows' object_tie names and that OwnLines does
	// not hold, HandedOn those of the objects handed to its objects that neither holds: facts,
	// counts on the objects. Each is sorted.
	OwnLines, Model, Behind, OnObject, HandedOn []string
	// Placements are the placements of its rows, by registration ID.
	Placements []DefinitionPlacement
	// Limits are the limits of its rows, and untied_left_out when the scan cut untied rows.
	Limits []string
	// Records are the findings whose sink lies inside its span, in report order; Outcomes
	// counts them once each.
	Records  []int
	Outcomes OutcomeCounts
	// Kinds counts the entries of Behind by kind when they are of more than one kind.
	Kinds map[string]int
}

// DefinitionPlacement is the placement of one row of a definition.
type DefinitionPlacement struct {
	RegistrationID string
	Placement      RegistrationPlacement
}

// CountSource is ties when only proven ties stand behind the definition, model when a model
// answer adds an entry, and "" when no entry stands behind it.
func (d *RegisteredDefinition) CountSource() string {
	switch {
	case len(d.Behind) == 0:
		return ""
	case len(d.Behind) > len(d.OwnLines):
		return CountSourceModel
	}
	return CountSourceTies
}

// Holding returns the index of the smallest registered definition whose span holds the
// span start..end of file at the digest sha, or -1.
func (v *RegistrationView) Holding(file, sha string, start, end int) int {
	if v == nil {
		return -1
	}
	best := -1
	for i := range v.Definitions {
		d := &v.Definitions[i]
		if d.Span.File != file || d.SHA256 != sha || start < d.Span.StartByte || end > d.Span.EndByte {
			continue
		}
		if best < 0 || sharedSmallerSpan(d.Span, v.Definitions[best].Span) {
			best = i
		}
	}
	return best
}

// registeredSource is the form that a view reads: the rows and objects that the scan
// collected, which the writer saves (a report in memory), or else those of the saved
// shared code (a saved report, whose collected rows are not read back).
func registeredSource(r *AnalysisReport) (rows []Registration, objects []RegistrationObject, untiedLeftOut int, digests []FileDigest) {
	if g := r.Registered; g != nil {
		return g.Registrations, g.Objects, g.UntiedLeftOut, nil
	}
	if s := r.SharedCode; s != nil {
		return s.Registrations, s.Objects, s.UntiedLeftOut, s.FileDigests
	}
	return nil, nil, 0, nil
}

// BuildRegistrationView groups the rows of a report by definition (07 section 4, "One view
// for each registered definition"). It reads saved fields only and gives the same view for
// shuffled rows, objects, entries and records. A report without rows has an empty view.
func BuildRegistrationView(r *AnalysisReport) *RegistrationView {
	v := &RegistrationView{In: make([]int, len(r.Findings))}
	for i := range v.In {
		v.In[i] = -1
	}
	rows, objects, untiedLeftOut, extra := registeredSource(r)
	if len(rows) == 0 {
		return v
	}
	digests := map[string]string{}
	for _, d := range extra {
		digests[d.File] = d.SHA256
	}
	for _, f := range r.Files {
		if _, seen := digests[f.Span.File]; !seen {
			digests[f.Span.File] = f.SHA256
		}
	}
	digest := func(l Location) string {
		if l.SHA256 != "" {
			return l.SHA256
		}
		return digests[l.File]
	}
	entries := map[string]*EntryPoint{}
	for i := range r.Entries {
		if _, seen := entries[r.Entries[i].ID]; !seen {
			entries[r.Entries[i].ID] = &r.Entries[i]
		}
	}
	function := func(id string) bool { e := entries[id]; return e != nil && e.Kind == FunctionEntryKind }
	byObject := map[string]*RegistrationObject{}
	into := map[string][]string{} // object -> the objects handed to it
	for i := range objects {
		byObject[objects[i].ID] = &objects[i]
	}
	for _, o := range objects {
		for _, h := range o.HandedTo {
			into[h.ObjectID] = append(into[h.ObjectID], o.ID)
		}
	}
	// handedInto gives the objects handed to object, followed to the end, each once, without
	// object itself.
	handedInto := func(object string) []string {
		seen := map[string]bool{object: true}
		var out []string
		for queue := []string{object}; len(queue) > 0; queue = queue[1:] {
			for _, next := range into[queue[0]] {
				if !seen[next] {
					seen[next] = true
					out = append(out, next)
					queue = append(queue, next)
				}
			}
		}
		return out
	}
	present := func(ids []string) []string {
		var out []string
		for _, id := range ids {
			if entries[id] != nil {
				out = append(out, id)
			}
		}
		return out
	}
	roster := func(id *string) *RegistrationObject {
		if id == nil {
			return nil
		}
		return byObject[*id]
	}

	type key struct {
		file, sha  string
		start, end int
	}
	defs := map[key]*RegisteredDefinition{}
	var order []key
	type sets struct{ own, model, object, handed map[string]bool }
	collected := map[key]*sets{}
	for n, row := range rows {
		k := key{row.Definition.File, digest(row.Definition), row.Definition.StartByte, row.Definition.EndByte}
		d := defs[k]
		if d == nil {
			d = &RegisteredDefinition{Span: row.Definition.Span, SHA256: k.sha, Name: row.Name,
				ID: FunctionID(k.file, k.sha, k.start, k.end)}
			defs[k] = d
			collected[k] = &sets{map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}}
			order = append(order, k)
		}
		if d.Name == nil {
			d.Name = row.Name
		}
		id := RegistrationID(row.SiteKind, row.Site.Span, digest(row.Site), &row.Definition.Span, row.ResultHanded, row.ObjectID)
		d.Rows = append(d.Rows, n)
		d.RowIDs = append(d.RowIDs, id)
		d.Limits = append(d.Limits, row.Limits...)
		if row.Placement != nil {
			d.Placements = append(d.Placements, DefinitionPlacement{RegistrationID: id, Placement: *row.Placement})
		}
		c := collected[k]
		add := func(set map[string]bool, ids []string) {
			for _, id := range present(ids) {
				set[id] = true
			}
		}
		add(c.own, row.EntryIDs)
		tied := ObjectTieEntries(row.ObjectTie, roster(row.ObjectID), function)
		add(c.object, tied)
		if row.ObjectID != nil {
			for _, o := range handedInto(*row.ObjectID) {
				add(c.handed, byObject[o].EntryIDs)
			}
		}
		if p := row.Placement; p != nil && p.Source == PlacementSourceModel && (p.Runs == PlacementRunsBefore || p.Runs == PlacementRunsAfter) {
			switch p.Reach {
			case PlacementReachTheseEntries:
				add(c.model, tied)
			case PlacementReachGroup:
				add(c.model, groupMembers(p.Group, row.ObjectID, r.Entries, entries, byObject, handedInto))
			}
		}
	}
	slices.SortFunc(order, func(a, b key) int {
		return cmp.Or(strings.Compare(a.file, b.file), cmp.Compare(a.start, b.start), cmp.Compare(a.end, b.end), strings.Compare(a.sha, b.sha))
	})
	for _, k := range order {
		d, c := defs[k], collected[k]
		// The row of a function entry: its definition holds the function of an entry of the
		// kind function. Every function entry is then left out of its sets.
		own := false
		for _, e := range entries {
			if e.Kind == FunctionEntryKind && sharedContains(d.Span, e.Location.Span) && (e.Location.SHA256 == "" || e.Location.SHA256 == d.SHA256) {
				own = true
				break
			}
		}
		keep := func(set map[string]bool) []string {
			out := []string{}
			for id := range set {
				if !own || !function(id) {
					out = append(out, id)
				}
			}
			slices.Sort(out)
			return out
		}
		d.OwnLines, d.Model = keep(c.own), keep(c.model)
		d.Behind = sortedSet(slices.Concat(d.OwnLines, d.Model))
		d.OnObject = slices.DeleteFunc(keep(c.object), func(id string) bool { return c.own[id] })
		d.HandedOn = slices.DeleteFunc(keep(c.handed), func(id string) bool { return c.own[id] || slices.Contains(d.OnObject, id) })
		if untiedLeftOut > 0 {
			d.Limits = append(d.Limits, LimitUntiedLeftOut)
		}
		d.Limits = sortedSet(d.Limits)
		slices.Sort(d.RowIDs)
		slices.SortFunc(d.Placements, func(a, b DefinitionPlacement) int { return strings.Compare(a.RegistrationID, b.RegistrationID) })
		kinds := map[string]int{}
		for _, id := range d.Behind {
			kinds[entries[id].Kind]++
		}
		if len(kinds) > 1 {
			d.Kinds = kinds
		}
		v.Definitions = append(v.Definitions, *d)
	}
	uses := make(map[string]*CandidateUse, len(r.Uses))
	for i := range r.Uses {
		if _, seen := uses[r.Uses[i].ID]; !seen {
			uses[r.Uses[i].ID] = &r.Uses[i]
		}
	}
	for f, finding := range r.Findings {
		u := uses[finding.UseID]
		if u == nil || !sharedSpanValid(u.Sink.Span) || u.Sink.SHA256 == "" {
			continue
		}
		s := u.Sink.Span
		for i := range v.Definitions {
			d := &v.Definitions[i]
			if d.Span.File == s.File && d.SHA256 == u.Sink.SHA256 && d.Span.StartByte <= s.StartByte && s.EndByte <= d.Span.EndByte {
				d.Records = append(d.Records, f)
				d.Outcomes.Add(OutcomeOf(finding))
			}
		}
		v.In[f] = v.Holding(s.File, u.Sink.SHA256, s.StartByte, s.EndByte)
	}
	return v
}

// groupMembers counts the members of a saved group again from the saved rows (design 2.4,
// 07.14): the entries of the group's kind on the row's object and on the objects handed to
// it, followed to the end, each once (object); on the named object (named_object); or in
// the files under the folder (folder, "." for the scan root). Present entries only. The
// caller takes the row's own function entry out.
func groupMembers(g *PlacementGroup, object *string, list []EntryPoint, entries map[string]*EntryPoint,
	objects map[string]*RegistrationObject, handedInto func(string) []string) []string {
	if g == nil {
		return nil
	}
	of := func(ids []string) []string {
		var out []string
		for _, id := range ids {
			if e := entries[id]; e != nil && e.Kind == g.Kind {
				out = append(out, id)
			}
		}
		return out
	}
	var out []string
	switch g.By {
	case PlacementGroupObject:
		if object == nil || objects[*object] == nil {
			return nil
		}
		for _, id := range append([]string{*object}, handedInto(*object)...) {
			out = append(out, of(objects[id].EntryIDs)...)
		}
	case PlacementGroupNamedObject:
		if g.ObjectID != nil && objects[*g.ObjectID] != nil {
			out = of(objects[*g.ObjectID].EntryIDs)
		}
	case PlacementGroupFolder:
		if g.Path == nil {
			return nil
		}
		for _, e := range list {
			if e.Kind == g.Kind && (*g.Path == "." || strings.HasPrefix(e.Location.Span.File, *g.Path+"/")) {
				out = append(out, e.ID)
			}
		}
	}
	return sortedSet(out)
}

// OutcomeKeys gives the counts of a definition's uses by their outcome keys, only the keys
// above zero (07 section 4, the packet's outcomes).
func (c OutcomeCounts) OutcomeKeys() map[string]int {
	out := map[string]int{}
	for o, n := range map[Outcome]int{OutcomeConfirmed: c.Vulnerable, OutcomeExposed: c.Exposed, OutcomePoorPractice: c.PoorPractice,
		OutcomeReview: c.Review, OutcomeProtected: c.Protected, OutcomeNotApplicable: c.NotApplicable} {
		if n > 0 {
			out[o.Key()] = n
		}
	}
	return out
}
