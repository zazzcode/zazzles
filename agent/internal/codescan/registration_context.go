package codescan

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// The registered functions of a report as the Agent reads them (step 07,
// .zazz/specifications/report-shared-code-middleware/07-middleware-report.md, sections 2 and
// 4; design 2.4 and 2.5): the saved rows grouped by definition, the records whose sink lies
// inside each one, and the entries behind each by source. The Agent cannot import the
// scanner, so it builds this from the saved rule on its own; a shared corpus holds it equal
// to the scanner's view (scan/internal/analysis/registration_view.go).
//
// Entries stand behind a registered definition by two sources: ties, the rows' entry_ids,
// and model, the entries that a saved placement of the source model settles (before or
// after the handler: the entries of the row's object that object_tie names for
// these_entries, the members of the chosen group for group). The entries of the object
// without such a placement are a fact and a count on the object, never entries behind the
// place. Each set is taken less the function entries whose function the definition is or
// holds. Another function entry is a member like a route when a saved row or object shows a
// line that hands its function over; one without such a line, a script's, is in no group.

// registeredDefinition is one registered definition with its sets of entries.
type registeredDefinition struct {
	id     string
	name   *string
	at     span
	sha    string
	rowIDs []string
	// own (ties), model, behind (own and model), onObject and handedOn are sorted.
	own, model, behind, onObject, handedOn []string
	// value are the entries behind it by the rows that hand the definition over, and called
	// those by the rows with result_handed, which hand over what a call of it returns.
	value, called entriesBehind
	placements    []contextPlacement
	limits        []string
	records       []string // use IDs whose sink lies inside
	outcomes      map[string]int
	kinds         map[string]int
	// tied: a row ties the definition to entries, by its lines, its object or a settling
	// placement.
	tied bool
}

// entriesBehind are the entries behind a definition by source.
type entriesBehind struct{ ties, model map[string]bool }

// contextPlacement is the placement of one row in a registration_context row.
type contextPlacement struct {
	RegistrationID string               `json:"registration_id"`
	Source         string               `json:"source"`
	Runs           string               `json:"runs"`
	Reach          string               `json:"reach"`
	Group          *savedPlacementGroup `json:"group"`
}

// registrationContextRow is one row of the packet's registration_context (07 section 4,
// "The packet shape").
type registrationContextRow struct {
	ID              string             `json:"id"`
	Name            *string            `json:"name"`
	Path            string             `json:"path"`
	StartLine       int                `json:"start_line"`
	EndLine         int                `json:"end_line"`
	RegistrationIDs []string           `json:"registration_ids"`
	EntriesOwnLines int                `json:"entries_own_lines"`
	EntriesOnObject int                `json:"entries_on_object"`
	EntriesHandedOn int                `json:"entries_handed_on"`
	EntriesTotal    *int               `json:"entries_total"`
	CountSource     *string            `json:"count_source"`
	Placements      []contextPlacement `json:"placements"`
	Limits          []string           `json:"limits"`
	Outcomes        map[string]int     `json:"outcomes"`
	Kinds           map[string]int     `json:"kinds"`
}

// registrationContext is the registered functions of one report by definition, sorted by
// file, start byte and end byte, and the smallest definition that holds the sink of each use.
type registrationContext struct {
	definitions []registeredDefinition
	in          map[string]int // use ID -> index of definitions
	// byID is the index of each definition by its ID, and byEntry that of the definition
	// that is the function of a function entry.
	byID, byEntry map[string]int
	blocks        savedBlocks
}

// behindOperation gives the entries that stand behind an operation by a registration, each
// list sorted. A registration counts for the function that its line hands over, with the
// callbacks of its block: the definition, or with result_handed a function that the definition
// returns, and then never the definition's own code. When the function handed over returns a
// function of its own, the saved rows do not say which of the two a request runs, so neither has
// the entries, and no function further in ever has. The entries stand behind an operation whose
// innermost row is function, and behind one that such a function reaches as one of entries, the
// function entries among them. A registered class gives its entries to no method, since no
// saved row says which one runs.
func (c *registrationContext) behindOperation(function string, entries []string) (ties, model []string) {
	own, settled := map[string]bool{}, map[string]bool{}
	join := func(e entriesBehind) {
		maps.Copy(own, e.ties)
		maps.Copy(settled, e.model)
	}
	count := func(id string) {
		id = c.blocks.block(id)
		if id == "" || c.blocks.returns[id] {
			return
		}
		if n, ok := c.byID[id]; ok {
			join(c.definitions[n].value)
		}
		if outer, ok := c.blocks.outward(id); ok && c.blocks.rows[id].Returned {
			if n, ok := c.byID[outer]; ok {
				join(c.definitions[n].called)
			}
		}
	}
	count(function)
	for _, id := range entries {
		count(c.blocks.ofEntry[id])
		if n, ok := c.byEntry[id]; ok && !c.blocks.returns[c.definitions[n].id] {
			join(c.definitions[n].value)
		}
	}
	return sortedTrue(own), sortedTrue(settled)
}

