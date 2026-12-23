package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// registeredFixture is a saved report written by hand with registration rows. Rows name
// their definition by file and line: a definition at line n covers the lines n to n+9, and a
// record of impactRecord at a line of the file lies inside it.
type registeredFixture struct {
	r *analysis.AnalysisReport
	g *analysis.RegisteredFunctions
}

func newRegisteredFixture(routes int) *registeredFixture {
	return &registeredFixture{impactReport(routes), &analysis.RegisteredFunctions{}}
}

func regAt(file string, line int) analysis.Location {
	return analysis.Location{SHA256: homeTestDigest, Span: analysis.Span{File: file, StartLine: line, EndLine: line + 9, StartByte: 10 * line, EndByte: 10*line + 99}}
}

// function adds a row of the functions table for the definition at a line, with its records
// at entries, and returns its ID.
func (x *registeredFixture) function(name, file string, line int) string {
	at := regAt(file, line)
	id := analysis.FunctionID(file, homeTestDigest, at.StartByte, at.EndByte)
	x.r.Functions = append(x.r.Functions, analysis.EnclosingFunction{ID: id, Name: name, Span: at.Span, SHA256: homeTestDigest})
	return id
}

// functionEntry adds the function entry of the function at a line.
func (x *registeredFixture) functionEntry(id, name, file string, line int) {
	at := regAt(file, line)
	x.r.Entries = append(x.r.Entries, analysis.EntryPoint{ID: id, Kind: analysis.FunctionEntryKind, Name: name, Location: analysis.Evidence{Span: at.Span, SHA256: homeTestDigest}})
}

func (x *registeredFixture) object(label string, line int, entries ...string) *analysis.RegistrationObject {
	at := regAt("server.js", line)
	entries = slices.Sorted(slices.Values(entries))
	x.g.Objects = append(x.g.Objects, analysis.RegistrationObject{ID: analysis.ObjectID(at.Span, homeTestDigest), Label: &label, Binding: at, EntryIDs: entries})
	return &x.g.Objects[len(x.g.Objects)-1]
}

// row adds the row of a line of server.js that hands the definition over.
func (x *registeredFixture) row(line int, name string, def analysis.Location, object, tie string, entries ...string) *analysis.Registration {
	g := analysis.Registration{SiteKind: analysis.RegistrationSiteValue, Site: regAt("server.js", line), Name: &name, Definition: def, ObjectTie: tie, EntryIDs: slices.Sorted(slices.Values(entries))}
	for _, o := range x.g.Objects {
		if object != "" && *o.Label == object {
			g.ObjectID = &o.ID
		}
	}
	x.g.Registrations = append(x.g.Registrations, g)
	return &x.g.Registrations[len(x.g.Registrations)-1]
}

func (x *registeredFixture) save() *analysis.AnalysisReport {
	x.r.Registered = x.g
	x.r.SharedCode = analysis.SharedCode(x.r)
	return x.r
}

func placed(source, runs, reach string) *analysis.RegistrationPlacement {
	return &analysis.RegistrationPlacement{Source: source, Runs: runs, Reach: reach}
}

var tagPattern = regexp.MustCompile(`<[^>]*>`)

// spoken is a page as a reader reads it: its text, with each name of the project between
// backticks as the text output writes it.
func spoken(page string) string {
	page = strings.NewReplacer("<code>", "`", "</code>", "`").Replace(page)
	return html.UnescapeString(tagPattern.ReplaceAllString(page, ""))
}

func renderText(r *analysis.AnalysisReport) string {
	var out bytes.Buffer
	p, _ := PrepareSaved(r)
	TextPrepared(&out, p)
	return out.String()
}

// rowOfEntry is the row of one entry on the page.
func rowOfEntry(t *testing.T, page, id string) string {
	t.Helper()
	_, row, ok := strings.Cut(page, `data-entry-id="`+id+`"`)
	if !ok {
		t.Fatalf("no row of the entry %s", id)
	}
	row, _, _ = strings.Cut(row, `<details class="entry" id=`)
	return row
}

// entryText is the part of one entry in the text output.
func entryText(t *testing.T, text, id string) string {
	t.Helper()
	_, part, ok := strings.Cut(text, "\nentry "+id+" ")
	if !ok {
		t.Fatalf("no entry %s in the text", id)
	}
	part, _, _ = strings.Cut(part, "\nentry ")
	return part
}

