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
// Each set is taken less the function entries whose function the definition is or holds: a
// function never stands behind itself. Another function entry is a member like a route when
// a saved row or object shows a line that hands its function over (a resolver, a service
// method); a function entry without one, such as a script's, is in no group.

// Runs values of a placement that put a function before or after the handlers of its entries.
const (
	PlacementRunsBefore = "before_the_handler"
	PlacementRunsAfter  = "after_the_handler"
	// PlacementRunsInsideHandlers and PlacementRunsUnmatched are the values of rule 5: handlers
	// call the function in their own code; and the function answers only requests that no
	// recorded entry handles, as a fallback does. Only the source model writes them, and
	// neither settles an entry.
	PlacementRunsInsideHandlers = "called_inside_handlers"
	PlacementRunsUnmatched      = "answers_unmatched_requests"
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
	// byID is the index in Definitions of each definition.
	byID map[string]int
	// started is, for each function entry whose function is a registered definition, the
	// index of that definition.
	started map[string]int
	blocks  functionBlocks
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
	// OwnLines are the entries of its rows' entry_ids (source ties); Model the entries that a
	// saved model placement settles (source model); Behind the two joined, each once. OnObject
	// are the entries of its objects that the rows' object_tie names and that OwnLines does
	// not hold, HandedOn those of the objects handed to its objects that neither holds: facts,
	// counts on the objects. Each is sorted.
	OwnLines, Model, Behind, OnObject, HandedOn []string
	// value are the entries behind the definition by the rows that hand it over itself, result
	// those by the rows that hand over the result of a call of it (result_handed).
	value, result handedEntries
	// Placements are the placements of its rows, by registration ID.
	Placements []DefinitionPlacement
	// Limits are the limits of its rows, and untied_left_out when the scan cut untied rows.
	Limits []string
	// Records are the findings whose sink lies inside its span, in report order; Outcomes
	// counts them once each.
	Records  []int
	Outcomes OutcomeCounts
	// Kinds counts the entries of Behind by kind, nil when there are none: a count names the
	// kind of its entries.
	Kinds map[string]int
}

// handedEntries are entries behind a definition by source, each sorted.
type handedEntries struct{ ties, model []string }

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