// holdsFunctionOf reports a function entry whose function lies in the span at of the file
// revision sha.
func holdsFunctionOf(at span, sha string, e *entry) bool {
	l := e.Location
	return e.Kind == "function" && l.Span.File == at.File && at.StartByte <= l.Span.StartByte && l.Span.EndByte <= at.EndByte &&
		(l.SHA256 == "" || l.SHA256 == sha)
}

// countSource is ties when only proven ties stand behind the definition, model when a model
// answer adds an entry, and "" when none stands behind it.
func (d *registeredDefinition) countSource() string {
	switch {
	case len(d.behind) == 0:
		return ""
	case len(d.behind) > len(d.own):
		return "model"
	}
	return "ties"
}

// row gives the definition as a registration_context row.
func (d *registeredDefinition) row() registrationContextRow {
	out := registrationContextRow{ID: d.id, Name: d.name, Path: d.at.File, StartLine: d.at.StartLine, EndLine: d.at.EndLine,
		RegistrationIDs: d.rowIDs, EntriesOwnLines: len(d.own), EntriesOnObject: len(d.onObject), EntriesHandedOn: len(d.handedOn),
		Placements: d.placements, Limits: d.limits, Outcomes: d.outcomes, Kinds: d.kinds}
	if out.Placements == nil {
		out.Placements = []contextPlacement{}
	}
	if n := len(d.behind); n > 0 {
		source := d.countSource()
		out.EntriesTotal, out.CountSource = &n, &source
	}
	return out
}

// holding returns the index of the smallest definition whose span holds start..end of file
// at the digest sha, or -1.
func (c *registrationContext) holding(file, sha string, start, end int) int {
	best := -1
	for n := range c.definitions {
		d := &c.definitions[n]
		if d.at.File != file || d.sha != sha || start < d.at.StartByte || end > d.at.EndByte {
			continue
		}
		if best < 0 || smallerSpan(d.at, c.definitions[best].at) {
			best = n
		}
	}
	return best
}

// smallerSpan orders definition spans: smaller first, then earlier, as the scanner orders
// the functions that hold an operation.
func smallerSpan(a, b span) bool {
	la, lb := a.EndByte-a.StartByte, b.EndByte-b.StartByte
	return la < lb || la == lb && (a.File < b.File || a.File == b.File && a.StartByte < b.StartByte)
}