// wordingReport has one function for each state of the wording table (07 section 4). Each
// has one problem that only its own function entry reaches, so the table's words stand at
// that entry; two that two function entries reach have a card.
func wordingReport() *registeredFixture {
	x := newRegisteredFixture(12)
	x.r.Entries = append(x.r.Entries, analysis.EntryPoint{ID: "q1", Kind: "graphql", Name: "Query.orders", Location: analysis.Evidence{Span: analysis.Span{File: "schema.js", StartLine: 1}}})
	x.functionEntry("f-listen", "listen", "listen.js", 1)
	bus := x.object("bus", 100, "r00", "r01", "q1", "f-listen", "f-guard")
	bus.UnresolvedValues = 3
	x.object("app", 200, routeIDs(0, 6)...)
	x.object("admin", 300, "r06", "r07").HandedTo = []analysis.ObjectHandedTo{{ObjectID: x.g.Objects[1].ID, Line: regAt("server.js", 9)}}
	x.object("cut", 400, "r08").EntriesLeftOut = 5
	x.object("part", 500, "r09").EntriesOutsideSelection = 4
	x.object("alone", 600)
	flawed := func(name string, line int) analysis.Location {
		fn := x.function(name, "guard.js", line)
		x.functionEntry("f-"+name, name, "guard.js", line)
		impactRecord(x.r, "f-"+name, "guard.js", line+2, fn, "needs_review")
		return regAt("guard.js", line)
	}
	x.row(10, "own", flawed("own", 100), "bus", analysis.ObjectTieNone, "r00", "r01", "q1")
	x.row(20, "guard", flawed("guard", 120), "bus", analysis.ObjectTieNotFunctions)
	both := flawed("both", 140)
	x.row(25, "both", both, "bus", analysis.ObjectTieNone, "r01")
	x.row(26, "both", both, "app", analysis.ObjectTieAll).ResultHanded = true
	x.row(40, "Base", flawed("Base", 160), "", analysis.ObjectTieNone, "r10")
	x.row(41, "text", flawed("text", 180), "", analysis.ObjectTieNone).SiteKind = analysis.RegistrationSiteText
	x.row(42, "adrift", flawed("adrift", 200), "alone", analysis.ObjectTieNone)
	x.row(50, "read", flawed("read", 220), "part", analysis.ObjectTieNone, "r09").Placement = placed("reader", "before_the_handler", "these_entries")
	x.row(55, "first", flawed("first", 260), "app", analysis.ObjectTieAll, "r05").Placement = placed("reader", "before_the_handler", "these_entries")
	branch := x.row(60, "branch", flawed("branch", 240), "app", analysis.ObjectTieAll)
	branch.Limits, branch.LinesLeftOut = []string{"conditional", "files_unread", "object_unresolved", "lines_left_out"}, 2
	x.row(80, "clean", regAt("clean.js", 1), "app", analysis.ObjectTieAll)
	x.row(81, "limiter", regAt("clean.js", 20), "app", analysis.ObjectTieNone, "r02").ResultHanded = true
	x.row(82, "cut", regAt("clean.js", 80), "cut", analysis.ObjectTieNone, "r08")
	x.row(90, "never", regAt("clean.js", 40), "", analysis.ObjectTieNone)
	x.g.UntiedWithoutObject, x.g.UntiedLeftOut = 7, 1
	return x
}

var wordingStates = []string{
	// At the problem's own entry, which has no other handler: what the saved rows hold.
	"Registered function `own()`, handed to `bus` at server.js:10. Recorded for 3 entries (2 routes, 1 GraphQL operation); whether it runs for them is not established.",
	"Registered function `guard()`, handed to `bus` at server.js:20. 3 entries (2 routes, 1 GraphQL operation) are recorded on `bus`; whether it runs for them is not established.",
	"Registered function `both()`, handed to `bus` at server.js:25, and its result handed to `app` at server.js:26. Recorded for 1 route, and a further 5 routes are recorded on `app`; whether it runs for them is not established.",
	"`Base()`, at server.js:40. Recorded for 1 route; whether it runs for it is not established.",
	"Registered function `text()`, named in a text at server.js:41. Routes: not established.",
	"Registered function `adrift()`, handed to `alone` at server.js:42. Routes: not established.",
	"Registered function `read()`, handed to `part` at server.js:50. Recorded for 1 route. Runs before the handler (read by the scan).",
	"Registered function `first()`, handed to `app` at server.js:55. Recorded for 1 route, and a further 5 routes are recorded on `app`; whether it runs for them is not established.",
	"Registered function `branch()`, handed to `app` at server.js:60. 6 routes are recorded on `app`; whether it runs for them is not established. A line that names it is inside a branch or loop. Its object can have other names, whose entries are not counted. 2 more lines that name it were not saved.",
	// The list: what holds for all of it stands once.
	"Whether a function runs for a route is not established, unless its line says so, and no line says that a function protects something. The scan can miss lines, functions and routes.",
	"`clean` (clean.js:1), at server.js:80.",
	"the result of `limiter` (clean.js:20), at server.js:81.",
	"`bus` · 3 entries (2 routes, 1 GraphQL operation) · 3 functions",
	"Recorded for a route, on no object · 1 function",
	"Values handed to it that could not be followed to a function: 3.",
	"Handed to `app` at server.js:9.",
	"Entries that were not saved: 5.",
	"Only selected entries were scanned. Entries outside the selection: 4.",
	"Without a recorded route, with a problem inside · 2 functions",
	"Further functions without a recorded route and without a recorded problem, only counted: 1.",
	"Further lines that hand over a function, without a recorded route, counted and not saved: 8.",
	"A file of tests was not read: lines in it can be missing.",
	// On a route.
	"Handed to `app`, the object of this route: 4 functions, whether they run here is not established.",
	"Recorded for this route: the result of `limiter` (clean.js:20), at server.js:81; whether it runs here is not established.",
	"Recorded for this route: `Base()` (guard.js:160), at server.js:40; whether it runs here is not established. Problem inside: line 162 SQL Injection.",
}