// BehindOperation gives the entries that stand behind an operation by a registration, by
// source, each sorted. function is the innermost recorded function that holds the operation, or
// "", and entries are the entries that reach it. A registration counts for the function that its
// line hands over, with the callbacks of its block (07 section 4, "Who gets the entries of a
// registration"): the definition itself, or with result_handed a function that the definition
// returns, and then never the definition's own code, which ran once with the registration. When
// the function handed over returns a function of its own, the saved rows do not say which of the
// two a request runs, as a mark and a middleware differ in it, so neither has the entries, and no
// function further in ever has. No other function inside the definition's range gets them either:
// which method of a registered class runs is not proven by the code. They stand behind a helper
// too, when a function entry that reaches it has them by the same rule.
func (v *RegistrationView) BehindOperation(function string, entries []string) (ties, model []string) {
	add := func(h handedEntries) {
		ties = append(ties, h.ties...)
		model = append(model, h.model...)
	}
	// of adds the entries of the lines that hand over the function whose block holds the row id.
	of := func(id string) {
		id = v.blocks.root(id)
		f := v.blocks.rows[id]
		if f == nil || v.blocks.returns[id] {
			return
		}
		if n, ok := v.byID[id]; ok {
			add(v.Definitions[n].value)
		}
		if outer := v.blocks.rows[f.ParentID]; f.Returned && outer != nil && spanInside(outer.Span, f.Span) {
			if n, ok := v.byID[outer.ID]; ok {
				add(v.Definitions[n].result)
			}
		}
	}
	of(function)
	for _, id := range entries {
		of(v.blocks.entries[id])
		if n, ok := v.started[id]; ok && !v.blocks.returns[v.Definitions[n].ID] {
			add(v.Definitions[n].value)
		}
	}
	return sortedSet(ties), sortedSet(model)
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
	v := &RegistrationView{In: make([]int, len(r.Findings)), byID: map[string]int{}, started: map[string]int{}}
	for i := range v.In {
		v.In[i] = -1
	}
	rows, objects, untiedLeftOut, extra := registeredSource(r)
	if len(rows) == 0 {
		v.blocks = newFunctionBlocks(r, v)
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

	// handedOver reports a function entry whose function the saved rows and objects show a
	// line handing over: it is on an object's roster, a row ties it, or a row's definition is
	// or holds its function. Built when a folder group of function entries asks.
	var shown map[string]bool
	handedOver := func(id string) bool {
		if shown == nil {
			shown = map[string]bool{}
			for _, o := range objects {
				for _, e := range o.EntryIDs {
					shown[e] = true
				}
			}
			for _, row := range rows {
				for _, e := range row.EntryIDs {
					shown[e] = true
				}
				d := &RegisteredDefinition{Span: row.Definition.Span, SHA256: digest(row.Definition)}
				for e, at := range entries {
					if holdsEntry(d, at) {
						shown[e] = true
					}
				}
			}
		}
		return shown[id]
	}

	type key struct {
		file, sha  string
		start, end int
	}
	defs := map[key]*RegisteredDefinition{}
	var order []key
	// own and model hold the entries of the rows without and with result_handed apart.
	type sets struct {
		own, model     [2]map[string]bool
		object, handed map[string]bool
	}
	collected := map[key]*sets{}
	for n, row := range rows {
		k := key{row.Definition.File, digest(row.Definition), row.Definition.StartByte, row.Definition.EndByte}
		d := defs[k]
		if d == nil {
			d = &RegisteredDefinition{Span: row.Definition.Span, SHA256: k.sha, Name: row.Name,
				ID: FunctionID(k.file, k.sha, k.start, k.end)}
			defs[k] = d
			collected[k] = &sets{[2]map[string]bool{{}, {}}, [2]map[string]bool{{}, {}}, map[string]bool{}, map[string]bool{}}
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
		by := 0
		if row.ResultHanded {
			by = 1
		}
		add(c.own[by], row.EntryIDs)
		tied := ObjectTieEntries(row.ObjectTie, roster(row.ObjectID), function)
		add(c.object, tied)
		if row.ObjectID != nil {
			for _, o := range handedInto(*row.ObjectID) {
				add(c.handed, byObject[o].EntryIDs)
			}
		}
		if p := row.Placement; p != nil && p.Source == PlacementSourceModel && (p.Runs == PlacementRunsBefore || p.Runs == PlacementRunsAfter) {
			d.Tied = true
			switch p.Reach {
			case PlacementReachTheseEntries:
				add(c.model[by], tied)
			case PlacementReachGroup:
				add(c.model[by], groupMembers(p.Group, row.ObjectID, r.Entries, entries, byObject, handedInto, handedOver))
			}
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
				if !holdsEntry(d, entries[id]) {
					out = append(out, id)
				}
			}
			slices.Sort(out)
			return out
		}
		d.value, d.result = handedEntries{keep(c.own[0]), keep(c.model[0])}, handedEntries{keep(c.own[1]), keep(c.model[1])}
		d.OwnLines, d.Model = sortedSet(slices.Concat(d.value.ties, d.result.ties)), sortedSet(slices.Concat(d.value.model, d.result.model))
		own := func(id string) bool { return c.own[0][id] || c.own[1][id] }
		d.Behind = sortedSet(slices.Concat(d.OwnLines, d.Model))
		d.OnObject = slices.DeleteFunc(keep(c.object), own)
		d.HandedOn = slices.DeleteFunc(keep(c.handed), func(id string) bool { return own(id) || slices.Contains(d.OnObject, id) })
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
		if len(kinds) > 0 {
			d.Kinds = kinds
		}
		v.byID[d.ID] = len(v.Definitions)
		v.Definitions = append(v.Definitions, *d)
	}
	for id, e := range entries {
		if e.Kind != FunctionEntryKind {
			continue
		}
		for i := range v.Definitions {
			if d := &v.Definitions[i]; holdsEntry(d, e) && d.Span.StartByte == e.Location.Span.StartByte {
				v.started[id] = i
			}
		}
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
	v.blocks = newFunctionBlocks(r, v)
	return v
}

// holdsEntry reports a function entry whose function the definition is or holds.
func holdsEntry(d *RegisteredDefinition, e *EntryPoint) bool {
	return e.Kind == FunctionEntryKind && sharedContains(d.Span, e.Location.Span) && (e.Location.SHA256 == "" || e.Location.SHA256 == d.SHA256)
}

// groupMembers counts the members of a saved group again from the saved rows (design 2.4,
// 07.14): the entries of the group's kind on the row's object and on the objects handed to
// it, followed to the end, each once (object); on the named object (named_object); or in
// the files under the folder (folder, "." for the scan root), a function entry there only
// when handedOver says that a line hands its function over: a script's function is no member.
// Present entries only. The caller takes the row's own function entry out.
func groupMembers(g *PlacementGroup, object *string, list []EntryPoint, entries map[string]*EntryPoint,
	objects map[string]*RegistrationObject, handedInto func(string) []string, handedOver func(string) bool) []string {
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
			if e.Kind == g.Kind && (*g.Path == "." || strings.HasPrefix(e.Location.Span.File, *g.Path+"/")) &&
				(e.Kind != FunctionEntryKind || handedOver(e.ID)) {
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