// buildRegistrationContext groups the saved rows of r by definition. It reads saved fields
// only and gives the same result for shuffled rows, objects, entries and records; a row
// whose locations do not read is left out, as the reader refuses such a report first.
func buildRegistrationContext(r report) *registrationContext {
	c := &registrationContext{in: map[string]int{}, byID: map[string]int{}, byEntry: map[string]int{}}
	s := r.SharedCode
	if s == nil || len(s.Registrations) == 0 {
		c.blocks = newSavedBlocks(r, nil)
		return c
	}
	digests := map[string]string{}
	for _, d := range s.FileDigests {
		digests[d.File] = d.SHA256
	}
	for _, f := range r.Files {
		if _, seen := digests[f.Span.File]; !seen {
			digests[f.Span.File] = f.SHA256
		}
	}
	entries := map[string]*entry{}
	for n := range r.Entries {
		if _, seen := entries[r.Entries[n].ID]; !seen {
			entries[r.Entries[n].ID] = &r.Entries[n]
		}
	}
	function := func(id string) bool { e := entries[id]; return e != nil && e.Kind == "function" }
	objects := map[string]*savedObject{}
	into := map[string][]string{}
	for n := range s.Objects {
		objects[s.Objects[n].ID] = &s.Objects[n]
	}
	for _, o := range s.Objects {
		for _, h := range o.HandedTo {
			into[h.ObjectID] = append(into[h.ObjectID], o.ID)
		}
	}
	// handedInto follows the objects handed to object to the end, each once.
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
	// handedOver gives the function entries whose function the saved rows and objects show a
	// line handing over: on an object's roster, tied by a row, or held by a row's definition.
	var handedOver map[string]bool
	collectHandedOver := func() map[string]bool {
		if handedOver != nil {
			return handedOver
		}
		handedOver = map[string]bool{}
		for _, o := range s.Objects {
			for _, id := range o.EntryIDs {
				handedOver[id] = true
			}
		}
		for n := range s.Registrations {
			g := &s.Registrations[n]
			for _, id := range g.EntryIDs {
				handedOver[id] = true
			}
			site, siteOK := savedLocation(g.Site)
			at, ok := savedLocation(g.Definition)
			if !ok || !siteOK {
				continue
			}
			if at.File == "" {
				at.File = site.File
			}
			for id, e := range entries {
				if holdsFunctionOf(at, digests[at.File], e) {
					handedOver[id] = true
				}
			}
		}
		return handedOver
	}
	type key struct {
		file, sha  string
		start, end int
	}
	type sets struct {
		own, model, object, handed map[string]bool
		value, called              entriesBehind
	}
	defs := map[key]*registeredDefinition{}
	collected := map[key]*sets{}
	var order []key
	add := func(set map[string]bool, ids []string) {
		for _, id := range ids {
			if entries[id] != nil {
				set[id] = true
			}
		}
	}
	for n := range s.Registrations {
		g := &s.Registrations[n]
		site, ok := savedLocation(g.Site)
		if !ok {
			continue
		}
		at, ok := savedLocation(g.Definition)
		if !ok {
			continue
		}
		if at.File == "" {
			at.File = site.File
		}
		k := key{at.File, digests[at.File], at.StartByte, at.EndByte}
		d := defs[k]
		if d == nil {
			d = &registeredDefinition{id: enclosingFunctionID(k.file, k.sha, k.start, k.end), name: g.Name, at: at, sha: k.sha}
			defs[k] = d
			collected[k] = &sets{own: map[string]bool{}, model: map[string]bool{}, object: map[string]bool{}, handed: map[string]bool{},
				value: entriesBehind{map[string]bool{}, map[string]bool{}}, called: entriesBehind{map[string]bool{}, map[string]bool{}}}
			order = append(order, k)
		}
		if d.name == nil {
			d.name = g.Name
		}
		id := savedRegistrationID(g.SiteKind, site, digests[site.File], &at, g.ResultHanded, g.ObjectID)
		d.rowIDs = append(d.rowIDs, id)
		d.limits = append(d.limits, g.Limits...)
		if p := g.Placement; p != nil {
			d.placements = append(d.placements, contextPlacement{RegistrationID: id, Source: p.Source, Runs: p.Runs, Reach: p.Reach, Group: p.Group})
		}
		sets := collected[k]
		d.tied = d.tied || len(g.EntryIDs) > 0 || g.ObjectTie != "none"
		over := sets.value
		if g.ResultHanded {
			over = sets.called
		}
		add(sets.own, g.EntryIDs)
		add(over.ties, g.EntryIDs)
		var object *savedObject
		if g.ObjectID != nil {
			object = objects[*g.ObjectID]
		}
		tied := objectTieEntries(g.ObjectTie, object, function)
		add(sets.object, tied)
		if object != nil {
			for _, other := range handedInto(object.ID) {
				add(sets.handed, objects[other].EntryIDs)
			}
		}
		if p := g.Placement; p != nil && p.Source == "model" && (p.Runs == "before_the_handler" || p.Runs == "after_the_handler") {
			d.tied = true
			switch p.Reach {
			case "these_entries":
				add(sets.model, tied)
				add(over.model, tied)
			case "group":
				members := savedGroupMembers(p.Group, object, r.Entries, entries, objects, handedInto, collectHandedOver)
				add(sets.model, members)
				add(over.model, members)
			}
		}
	}
	slices.SortFunc(order, func(a, b key) int {
		return cmp.Or(strings.Compare(a.file, b.file), cmp.Compare(a.start, b.start), cmp.Compare(a.end, b.end), strings.Compare(a.sha, b.sha))
	})
	for _, k := range order {
		d, sets := defs[k], collected[k]
		// The function entries whose function this definition is or holds stand in none
		// of its sets.
		keep := func(set map[string]bool, skip ...map[string]bool) []string {
			out := []string{}
			for id := range set {
				if holdsFunctionOf(d.at, d.sha, entries[id]) || slices.ContainsFunc(skip, func(m map[string]bool) bool { return m[id] }) {
					continue
				}
				out = append(out, id)
			}
			slices.Sort(out)
			return out
		}
		d.own, d.model = keep(sets.own), keep(sets.model)
		d.value, d.called = sets.value, sets.called
		for _, set := range []map[string]bool{d.value.ties, d.value.model, d.called.ties, d.called.model} {
			maps.DeleteFunc(set, func(id string, _ bool) bool { return holdsFunctionOf(d.at, d.sha, entries[id]) })
		}
		behind := map[string]bool{}
		for _, id := range slices.Concat(d.own, d.model) {
			behind[id] = true
		}
		d.behind = keep(behind)
		d.onObject = keep(sets.object, sets.own)
		onObject := map[string]bool{}
		for _, id := range d.onObject {
			onObject[id] = true
		}
		d.handedOn = keep(sets.handed, sets.own, onObject)
		if s.UntiedLeftOut > 0 {
			d.limits = append(d.limits, "untied_left_out")
		}
		slices.Sort(d.limits)
		d.limits = slices.Compact(d.limits)
		if d.limits == nil {
			d.limits = []string{}
		}
		slices.Sort(d.rowIDs)
		slices.SortFunc(d.placements, func(a, b contextPlacement) int { return strings.Compare(a.RegistrationID, b.RegistrationID) })
		kinds := map[string]int{}
		for _, id := range d.behind {
			kinds[entries[id].Kind]++
		}
		if len(kinds) > 0 {
			d.kinds = kinds
		}
		d.outcomes, d.records = map[string]int{}, []string{}
		c.byID[d.id] = len(c.definitions)
		c.definitions = append(c.definitions, *d)
	}
	tied := map[string]bool{}
	for n := range c.definitions {
		d := &c.definitions[n]
		tied[d.id] = d.tied
		for id, e := range entries {
			if holdsFunctionOf(d.at, d.sha, e) && e.Location.Span.StartByte == d.at.StartByte {
				c.byEntry[id] = n
			}
		}
	}
	c.blocks = newSavedBlocks(r, tied)
	findings := map[string]scanFinding{}
	for _, f := range r.Findings {
		if _, seen := findings[f.UseID]; !seen {
			findings[f.UseID] = f
		}
	}
	for _, u := range r.Uses {
		f, ok := findings[u.ID]
		s := u.Sink.Span
		if !ok || s.File == "" || s.EndByte <= s.StartByte || s.StartByte < 0 || u.Sink.SHA256 == "" {
			continue
		}
		for n := range c.definitions {
			d := &c.definitions[n]
			if d.at.File == s.File && d.sha == u.Sink.SHA256 && d.at.StartByte <= s.StartByte && s.EndByte <= d.at.EndByte {
				d.records = append(d.records, u.ID)
				d.outcomes[scanmeaning.OutcomeOf(f.RecordType, f.Status).Key()]++
			}
		}
		if n := c.holding(s.File, u.Sink.SHA256, s.StartByte, s.EndByte); n >= 0 {
			c.in[u.ID] = n
		}
	}
	for n := range c.definitions {
		slices.Sort(c.definitions[n].records)
	}
	return c
}