// TestHTMLRegistrations is 07.2 on the page: each state of the wording table with exactly its
// words, hostile names as text, and links that lead somewhere.
func TestHTMLRegistrations(t *testing.T) {
	x := wordingReport()
	hostile := `<img src=x onerror=alert(1)>`
	x.row(95, hostile, regAt("clean.js", 60), "app", analysis.ObjectTieNone, "r03")
	x.g.Objects[5].Label = &hostile
	page := renderSharedHTML(t, x.save())
	text := spoken(page)
	for _, want := range wordingStates {
		want = strings.ReplaceAll(want, "`alone`", "`"+hostile+"`")
		if !strings.Contains(text, want) {
			t.Errorf("the page does not say %q", want)
		}
	}
	if strings.Contains(page, "<img") || !strings.Contains(page, "&lt;img src=x onerror=alert(1)&gt;") {
		t.Error("a hostile name is not shown as text")
	}
	for _, never := range []string{"later", "not listed", "is protected", "protects it", "protected by"} {
		_, part, _ := strings.Cut(page, `id="registered-functions"`)
		part, _, _ = strings.Cut(part, `id="entry-findings"`)
		if strings.Contains(spoken(part), never) {
			t.Errorf("the registered functions say %q", never)
		}
	}
	ids := map[string]int{}
	for _, m := range htmlIDPattern.FindAllStringSubmatch(page, -1) {
		ids[m[1]]++
	}
	for id, n := range ids {
		if n > 1 {
			t.Errorf("%d elements have the id %s", n, id)
		}
	}
	for _, m := range htmlHrefPattern.FindAllStringSubmatch(page, -1) {
		if ids[m[1]] == 0 {
			t.Errorf("a link leads to %s, which is no element", m[1])
		}
	}
	// A report without rows says once that none were recorded.
	if none := spoken(renderSharedHTML(t, tenRoutes("needs_review", "needs_review"))); strings.Count(none, "Registered functions were not recorded by this scan.") != 1 {
		t.Error("a report without rows does not say so once")
	}
}

// TestRegistrationsText is 07.2 for the text output, which has the words of the page.
func TestRegistrationsText(t *testing.T) {
	text := renderText(wordingReport().save())
	for _, want := range wordingStates {
		if !strings.Contains(text, want) {
			t.Errorf("the text does not say %q", want)
		}
	}
	if none := renderText(tenRoutes("needs_review", "needs_review")); strings.Count(none, "Registered functions were not recorded by this scan.") != 1 {
		t.Error("a report without rows does not say so once")
	}
}

// TestRegistrationPlacementWords is 07.2 for each answer of a model that rule 5 admits, on
// rows written by hand: the words stand with the function and on the roster, and no answer
// names the function on a route or gives an entry to a card.
func TestRegistrationPlacementWords(t *testing.T) {
	for _, tc := range []struct{ runs, want string }{
		{"before_the_handler", "Runs before the handler (model answer)."},
		{"after_the_handler", "Runs after the handler (model answer)."},
		{"called_inside_handlers", "Called inside the handlers (model answer): it runs as the handlers' own code, not around them."},
		{"answers_unmatched_requests", "Answers only requests that no recorded entry handles (model answer)."},
		{"is_the_handler", "The handler of its own entry (model answer)."},
		{"not_for_requests", "Not run for requests (model answer)."},
		{"cannot_tell", "The model could not tell."},
	} {
		x := newRegisteredFixture(5)
		x.object("app", 100, routeIDs(0, 4)...)
		fn := x.function("audit", "guard.js", 10)
		x.functionEntry("f-audit", "audit", "guard.js", 10)
		impactRecord(x.r, "f-audit", "guard.js", 12, fn, "needs_review")
		x.row(20, "audit", regAt("guard.js", 10), "app", analysis.ObjectTieAll).Placement = placed("model", tc.runs, "cannot_tell")
		r := x.save()
		page := renderSharedHTML(t, r)
		if n := strings.Count(spoken(page), tc.want); n != 2 {
			t.Errorf("%s: the page says %q %d times, want with the problem and on the roster", tc.runs, tc.want, n)
		}
		if text := renderText(r); strings.Count(text, tc.want) != 2 {
			t.Errorf("%s: the text does not say %q twice", tc.runs, tc.want)
		}
		if row := spoken(rowOfEntry(t, page, "r00")); strings.Contains(row, "audit") || strings.Contains(row, "model answer") {
			t.Errorf("%s: a route names the function: %s", tc.runs, row)
		}
		if len(r.SharedCode.Cards) != 0 {
			t.Errorf("%s: a placement gives a card", tc.runs)
		}
	}
}

