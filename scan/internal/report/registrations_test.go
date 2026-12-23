package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"regexp"
	"slices"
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
	bus := x.object("bus", 100, "r00", "r01", "f-listen", "f-guard")
	bus.PackageValues = analysis.PackageValues{Total: 2, Lines: []analysis.Location{regAt("server.js", 7), regAt("server.js", 8)}}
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
	x.row(10, "own", flawed("own", 100), "", analysis.ObjectTieNone, "r00", "r01", "q1")
	x.row(20, "guard", flawed("guard", 120), "bus", analysis.ObjectTieNotFunctions)
	x.row(30, "all", flawed("all", 140), "app", analysis.ObjectTieAll)
	x.row(40, "loose", flawed("loose", 160), "", analysis.ObjectTieNone)
	x.row(41, "adrift", flawed("adrift", 180), "alone", analysis.ObjectTieNone)
	x.row(50, "read", flawed("read", 200), "part", analysis.ObjectTieNone, "r09").Placement = placed("reader", "before_the_handler", "these_entries")
	x.row(60, "branch", flawed("branch", 220), "app", analysis.ObjectTieAll).Limits = []string{"conditional", "files_unread", "object_unresolved"}
	many := x.row(70, "many", flawed("many", 240), "cut", analysis.ObjectTieNone, "r08")
	many.Limits, many.LinesLeftOut = []string{"entries_left_out", "lines_left_out"}, 2
	x.row(80, "clean", regAt("clean.js", 1), "app", analysis.ObjectTieAll)
	x.row(81, "limiter", regAt("clean.js", 20), "app", analysis.ObjectTieNone, "r02").ResultHanded = true
	x.row(90, "never", regAt("clean.js", 40), "", analysis.ObjectTieNone)
	x.g.UntiedWithoutObject, x.g.UntiedLeftOut = 7, 1
	return x
}

