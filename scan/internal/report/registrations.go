package report

// This file words the registered functions of a report (step 07,
// .zazz/specifications/report-shared-code-middleware/07-middleware-report.md, section 4):
// analysis.RegistrationView holds the facts, and the HTML and the text take every sentence
// from here. A registration is a fact about a line, and a sentence says what the saved row
// holds: a row without an object can be a mark or a base class, so nothing is "handed over"
// there. No sentence says that the function runs for an entry unless a reader recorded it,
// none gives an entry to a card, and none says that a function protects something. The
// limits that hold for the whole scan stand once, at the list.

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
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
	// onLine are the entries that a reader sees as one, without function entries.
	onLine  map[analysis.EntryLine][]string
	objects map[string]*analysis.RegistrationObject
	// shared are the names that two or more objects have.
	shared map[string]bool
	// called marks the definitions that the functions table names: they are functions, and
	// their name gets "()". A definition can be a class.
	called map[string]bool
	// groups are in saved order; of are those of each definition, the routed ones
	// first: the first one has a line on the list, for the links to it.
	groups []*handOver
	of     map[int][]*handOver
	// proven are the rows whose entry_ids hold each entry: the only ones that its record names.
	proven map[string][]provenRow
	// problems are the problems inside each definition, by their line.
	problems [][]int
	// noted keeps the sentences of atEntry, which every record in one definition repeats.
	noted map[int]factLine
}

// handOver is the rows of one definition with one object, or without an object, apart for
// the function itself and the result of calling it. own are the entries that its rows hold,
// tied the further ones that the object ties. Function entries stand in neither: no handler
// is known for them, so nothing can be said to run before it.
type handOver struct {
	def       int
	object    *analysis.RegistrationObject
	result    bool
	rows      []int
	own, tied []string
}

// routed reports that a row of the group or its object has a recorded route.
func (h *handOver) routed() bool { return len(h.own)+len(h.tied) > 0 }

type provenRow struct {
	row int
	h   *handOver
}