// problemsReport has the function requireToken(), which three routes reach and the lines of
// four name, with two problems, one reached by two of the three; publicScope(), which only
// its function entry reaches; and a controller class with a method that one route reaches,
// marked with the class AccessGuard.
func problemsReport() *registeredFixture {
	x := newRegisteredFixture(6)
	x.object("router", 100, routeIDs(0, 5)...)
	x.object("fastify", 200)
	token := x.function("requireToken", "auth.js", 10)
	for _, id := range routeIDs(0, 3) {
		impactRecord(x.r, id, "auth.js", 12, token, "needs_review")
	}
	for _, id := range routeIDs(0, 2) {
		impactRecord(x.r, id, "auth.js", 14, token, "confirmed_vulnerability")
	}
	scope := x.function("publicScope", "edge.js", 10)
	x.functionEntry("f-scope", "publicScope", "edge.js", 10)
	impactRecord(x.r, "f-scope", "edge.js", 12, scope, "needs_review")
	impactRecord(x.r, "f-scope", "edge.js", 13, scope, "needs_review")
	controller := x.function("OrdersController.show", "orders.js", 10)
	impactRecord(x.r, "r05", "orders.js", 12, controller, "needs_review")
	x.row(20, "requireToken", regAt("auth.js", 10), "router", analysis.ObjectTieNone, routeIDs(0, 4)...)
	x.row(30, "publicScope", regAt("edge.js", 10), "fastify", analysis.ObjectTieNone)
	x.row(40, "AccessGuard", regAt("access.js", 1), "", analysis.ObjectTieNone, "r05")
	return x
}

// TestRegistrationProblems is 07.1 and 07.3 on the page: one card for the two problems of a
// function that two or more entries reach, with its entries once and no entry of a line;
// a problem that one entry reaches stays there; no card for a function without a problem or
// for the method of a marked class; and each status and home is that of the report without
// the rows.
func TestRegistrationProblems(t *testing.T) {
	x := problemsReport()
	r := x.save()
	page := renderSharedHTML(t, r)
	if len(r.SharedCode.Cards) != 1 || strings.Count(page, `<div class="place" id=`) != 1 {
		t.Fatalf("cards %d, want the one of requireToken()", len(r.SharedCode.Cards))
	}
	_, card, _ := strings.Cut(page, `<div class="place" id=`)
	card, _, _ = strings.Cut(card, `id="registered-functions"`)
	said := spoken(card)
	for _, want := range []string{"Registered functionrequireToken()", "2 problems at this place. Each needs its own repair and its own check.",
		"Registered function `requireToken()`, handed to `router` at server.js:20. Recorded for 4 routes; whether it runs for them is not established.",
		"affects 2 routes · reached by 2 of the 3", "All 3 routes that reach this function"} {
		if !strings.Contains(said, want) {
			t.Errorf("the card does not say %q", want)
		}
	}
	if strings.Count(said, " · reached by ") != 1 {
		t.Error("a problem that every entry of the card reaches counts them again")
	}
	_, callers, _ := strings.Cut(card, `<div class="callers"`)
	for _, id := range routeIDs(0, 6) {
		if got, want := strings.Count(callers, `<li id="`+callerAnchor(r.SharedCode.Cards[0].ID, id)+`"`), map[bool]int{true: 1}[id < "r03"]; got != want {
			t.Errorf("the entry %s stands %d times in the list of the card, want %d", id, got, want)
		}
	}
	scope := spoken(rowOfEntry(t, page, "f-scope"))
	if want := "Registered function `publicScope()`, handed to `fastify` at server.js:30. Routes: not established."; strings.Count(scope, want) != 2 {
		t.Errorf("the two problems of publicScope() do not both say %q", want)
	}
	marked := rowOfEntry(t, page, "r05")
	if !strings.Contains(spoken(marked), "Recorded for this route: `AccessGuard` (access.js:1), at server.js:40; whether it runs here is not established.") || strings.Contains(marked, `data-registered="problem"`) {
		t.Error("the method of a marked class: its route names the mark, and its problem is no problem of a registered function")
	}
	// The route line leads to the problem, and the problem to the function's line.
	first := rowOfEntry(t, page, "r03")
	p := slices.IndexFunc(mustHomes(t, r).Problems, func(p analysis.Problem) bool { return p.File == "auth.js" && p.StartLine == 12 })
	if !strings.Contains(first, `href="#`+problemAnchor(&mustHomes(t, r).Problems[p], p)+`"`) || !strings.Contains(card, `href="#review-registered-`) {
		t.Error("the route line does not link to the problem, or the card not back to the line of the function")
	}
	bare := problemsReport()
	bare.g = &analysis.RegisteredFunctions{}
	b := bare.save()
	was, now := mustHomes(t, b), mustHomes(t, r)
	if !slices.Equal(was.Of, now.Of) || was.Totals != now.Totals {
		t.Error("the rows move a home or a count")
	}
}

