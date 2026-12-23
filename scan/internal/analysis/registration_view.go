package analysis

import (
	"cmp"
	"slices"
	"strings"
)

// This file is the view of the registered functions of a report (step 07,
// .zazz/specifications/report-shared-code-middleware/07-middleware-report.md, section 2 and 4;
// design 2.4 and 2.5): the saved rows grouped by their definition, the records whose sink
// lies inside each definition, and the entries that its rows and objects name. It holds
// no presentation text. The Agent builds the same view on its own from the saved rule
// (agent/internal/codescan/registration_context.go); a shared corpus holds the two equal.
//
// The entries are facts about lines and objects: those of the rows' entry_ids, those on the
// rows' objects and those on the objects handed to these. None of them says that the
// function runs for a request, and none reaches a card: a card has the entries that tracing
// finds (homes.go). Each set is taken less the function entries whose function the
// definition is or holds.

// Runs values of a placement that put a function before or after the handlers of its entries.
const (
	PlacementRunsBefore = "before_the_handler"
	PlacementRunsAfter  = "after_the_handler"
	// PlacementRunsInsideHandlers and PlacementRunsUnmatched are the values of rule 5: handlers
	// call the function in their own code; and the function answers only requests that no
	// recorded entry handles, as a fallback does. Only the source model writes them.
	PlacementRunsInsideHandlers = "called_inside_handlers"
	PlacementRunsUnmatched      = "answers_unmatched_requests"
)

// LimitUntiedLeftOut is the limit of a definition in a scan whose budget cut untied rows: a
// row of it may be among them.
const LimitUntiedLeftOut = "untied_left_out"

// RegistrationView is the registered functions of one report, grouped by definition.
type RegistrationView struct {
	// Saved are the rows and objects that the view reads, with the counts of the scan: the
	// rows that RegisteredDefinition.Rows names. A reader of the view reads no other copy.
	Saved RegisteredFunctions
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
	// Tied says that a row ties the definition to entries: by its own lines, by its object, or
	// by a model placement before or after the handler.
	Tied bool
	// Rows are the indexes of its rows among the saved rows, in saved order; RowIDs their
	// reg:v1: IDs, sorted.
	Rows   []int
	RowIDs []string
	// OwnLines are the entries of its rows' entry_ids. OnObject are the entries of its
	// objects that the rows' object_tie names and that OwnLines does not hold, HandedOn those
	// of the objects handed to its objects that neither holds. Each is sorted.
	OwnLines, OnObject, HandedOn []string
	// Placements are the placements of its rows, by registration ID.
	Placements []DefinitionPlacement
	// Limits are the limits of its rows, and untied_left_out when the scan cut untied rows.
	Limits []string
	// Records are the findings whose sink lies inside its span, in report order; Outcomes
	// counts them once each.
	Records  []int
	Outcomes OutcomeCounts
	// Kinds counts the entries of OwnLines by kind, nil when there are none: a count names
	// the kind of its entries.
	Kinds map[string]int
}

// DefinitionPlacement is the placement of one row of a definition.
type DefinitionPlacement struct {
	RegistrationID string
	Placement      RegistrationPlacement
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
func registeredSource(r *AnalysisReport) (saved RegisteredFunctions, digests []FileDigest) {
	if g := r.Registered; g != nil {
		return RegisteredFunctions{Registrations: g.Registrations, Objects: g.Objects, UntiedLeftOut: g.UntiedLeftOut, UntiedWithoutObject: g.UntiedWithoutObject}, nil
	}
	if s := r.SharedCode; s != nil {
		return RegisteredFunctions{Registrations: s.Registrations, Objects: s.Objects, UntiedLeftOut: s.UntiedLeftOut, UntiedWithoutObject: s.UntiedWithoutObject}, s.FileDigests
	}
	return RegisteredFunctions{}, nil
}

// BuildRegistrationView groups the rows of a report by definition (07 section 4, "One view
// for each registered definition"). It reads saved fields only and gives the same view for
// shuffled rows, objects, entries and records. A report without rows has an empty view.
func BuildRegistrationView(r *AnalysisReport) *RegistrationView {
	v := &RegistrationView{In: make([]int, len(r.Findings))}
	for i := range v.In {
		v.In[i] = -1
	}
	saved, extra := registeredSource(r)
	v.Saved = saved
	rows, objects, untiedLeftOut := saved.Registrations, saved.Objects, saved.UntiedLeftOut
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
	type sets struct{ own, object, handed map[string]bool }
	collected := map[key]*sets{}
	for n, row := range rows {
		k := key{row.Definition.File, digest(row.Definition), row.Definition.StartByte, row.Definition.EndByte}
		d := defs[k]
		if d == nil {
			d = &RegisteredDefinition{Span: row.Definition.Span, SHA256: k.sha, Name: row.Name,
				ID: FunctionID(k.file, k.sha, k.start, k.end)}
			defs[k] = d
			collected[k] = &sets{map[string]bool{}, map[string]bool{}, map[string]bool{}}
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
		d.Tied = d.Tied || len(row.EntryIDs) > 0 || row.ObjectTie != ObjectTieNone
		add := func(set map[string]bool, ids []string) {
			for _, id := range present(ids) {
				set[id] = true
			}
		}
		add(c.own, row.EntryIDs)
		add(c.object, ObjectTieEntries(row.ObjectTie, roster(row.ObjectID), function))
		if row.ObjectID != nil {
			for _, o := range handedInto(*row.ObjectID) {
				add(c.handed, byObject[o].EntryIDs)
			}
		}
		if p := row.Placement; p != nil && p.Source == PlacementSourceModel && (p.Runs == PlacementRunsBefore || p.Runs == PlacementRunsAfter) {
			d.Tied = true
		}
	}
	slices.SortFunc(order, func(a, b key) int {
		return cmp.Or(strings.Compare(a.file, b.file), cmp.Compare(a.start, b.start), cmp.Compare(a.end, b.end), strings.Compare(a.sha, b.sha))
	})
	for _, k := range order {
		d, c := defs[k], collected[k]
		// The function entries whose function this definition is or holds stand in none of
		// its sets.
		keep := func(set map[string]bool) []string {
			out := []string{}
			for id := range set {
				if !d.HoldsEntry(entries[id]) {
					out = append(out, id)
				}
			}
			slices.Sort(out)
			return out
		}
		d.OwnLines = keep(c.own)
		own := func(id string) bool { return c.own[id] }
		d.OnObject = slices.DeleteFunc(keep(c.object), own)
		d.HandedOn = slices.DeleteFunc(keep(c.handed), func(id string) bool { return own(id) || slices.Contains(d.OnObject, id) })
		if untiedLeftOut > 0 {
			d.Limits = append(d.Limits, LimitUntiedLeftOut)
		}
		d.Limits = sortedSet(d.Limits)
		slices.Sort(d.RowIDs)
		slices.SortFunc(d.Placements, func(a, b DefinitionPlacement) int { return strings.Compare(a.RegistrationID, b.RegistrationID) })
		kinds := map[string]int{}
		for _, id := range d.OwnLines {
			kinds[entries[id].Kind]++
		}
		if len(kinds) > 0 {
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

// HoldsEntry reports a function entry whose function the definition is or holds: it stands
// in none of its sets of entries.
func (d *RegisteredDefinition) HoldsEntry(e *EntryPoint) bool {
	return e.Kind == FunctionEntryKind && sharedContains(d.Span, e.Location.Span) && (e.Location.SHA256 == "" || e.Location.SHA256 == d.SHA256)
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
