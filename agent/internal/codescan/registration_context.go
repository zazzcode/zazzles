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
// inside each one, and the entries that its rows and objects name. The Agent cannot import
// the scanner, so it builds this from the saved rule on its own; a shared corpus holds it
// equal to the scanner's view (scan/internal/analysis/registration_view.go).
//
// The entries are facts about lines and objects. None of them says that the function runs
// for a request, and none reaches a card: a card has the entries that tracing finds
// (card_index.go). Function entries are in no set, since no handler is known for them, and
// entries that a reader sees as one count once, as on the page. packet_registrations.go
// writes this into a packet.

// registeredDefinition is one registered definition with its sets of entries.
type registeredDefinition struct {
	id   string
	name *string
	at   span
	sha  string
	// rows are the positions of its rows among the saved ones.
	rows []int
	// own are the entries of its rows' entry_ids, onObject the further ones that the rows'
	// object_tie names on their objects. kinds counts own by kind.
	own, onObject []string
	records       []string // use IDs whose sink lies inside
	outcomes      map[string]int
	kinds         map[string]int
	// tied: a row ties the definition to entries, by its lines, its object or a settling
	// placement.
	tied bool
	// registers: a row stands in a call on an object or in a text, or a reader recorded it.
	// Any other definition can be a base class, and is not called registered.
	registers bool
}

// registrationContext is the registered functions of one report by definition, sorted by
// file, start byte and end byte, and the smallest definition that holds the sink of each use.
type registrationContext struct {
	definitions []registeredDefinition
	in          map[string]int // use ID -> index of definitions
	// rows are the saved rows with what the reader derives for them.
	rows []contextRow
	// functions counts, for each object, the definitions that a line hands to it and that
	// the line or the object ties to an entry with a handler.
	functions map[string]int
	blocks    savedBlocks
}

// contextRow is one saved row: its ID, its definition, by position and with its file, and
// its entries with a handler.
type contextRow struct {
	saved      *savedRegistration
	id         string
	def        int
	definition string
	entries    []string
}

// holdsFunctionOf reports a function entry whose function lies in the span at of the file
// revision sha.
func holdsFunctionOf(at span, sha string, e *entry) bool {
	l := e.Location
	return e.Kind == "function" && l.Span.File == at.File && at.StartByte <= l.Span.StartByte && l.Span.EndByte <= at.EndByte &&
		(l.SHA256 == "" || l.SHA256 == sha)
}

// entryLine is what a reader sees of an entry: its kind, its saved name and its line. A route
// with two functions in its call can be two entries, which count once. It is the scanner's
// analysis.EntryLineOf, by which the page counts. The packet's descriptor of an entry is no
// measure: it leaves out a path that it does not take, such as one with an optional part.
type entryLine struct {
	kind, name, file string
	line             int
}

func entryLineOf(e *entry) entryLine {
	return entryLine{e.Kind, e.Name, e.Location.Span.File, e.Location.Span.StartLine}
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
	c := &registrationContext{in: map[string]int{}, functions: map[string]int{}}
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
	for n := range s.Objects {
		objects[s.Objects[n].ID] = &s.Objects[n]
	}
	type key struct {
		file, sha  string
		start, end int
	}
	type sets struct{ own, object map[string]bool }
	defs := map[key]*registeredDefinition{}
	collected := map[key]*sets{}
	var order []key
	handled := func(ids []string) []string {
		out := []string{}
		for _, id := range ids {
			if entries[id] != nil && !function(id) {
				out = append(out, id)
			}
		}
		return out
	}
	add := func(set map[string]bool, ids []string) {
		for _, id := range ids {
			set[id] = true
		}
	}
	type onObject struct {
		object string
		def    key
	}
	counted := map[onObject]bool{}
	keyOf := []key{}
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
			collected[k] = &sets{own: map[string]bool{}, object: map[string]bool{}}
			order = append(order, k)
		}
		if d.name == nil {
			d.name = g.Name
		}
		id := savedRegistrationID(g.SiteKind, site, digests[site.File], &at, g.ResultHanded, g.ObjectID)
		row := contextRow{saved: g, id: id, definition: strings.TrimPrefix(g.Definition, at.File+":"), entries: handled(g.EntryIDs)}
		row.definition = at.File + ":" + row.definition
		d.rows = append(d.rows, len(c.rows))
		c.rows, keyOf = append(c.rows, row), append(keyOf, k)
		d.registers = d.registers || g.ObjectID != nil || oneOf(g.SiteKind, "text", "reader") || g.Placement != nil && g.Placement.Source == "reader"
		sets := collected[k]
		d.tied = d.tied || len(g.EntryIDs) > 0 || g.ObjectTie != "none"
		add(sets.own, row.entries)
		var object *savedObject
		if g.ObjectID != nil {
			object = objects[*g.ObjectID]
		}
		tied := handled(objectTieEntries(g.ObjectTie, object, function))
		add(sets.object, tied)
		if at := (onObject{str(g.ObjectID), k}); object != nil && len(row.entries)+len(tied) > 0 && !counted[at] {
			counted[at] = true
			c.functions[object.ID]++
		}
		if p := g.Placement; p != nil && p.Source == "model" && (p.Runs == "before_the_handler" || p.Runs == "after_the_handler") {
			d.tied = true
		}
	}
	slices.SortFunc(order, func(a, b key) int {
		return cmp.Or(strings.Compare(a.file, b.file), cmp.Compare(a.start, b.start), cmp.Compare(a.end, b.end), strings.Compare(a.sha, b.sha))
	})
	for _, k := range order {
		d, sets := defs[k], collected[k]
		seen := map[entryLine]bool{}
		keep := func(set map[string]bool) []string {
			out := []string{}
			for _, id := range slices.Sorted(maps.Keys(set)) {
				if at := entryLineOf(entries[id]); !seen[at] {
					seen[at] = true
					out = append(out, id)
				}
			}
			return out
		}
		d.own = keep(sets.own)
		d.onObject = keep(sets.object)
		kinds := map[string]int{}
		for _, id := range d.own {
			kinds[entries[id].Kind]++
		}
		if len(kinds) > 0 {
			d.kinds = kinds
		}
		d.outcomes, d.records = map[string]int{}, []string{}
		c.definitions = append(c.definitions, *d)
	}
	at := map[key]int{}
	for n, k := range order {
		at[k] = n
	}
	for n := range c.rows {
		c.rows[n].def = at[keyOf[n]]
	}
	tied := map[string]bool{}
	for n := range c.definitions {
		d := &c.definitions[n]
		tied[d.id] = d.tied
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