var wordingStates = []string{
	// The table, each state at the problem's own entry.
	"Registered function `own()`, handed over at server.js:10. In the registration of 3 recorded entries (2 routes, 1 GraphQL operation); whether it runs for them is not established. Routes: not established.",
	"Registered function `guard()`, handed over at server.js:20. Handed to `bus`. 3 recorded entries are registered on `bus`, 2 of them not function entries; whether it runs for them is not established.",
	"Registered function `all()`, handed over at server.js:30. Handed to `app`. 6 recorded routes are registered on `app`, and 2 on objects handed to `app`; whether it runs for them is not established.",
	"Registered function `loose()`, handed over at server.js:40. Routes: not established.",
	"Registered function `adrift()`, handed to `alone` at server.js:41. Routes: not established.",
	"Registered function `read()`, handed to `part` at server.js:50. In the registration of 1 recorded route. Runs before the handler (read from the registration order). Only selected entries were scanned: 4 entries on `part` outside the selection are not shown.",
	"and 2 on objects handed to `app`; whether it runs for them is not established. Handed over inside a branch or loop: it may not be registered on every run. The object could not be followed to one binding: entries on other names of it are not counted. A file of tests was not read: a part of this registration may be missing.",
	"2 more lines that hand it over were not saved. The roster of `cut` was cut: 5 more entries were not saved.",
	// The rosters.
	"Registered on `app`, 6 recorded routes; whether it runs for them is not established. What it checks is not established.",
	"the result of `limiter` (clean.js:20), handed over at server.js:81. In the registration of 1 recorded route.",
	"2 registered functions share no line or object with a recorded entry. Their routes: not established",
	"1 function handed to it is tied to no recorded entry. Its routes: not established",
	"2 values from packages are handed to `bus`",
	"At server.js:7 and server.js:8.",
	"3 values handed to `bus` name no definition of the project.",
	"Handed to `app` at server.js:9.",
	// The scan.
	"7 more lines hand a function of the project to code that no recorded entry shares; they were counted, not saved.",
	"1 more untied row was not saved in this scan.",
	// The count on a route, with the limits of the rows that it counts, and the result of a call.
	"Handed to `app`, the object of this route: 3 functions, whether they run here is not established. Handed over inside a branch or loop: it may not be registered on every run.",
	"Registered for this route: the result of `limiter` (clean.js:20), handed over at server.js:81; whether it runs here is not established. What it checks is not established.",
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
	folder := "routes"
	for _, tc := range []struct {
		p    *analysis.RegistrationPlacement
		want string
	}{
		{placed("model", "before_the_handler", "these_entries"), "Runs before the handler (model answer) · 4 recorded routes on `app`."},
		{placed("model", "after_the_handler", "these_entries"), "Runs after the handler (model answer) · 4 recorded routes on `app`."},
		{&analysis.RegistrationPlacement{Source: "model", Runs: "before_the_handler", Reach: "group", Group: &analysis.PlacementGroup{By: "folder", Path: &folder, Kind: "http"}}, "Runs before the handler (model answer) · 5 recorded routes in `routes` (count from the model)."},
		{&analysis.RegistrationPlacement{Source: "model", Runs: "before_the_handler", Reach: "group", Group: &analysis.PlacementGroup{By: "object", Kind: "http"}}, "Runs before the handler (model answer) · 4 recorded routes in `app` (count from the model)."},
		{placed("model", "before_the_handler", "cannot_tell"), "Runs before the handler (model answer). Which entries: not established."},
		{placed("model", "called_inside_handlers", "cannot_tell"), "Called inside the handlers (model answer): it runs as the handlers' own code, not around them."},
		{placed("model", "answers_unmatched_requests", "cannot_tell"), "Answers only requests that no recorded entry handles (model answer)."},
		{placed("model", "is_the_handler", "cannot_tell"), "The handler of its own entry (model answer)."},
		{placed("model", "not_for_requests", "cannot_tell"), "Not run for requests (model answer)."},
		{placed("model", "cannot_tell", "cannot_tell"), "The model could not tell."},
	} {
		x := newRegisteredFixture(5)
		x.object("app", 100, routeIDs(0, 4)...)
		fn := x.function("audit", "guard.js", 10)
		x.functionEntry("f-audit", "audit", "guard.js", 10)
		impactRecord(x.r, "f-audit", "guard.js", 12, fn, "needs_review")
		x.row(20, "audit", regAt("guard.js", 10), "app", analysis.ObjectTieAll).Placement = tc.p
		r := x.save()
		page := renderSharedHTML(t, r)
		if n := strings.Count(spoken(page), tc.want); n != 2 {
			t.Errorf("%s, %s: the page says %q %d times, want with the problem and on the roster", tc.p.Runs, tc.p.Reach, tc.want, n)
		}
		if text := renderText(r); strings.Count(text, tc.want) != 2 {
			t.Errorf("%s, %s: the text does not say %q twice", tc.p.Runs, tc.p.Reach, tc.want)
		}
		if row := spoken(rowOfEntry(t, page, "r00")); strings.Contains(row, "audit") || strings.Contains(row, "model answer") {
			t.Errorf("%s, %s: a route names the function: %s", tc.p.Runs, tc.p.Reach, row)
		}
		if len(r.SharedCode.Cards) != 0 {
			t.Errorf("%s, %s: a placement gives a card", tc.p.Runs, tc.p.Reach)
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
		"Registered function `requireToken()`, handed to `router` at server.js:20. In the registration of 4 recorded routes. Whether and when it runs is not established.",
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
	if !strings.Contains(spoken(marked), "Registered for this route: `AccessGuard` (access.js:1), handed over at server.js:40; whether it runs here is not established. What it checks is not established.") || strings.Contains(marked, `data-registered="problem"`) {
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

// TestRegistrationNeighbors is 07.4: the list "Similar routes without it" of a card is a fact
// about lines, and stands only where the lines alone answer it.
func TestRegistrationNeighbors(t *testing.T) {
	build := func(change func(*registeredFixture, *analysis.Registration)) (*analysis.AnalysisReport, string) {
		x := newRegisteredFixture(20)
		x.functionEntry("f-job", "job", "job.js", 1)
		x.object("router", 100, append(routeIDs(0, 18), "f-job")...)
		fn := x.function("requireToken", "auth.js", 10)
		for _, id := range routeIDs(0, 3) {
			impactRecord(x.r, id, "auth.js", 12, fn, "needs_review")
		}
		g := x.row(20, "requireToken", regAt("auth.js", 10), "router", analysis.ObjectTieNone, routeIDs(0, 3)...)
		if change != nil {
			change(x, g)
		}
		r := x.save()
		return r, renderSharedHTML(t, r)
	}
	r, page := build(nil)
	said := spoken(page)
	if !strings.Contains(said, "Similar routes without it: 15 other routes on `router`, a fact") || !strings.Contains(said, "GET /r12 and 5 more on the roster of `router`") {
		t.Error("the card does not list the other routes of the object")
	}
	if text := renderText(r); !strings.Contains(text, "similar: Similar routes without it: 15 other routes on `router`, a fact: GET /r03,") {
		t.Error("the text does not list the other routes of the object")
	}
	if row := rowOfEntry(t, page, "r03"); strings.Contains(row, "requireToken") || strings.Contains(row, "data-registered=") {
		t.Error("a route without the function says something about it")
	}
	for name, change := range map[string]func(*registeredFixture, *analysis.Registration){
		"tied by the object": func(_ *registeredFixture, g *analysis.Registration) { g.ObjectTie = analysis.ObjectTieAll },
		"only by the object": func(_ *registeredFixture, g *analysis.Registration) {
			g.ObjectTie, g.EntryIDs = analysis.ObjectTieAll, nil
		},
		"untied":                   func(_ *registeredFixture, g *analysis.Registration) { g.EntryIDs = nil },
		"conditional":              func(_ *registeredFixture, g *analysis.Registration) { g.Limits = []string{"conditional"} },
		"object not followed":      func(_ *registeredFixture, g *analysis.Registration) { g.Limits = []string{"object_unresolved"} },
		"lines left out":           func(_ *registeredFixture, g *analysis.Registration) { g.LinesLeftOut = 1 },
		"cut roster":               func(x *registeredFixture, _ *analysis.Registration) { x.g.Objects[0].EntriesLeftOut = 1 },
		"entries not selected":     func(x *registeredFixture, _ *analysis.Registration) { x.g.Objects[0].EntriesOutsideSelection = 1 },
		"every route on the lines": func(_ *registeredFixture, g *analysis.Registration) { g.EntryIDs = routeIDs(0, 18) },
	} {
		if r, page := build(change); strings.Contains(page, "Similar routes") || strings.Contains(renderText(r), "Similar routes") {
			t.Errorf("%s: the card has a list of similar routes", name)
		}
	}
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
			if id == "r01" && !strings.Contains(said, "Registered for this route: `flagged` (lib.js:40), handed over at server.js:30; whether it runs here is not established. Handed over inside a branch or loop: it may not be registered on every run.") {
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

// TestRegistrationCardUntied is the "No tie" row of the wording table (07.2) on a card: the
// entries of the card are those that reach the function, and the line gives none.
func TestRegistrationCardUntied(t *testing.T) {
	x := newRegisteredFixture(3)
	fn := x.function("loose", "lib.js", 10)
	impactRecord(x.r, "r00", "lib.js", 12, fn, "needs_review")
	impactRecord(x.r, "r01", "lib.js", 12, fn, "needs_review")
	x.row(20, "loose", regAt("lib.js", 10), "", analysis.ObjectTieNone)
	r := x.save()
	want := "Registered function `loose()`, handed over at server.js:20. No recorded entry shares its line or object. Routes: not established. Whether and when it runs is not established."
	if page := renderSharedHTML(t, r); len(r.SharedCode.Cards) != 1 || strings.Count(spoken(page), want) != 1 || !strings.Contains(spoken(page), "All 2 routes that reach this function") {
		t.Errorf("the card does not say %q once", want)
	}
	if text := renderText(r); strings.Count(text, want) != 1 {
		t.Errorf("the text does not say %q once", want)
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
	x.row(40, "counted", regAt("lib.js", 60), "app", analysis.ObjectTieAll)
	for n, runs := range []string{"not_for_requests", "answers_unmatched_requests", "is_the_handler"} {
		x.row(50+n, runs, regAt("lib.js", 80+20*n), "app", analysis.ObjectTieAll).Placement = placed("model", runs, "cannot_tell")
	}
	r := x.save()
	for medium, said := range map[string]string{"page": spoken(rowOfEntry(t, renderSharedHTML(t, r), "r00")), "text": entryText(t, renderText(r), "r00")} {
		for _, want := range []string{
			"Registered for this route: `answered` (lib.js:1), handed over at server.js:10; " + unknown,
			"Registered for this route: `unread` (lib.js:20), handed over at server.js:20; " + unknown,
			"Registered for this route: `matched` (lib.js:40). Runs before the handler (read from the registration order).",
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
		words := "Registered function `first()`, handed over at server.js:20 to `app`, which holds 10 recorded routes; whether it runs for them is not established."
		if tie == analysis.ObjectTieNone {
			words = "Registered function `first()`, handed to `app` at server.js:20. In the registration of 10 recorded routes; whether it runs for them is not established. Routes: not established."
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
	roster, _, _ = strings.Cut(roster, "Functions handed to it")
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
