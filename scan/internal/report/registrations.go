package report

// This file words the registered functions of a report (step 07,
// .zazz/specifications/report-shared-code-middleware/07-middleware-report.md, section 4):
// analysis.RegistrationView holds the facts, and the HTML and the text take every sentence
// from here. A registration is a fact about a line. No sentence says that the function runs
// for an entry unless a reader recorded it, none names an entry for a card, and none says
// that a function protects something.

import (
	"cmp"
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Visible limits of the lists of this part; each list says how many more there are.
const (
	registeredEntryLimit = 10
	registeredSiteLimit  = 3
)

// factPart is a piece of a sentence: plain words, a name of the project (Code) or a link.
type factPart struct {
	Text, Anchor string
	Code         bool
}

// factLine is one sentence, or more, about a registration.
type factLine []factPart

// fact builds a sentence: each "{}" of words stands for the next part.
func fact(words string, parts ...factPart) factLine {
	var out factLine
	for i, text := range strings.Split(words, "{}") {
		if i > 0 {
			out = append(out, parts[i-1])
		}
		if text != "" {
			out = append(out, factPart{Text: text})
		}
	}
	return out
}

// String is the sentence as text, with the names of the project between backticks.
func (l factLine) String() string {
	var b strings.Builder
	for _, p := range l {
		if p.Code {
			b.WriteString("`" + p.Text + "`")
			continue
		}
		b.WriteString(p.Text)
	}
	return b.String()
}

// joinFacts puts sentences on one line.
func joinFacts(lines []factLine) factLine {
	var out factLine
	for i, l := range lines {
		if i > 0 {
			out = append(out, factPart{Text: " "})
		}
		out = append(out, l...)
	}
	return out
}

func code(text string) factPart { return factPart{Text: boundedReviewText(text), Code: true} }

func isAre(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// registered holds the registered functions of a report with their words.
type registered struct {
	w       *homeWords
	v       *analysis.RegistrationView
	entries map[string]*analysis.EntryPoint
	objects map[string]*analysis.RegistrationObject
	// called marks the definitions that the functions table names: they are functions, and
	// their name gets "()". A definition can be a class.
	called map[string]bool
	groups []*handOver
	// of are the groups of each definition, on each object those of the object ("" for none).
	of map[int][]*handOver
	on map[string][]*handOver
	// proven are the rows of each entry's own lines: the only ones that its record names.
	proven map[string][]provenRow
	// problems are the problems inside each definition, by their line.
	problems [][]int
	// said keeps the sentences of atEntry, which every record in one definition repeats.
	said map[int]factLine
}

// handOver is the rows that hand one definition to one object, or without an object, apart
// for the function itself and the result of calling it.
type handOver struct {
	def    int
	object *analysis.RegistrationObject
	result bool
	rows   []int
	// own are the entries of the rows' own lines, tied the further entries that the object
	// ties, handed those on objects handed to the object; none is the definition's own.
	own, tied []string
}

type provenRow struct{ row, group int }

func newRegistered(w *homeWords) *registered {
	x := &registered{w: w, v: analysis.BuildRegistrationView(w.r), entries: map[string]*analysis.EntryPoint{}, objects: map[string]*analysis.RegistrationObject{},
		called: map[string]bool{}, of: map[int][]*handOver{}, on: map[string][]*handOver{}, proven: map[string][]provenRow{}, said: map[int]factLine{}}
	x.problems = make([][]int, len(x.v.Definitions))
	if len(x.v.Definitions) == 0 {
		return x
	}
	for i := range w.r.Entries {
		if e := &w.r.Entries[i]; x.entries[e.ID] == nil {
			x.entries[e.ID] = e
		}
	}
	for i := range x.v.Saved.Objects {
		x.objects[x.v.Saved.Objects[i].ID] = &x.v.Saved.Objects[i]
	}
	for _, f := range w.r.Functions {
		x.called[f.ID] = true
	}
	defOf := make([]int, len(x.v.Saved.Registrations))
	for d := range x.v.Definitions {
		for _, row := range x.v.Definitions[d].Rows {
			defOf[row] = d
		}
	}
	type key struct {
		def    int
		object string
		result bool
	}
	seen := map[key]int{}
	for n := range x.v.Saved.Registrations {
		row := &x.v.Saved.Registrations[n]
		k := key{def: defOf[n], result: row.ResultHanded}
		if row.ObjectID != nil {
			k.object = *row.ObjectID
		}
		g, ok := seen[k]
		if !ok {
			g = len(x.groups)
			seen[k] = g
			x.groups = append(x.groups, &handOver{def: k.def, object: x.objects[k.object], result: k.result})
			x.of[k.def] = append(x.of[k.def], x.groups[g])
			x.on[k.object] = append(x.on[k.object], x.groups[g])
		}
		h := x.groups[g]
		h.rows = append(h.rows, n)
		for _, id := range x.outside(k.def, row.EntryIDs) {
			if !slices.Contains(h.own, id) {
				h.own = append(h.own, id)
			}
			x.proven[id] = append(x.proven[id], provenRow{n, g})
		}
		h.tied = append(h.tied, x.outside(k.def, analysis.ObjectTieEntries(row.ObjectTie, h.object, x.function))...)
	}
	for _, h := range x.groups {
		slices.Sort(h.own)
		own := setOf(h.own)
		slices.Sort(h.tied)
		h.tied = slices.DeleteFunc(slices.Compact(h.tied), func(id string) bool { return own[id] })
	}
	inside := make([]map[int]bool, len(x.v.Definitions))
	for d := range x.v.Definitions {
		inside[d] = setOf(x.v.Definitions[d].Records)
	}
	for p := range w.h.Problems {
		for d := range inside {
			if len(inside[d]) > 0 && slices.ContainsFunc(w.h.Problems[p].Records, func(f int) bool { return inside[d][f] }) {
				x.problems[d] = append(x.problems[d], p)
			}
		}
	}
	for _, inside := range x.problems {
		slices.SortStableFunc(inside, func(a, b int) int {
			return cmp.Compare(w.h.Problems[a].StartLine, w.h.Problems[b].StartLine)
		})
	}
	return x
}

func setOf[T comparable](values []T) map[T]bool {
	out := make(map[T]bool, len(values))
	for _, v := range values {
		out[v] = true
	}
	return out
}

func (x *registered) function(id string) bool {
	e := x.entries[id]
	return e != nil && e.Kind == analysis.FunctionEntryKind
}

// outside are the entries of ids that the report has, without the function entries whose
// function the definition is or holds.
func (x *registered) outside(def int, ids []string) []string {
	var out []string
	for _, id := range ids {
		if e := x.entries[id]; e != nil && !x.v.Definitions[def].HoldsEntry(e) {
			out = append(out, id)
		}
	}
	return out
}

// at is the registered definition that holds the operation of a finding, or -1.
func (x *registered) at(finding int) int { return x.v.In[finding] }

// ofCard are the registered definitions that hold a problem of a card, in saved order.
func (x *registered) ofCard(c *analysis.Card) []int {
	var out []int
	for _, p := range c.Problems {
		for _, f := range x.w.h.Problems[p].Records {
			if d := x.at(f); d >= 0 && !slices.Contains(out, d) {
				out = append(out, d)
			}
		}
	}
	slices.Sort(out)
	return out
}

// name is the name of a definition: its name, with "()" for a function of the functions
// table, or the line label of a function without a name.
func (x *registered) name(def int) factPart {
	d := &x.v.Definitions[def]
	switch {
	case d.Name == nil:
		return code(analysis.UnnamedFunctionLabel(d.Span))
	case x.called[d.ID]:
		return code(*d.Name + "()")
	}
	return code(*d.Name)
}

// place is " (auth.js:6)" after the name of a definition; a label without a name holds it.
func (x *registered) place(def int) string {
	if x.v.Definitions[def].Name == nil {
		return ""
	}
	return " (" + spanWords(x.v.Definitions[def].Span) + ")"
}

// handed is the name of what a group hands over: the function, or the result of calling it.
func (h *handOver) handed(x *registered) factLine {
	name := x.name(h.def)
	name.Anchor = x.groupAnchor(h)
	if h.result {
		return fact("the result of {}", name)
	}
	return factLine{name}
}

// objectName is the label of an object, which can lack one.
func objectName(o *analysis.RegistrationObject) factPart {
	if o.Label != nil && *o.Label != "" {
		return code(*o.Label)
	}
	return code(spanWords(o.Binding.Span))
}

// objectLink is the name of an object with the link to its roster.
func objectLink(o *analysis.RegistrationObject) factPart {
	name := objectName(o)
	name.Anchor = objectAnchor(o)
	return name
}

func objectAnchor(o *analysis.RegistrationObject) string { return reviewAnchor("object", o.ID) }

// groupAnchor is the anchor of a group's line on its object's roster.
func (x *registered) groupAnchor(h *handOver) string {
	object := ""
	if h.object != nil {
		object = h.object.ID
	}
	return reviewAnchor("registered", fmt.Sprintf("%s\x00%s\x00%t", x.v.Definitions[h.def].ID, object, h.result))
}

// sites are the lines that hand the function over: "handed over at server.js:9", "named in
// a text at config.yaml:3", or "" for a row of a reader, which has no such line.
func (x *registered) sites(h *handOver) string {
	var lines []string
	verb := "handed over at"
	for _, n := range h.rows {
		row := &x.v.Saved.Registrations[n]
		if row.SiteKind == analysis.RegistrationSiteReader {
			continue
		}
		if row.SiteKind == analysis.RegistrationSiteText {
			verb = "named in a text at"
		}
		if at := spanWords(row.Site.Span); !slices.Contains(lines, at) {
			lines = append(lines, at)
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return verb + " " + listWords(lines, registeredSiteLimit)
}

// listWords joins values: "a, b and c", or "a, b, c and 4 more".
func listWords(values []string, limit int) string {
	last := ""
	if len(values) > limit {
		values, last = values[:limit], fmt.Sprintf("%d more", len(values)-limit)
	} else if n := len(values); n > 1 {
		values, last = values[:n-1], values[n-1]
	}
	if last == "" {
		return strings.Join(values, ", ")
	}
	return strings.Join(values, ", ") + " and " + last
}

// recorded counts entries by their kind for a sentence: "9 recorded routes", or "5 recorded
// entries (3 routes, 2 GraphQL operations)" when the kinds are mixed. more marks entries
// beside others that the sentence before counts.
func (x *registered) recorded(ids []string, more bool) string {
	head, kinds, mixed := strings.Cut(x.w.entriesWords(ids), " · ")
	n, noun, _ := strings.Cut(head, " ")
	if more {
		n += " more"
	}
	out := n + " recorded " + noun
	if mixed {
		out += " (" + strings.ReplaceAll(kinds, " · ", ", ") + ")"
	}
	return out
}

// onObject are the sentences about the entries that only the object ties to a function:
// they are registered on the object, and nothing says that the function runs for them. ids
// are these entries, handed those on objects handed to it, more says that others stand on
// the function's own lines, and functions that the object also holds function entries, to
// which the function is not tied.
func (x *registered) onObject(def int, o *analysis.RegistrationObject, ids, handed []string, functions, more bool) factLine {
	name := objectLink(o)
	if len(ids) == 0 && len(handed) == 0 {
		return nil
	}
	if len(ids) == 0 {
		return fact(fmt.Sprintf("Handed to {}. %s %s registered on objects handed to {}; whether it runs for them is not established.", x.recorded(handed, more), isAre(len(handed), "is", "are")), name, objectName(o))
	}
	count := x.recorded(ids, more)
	if functions {
		// The function of a function entry is tied to the other entries of the object, never
		// to its function entries.
		if all := x.outside(def, o.EntryIDs); len(all) > len(ids) && !more {
			count = fmt.Sprintf("%d recorded entries are registered on {}, %d of them not function entries", len(all), len(ids))
			if len(handed) > 0 {
				count += fmt.Sprintf(", and %d on objects handed to {}", len(handed))
				return fact("Handed to {}. "+count+"; whether it runs for them is not established.", name, objectName(o), objectName(o))
			}
			return fact("Handed to {}. "+count+"; whether it runs for them is not established.", name, objectName(o))
		}
	}
	words := fmt.Sprintf("Handed to {}. %s %s registered on {}", count, isAre(len(ids), "is", "are"))
	if len(handed) > 0 {
		return fact(words+fmt.Sprintf(", and %d on objects handed to {}; whether it runs for them is not established.", len(handed)), name, objectName(o), objectName(o))
	}
	return fact(words+"; whether it runs for "+isAre(len(ids), "it", "them")+" is not established.", name, objectName(o))
}

// placementWords words a placement; nil for none, and for a reader's that settles nothing.
func (x *registered) placementWords(row *analysis.Registration, def int) factLine {
	p := row.Placement
	if p == nil {
		return nil
	}
	when := ""
	switch p.Runs {
	case analysis.PlacementRunsBefore:
		when = "Runs before the handler"
	case analysis.PlacementRunsAfter:
		when = "Runs after the handler"
	}
	if p.Source == analysis.PlacementSourceReader {
		if when == "" {
			return nil
		}
		return fact(when + " (read from the registration order).")
	}
	switch p.Runs {
	case analysis.PlacementRunsInsideHandlers:
		return fact("Called inside the handlers (model answer): it runs as the handlers' own code, not around them.")
	case analysis.PlacementRunsUnmatched:
		return fact("Answers only requests that no recorded entry handles (model answer).")
	case placementRunsHandler:
		return fact("The handler of its own entry (model answer).")
	case placementRunsNoRequest:
		return fact("Not run for requests (model answer).")
	}
	if when == "" {
		return fact("The model could not tell.")
	}
	when += " (model answer)"
	var object *analysis.RegistrationObject
	if row.ObjectID != nil {
		object = x.objects[*row.ObjectID]
	}
	switch p.Reach {
	case placementReachThese:
		ids := append(slices.Clone(row.EntryIDs), analysis.ObjectTieEntries(row.ObjectTie, object, x.function)...)
		slices.Sort(ids)
		count := x.recorded(x.outside(def, slices.Compact(ids)), false)
		if object == nil {
			return fact(when + " · " + count + ".")
		}
		return fact(when+" · "+count+" on {}.", objectName(object))
	case analysis.PlacementReachGroup:
		label, ids := x.groupMembers(p.Group, object)
		return fact(when+" · "+x.recorded(x.outside(def, ids), false)+" in {} (count from the model).", label)
	}
	return fact(when + ". Which entries: not established.")
}

// The values of a placement that only the words of this file name.
const (
	placementRunsHandler   = "is_the_handler"
	placementRunsNoRequest = "not_for_requests"
	placementReachThese    = "these_entries"
)

// groupMembers counts the entries of a group that a model named again from the report: those
// of its kind in its folder, or on its object and the objects handed to it.
func (x *registered) groupMembers(g *analysis.PlacementGroup, object *analysis.RegistrationObject) (factPart, []string) {
	var ids []string
	add := func(id string) {
		if e := x.entries[id]; e != nil && e.Kind == g.Kind && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	if g.Path != nil {
		for _, e := range x.w.r.Entries {
			if *g.Path == "." || strings.HasPrefix(path.Dir(e.Location.Span.File)+"/", *g.Path+"/") {
				add(e.ID)
			}
		}
		return code(*g.Path), ids
	}
	if g.ObjectID != nil {
		object = x.objects[*g.ObjectID]
	}
	if object == nil {
		return code("unknown object"), nil
	}
	for _, o := range append([]*analysis.RegistrationObject{object}, x.handedInto(object)...) {
		for _, id := range o.EntryIDs {
			add(id)
		}
	}
	return objectName(object), ids
}

// handedInto are the objects handed to o, followed to the end, in saved order.
func (x *registered) handedInto(o *analysis.RegistrationObject) []*analysis.RegistrationObject {
	seen := map[string]bool{o.ID: true}
	var out []*analysis.RegistrationObject
	for queue := []string{o.ID}; len(queue) > 0; queue = queue[1:] {
		for i := range x.v.Saved.Objects {
			from := &x.v.Saved.Objects[i]
			if !seen[from.ID] && slices.ContainsFunc(from.HandedTo, func(h analysis.ObjectHandedTo) bool { return h.ObjectID == queue[0] }) {
				seen[from.ID] = true
				out = append(out, from)
				queue = append(queue, from.ID)
			}
		}
	}
	return out
}

// limitWords words the limits of rows, each once, in one order. A count that a row with
// such a limit adds to never stands without them.
func (x *registered) limitWords(rows []int) []factLine {
	has := map[string]bool{}
	left := 0
	var cut []*analysis.RegistrationObject
	for _, n := range rows {
		row := &x.v.Saved.Registrations[n]
		for _, l := range row.Limits {
			has[l] = true
		}
		left += row.LinesLeftOut
		if row.ObjectID != nil {
			if o := x.objects[*row.ObjectID]; o != nil && o.EntriesLeftOut > 0 && !slices.Contains(cut, o) {
				cut = append(cut, o)
			}
		}
	}
	var out []factLine
	if has[analysis.RegistrationLimitConditional] {
		out = append(out, fact("Handed over inside a branch or loop: it may not be registered on every run."))
	}
	if has[analysis.RegistrationLimitObjectUnresolved] {
		out = append(out, fact("The object could not be followed to one binding: entries on other names of it are not counted."))
	}
	if left > 0 {
		out = append(out, fact(fmt.Sprintf("%d more %s it over were not saved.", left, isAre(left, "line that hands", "lines that hand"))))
	}
	for _, o := range cut {
		out = append(out, rosterCut(o))
	}
	if has[analysis.RegistrationLimitFilesUnread] {
		out = append(out, fact("A file of tests was not read: a part of this registration may be missing."))
	}
	return out
}

func rosterCut(o *analysis.RegistrationObject) factLine {
	return fact(fmt.Sprintf("The roster of {} was cut: %d more %s not saved.", o.EntriesLeftOut, isAre(o.EntriesLeftOut, "entry was", "entries were")), objectName(o))
}

func selectionWords(o *analysis.RegistrationObject) factLine {
	n := o.EntriesOutsideSelection
	return fact(fmt.Sprintf("Only selected entries were scanned: %d %s on {} outside the selection %s not shown.", n, isAre(n, "entry", "entries"), isAre(n, "is", "are")), objectName(o))
}

// unplaced reports that a row of a definition has no word of a placement: whether and when
// it runs is then not established.
func (x *registered) unplaced(rows []int) bool {
	return slices.ContainsFunc(rows, func(n int) bool {
		row := &x.v.Saved.Registrations[n]
		return row.Placement == nil || row.Placement.Runs == placementRunsUnknown
	})
}

const placementRunsUnknown = "cannot_tell"

// facts are the sentences about a registered function with a problem inside, for its card
// or, when fewer than two entries reach it, for its problem at an entry (atEntry): which
// line hands it to which object, the entries that this names, its placement and its limits.
func (x *registered) facts(def int, atEntry bool) []factLine {
	d := &x.v.Definitions[def]
	var out []factLine
	groups := x.of[def]
	routesUnknown := atEntry
	// One object that alone ties the function: the problem names it in one sentence.
	if h := groups[0]; atEntry && len(groups) == 1 && h.object != nil && len(h.own) == 0 && len(h.tied) > 0 && len(d.HandedOn) == 0 && !x.functionsToo(def, h.object, h.tied) && x.unplaced(h.rows) {
		out = append(out, append(x.head(h, true, false), fact(fmt.Sprintf(", which holds %s; whether it runs for %s is not established.", x.recorded(h.tied, false), isAre(len(h.tied), "it", "them")))...))
		out = append(out, x.modelWords(h.rows, def)...)
		return append(out, x.scopeWords(h.rows)...)
	}
	placed := !x.unplaced(d.Rows)
	counted := map[string]bool{}
	fresh := func(ids []string, among map[string]bool) []string {
		var out []string
		for _, id := range ids {
			if among[id] && !counted[id] {
				counted[id] = true
				out = append(out, id)
			}
		}
		return out
	}
	object, handedOn := setOf(d.OnObject), setOf(d.HandedOn)
	onObjects := map[*analysis.RegistrationObject]factLine{}
	var objects []*analysis.RegistrationObject
	for _, h := range groups {
		if h.object == nil || slices.Contains(objects, h.object) {
			continue
		}
		objects = append(objects, h.object)
		var tied, handed []string
		for _, g := range groups {
			if g.object == h.object {
				tied = append(tied, fresh(g.tied, object)...)
			}
		}
		for _, o := range x.handedInto(h.object) {
			handed = append(handed, fresh(o.EntryIDs, handedOn)...)
		}
		onObjects[h.object] = x.onObject(def, h.object, tied, handed, x.functionsToo(def, h.object, tied), len(d.OwnLines) > 0)
	}
	// The sentence about an object names it: the first one then names the line alone.
	for _, h := range groups {
		out = append(out, x.head(h, h.object != nil && onObjects[h.object] == nil, true))
	}
	if len(d.OwnLines) > 0 {
		own := "In the registration of " + x.recorded(d.OwnLines, false)
		if atEntry && !placed {
			own += "; whether it runs for " + isAre(len(d.OwnLines), "it", "them") + " is not established"
		}
		out = append(out, fact(own+"."))
	}
	var placements []string
	for _, n := range d.Rows {
		row := &x.v.Saved.Registrations[n]
		if line := x.placementWords(row, def); line != nil && !slices.Contains(placements, line.String()) {
			placements = append(placements, line.String())
			out = append(out, line)
			routesUnknown = routesUnknown && !(placed && row.Placement.Source == analysis.PlacementSourceReader)
		}
	}
	for _, o := range objects {
		if onObjects[o] != nil {
			out, routesUnknown = append(out, onObjects[o]), false
		}
	}
	out = append(out, x.scopeWords(d.Rows)...)
	switch {
	case !d.Tied && len(d.HandedOn) == 0:
		if !slices.ContainsFunc(groups, func(h *handOver) bool { return h.object != nil && len(x.outside(def, h.object.EntryIDs)) > 0 }) && !atEntry {
			out = append(out, fact("No recorded entry shares its line or object. Routes: not established."))
			break
		}
		out = append(out, fact("Routes: not established."))
	case routesUnknown:
		out = append(out, fact("Routes: not established."))
	}
	if !atEntry && !placed {
		out = append(out, fact("Whether and when it runs is not established."))
	}
	return out
}

// atEntry is what the record of a problem at an entry says of its registered function, nil
// for an operation in no registered definition.
func (x *registered) atEntry(finding int) factLine {
	d := x.at(finding)
	if d < 0 {
		return nil
	}
	if x.said[d] == nil {
		x.said[d] = joinFacts(x.facts(d, true))
	}
	return x.said[d]
}

// functionsToo reports that a function entry's object holds further function entries, to
// which the function is not tied.
func (x *registered) functionsToo(def int, o *analysis.RegistrationObject, tied []string) bool {
	return slices.ContainsFunc(x.of[def], func(h *handOver) bool {
		return h.object == o && slices.ContainsFunc(h.rows, func(n int) bool {
			return x.v.Saved.Registrations[n].ObjectTie == analysis.ObjectTieNotFunctions
		})
	}) && len(x.outside(def, o.EntryIDs)) > len(tied) && len(tied) > 0
}

// head is the first sentence about a hand-over: "Registered function `publicScope()`,
// handed to `fastify` at edge.ts:109." object names the object, else the lines stand alone;
// end closes the sentence.
func (x *registered) head(h *handOver, object, end bool) factLine {
	name := x.name(h.def)
	name.Anchor = x.groupAnchor(h)
	sites := x.sites(h)
	result := ""
	if h.result {
		result = "its result "
	}
	words, parts := "Registered function {}", []factPart{name}
	switch {
	case object && !end && strings.HasPrefix(sites, "handed over"):
		// What follows is about the object, so the object comes last.
		words += ", " + result + sites + " to {}"
		parts = append(parts, objectLink(h.object))
	case object:
		words += ", " + result + "handed to {}"
		parts = append(parts, objectLink(h.object))
		if at := strings.TrimPrefix(sites, "handed over"); at != sites {
			words += at
		} else if sites != "" {
			words += ", " + sites
		}
	case sites != "":
		words += ", " + result + sites
	}
	if end {
		words += "."
	}
	return fact(words, parts...)
}

// modelWords are the placements of rows that a sentence about the object does not replace.
func (x *registered) modelWords(rows []int, def int) []factLine {
	var out []factLine
	for _, n := range rows {
		if line := x.placementWords(&x.v.Saved.Registrations[n], def); line != nil {
			out = append(out, line)
		}
	}
	return out
}

// scopeWords are the limits of rows and what a selection of entries leaves out.
func (x *registered) scopeWords(rows []int) []factLine {
	out := x.limitWords(rows)
	var seen []string
	for _, n := range rows {
		if id := x.v.Saved.Registrations[n].ObjectID; id != nil && !slices.Contains(seen, *id) {
			seen = append(seen, *id)
			if o := x.objects[*id]; o != nil && o.EntriesOutsideSelection > 0 {
				out = append(out, selectionWords(o))
			}
		}
	}
	return out
}

// problemLinks names the problems inside a definition, each with its link, or says that what
// the function checks is not established.
func (x *registered) problemLinks(def int) factLine {
	problems := x.problems[def]
	if len(problems) == 0 {
		return fact("What it checks is not established.")
	}
	words := isAre(len(problems), "Problem inside: ", "Problems inside: ")
	var parts []factPart
	for i, p := range problems {
		if i == registeredSiteLimit {
			words += fmt.Sprintf(" and %d more", len(problems)-i)
			break
		}
		if i > 0 {
			words += ", "
		}
		words += "{}"
		pr := &x.w.h.Problems[p]
		parts = append(parts, factPart{Text: x.w.problemWords(pr), Anchor: x.problemTarget(pr, p)})
	}
	return fact(words+".", parts...)
}

// problemTarget is the anchor of a problem: its place on a card, or its first record.
func (x *registered) problemTarget(p *analysis.Problem, n int) string {
	if p.Home.Kind == analysis.HomeCard {
		return problemAnchor(p, n)
	}
	return reviewAnchor("finding", x.w.r.Findings[p.Records[0]].ID)
}

// routeFacts are the lines on the record of an entry: the functions of its own lines
// by name, and one count for each object that it stands on (07 section 4, "What a route
// record lists"). A row that only the object ties, or none, is never named here.
func (x *registered) routeFacts(entry string) (named, counts []factLine) {
	unit := "entry"
	if x.w.kinds[entry] == "http" {
		unit = "route"
	}
	type said struct {
		group int
		words string
	}
	seen := map[said]bool{}
	for _, p := range x.proven[entry] {
		row, h := &x.v.Saved.Registrations[p.row], x.groups[p.group]
		line := fact("Registered for this " + unit + ": ")
		line = append(line, h.handed(x)...)
		line = append(line, factPart{Text: x.place(h.def)})
		if row.SiteKind != analysis.RegistrationSiteReader {
			line = append(line, factPart{Text: ", handed over at " + spanWords(row.Site.Span)})
		}
		// Only a reader's record of the order says here that the function runs: no answer of a
		// model gives a route.
		runs := factLine(nil)
		if q := row.Placement; q != nil && q.Source == analysis.PlacementSourceReader && !slices.Contains(row.Limits, analysis.RegistrationLimitObjectUnresolved) {
			runs = x.placementWords(row, h.def)
		}
		if runs == nil {
			line = append(line, factPart{Text: "; whether it runs here is not established."})
		} else {
			line = append(line, factPart{Text: ". "})
			line = append(line, runs...)
		}
		line = joinFacts(append(append([]factLine{line}, x.limitWords([]int{p.row})...), x.problemLinks(h.def)))
		if k := (said{p.group, line.String()}); !seen[k] {
			seen[k] = true
			named = append(named, line)
		}
	}
	for i := range x.v.Saved.Objects {
		o := &x.v.Saved.Objects[i]
		if _, on := slices.BinarySearch(o.EntryIDs, entry); !on {
			continue
		}
		defs := map[int]bool{}
		var rows []int
		for _, h := range x.on[o.ID] {
			if _, tied := slices.BinarySearch(h.tied, entry); !tied {
				continue
			}
			for _, n := range h.rows {
				if row := &x.v.Saved.Registrations[n]; row.ObjectTie != analysis.ObjectTieNone && !settledElsewhere(row) {
					defs[h.def] = true
					rows = append(rows, n)
				}
			}
		}
		if len(defs) == 0 {
			continue
		}
		n := len(defs)
		line := fact(fmt.Sprintf("Handed to {}, the object of this %s: %d %s, whether %s not established.", unit, n, isAre(n, "function", "functions"), isAre(n, "it runs here is", "they run here is")), objectLink(o))
		counts = append(counts, joinFacts(append([]factLine{line}, x.limitWords(rows)...)))
	}
	return named, counts
}

// settledElsewhere reports a row that an answer of the model puts beside the entries of its
// object: it is a count on the object, not on a route.
func settledElsewhere(row *analysis.Registration) bool {
	return row.Placement != nil && slices.Contains([]string{placementRunsNoRequest, analysis.PlacementRunsUnmatched, placementRunsHandler}, row.Placement.Runs)
}

// neighbors is the list "Similar routes without it" of a card: the other entries of an
// object whose own lines do not name the function, of the kinds that its own lines have.
type neighbors struct {
	object  *analysis.RegistrationObject
	entries []string
}

// similar gives the entries beside those of the function's own lines, for a function that
// its own lines alone tie. There is no list when the comparison would need a guess: a tie by
// the object, an object or line that was not followed, a cut list, or entries outside the
// selection. reached are the entries of the card.
func (x *registered) similar(def int, reached []string) []neighbors {
	d := &x.v.Definitions[def]
	if len(d.OwnLines) == 0 {
		return nil
	}
	for _, n := range d.Rows {
		row := &x.v.Saved.Registrations[n]
		if row.ObjectTie != analysis.ObjectTieNone || len(row.Limits) > 0 || row.LinesLeftOut > 0 {
			return nil
		}
	}
	named := setOf(append(slices.Clone(reached), d.OwnLines...))
	var out []neighbors
	for _, h := range x.of[def] {
		o := h.object
		if o == nil || len(h.own) == 0 || slices.ContainsFunc(out, func(n neighbors) bool { return n.object == o }) {
			continue
		}
		if o.EntriesLeftOut > 0 || o.EntriesOutsideSelection > 0 {
			return nil
		}
		var others []string
		for _, id := range x.outside(def, o.EntryIDs) {
			if !named[id] && d.Kinds[x.entries[id].Kind] > 0 {
				others = append(others, id)
			}
		}
		if len(others) > 0 {
			slices.SortFunc(others, x.byLabel)
			out = append(out, neighbors{o, others})
		}
	}
	return out
}

func (x *registered) byLabel(a, b string) int {
	return cmp.Or(strings.Compare(x.w.label(a), x.w.label(b)), strings.Compare(a, b))
}

// words heads the list: "3 other routes on `router`, a fact".
func (n neighbors) words(x *registered) factLine {
	head, _, _ := strings.Cut(x.w.entriesWords(n.entries), " · ")
	count, noun, _ := strings.Cut(head, " ")
	return fact("Similar routes without it: "+count+" other "+noun+" on {}, a fact", objectName(n.object))
}

// roster is one object of the scan with what its lines hand to it, or, without an object,
// the functions that lines hand over with no object that the scan could name.
type roster struct {
	Object factPart
	Anchor string
	// Head counts what is on it, Notes are sentences about the object.
	Head  string
	Notes []factLine
	// Entries are the recorded entries registered on it.
	Entries []string
	// Tied are the functions tied to an entry, Untied those without a tie, NotRequests
	// those that a model says run for no request. Each but the first is folded behind its
	// number.
	Tied, Untied, NotRequests []rosterLine
	UntiedWords               string
	PackageWords              factLine
	PackageAt                 string
}

// rosterLine is one function on a roster, with the entries of its own lines.
type rosterLine struct {
	Anchor  string
	Line    factLine
	Entries []string
}

// rosters gives the objects of the scan in saved order, then the functions without one.
func (x *registered) rosters() []roster {
	var out []roster
	for i := range x.v.Saved.Objects {
		o := &x.v.Saved.Objects[i]
		ro := roster{Object: objectName(o), Anchor: objectAnchor(o), Entries: slices.Clone(o.EntryIDs)}
		slices.SortFunc(ro.Entries, x.byLabel)
		for _, h := range o.HandedTo {
			if to := x.objects[h.ObjectID]; to != nil {
				ro.Notes = append(ro.Notes, fact("Handed to {} at "+spanWords(h.Line.Span)+".", objectLink(to)))
			}
		}
		if o.EntriesLeftOut > 0 {
			ro.Notes = append(ro.Notes, rosterCut(o))
		}
		if o.EntriesOutsideSelection > 0 {
			ro.Notes = append(ro.Notes, selectionWords(o))
		}
		if n := o.UnresolvedValues; n > 0 {
			ro.Notes = append(ro.Notes, fact(fmt.Sprintf("%d %s handed to {} %s no definition of the project.", n, isAre(n, "value", "values"), isAre(n, "names", "name")), objectName(o)))
		}
		if n := o.PackageValues.Total; n > 0 {
			ro.PackageWords = fact(fmt.Sprintf("%d %s from packages %s handed to {}", n, isAre(n, "value", "values"), isAre(n, "is", "are")), objectName(o))
			var lines []string
			for _, l := range o.PackageValues.Lines {
				lines = append(lines, spanWords(l.Span))
			}
			ro.PackageAt = "At " + listWords(lines, analysis.RegistrationPackageLines)
			if n > len(lines) {
				ro.PackageAt = "The first lines: " + strings.Join(lines, ", ")
			}
			ro.PackageAt += "."
		}
		x.fill(&ro, x.on[o.ID])
		head := "no recorded entry"
		if len(o.EntryIDs) > 0 {
			head = x.recorded(o.EntryIDs, false)
		}
		ro.Head = head + " · " + x.count(x.on[o.ID])
		if n := len(ro.Untied); n > 0 {
			ro.UntiedWords = fmt.Sprintf("%d %s tied to no recorded entry. %s: not established", n, isAre(n, "function handed to it is", "functions handed to it are"), isAre(n, "Its routes", "Their routes"))
		}
		out = append(out, ro)
	}
	if rest := x.on[""]; len(rest) > 0 {
		ro := roster{Anchor: reviewAnchor("object", ""), Head: x.count(rest)}
		x.fill(&ro, rest)
		if n := len(ro.Untied); n > 0 {
			ro.UntiedWords = fmt.Sprintf("%d registered %s no line or object with a recorded entry. %s: not established", n, isAre(n, "function shares", "functions share"), isAre(n, "Its routes", "Their routes"))
		}
		out = append(out, ro)
	}
	return out
}

func (x *registered) count(groups []*handOver) string {
	defs := map[int]bool{}
	for _, h := range groups {
		defs[h.def] = true
	}
	return plural(len(defs), "function")
}

// fill sorts the hand-overs of a roster into its lists.
func (x *registered) fill(ro *roster, groups []*handOver) {
	for _, h := range groups {
		line := append(factLine{}, h.handed(x)...)
		line[len(line)-1].Anchor = ""
		at := x.place(h.def)
		if sites := x.sites(h); sites != "" {
			at += ", " + sites
		}
		line = append(line, factPart{Text: at + "."})
		lines := []factLine{line}
		if len(h.own) > 0 {
			lines = append(lines, fact("In the registration of "+x.recorded(h.own, false)+"."))
		}
		noRequests := true
		var said []string
		for _, n := range h.rows {
			row := &x.v.Saved.Registrations[n]
			noRequests = noRequests && row.Placement != nil && row.Placement.Runs == placementRunsNoRequest
			if words := x.placementWords(row, h.def); words != nil && !slices.Contains(said, words.String()) {
				said = append(said, words.String())
				lines = append(lines, words)
			}
		}
		if len(h.tied) > 0 {
			lines = append(lines, fact("Registered on {}, "+x.recorded(h.tied, len(h.own) > 0)+"; whether it runs for "+isAre(len(h.tied), "it", "them")+" is not established.", objectName(h.object)))
		}
		lines = append(lines, x.limitWords(h.rows)...)
		if x.unplaced(h.rows) && len(h.tied) == 0 {
			lines = append(lines, fact("Whether and when it runs is not established."))
		}
		lines = append(lines, x.problemLinks(h.def))
		rl := rosterLine{Anchor: x.groupAnchor(h), Line: joinFacts(lines), Entries: slices.Clone(h.own)}
		slices.SortFunc(rl.Entries, x.byLabel)
		switch {
		case noRequests:
			ro.NotRequests = append(ro.NotRequests, rl)
		case len(h.own)+len(h.tied) == 0:
			ro.Untied = append(ro.Untied, rl)
		default:
			ro.Tied = append(ro.Tied, rl)
		}
	}
}

// scanWords are the sentences about the whole scan: what it counted and did not save, or
// that it recorded no registered function.
func (x *registered) scanWords() []factLine {
	var out []factLine
	if len(x.v.Saved.Registrations) == 0 {
		out = append(out, fact("Registered functions were not recorded by this scan."))
	}
	if n := x.v.Saved.UntiedWithoutObject; n > 0 {
		out = append(out, fact(fmt.Sprintf("%d more %s a function of the project to code that no recorded entry shares; %s counted, not saved.", n, isAre(n, "line hands", "lines hand"), isAre(n, "it was", "they were"))))
	}
	if n := x.v.Saved.UntiedLeftOut; n > 0 {
		out = append(out, fact(fmt.Sprintf("%d more untied %s not saved in this scan.", n, isAre(n, "row was", "rows were"))))
	}
	return out
}

// registeredConsoleWords count the registered functions for the terminal line of a scan.
func registeredConsoleWords(r *analysis.AnalysisReport) string {
	n := len(analysis.BuildRegistrationView(r).Definitions)
	return strconv.Itoa(n) + " registered " + isAre(n, "function", "functions") + " listed as facts"
}