// savedGroupMembers counts the members of a saved group from the saved rows (design 2.4,
// 07.14): the entries of the group's kind on the row's object and on the objects handed to
// it, followed to the end, each once (object); on the named object (named_object); or in the
// files under the folder (folder, "." for the scan root), a function entry there only when a
// saved line hands its function over. Present entries only; the caller takes the row's own
// function entry out.
func savedGroupMembers(g *savedPlacementGroup, object *savedObject, list []entry, entries map[string]*entry,
	objects map[string]*savedObject, handedInto func(string) []string, handedOver func() map[string]bool) []string {
	if g == nil {
		return nil
	}
	var out []string
	of := func(ids []string) {
		for _, id := range ids {
			if e := entries[id]; e != nil && e.Kind == g.Kind {
				out = append(out, id)
			}
		}
	}
	switch g.By {
	case "object":
		if object == nil {
			return nil
		}
		of(object.EntryIDs)
		for _, other := range handedInto(object.ID) {
			of(objects[other].EntryIDs)
		}
	case "named_object":
		if g.ObjectID != nil && objects[*g.ObjectID] != nil {
			of(objects[*g.ObjectID].EntryIDs)
		}
	case "folder":
		if g.Path == nil {
			return nil
		}
		for _, e := range list {
			if e.Kind == g.Kind && (*g.Path == "." || strings.HasPrefix(e.Location.Span.File, *g.Path+"/")) &&
				(e.Kind != "function" || handedOver()[e.ID]) {
				out = append(out, e.ID)
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}