func newRegistered(w *homeWords) *registered {
	x := &registered{w: w, v: analysis.BuildRegistrationView(w.r), entries: map[string]*analysis.EntryPoint{}, onLine: map[analysis.EntryLine][]string{}, objects: map[string]*analysis.RegistrationObject{},
		shared: map[string]bool{}, called: map[string]bool{}, of: map[int][]*handOver{}, proven: map[string][]provenRow{}, noted: map[int]factLine{}}
	x.problems = make([][]int, len(x.v.Definitions))
	if len(x.v.Definitions) == 0 {
		return x
	}
	for i := range w.r.Entries {
		if e := &w.r.Entries[i]; x.entries[e.ID] == nil {
			x.entries[e.ID] = e
			if !x.function(e.ID) {
				at := analysis.EntryLineOf(e)
				x.onLine[at] = append(x.onLine[at], e.ID)
			}
		}
	}
	names := map[string]bool{}
	for i := range x.v.Saved.Objects {
		o := &x.v.Saved.Objects[i]
		x.objects[o.ID] = o
		if o.Label != nil {
			x.shared[*o.Label] = names[*o.Label]
			names[*o.Label] = true
		}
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
	seen := map[key]*handOver{}
	for n := range x.v.Saved.Registrations {
		row := &x.v.Saved.Registrations[n]
		k := key{def: defOf[n], result: row.ResultHanded}
		if row.ObjectID != nil {
			k.object = *row.ObjectID
		}
		h := seen[k]
		if h == nil {
			h = &handOver{def: k.def, object: x.objects[k.object], result: k.result}
			seen[k] = h
			x.groups = append(x.groups, h)
		}
		h.rows = append(h.rows, n)
		own := x.routes(row.EntryIDs)
		h.own = append(h.own, own...)
		for _, id := range own {
			x.proven[id] = append(x.proven[id], provenRow{n, h})
		}
		h.tied = append(h.tied, x.routes(analysis.ObjectTieEntries(row.ObjectTie, h.object, x.function))...)
	}
	for _, h := range x.groups {
		h.own = x.distinct(h.own)
		h.tied = x.further(x.distinct(h.tied), x.lineSet(h.own))
	}
	for _, routed := range []bool{true, false} {
		for _, h := range x.groups {
			if h.routed() == routed {
				x.of[h.def] = append(x.of[h.def], h)
			}
		}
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

// routes are the entries of ids that the report has and that are no function entries.
func (x *registered) routes(ids []string) []string {
	var out []string
	for _, id := range ids {
		if x.entries[id] != nil && !x.function(id) {
			out = append(out, id)
		}
	}
	return out
}

// lineSet are the lines of entries, by which a reader tells them apart (analysis.EntryLine).
func (x *registered) lineSet(ids []string) map[analysis.EntryLine]bool {
	out := make(map[analysis.EntryLine]bool, len(ids))
	for _, id := range ids {
		out[analysis.EntryLineOf(x.entries[id])] = true
	}
	return out
}

// further are the entries of ids on none of the counted lines: a line can name one of the two
// entries of a route, and the other one is no further route.
func (x *registered) further(ids []string, counted map[analysis.EntryLine]bool) []string {
	return slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return counted[analysis.EntryLineOf(x.entries[id])] })
}

// distinct sorts entries by label and keeps one of those that a reader sees as one.
func (x *registered) distinct(ids []string) []string {
	out := slices.Clone(ids)
	slices.SortFunc(out, func(a, b string) int {
		return cmp.Or(strings.Compare(x.w.label(a), x.w.label(b)), strings.Compare(a, b))
	})
	seen := map[analysis.EntryLine]bool{}
	return slices.DeleteFunc(out, func(id string) bool {
		at := analysis.EntryLineOf(x.entries[id])
		again := seen[at]
		seen[at] = true
		return again
	})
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

// registers reports that a row says more than that a line names the definition: it stands
// in a call on an object, in a text, or a reader recorded it. The others can be a base class.
func (x *registered) registers(def int) bool {
	return slices.ContainsFunc(x.of[def], func(h *handOver) bool {
		return h.object != nil || slices.ContainsFunc(h.rows, func(n int) bool {
			row := &x.v.Saved.Registrations[n]
			return row.SiteKind == analysis.RegistrationSiteText || byReader(row)
		})
	})
}

func byReader(row *analysis.Registration) bool {
	return row.SiteKind == analysis.RegistrationSiteReader || row.Placement != nil && row.Placement.Source == analysis.PlacementSourceReader
}

// name is the name of a definition with the link to its line of the list: with "()" for a
// function of the functions table, or the line label of a function without a name.
func (x *registered) name(h *handOver) factPart {
	d := &x.v.Definitions[h.def]
	out := code(analysis.UnnamedFunctionLabel(d.Span))
	if d.Name != nil {
		out = code(*d.Name)
		if x.called[d.ID] {
			out = code(*d.Name + "()")
		}
	}
	out.Anchor = x.anchor(h)
	return out
}

// subject is what a line hands over or names, with its place: "the result of `limiter()`
// (guard.js:12)". A label without a name holds its place.
func (x *registered) subject(h *handOver) factLine {
	place := ""
	if d := &x.v.Definitions[h.def]; d.Name != nil {
		place = " (" + spanWords(d.Span) + ")"
	}
	if h.result {
		return fact("the result of {}"+place, x.name(h))
	}
	return fact("{}"+place, x.name(h))
}

// anchor is the anchor of a group's line on the list.
func (x *registered) anchor(h *handOver) string {
	object := ""
	if h.object != nil {
		object = h.object.ID
	}
	return reviewAnchor("registered", fmt.Sprintf("%s\x00%s\x00%t", x.v.Definitions[h.def].ID, object, h.result))
}

// objectName is the label of an object, with its place when another object has the same.
func (x *registered) objectName(o *analysis.RegistrationObject) factPart {
	at := spanWords(o.Binding.Span)
	switch {
	case o.Label == nil || *o.Label == "":
		return code(at)
	case x.shared[*o.Label]:
		return code(*o.Label + " (" + at + ")")
	}
	return code(*o.Label)
}

func objectAnchor(o *analysis.RegistrationObject) string { return reviewAnchor("object", o.ID) }

// lines says where a group stands: "handed to `app` at server.js:9", "named in a text at
// config.yaml:3", "at auth.py:5" for a row without an object or below the object, or nothing
// for a row of a reader that has no such line.
func (x *registered) lines(h *handOver, below bool) factLine {
	var at []string
	texts := true
	for _, n := range h.rows {
		row := &x.v.Saved.Registrations[n]
		texts = texts && row.SiteKind == analysis.RegistrationSiteText
		if site := spanWords(row.Site.Span); row.SiteKind != analysis.RegistrationSiteReader && !slices.Contains(at, site) {
			at = append(at, site)
		}
	}
	switch sites := " at " + listWords(at, registeredSiteLimit); {
	case len(at) == 0:
		return nil
	case h.object != nil && !below:
		return fact("handed to {}"+sites, x.objectName(h.object))
	case texts:
		return fact("named in a text" + sites)
	default:
		return fact(strings.TrimSpace(sites))
	}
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

// counted counts entries by their kind: "9 routes", or "5 entries (3 routes, 2 GraphQL
// operations)" when the kinds are mixed.
func (x *registered) counted(ids []string) string {
	head, kinds, mixed := strings.Cut(x.w.entriesWords(ids), " · ")
	if mixed {
		head += " (" + strings.ReplaceAll(kinds, " · ", ", ") + ")"
	}
	return head
}

// beside reports that only the object ties a row to the routes on it: no model answered that
// it runs for other requests, or for none.
func beside(row *analysis.Registration) bool {
	return row.ObjectTie != analysis.ObjectTieNone && (row.Placement == nil ||
		!slices.Contains([]string{"not_for_requests", analysis.PlacementRunsUnmatched, "is_the_handler"}, row.Placement.Runs))
}

// runs words a placement; "" for none, and for a reader's that does not hold for each entry
// of its row: a line can have a handler on each side of the function. Which
// entries the answer of a model means comes with step 08.
func runs(row *analysis.Registration) string {
	if row.Placement == nil {
		return ""
	}
	if byReader(row) {
		if row.Placement.Reach != "these_entries" || slices.Contains(row.Limits, analysis.RegistrationLimitObjectUnresolved) {
			return ""
		}
		return map[string]string{
			analysis.PlacementRunsBefore: "Runs before the handler (read by the scan).",
			analysis.PlacementRunsAfter:  "Runs after the handler (read by the scan).",
		}[row.Placement.Runs]
	}
	return map[string]string{
		analysis.PlacementRunsBefore:         "Runs before the handler (model answer).",
		analysis.PlacementRunsAfter:          "Runs after the handler (model answer).",
		analysis.PlacementRunsInsideHandlers: "Called inside the handlers (model answer): it runs as the handlers' own code, not around them.",
		analysis.PlacementRunsUnmatched:      "Answers only requests that no recorded entry handles (model answer).",
		"is_the_handler":                     "The handler of its own entry (model answer).",
		"not_for_requests":                   "Not run for requests (model answer).",
		"cannot_tell":                        "The model could not tell.",
	}[row.Placement.Runs]
}

// wholeRoutes reports that a row names every entry that a reader sees as one of its routes. In
// app.route('/z').get(load).get(check, show) it names one of two: check runs before show, and
// not before load.
func (x *registered) wholeRoutes(row *analysis.Registration) bool {
	return !slices.ContainsFunc(x.routes(row.EntryIDs), func(id string) bool {
		return slices.ContainsFunc(x.onLine[analysis.EntryLineOf(x.entries[id])], func(other string) bool { return other != id && !slices.Contains(row.EntryIDs, other) })
	})
}

// said are the sentences that hold for a group itself: its placement, when each of its rows
// has the same, and the limits of its own lines. A reader read the order for the entries of
// its rows only, so its words stand, and settle the entries, when the object ties no others and
// each row names every entry of its routes.
func (x *registered) said(alone bool, groups ...*handOver) (words []factLine, settled bool) {
	settled = alone
	left := 0
	var placed []string
	has := map[string]bool{}
	for _, h := range groups {
		for _, n := range h.rows {
			row := &x.v.Saved.Registrations[n]
			placed = append(placed, runs(row))
			settled = settled && byReader(row) && runs(row) != "" && x.wholeRoutes(row)
			left += row.LinesLeftOut
			for _, l := range row.Limits {
				has[l] = true
			}
		}
	}
	if placed = slices.Compact(placed); len(placed) == 1 && placed[0] != "" && (settled || !byReader(&x.v.Saved.Registrations[groups[0].rows[0]])) {
		words = append(words, fact(placed[0]))
	} else {
		settled = false
	}
	if has[analysis.RegistrationLimitConditional] {
		words = append(words, fact("A line that names it is inside a branch or loop."))
	}
	if has[analysis.RegistrationLimitObjectUnresolved] {
		words = append(words, fact("Its object can have other names, whose entries are not counted."))
	}
	if left > 0 {
		words = append(words, fact(fmt.Sprintf("%d more %s it %s not saved.", left, isAre(left, "line that names", "lines that name"), isAre(left, "was", "were"))))
	}
	return words, settled
}

// facts are the sentences about a registered function with a problem inside, for its card,
// or at an entry for a problem that fewer than two entries reach.
func (x *registered) facts(def int, atEntry bool) factLine {
	groups := x.of[def]
	line := factLine{x.name(groups[0])}
	if x.registers(def) {
		line = append(fact("Registered function "), line...)
	}
	var own []string
	for i, h := range groups {
		own = append(own, h.own...)
		if at := x.lines(h, false); at != nil {
			sep := ", "
			if i > 0 {
				sep = ", and "
			}
			if h.result {
				sep += "its result "
			}
			line = append(append(line, factPart{Text: sep}), at...)
		}
	}
	out := []factLine{append(line, factPart{Text: "."})}
	var routes factLine
	add := func(l factLine) {
		if routes != nil {
			routes = append(routes, factPart{Text: ", and "})
		}
		routes = append(routes, l...)
	}
	if own = x.distinct(own); len(own) > 0 {
		add(fact("Recorded for " + x.counted(own)))
	}
	counted := x.lineSet(own)
	for _, h := range groups {
		tied := x.further(h.tied, counted)
		if len(tied) > 0 {
			more := ""
			if len(counted) > 0 {
				more = "a further "
			}
			add(fact(more+x.counted(tied)+isAre(len(tied), " is", " are")+" recorded on {}", x.objectName(h.object)))
		}
		maps.Copy(counted, x.lineSet(tied))
	}
	words, settled := x.said(len(counted) == len(own), groups...)
	switch {
	case routes == nil && atEntry:
		out = append(out, fact("Routes: not established."))
	case routes != nil && settled:
		out = append(out, append(routes, factPart{Text: "."}))
	case routes != nil:
		out = append(out, append(routes, factPart{Text: "; whether it runs for " + isAre(len(counted), "it", "them") + " is not established."}))
	}
	return joinFacts(append(out, words...))
}

// atEntry is what the record of a problem at an entry says of its registered function, nil
// for an operation in no registered definition.
func (x *registered) atEntry(finding int) factLine {
	d := x.at(finding)
	if d < 0 {
		return nil
	}
	if x.noted[d] == nil {
		x.noted[d] = x.facts(d, true)
	}
	return x.noted[d]
}

// problemLinks names the problems inside a definition, each with its link; nil for none.
func (x *registered) problemLinks(def int) []factLine {
	problems := x.problems[def]
	if len(problems) == 0 {
		return nil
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
	return []factLine{fact(words+".", parts...)}
}

// problemTarget is the anchor of a problem: its place on a card, or its first record.
func (x *registered) problemTarget(p *analysis.Problem, n int) string {
	if p.Home.Kind == analysis.HomeCard {
		return problemAnchor(p, n)
	}
	return reviewAnchor("finding", x.w.r.Findings[p.Records[0]].ID)
}

// routeFacts are the lines on the record of an entry: the functions of the rows that hold
// it, by name, and one count for each object that it stands on (07 section 4, "What a route
// record lists"). A row that only the object ties, or none, is never named here.
func (x *registered) routeFacts(entry string) (named, counts []factLine) {
	if x.function(entry) {
		return nil, nil
	}
	unit := "entry"
	if x.w.kinds[entry] == "http" {
		unit = "route"
	}
	seen := map[string]bool{}
	for _, p := range x.proven[entry] {
		row := &x.v.Saved.Registrations[p.row]
		line := append(fact("Recorded for this "+unit+": "), x.subject(p.h)...)
		if row.SiteKind != analysis.RegistrationSiteReader {
			line = append(line, factPart{Text: ", at " + spanWords(row.Site.Span)})
		}
		// No answer of a model gives a route.
		if words := runs(row); byReader(row) && words != "" {
			line = append(line, factPart{Text: ". " + words})
		} else {
			line = append(line, factPart{Text: "; whether it runs here is not established."})
		}
		if slices.Contains(row.Limits, analysis.RegistrationLimitConditional) {
			line = append(line, factPart{Text: " The line is inside a branch or loop."})
		}
		line = joinFacts(append([]factLine{line}, x.problemLinks(p.h.def)...))
		if key := x.anchor(p.h) + line.String(); !seen[key] {
			seen[key] = true
			named = append(named, line)
		}
	}
	for i := range x.v.Saved.Objects {
		o := &x.v.Saved.Objects[i]
		if _, on := slices.BinarySearch(o.EntryIDs, entry); !on {
			continue
		}
		own, defs := map[int]bool{}, map[int]bool{}
		for _, p := range x.proven[entry] {
			own[p.h.def] = true
		}
		for _, h := range x.groups {
			if h.object == o && !own[h.def] && slices.ContainsFunc(h.rows, func(n int) bool { return beside(&x.v.Saved.Registrations[n]) }) {
				defs[h.def] = true
			}
		}
		if n := len(defs); n > 0 {
			name := x.objectName(o)
			name.Anchor = objectAnchor(o)
			counts = append(counts, fact(fmt.Sprintf("Handed to {}, the object of this %s: %s, whether %s not established.", unit, plural(n, "function"), isAre(n, "it runs here is", "they run here is")), name))
		}
	}
	return named, counts
}

// registeredIntro stands once above the list, for all that the lines leave open.
const registeredIntro = "These are facts about lines. Whether a function runs for a route is not established, unless its line says so, and no line says that a function protects something. " +
	"The scan can miss lines, functions and routes. Where no problem is named, none is recorded inside."

const noObjectHead = "Recorded for a route, on no object"

func noRouteHead(lines []rosterLine) string {
	return "Without a recorded route, with a problem inside · " + functions(lines)
}

// functions counts the functions of lines: one can stand on two objects.
func functions(lines []rosterLine) string {
	defs := map[int]bool{}
	for _, l := range lines {
		defs[l.def] = true
	}
	return plural(len(defs), "function")
}

// roster is one object that recorded routes stand on, with the functions that its lines
// hand to it, or, without an object, the functions that a line names for a route.
type roster struct {
	Object factPart
	Anchor string
	// Head counts what is on it, Notes are sentences about the object.
	Head      string
	Notes     []factLine
	Entries   []string
	Functions []rosterLine
}

// rosterLine is one function on the list, with the entries that its rows hold and their count.
type rosterLine struct {
	def     int
	Anchor  string
	Line    factLine
	Entries []string
	Count   string
}

// rosters gives the objects with a recorded route in saved order, then the functions that
// stand on none, and apart from them the functions with a problem inside that no line ties to
// a route. The others are a count of scanWords.
func (x *registered) rosters() (out []roster, rest []rosterLine) {
	on := map[*analysis.RegistrationObject][]rosterLine{}
	for _, h := range x.groups {
		alone := !h.routed()
		if alone && (x.of[h.def][0].routed() || len(x.problems[h.def]) == 0) {
			continue
		}
		line := x.subject(h)
		for i := range line {
			line[i].Anchor = ""
		}
		if at := x.lines(h, !alone); at != nil {
			line = append(append(line, factPart{Text: ", "}), at...)
		}
		words, _ := x.said(len(h.tied) == 0, h)
		line = joinFacts(slices.Concat([]factLine{append(line, factPart{Text: "."})}, words, x.problemLinks(h.def)))
		l := rosterLine{def: h.def, Anchor: x.anchor(h), Line: line, Entries: h.own, Count: x.counted(h.own)}
		if alone {
			rest = append(rest, l)
			continue
		}
		on[h.object] = append(on[h.object], l)
	}
	for i := range x.v.Saved.Objects {
		o := &x.v.Saved.Objects[i]
		entries := x.distinct(x.routes(o.EntryIDs))
		if len(entries) == 0 && len(on[o]) == 0 {
			continue
		}
		ro := roster{Object: x.objectName(o), Anchor: objectAnchor(o), Entries: entries, Functions: on[o]}
		ro.Head = functions(ro.Functions)
		if len(entries) > 0 {
			ro.Head = x.counted(entries) + " · " + ro.Head
		}
		note := func(n int, words string) {
			if n > 0 {
				ro.Notes = append(ro.Notes, fact(fmt.Sprintf(words, n)))
			}
		}
		for _, h := range o.HandedTo {
			if to := x.objects[h.ObjectID]; to != nil {
				ro.Notes = append(ro.Notes, fact("Handed to {} at "+spanWords(h.Line.Span)+".", x.objectName(to)))
			}
		}
		note(o.EntriesLeftOut, "Entries that were not saved: %d.")
		note(o.EntriesOutsideSelection, "Only selected entries were scanned. Entries outside the selection: %d.")
		note(o.UnresolvedValues, "Values handed to it that could not be followed to a function: %d.")
		out = append(out, ro)
	}
	if lines := on[nil]; len(lines) > 0 {
		out = append(out, roster{Anchor: reviewAnchor("object", ""), Head: functions(lines), Functions: lines})
	}
	return out, rest
}

// scanWords are the sentences about the whole scan: what it counted and did not save, or
// that it recorded no registered function.
func (x *registered) scanWords() []factLine {
	var out []factLine
	rows := x.v.Saved.Registrations
	if len(rows) == 0 {
		out = append(out, fact("Registered functions were not recorded by this scan."))
	}
	quiet := 0
	for d, groups := range x.of {
		if !groups[0].routed() && len(x.problems[d]) == 0 {
			quiet++
		}
	}
	if quiet > 0 {
		out = append(out, fact(fmt.Sprintf("Further functions without a recorded route and without a recorded problem, only counted: %d.", quiet)))
	}
	if n := x.v.Saved.UntiedWithoutObject + x.v.Saved.UntiedLeftOut; n > 0 {
		out = append(out, fact(fmt.Sprintf("Further lines that hand over a function, without a recorded route, counted and not saved: %d.", n)))
	}
	if slices.ContainsFunc(rows, func(g analysis.Registration) bool {
		return slices.Contains(g.Limits, analysis.RegistrationLimitFilesUnread)
	}) {
		out = append(out, fact("A file of tests was not read: lines in it can be missing."))
	}
	return out
}

// registeredConsoleWords count the definitions of the list for the terminal line of a scan,
// not as registered: one can be a base class.
func registeredConsoleWords(r *analysis.AnalysisReport) string {
	return fmt.Sprintf("other functions or classes recorded as facts: %d", len(analysis.BuildRegistrationView(r).Definitions))
}