func mustHomes(t *testing.T, r *analysis.AnalysisReport) *analysis.Homes {
	t.Helper()
	h, err := analysis.BuildHomes(r)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// TestRouteListsProvenOnly is 07.13, the owner's bar: a route names exactly the functions of
// the rows whose entry_ids hold it.
func TestRouteListsProvenOnly(t *testing.T) {
	x := newRegisteredFixture(3)
	x.object("app", 100, routeIDs(0, 3)...)
	x.functionEntry("f-hook", "hook", "lib.js", 100)
	names := []string{"ownLine", "readBefore", "flagged", "onStart", "catchAll", "stray", "hook"}
	x.row(10, "ownLine", regAt("lib.js", 1), "app", analysis.ObjectTieNone, "r00")
	x.row(20, "readBefore", regAt("lib.js", 20), "app", analysis.ObjectTieAll, "r00", "r01").Placement = placed("reader", "before_the_handler", "these_entries")
	flagged := x.row(30, "flagged", regAt("lib.js", 40), "app", analysis.ObjectTieNone, "r01")
	flagged.Placement, flagged.Limits = placed("reader", "cannot_tell", "these_entries"), []string{"conditional"}
	x.row(40, "onStart", regAt("lib.js", 60), "app", analysis.ObjectTieAll)
	x.row(50, "catchAll", regAt("lib.js", 80), "app", analysis.ObjectTieAll)
	x.row(60, "stray", regAt("lib.js", 200), "", analysis.ObjectTieNone)
	x.row(70, "hook", regAt("lib.js", 100), "app", analysis.ObjectTieNotFunctions)
	r := x.save()
	page, text := renderSharedHTML(t, r), renderText(r)
	for id, want := range map[string]struct {
		names []string
		count string
	}{
		"r00": {[]string{"ownLine", "readBefore"}, "3 functions"},
		"r01": {[]string{"readBefore", "flagged"}, "3 functions"},
		"r02": {nil, "4 functions"},
	} {
		for medium, said := range map[string]string{"page": spoken(rowOfEntry(t, page, id)), "text": entryText(t, text, id)} {
			for _, name := range names {
				if got := strings.Contains(said, "`"+name+"`"); got != slices.Contains(want.names, name) {
					t.Errorf("%s, %s: names %s: %t", medium, id, name, got)
				}
			}
			if line := "Handed to `app`, the object of this route: " + want.count + ", whether they run here is not established."; !strings.Contains(said, line) {
				t.Errorf("%s, %s: no line %q", medium, id, line)
			}
			if id == "r01" && !strings.Contains(said, "Recorded for this route: `flagged` (lib.js:40), at server.js:30; whether it runs here is not established. The line is inside a branch or loop.") {
				t.Errorf("%s: the conditional row does not show its limit on the route", medium)
			}
		}
	}
	for _, name := range []string{"onStart", "catchAll"} {
		if want := "`" + name + "` (lib.js:"; strings.Count(text, want) != 1 || strings.Count(spoken(page), want) != 1 {
			t.Errorf("%s does not stand once on the roster of its object", name)
		}
	}
}

// TestRegistrationSaysNoMore holds the claims that a saved row does not carry: a row without
// an object can be a base class, a line can stand for a function entry, a route with two
// functions in its call is two entries, and two objects can have one name.
func TestRegistrationSaysNoMore(t *testing.T) {
	x := newRegisteredFixture(3)
	twin := x.r.Entries[0]
	twin.ID = "r00-twin"
	x.r.Entries = append(x.r.Entries, twin)
	x.functionEntry("f-job", "job", "job.js", 1)
	x.object("app", 100, "r00", "r00-twin", "r01", "f-job")
	x.object("app", 200, "r02")
	fn := x.function("Base.run", "base.js", 12)
	impactRecord(x.r, "r00", "base.js", 14, fn, "needs_review")
	impactRecord(x.r, "r01", "base.js", 14, fn, "needs_review")
	base := regAt("base.js", 10)
	base.EndLine, base.EndByte = 40, 499
	x.row(20, "Base", base, "", analysis.ObjectTieNone, "r00", "f-job")
	hook := x.row(30, "hook", regAt("hook.js", 1), "", analysis.ObjectTieAll)
	hook.ObjectID = &x.g.Objects[0].ID
	r := x.save()
	page := renderSharedHTML(t, r)
	said := spoken(page)
	if strings.Contains(said, "Registered function `Base") || strings.Contains(page, `<span class="source">Registered function</span>`) || !strings.Contains(said, "`Base`, at server.js:20. Recorded for 1 route; whether it runs for it is not established.") {
		t.Error("a definition that a line only names is called registered")
	}
	if row := rowOfEntry(t, page, "f-job"); strings.Contains(row, "data-registered=") || strings.Contains(entryText(t, renderText(r), "f-job"), "this entry") {
		t.Error("the record of a function entry says what is registered for it")
	}
	for _, want := range []string{"`app (server.js:100)` · 2 routes · 1 function", "`app (server.js:200)` · 1 route · 0 functions", "Handed to `app (server.js:100)`, the object of this route: 1 function"} {
		if !strings.Contains(said, want) {
			t.Errorf("the page does not say %q", want)
		}
	}
}

// TestRegistrationTwinEntries has a route with two entries, of which a line names one. The other
// one is no further route, on the line's own object or on a second one with the route, and the
// placement of the line is not said of the route.
func TestRegistrationTwinEntries(t *testing.T) {
	x := newRegisteredFixture(1)
	twin := x.r.Entries[0]
	twin.ID = "a-twin" // before r00, so that it stands for the route
	x.r.Entries = append(x.r.Entries, twin)
	x.object("app", 100, "a-twin", "r00")
	x.object("sub", 200, "a-twin")
	fn := x.function("guard", "lib.js", 10)
	impactRecord(x.r, "r00", "lib.js", 12, fn, "needs_review")
	x.row(20, "guard", regAt("lib.js", 10), "app", analysis.ObjectTieAll, "r00").Placement = placed("reader", "before_the_handler", "these_entries")
	x.row(30, "guard", regAt("lib.js", 10), "sub", analysis.ObjectTieAll)
	r := x.save()
	for medium, said := range map[string]string{"page": spoken(renderSharedHTML(t, r)), "text": renderText(r)} {
		if !strings.Contains(said, "Recorded for 1 route") || strings.Contains(said, "a further") {
			t.Errorf("%s: a route with two entries is counted as a further one", medium)
		}
		// A reader sees one route, and the function can run after the handler of its other entry.
		if _, app, on := strings.Cut(said, "`app` · 1 route · 1 function"); !on || strings.Contains(app[:min(len(app), 200)], "Runs before the handler") {
			t.Errorf("%s: a placement for one of the two entries of a route is said of the route: %q", medium, app[:min(len(app), 200)])
		}
	}
}

// TestRegistrationCardUntied is the "No tie" row of the wording table (07.2) on a card: the
// entries of the card are those that reach the function, and the line gives none.
func TestRegistrationCardUntied(t *testing.T) {
	x := newRegisteredFixture(3)
	fn := x.function("loose", "lib.js", 10)
	impactRecord(x.r, "r00", "lib.js", 12, fn, "needs_review")
	impactRecord(x.r, "r01", "lib.js", 12, fn, "needs_review")
	x.row(20, "loose", regAt("lib.js", 10), "", analysis.ObjectTieNone).SiteKind = analysis.RegistrationSiteText
	r := x.save()
	want := "Registered function `loose()`, named in a text at server.js:20."
	if page := renderSharedHTML(t, r); len(r.SharedCode.Cards) != 1 || strings.Count(spoken(page), want) != 1 || !strings.Contains(spoken(page), "All 2 routes that reach this function") {
		t.Errorf("the card does not say %q once", want)
	}
	if text := renderText(r); strings.Count(text, want) != 1 {
		t.Errorf("the text does not say %q once", want)
	}
}

// TestRegistrationCounts holds what each count of the list counts: functions, not lines, and
// a function that one line ties to a route is not among those without a route.
func TestRegistrationCounts(t *testing.T) {
	x := newRegisteredFixture(1)
	x.object("app", 100, "r00")
	x.object("jobs", 200)
	flawed := func(name string, line int) analysis.Location {
		fn := x.function(name, "lib.js", line)
		x.functionEntry("f-"+name, name, "lib.js", line)
		impactRecord(x.r, "f-"+name, "lib.js", line+2, fn, "needs_review")
		return regAt("lib.js", line)
	}
	audit, lone := flawed("audit", 10), flawed("lone", 40)
	x.row(5, "audit", audit, "jobs", analysis.ObjectTieNone)
	x.row(10, "audit", audit, "app", analysis.ObjectTieAll)
	x.row(11, "audit", audit, "app", analysis.ObjectTieAll).ResultHanded = true
	x.row(20, "lone", lone, "jobs", analysis.ObjectTieNone)
	x.row(21, "lone", lone, "jobs", analysis.ObjectTieNone).ResultHanded = true
	x.row(30, "quiet", regAt("lib.js", 70), "jobs", analysis.ObjectTieNone)
	x.row(31, "quiet", regAt("lib.js", 70), "jobs", analysis.ObjectTieNone).ResultHanded = true
	r := x.save()
	page := renderSharedHTML(t, r)
	for medium, said := range map[string]string{"page": spoken(page), "text": renderText(r)} {
		for _, want := range []string{"`app` · 1 route · 1 function", "with a problem inside · 1 function", "only counted: 1."} {
			if !strings.Contains(said, want) {
				t.Errorf("%s: no count %q", medium, want)
			}
		}
	}
	ids := map[string]bool{}
	for _, m := range htmlIDPattern.FindAllStringSubmatch(page, -1) {
		ids[m[1]] = true
	}
	for _, m := range htmlHrefPattern.FindAllStringSubmatch(page, -1) {
		if !ids[m[1]] {
			t.Errorf("a link leads to %s, which is no element", m[1])
		}
	}
}

// TestRouteLinesOfPlacements holds what a route may say of a placement: only a reader's
// record, on an object that the scan followed, says that a function runs there; the answer of
// a model never does, and a row that it puts beside the entries is in no count of a route.
func TestRouteLinesOfPlacements(t *testing.T) {
	const unknown = "whether it runs here is not established."
	x := newRegisteredFixture(1)
	x.object("app", 100, "r00")
	x.row(10, "answered", regAt("lib.js", 1), "app", analysis.ObjectTieNone, "r00").Placement = placed("model", "before_the_handler", "these_entries")
	unread := x.row(20, "unread", regAt("lib.js", 20), "app", analysis.ObjectTieNone, "r00")
	unread.Placement, unread.Limits = placed("reader", "before_the_handler", "these_entries"), []string{"object_unresolved"}
	reader := x.row(30, "matched", regAt("lib.js", 40), "app", analysis.ObjectTieNone, "r00")
	reader.SiteKind, reader.Placement = analysis.RegistrationSiteReader, placed("reader", "before_the_handler", "these_entries")
	// The reader records the order, but not for each entry of the line.
	x.row(60, "unsure", regAt("lib.js", 200), "app", analysis.ObjectTieNone, "r00").Placement = placed("reader", "before_the_handler", "cannot_tell")
	x.row(40, "counted", regAt("lib.js", 60), "app", analysis.ObjectTieAll)
	for n, runs := range []string{"not_for_requests", "answers_unmatched_requests", "is_the_handler"} {
		x.row(50+n, runs, regAt("lib.js", 80+20*n), "app", analysis.ObjectTieAll).Placement = placed("model", runs, "cannot_tell")
	}
	r := x.save()
	for medium, said := range map[string]string{"page": spoken(rowOfEntry(t, renderSharedHTML(t, r), "r00")), "text": entryText(t, renderText(r), "r00")} {
		for _, want := range []string{
			"Recorded for this route: `answered` (lib.js:1), at server.js:10; " + unknown,
			"Recorded for this route: `unread` (lib.js:20), at server.js:20; " + unknown,
			"Recorded for this route: `unsure` (lib.js:200), at server.js:60; " + unknown,
			"Recorded for this route: `matched` (lib.js:40). Runs before the handler (read by the scan).",
			"Handed to `app`, the object of this route: 1 function, " + unknown,
		} {
			if !strings.Contains(said, want) {
				t.Errorf("%s: no line %q", medium, want)
			}
		}
		if strings.Contains(said, "model answer") {
			t.Errorf("%s: a route gives the answer of a model", medium)
		}
	}
}

// TestRepairOrder is the page's part of 07.6: a function that one entry reaches is an item of
// that entry with reach 1, whatever number of routes its line or its object names, and a card
// with ten evidenced routes comes first.
func TestRepairOrder(t *testing.T) {
	for _, tie := range []string{analysis.ObjectTieNone, analysis.ObjectTieAll} {
		x := &registeredFixture{tenRoutes("confirmed_vulnerability", "confirmed_vulnerability"), &analysis.RegisteredFunctions{}}
		x.object("app", 100, routeIDs(0, 10)...)
		var own []string
		if tie == analysis.ObjectTieNone {
			own = routeIDs(0, 10)
		}
		for n, name := range []string{"first", "second"} {
			file := name + ".js"
			fn := x.function(name, file, 10)
			x.functionEntry("f-"+name, name, file, 10)
			impactRecord(x.r, "f-"+name, file, 12, fn, "confirmed_vulnerability")
			x.row(20+10*n, name, regAt(file, 10), "app", tie, own...)
		}
		r := x.save()
		var got []string
		for _, it := range mustHomes(t, r).Repair {
			got = append(got, fmt.Sprintf("%s %d", it.Kind, *it.Impact))
		}
		if strings.Join(got, ", ") != "card 10, route 1, route 1, route 1" {
			t.Errorf("%s: the sequence is %q", tie, got)
		}
		words := "Registered function `first()`, handed to `app` at server.js:20. 10 routes are recorded on `app`; whether it runs for them is not established."
		if tie == analysis.ObjectTieNone {
			words = "Registered function `first()`, handed to `app` at server.js:20. Recorded for 10 routes; whether it runs for them is not established."
		}
		if said := spoken(rowOfEntry(t, renderSharedHTML(t, r), "f-first")); !strings.Contains(said, words) {
			t.Errorf("%s: the record does not say %q", tie, words)
		}
		if results := sarifResultCount(t, r); results != 5 {
			t.Errorf("%s: %d SARIF results, want one for each problem", tie, results)
		}
	}
}

// TestHTMLRegistrationsSize is 07.7: an object with 2,000 entries lists each once with its
// link and folds the rest, no route repeats the list, and the page stays near the size of
// the page without the rows.
func TestHTMLRegistrationsSize(t *testing.T) {
	build := func(rows bool) (*analysis.AnalysisReport, string) {
		x := newRegisteredFixture(2000)
		if rows {
			var ids []string
			for _, e := range x.r.Entries {
				ids = append(ids, e.ID)
			}
			x.object("app", 100, ids...)
			for n := range 10 {
				x.row(10+n, fmt.Sprintf("m%d", n), regAt("lib.js", 1+20*n), "app", analysis.ObjectTieAll)
			}
		}
		r := x.save()
		return r, renderSharedHTML(t, r)
	}
	_, without := build(false)
	r, page := build(true)
	_, roster, _ := strings.Cut(page, `<details class="fact" id="`+objectAnchor(&r.Registered.Objects[0])+`">`)
	roster, _, _ = strings.Cut(roster, "<ul>")
	if n := strings.Count(roster, "data-review-link"); n != 2000 || !strings.Contains(roster, "<summary>Show the other 1990</summary>") {
		t.Errorf("the roster has %d links, or does not fold the rest", n)
	}
	if grown := (len(page) - len(without)) / 2000; grown > 1000 {
		t.Errorf("the page grows by %d bytes for each entry", grown)
	}
}

func sarifResultCount(t *testing.T, r *analysis.AnalysisReport) int {
	t.Helper()
	p, err := PrepareSaved(r)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(SARIFPrepared(p))
	if err != nil {
		t.Fatal(err)
	}
	var log struct {
		Runs []struct{ Results []json.RawMessage }
	}
	if err := json.Unmarshal(raw, &log); err != nil {
		t.Fatal(err)
	}
	return len(log.Runs[0].Results)
}

const registrationsGolden = "testdata/registrations-cards.html"

// TestHTMLRegistrationsGolden holds the shared code part of problemsReport. Rewrite it with
// -update-shared-code-html and read the diff.
func TestHTMLRegistrationsGolden(t *testing.T) {
	page := renderSharedHTML(t, problemsReport().save())
	start, end := strings.Index(page, `<section class="part shared-code"`), strings.Index(page, `<p class="divider" id="entry-findings">`)
	got := page[start:end]
	if *updateSharedCodeHTML {
		if err := os.WriteFile(registrationsGolden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(registrationsGolden)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("the shared code part differs from %s; run go test ./scan/internal/report -run TestHTMLRegistrationsGolden -update-shared-code-html", registrationsGolden)
	}
}

// TestRegistrationNumbersOfPage is 07.5 for the page: on every saved capture of the view
// corpus, also shuffled, the page counts for each definition and object what the corpus holds.
// The Agent reads the same corpus and writes its numbers into the packet
// (agent/internal/codescan/registration_context_test.go).
func TestRegistrationNumbersOfPage(t *testing.T) {
	root := filepath.Join("..", "..", "cli", "testdata", "registrations")
	raw, err := os.ReadFile(filepath.Join(root, "view.json"))
	if err != nil {
		t.Fatal(err)
	}
	var corpus struct {
		Cases []struct {
			Name, Capture string
			Edits         []json.RawMessage
			Definitions   []struct {
				Row struct {
					ID       string
					Own      int `json:"entries_own_lines"`
					OnObject int `json:"entries_on_object"`
				}
				Registers bool
			}
			Objects []struct {
				ID                 string
				Entries, Functions int
			}
		}
	}
	if err := json.Unmarshal(raw, &corpus); err != nil {
		t.Fatal(err)
	}
	own := regexp.MustCompile(`Recorded for (\d+) `)
	onObject := regexp.MustCompile(`(\d+) [^\d;.(]*(?:\([^)]*\) )?(?:is|are) recorded on `)
	head := regexp.MustCompile(`^(?:(\d+) .*· )?(\d+) functions?$`)
	sum := func(pattern *regexp.Regexp, sentence string) (n int) {
		for _, m := range pattern.FindAllStringSubmatch(sentence, -1) {
			v, err := strconv.Atoi(m[1])
			if err != nil {
				t.Fatal(err)
			}
			n += v
		}
		return n
	}
	compared := 0
	for _, c := range corpus.Cases {
		if len(c.Edits) > 0 {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(root, "capture", c.Capture, "findings.json"))
		if err != nil {
			t.Fatal(err)
		}
		for seed := range uint64(3) {
			r, err := analysis.ReadSaved(raw)
			if err != nil {
				t.Fatal(err)
			}
			if seed > 0 {
				rng := rand.New(rand.NewPCG(seed, seed))
				rng.Shuffle(len(r.Entries), func(i, j int) { r.Entries[i], r.Entries[j] = r.Entries[j], r.Entries[i] })
				s := r.SharedCode
				rng.Shuffle(len(s.Registrations), func(i, j int) { s.Registrations[i], s.Registrations[j] = s.Registrations[j], s.Registrations[i] })
				rng.Shuffle(len(s.Objects), func(i, j int) { s.Objects[i], s.Objects[j] = s.Objects[j], s.Objects[i] })
			}
			x := newRegistered(newHomeWords(r, mustHomes(t, r)))
			of := map[string]int{}
			for d := range x.v.Definitions {
				of[x.v.Definitions[d].ID] = d
			}
			for _, d := range c.Definitions {
				n := of[d.Row.ID]
				said := x.facts(n, true).String()
				if sum(own, said) != d.Row.Own || sum(onObject, said) != d.Row.OnObject || x.registers(n) != d.Registers {
					t.Errorf("%s (seed %d), %s: the page says %q, the corpus %+v, registers %v", c.Name, seed, d.Row.ID, said, d.Row, d.Registers)
				}
				compared += d.Row.Own + d.Row.OnObject
			}
			heads := map[string]string{}
			rosters, _ := x.rosters()
			for _, ro := range rosters {
				heads[ro.Anchor] = ro.Head
			}
			for _, o := range c.Objects {
				entries, functions := 0, 0
				if m := head.FindStringSubmatch(heads[reviewAnchor("object", o.ID)]); m != nil {
					entries, _ = strconv.Atoi(m[1])
					functions, _ = strconv.Atoi(m[2])
				}
				if entries != o.Entries || functions != o.Functions {
					t.Errorf("%s (seed %d), %s: the page says %q, the corpus %+v", c.Name, seed, o.ID, heads[reviewAnchor("object", o.ID)], o)
				}
				compared += entries + functions
			}
		}
	}
	if compared == 0 {
		t.Error("no number was compared")
	}
}
