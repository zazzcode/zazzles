package analysis

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// TestHomeExposurePriority checks the home index: an exposure and a
// vulnerability tie on urgency in the order of the cards, of the problems of
// a setting group and at the start, so the next key decides, and both come
// before a poor practice. TestHomeExposureTie holds the other two orders.
func TestHomeExposurePriority(t *testing.T) {
	for _, swap := range []bool{false, true} {
		first, second := "confirmed_vulnerability", "confirmed_data_exposure"
		if swap {
			first, second = second, first
		}
		x := newHomeFixture()
		routes := x.routes("r", 2)
		for _, id := range routes {
			x.add(id, op{"lib/a.js", 1, 10, 20, ""}, "t", "poor_practice")
			x.add(id, op{"lib/b.js", 1, 10, 20, ""}, "t", first)
			x.add(id, op{"lib/c.js", 1, 10, 20, ""}, "t", second)
		}
		x.r.Applications = []Application{{ID: "app1", Root: ".", EntryIDs: routes}}
		for n, status := range []string{"poor_practice", first, second} {
			x.add("r00", op{"config/app.yml", n + 1, 10 * n, 10*n + 9, ""}, "insecure-configuration", status, setting("app1", "check"))
		}
		h := buildHomes(t, x.r)
		tied := []string{h.Cards[0].ID, h.Cards[1].ID}
		if last := h.Cards[2]; last.Worst != OutcomePoorPractice || !slices.IsSorted(tied) {
			t.Errorf("%s first: cards %v, then %s", first, tied, last.Worst.Words())
		}
		var order []int
		for _, p := range h.Settings[0].Problems {
			order = append(order, h.Problems[p].StartLine)
		}
		if f := h.First(); !slices.Equal(order, []int{2, 3, 1}) || f.Kind != scanmeaning.HomeSetting || *f.Impact != 2 {
			t.Errorf("%s first: the settings stand by line %v and the report starts at %+v", first, order, f)
		}
	}
}

// TestHomeExposureTie checks the two orders of the home index that
// TestHomeExposurePriority does not reach: the problems of one operation of a
// card, and two setting groups. A vulnerability and an exposure tie there, so
// the next key decides (the type, the group key) and never the outcome.
func TestHomeExposureTie(t *testing.T) {
	for _, exposedFirst := range []bool{false, true} {
		early, late := "confirmed_vulnerability", "confirmed_data_exposure"
		if exposedFirst {
			early, late = late, early
		}
		x := newHomeFixture()
		x.function("fn", "send")
		at := op{"lib/send.js", 5, 100, 140, "fn"}
		for _, id := range x.routes("r", 2) {
			x.add(id, at, "z-type", late)
			x.add(id, at, "a-type", early)
			x.add(id, at, "b-type", "poor_practice")
		}
		h := buildHomes(t, x.r)
		var types []string
		for _, p := range h.Cards[0].Problems {
			types = append(types, h.Problems[p].Type)
		}
		if !slices.Equal(types, []string{"a-type", "z-type", "b-type"}) || h.Cards[0].Worst != OutcomeConfirmed {
			t.Errorf("%s on the first type: problems %q, card %s", early, types, h.Cards[0].Worst.Words())
		}

		worst := map[string]Outcome{"confirmed_vulnerability": OutcomeConfirmed, "confirmed_data_exposure": OutcomeExposed}
		group := func(key string, o Outcome) scanmeaning.RepairHome {
			return scanmeaning.RepairHome{Kind: scanmeaning.HomeSetting, ID: key, Worst: o, Impact: 3, ImpactKnown: true}
		}
		a, b, poor := group("setting:a", worst[early]), group("setting:b", worst[late]), group("setting:0", OutcomePoorPractice)
		compare := scanmeaning.CompareRepairHomes
		if compare(a, b) >= 0 || compare(b, a) <= 0 || compare(b, poor) >= 0 || compare(poor, a) <= 0 {
			t.Errorf("%s in the first group: the setting groups do not tie on urgency before a poor practice", early)
		}
	}
}

// TestHomeFunctionRoster: notify() is one card with two
// lines and 44 entries behind it: line 18 holds an outbound problem of 43
// routes and an SSRF problem of one function entry, line 40 a logging
// problem of 42 routes; three problems in all. Separate ranges on one line
// and two functions in one file stay distinct; distinct caller sets inside
// one function survive, also when each line has one entry; a function that
// one entry reaches stays local; identical text at another place is another
// operation.
func TestHomeFunctionRoster(t *testing.T) {
	x := newHomeFixture()
	x.function("fn-notify", "notify")
	routes := x.routes("r", 43)
	x.entries("function", "job")
	line18, line40 := op{"lib/notify.js", 18, 400, 460, "fn-notify"}, op{"lib/notify.js", 40, 900, 950, "fn-notify"}
	for i, id := range routes {
		x.add(id, line18, "outbound-request-safety", "needs_review")
		if i < 42 {
			x.add(id, line40, "log-injection", "needs_review")
		}
	}
	x.add("job", line18, "server-side-request-forgery", "confirmed_vulnerability")
	// Two ranges on one line of another function in the same file, each
	// reached by its own two routes.
	x.function("fn-other", "other")
	x.add("r00", op{"lib/notify.js", 60, 1200, 1210, "fn-other"}, "sql-injection", "needs_review")
	x.add("r01", op{"lib/notify.js", 60, 1200, 1210, "fn-other"}, "sql-injection", "needs_review")
	x.add("r02", op{"lib/notify.js", 60, 1220, 1230, "fn-other"}, "sql-injection", "needs_review")
	x.add("r03", op{"lib/notify.js", 60, 1220, 1230, "fn-other"}, "sql-injection", "needs_review")
	// A function whose lines each one entry reaches, a line one entry repeats,
	// and the same text at another place.
	x.function("fn-split", "split")
	x.function("fn-lone", "lone")
	split := []int{
		x.add("r04", op{"lib/split.js", 2, 10, 20, "fn-split"}, "sql-injection", "needs_review"),
		x.add("r05", op{"lib/split.js", 3, 30, 40, "fn-split"}, "sql-injection", "needs_review"),
		x.add("r06", op{"lib/split.js", 4, 50, 60, "fn-split"}, "sql-injection", "needs_review"),
		x.add("r06", op{"lib/split.js", 4, 50, 60, "fn-split"}, "sql-injection", "needs_review"),
	}
	lone := []int{
		x.add("r07", op{"lib/copy.js", 2, 10, 20, ""}, "sql-injection", "needs_review"),
		x.add("r07", op{"lib/copy.js", 9, 90, 95, "fn-lone"}, "sql-injection", "needs_review"),
		x.add("r07", op{"lib/copy.js", 9, 96, 99, "fn-lone"}, "sql-injection", "needs_review"),
	}
	h := buildHomes(t, x.r)
	checkPartition(t, x.r, h)
	notify := h.CardOf(CardID("fn-notify", ""))
	if len(h.Cards) != 3 || notify == nil || len(notify.Operations) != 2 || len(notify.Problems) != 3 || len(notify.Entries) != 44 {
		t.Fatalf("cards %d; notify: %+v", len(h.Cards), notify)
	}
	byType := map[string]*Problem{}
	for _, p := range notify.Problems {
		byType[h.Problems[p].Type] = &h.Problems[p]
	}
	if len(byType["server-side-request-forgery"].Callers) != 1 || len(byType["outbound-request-safety"].Callers) != 43 || len(byType["log-injection"].Callers) != 42 {
		t.Fatal("caller sets inside notify() did not survive")
	}
	if byType["server-side-request-forgery"].Operation != byType["outbound-request-safety"].Operation {
		t.Fatal("two problems at line 18 are not at one operation")
	}
	other := h.CardOf(CardID("fn-other", ""))
	if other == nil || len(other.Operations) != 2 || len(other.Problems) != 2 {
		t.Fatalf("separate ranges on one line: %+v", other)
	}
	if c := h.CardOf(CardID("fn-split", "")); c == nil || len(c.Operations) != 3 || len(c.Problems) != 3 || !slices.Equal(c.Entries, []string{"r04", "r05", "r06"}) {
		t.Fatalf("a function whose lines each one entry reaches: %+v", c)
	}
	for _, i := range split {
		if p := h.Problems[h.ProblemOf[i]]; len(p.Callers) != 1 {
			t.Fatalf("record %d has %d callers of its own", i, len(p.Callers))
		}
	}
	for _, i := range lone {
		if h.Of[i].Kind != HomeEntry {
			t.Fatalf("record %d left its entry: %v", i, h.Of[i])
		}
	}
}

// TestHomeOrigins: reflected and stored XSS at one line are two
// problems on one card; records group by raw status, check and value origin;
// an exposure record is a third problem; entries reached through several
// outcomes or origins count once.
func TestHomeOrigins(t *testing.T) {
	x := newHomeFixture()
	x.function("fn-echo", "dvwaHtmlEcho")
	at := op{"dvwa/includes/dvwaPage.inc.php", 388, 9000, 9040, "fn-echo"}
	routes := x.routes("r", 25)
	for i, id := range routes[:24] {
		file := "vulnerabilities/a.php"
		if i >= 12 {
			file = "vulnerabilities/b.php"
		}
		x.add(id, at, "cross-site-scripting-reflected", "confirmed_vulnerability", source(file))
		if i < 4 {
			x.add(id, at, "cross-site-scripting-stored", "confirmed_vulnerability", source("vulnerabilities/store.php"))
		}
		if i < 9 {
			x.add(id, at, "cross-site-scripting-reflected", "poor_practice", source(file))
		}
	}
	x.add(routes[24], at, "sensitive-data-exposure", "needs_review")
	x.add(routes[23], at, "sensitive-data-exposure", "needs_review")
	h := buildHomes(t, x.r)
	checkPartition(t, x.r, h)
	if len(h.Cards) != 1 || len(h.Cards[0].Problems) != 3 || len(h.Cards[0].Entries) != 25 || len(h.Cards[0].Operations) != 1 {
		t.Fatalf("cards: %+v", h.Cards)
	}
	byType := map[string]*Problem{}
	for _, p := range h.Cards[0].Problems {
		byType[h.Problems[p].Type] = &h.Problems[p]
	}
	reflected, stored := byType["cross-site-scripting-reflected"], byType["cross-site-scripting-stored"]
	if len(reflected.Groups) != 3 || len(reflected.Callers) != 24 || len(stored.Groups) != 1 || len(stored.Callers) != 4 {
		t.Fatalf("reflected: %d groups %d callers; stored: %d groups %d callers", len(reflected.Groups), len(reflected.Callers), len(stored.Groups), len(stored.Callers))
	}
	if g := reflected.Groups[2]; g.Status != "poor_practice" || len(g.Records) != 9 {
		t.Fatalf("Poor practice records are not their own group: %+v", g)
	}
	if h.Cards[0].Counts != (OutcomeCounts{Vulnerable: 2, Review: 1}) {
		t.Fatalf("counts: %+v", h.Cards[0].Counts)
	}
}

// TestRule5Cards checks the writer: the entries of a card are those that tracing finds.
// No registration row gives a function an entry, whatever ties it or places it: with the rows
// a report has the same places and cards as without them, and a function that one entry
// reaches keeps its problem at that entry.
func TestRule5Cards(t *testing.T) {
	def, root := at("auth.js", 0, 400), "."
	ten := op{file: "auth.js", line: 10, start: 100, end: 110}
	helper := op{file: "session.js", line: 1, start: 10, end: 18, fn: "fn-helper"}
	// build has a function that two of nine routes reach at line 10 and a third at line 20, or
	// with alone only its own function entry, which also reaches a helper that it calls.
	build := func(alone bool, register func(x *viewFixture, routes []string, object string)) *viewFixture {
		x := newViewFixture()
		routes := x.routes("r", 9)
		ten.fn = x.functionAt(def, "requireRole")
		x.functionEntry("f-role", def)
		x.function("fn-helper", "readSession")
		if alone {
			x.add("f-role", ten, "sql_injection", "needs_review")
			x.add("f-role", helper, "sql_injection", "needs_review")
		} else {
			x.add(routes[0], ten, "sql_injection", "needs_review")
			x.add(routes[1], ten, "sql_injection", "needs_review")
			x.add(routes[2], op{file: "auth.js", line: 20, start: 200, end: 210, fn: ten.fn}, "sql_injection", "confirmed_vulnerability")
		}
		if register != nil {
			register(x, routes, x.object("app", 500, routes...))
		}
		return x
	}
	plain := SharedCode(build(false, nil).r)
	if len(plain.Cards) != 1 || plain.Cards[0].FunctionID != ten.fn || len(plain.Cards[0].PlaceIDs) != 2 || len(plain.Places) != 2 {
		t.Fatalf("a function that three routes reach: cards %+v", plain.Cards)
	}
	row := func(tie string, own int, p *RegistrationPlacement) func(*viewFixture, []string, string) {
		return func(x *viewFixture, routes []string, object string) { x.row(10, def, object, tie, routes[:own], p) }
	}
	for name, register := range map[string]func(*viewFixture, []string, string){
		"its own lines":              row(ObjectTieNone, 9, nil),
		"its object":                 row(ObjectTieAll, 0, nil),
		"a reader's placement":       row(ObjectTieNone, 9, &RegistrationPlacement{Source: PlacementSourceReader, Runs: PlacementRunsBefore, Reach: "these_entries"}),
		"a model answer":             row(ObjectTieAll, 0, model(PlacementRunsBefore, "these_entries", nil)),
		"a model answer for a group": row(ObjectTieNone, 0, model(PlacementRunsAfter, PlacementReachGroup, &PlacementGroup{By: "folder", Path: &root, Kind: "http"})),
		"the result of a call": func(x *viewFixture, routes []string, object string) {
			x.callback(at("auth.js", 90, 300), ten.fn, true)
			x.row(10, def, object, ObjectTieAll, routes, nil)
			x.r.SharedCode.Registrations[0].ResultHanded = true
		},
	} {
		if s := SharedCode(build(false, register).r); !reflect.DeepEqual(s.Cards, plain.Cards) || !reflect.DeepEqual(s.Places, plain.Places) {
			t.Errorf("%s changes the cards: %+v, without the row %+v", name, s.Cards, plain.Cards)
		}
		x := build(true, register)
		if s := SharedCode(x.r); len(s.Cards) != 0 || len(s.Places) != 0 {
			t.Errorf("%s gives a function an entry: cards %+v", name, s.Cards)
		}
		h := buildHomes(t, x.r)
		checkPartition(t, x.r, h)
		for i := range h.Of {
			if h.Of[i] != (Home{HomeEntry, "f-role"}) {
				t.Errorf("%s: record %d is at %v, want its own entry", name, i, h.Of[i])
			}
		}
	}
}

// TestRule5OneCardPerFunction checks the writer: a card is a function. Two or more
// distinct entries behind the function, joined over its operations, put every problem
// inside it on its one card, each with its own entries and its own key; with fewer, every
// problem stays at its entry.
func TestRule5OneCardPerFunction(t *testing.T) {
	line := func(file string, n int, fn string) op {
		return op{file: file, line: n, start: n * 10, end: n*10 + 8, fn: fn}
	}
	// on asserts that the records are on the card of the function, and returns it.
	on := func(t *testing.T, r *AnalysisReport, h *Homes, fn string, records ...int) *Card {
		t.Helper()
		checkPartition(t, r, h)
		c := h.CardOf(CardID(fn, ""))
		if c == nil {
			t.Fatalf("no card of %s; cards %+v", fn, h.Cards)
		}
		for _, i := range records {
			if h.Of[i] != (Home{HomeCard, c.ID}) {
				t.Errorf("record %d is at %v, want the card of %s", i, h.Of[i], fn)
			}
		}
		return c
	}
	saved := func(t *testing.T, r *AnalysisReport, fn string) SharedCard {
		t.Helper()
		s := SharedCode(r)
		n := slices.IndexFunc(s.Cards, func(c SharedCard) bool { return c.FunctionID == fn })
		if n < 0 {
			t.Fatalf("no saved card of %s: %+v", fn, s.Cards)
		}
		return s.Cards[n]
	}

	t.Run("two problems reached by different entries", func(t *testing.T) {
		x := newHomeFixture()
		routes := x.routes("r", 5)
		x.function("fn", "requireRole")
		sql := x.add(routes[0], line("auth.js", 10, "fn"), "sql-injection", "confirmed_vulnerability")
		var xss []int
		for _, id := range routes[1:4] {
			xss = append(xss, x.add(id, line("auth.js", 20, "fn"), "cross-site-scripting-reflected", "needs_review"))
		}
		both := x.add(routes[4], line("auth.js", 20, "fn"), "cross-site-scripting-reflected", "needs_review")
		h := buildHomes(t, x.r)
		c := on(t, x.r, h, "fn", append(xss, sql, both)...)
		if !slices.Equal(c.Entries, routes) || len(c.Problems) != 2 || len(c.Operations) != 2 {
			t.Fatalf("card %+v", c)
		}
		for i, want := range map[int]int{sql: 1, both: 4} {
			if p := h.Problems[h.ProblemOf[i]]; len(p.Callers) != want {
				t.Errorf("the problem of record %d has %d entries of its own, want %d", i, len(p.Callers), want)
			}
		}
		if s := saved(t, x.r, "fn"); len(s.PlaceIDs) != 2 {
			t.Errorf("saved places %v", s.PlaceIDs)
		}
		// The problem that one entry reaches keeps the key it had at that entry; the shared one
		// has the key of a shared place.
		if got, want := h.Problems[h.ProblemOf[sql]].Key, ProblemKey("auth.js", 100, 108, "sql-injection", routes[0]); got != want {
			t.Errorf("key %s, want the key at the entry %s", got, want)
		}
		if got, want := h.Problems[h.ProblemOf[both]].Key, ProblemKey("auth.js", 200, 208, "cross-site-scripting-reflected", nil); got != want {
			t.Errorf("key %s, want %s", got, want)
		}
	})
	t.Run("a function that one entry reaches", func(t *testing.T) {
		x := newHomeFixture()
		routes := x.routes("r", 2)
		x.function("fn", "requireRole")
		x.function("fn-2", "audit")
		a := x.add(routes[0], line("auth.js", 10, "fn"), "sql-injection", "needs_review")
		b := x.add(routes[0], line("auth.js", 20, "fn"), "log-injection", "needs_review")
		c := x.add(routes[1], line("auth.js", 40, "fn-2"), "log-injection", "needs_review")
		h := buildHomes(t, x.r)
		checkPartition(t, x.r, h)
		if len(h.Cards) != 0 || h.Of[a].Kind != HomeEntry || h.Of[b].Kind != HomeEntry || h.Of[c].Kind != HomeEntry {
			t.Fatalf("cards %+v", h.Cards)
		}
		if s := SharedCode(x.r); len(s.Cards) != 0 || len(s.Places) != 0 {
			t.Fatalf("saved %+v", s)
		}
	})
	t.Run("an anonymous function", func(t *testing.T) {
		// A function without a name that another returns has a row of its own: one card.
		x := newHomeFixture()
		routes := x.routes("r", 2)
		x.function("fn-returned", "function returned by guard")
		a := x.add(routes[0], line("guard.js", 10, "fn-returned"), "sql-injection", "needs_review")
		b := x.add(routes[1], line("guard.js", 20, "fn-returned"), "log-injection", "needs_review")
		on(t, x.r, buildHomes(t, x.r), "fn-returned", a, b)
	})
	t.Run("an operation without a recorded function stands alone", func(t *testing.T) {
		x := newHomeFixture()
		routes := x.routes("r", 2)
		shared := line("boot.js", 10, "")
		a, b := x.add(routes[0], shared, "sql-injection", "needs_review"), x.add(routes[1], shared, "sql-injection", "needs_review")
		lone := x.add(routes[0], line("boot.js", 20, ""), "log-injection", "needs_review")
		h := buildHomes(t, x.r)
		checkPartition(t, x.r, h)
		if len(h.Cards) != 1 || h.Cards[0].FunctionID != "" || h.Of[a].Kind != HomeCard || h.Of[b] != h.Of[a] || h.Of[lone].Kind != HomeEntry {
			t.Fatalf("cards %+v, lone at %v", h.Cards, h.Of[lone])
		}
	})
	t.Run("a function of an included page", func(t *testing.T) {
		// The two entries of an included page: what both reach is on the page, what one
		// reaches at that entry, as for an operation outside any function. With a third entry
		// behind the function no page owns it: everything inside is on its card.
		build := func(third bool) (*homeFixture, int, int) {
			x := pageFixture()
			for i := range x.r.Uses {
				x.r.Uses[i].FunctionID = "fn-inc"
			}
			x.r.Functions = append(x.r.Functions, EnclosingFunction{ID: "fn-inc", Name: "render", SHA256: homeDigest,
				Span: Span{File: "inc/lib.php", StartLine: 1, EndLine: 90, StartByte: 50, EndByte: 490}})
			lone := x.add("page", op{"inc/lib.php", 20, 400, 420, "fn-inc"}, "sql-injection", "needs_review")
			if third {
				x.routes("r", 1)
				x.add("r00", op{"inc/lib.php", 30, 440, 460, "fn-inc"}, "sql-injection", "needs_review")
			}
			return x, 0, lone
		}
		x, both, lone := build(false)
		h := buildHomes(t, x.r)
		checkPartition(t, x.r, h)
		if len(h.Cards) != 0 || h.Of[both] != (Home{HomePage, "page"}) || h.Of[lone] != (Home{HomeEntry, "page"}) {
			t.Errorf("two entries: cards %d, both at %v, lone at %v", len(h.Cards), h.Of[both], h.Of[lone])
		}
		x, both, lone = build(true)
		h = buildHomes(t, x.r)
		on(t, x.r, h, "fn-inc", both, lone)
		if len(h.Pages) != 0 {
			t.Errorf("three entries: pages %+v", h.Pages)
		}
		// The function's own function entry is no caller of it, so the function is still reached
		// by the page's two. An operation that it reaches with one of them, or with both, belongs
		// to no page: the function has its card.
		for name, reached := range map[string][]string{"with both": {"page", "direct", "own"}, "with the page": {"page", "own"}} {
			x, both, lone := build(false)
			f := x.r.Functions[len(x.r.Functions)-1]
			x.r.Entries = append(x.r.Entries, EntryPoint{ID: "own", Kind: "function", Location: Evidence{Span: f.Span, SHA256: f.SHA256}})
			records := []int{both, lone}
			for _, entry := range reached {
				records = append(records, x.add(entry, op{"inc/lib.php", 30, 440, 460, "fn-inc"}, "sql-injection", "needs_review"))
			}
			h := buildHomes(t, x.r)
			on(t, x.r, h, "fn-inc", records...)
			if len(h.Pages) != 0 {
				t.Errorf("its own entry %s: pages %+v", name, h.Pages)
			}
		}
	})
	t.Run("an operation read in two file versions", func(t *testing.T) {
		// A saved report cannot hold this: both readers refuse two digests of one file. The
		// writer leaves the operation off every card, also off the card of its function.
		x := newHomeFixture()
		routes := x.routes("r", 2)
		x.function("fn", "requireRole")
		for _, id := range routes {
			x.add(id, line("auth.js", 10, "fn"), "sql-injection", "needs_review")
			x.add(id, line("auth.js", 20, "fn"), "log-injection", "needs_review")
		}
		x.r.Uses[len(x.r.Uses)-1].Sink.SHA256 = strings.Repeat("b", 64)
		s := SharedCode(x.r)
		if want := []string{SharedPlaceID(SharedRoleOperation, x.r.Uses[0].Sink.Span, homeDigest)}; len(s.Cards) != 1 || !slices.Equal(s.Cards[0].PlaceIDs, want) {
			t.Fatalf("cards %+v, want one of fn with the operation of line 10 only", s.Cards)
		}
	})
}

// TestRule5FunctionBlock checks which function's card holds the operations of
// a function without a name, and which entries count behind it.
func TestRule5FunctionBlock(t *testing.T) {
	outer, inner, deep := at("auth.js", 0, 900), at("auth.js", 200, 700), at("auth.js", 300, 500)
	// build has a function auth with a callback in it and a callback in that one, an
	// operation in each, and the reach of two routes to all three.
	build := func(edit func(x *viewFixture, fns [3]string)) (*viewFixture, [3]string, *SharedCodeReport) {
		x := newViewFixture()
		x.routes("r", 2)
		var fns [3]string
		fns[0] = x.functionAt(outer, "auth")
		fns[1] = x.callback(inner, fns[0], false)
		fns[2] = x.callback(deep, fns[1], false)
		for n, line := range []int{5, 25, 35} {
			for _, id := range []string{"r00", "r01"} {
				x.add(id, op{file: "auth.js", line: line, start: line * 10, end: line*10 + 8, fn: fns[n]}, "sql-injection", "needs_review")
			}
		}
		if edit != nil {
			edit(x, fns)
		}
		return x, fns, SharedCode(x.r)
	}
	handler := func(entry string, callable Location) func(*viewFixture, [3]string) {
		return func(x *viewFixture, _ [3]string) {
			x.r.Callables = append(x.r.Callables, Callable{ID: "callable", Definition: Evidence{Span: callable.Span, SHA256: homeDigest}})
			x.r.DispatchBindings = append(x.r.DispatchBindings, DispatchBinding{ID: "dispatch", EntryID: entry, CallableID: "callable"})
		}
	}
	register := func(def Location, tie string, own []string, p *RegistrationPlacement) func(*viewFixture, [3]string) {
		return func(x *viewFixture, _ [3]string) {
			object := ""
			if tie != ObjectTieNone || p != nil {
				object = x.object("app", 500, "r00", "r01")
			}
			x.row(10, def, object, tie, own, p)
		}
	}
	body := at("auth.js", 210, 700)
	for _, tc := range []struct {
		name  string
		edit  func(*viewFixture, [3]string)
		roots [3]int // the function whose card holds the operation of each function
	}{
		{"callbacks", nil, [3]int{0, 0, 0}},
		{"(a) the handler of a route, its body saved", handler("r00", body), [3]int{0, 1, 1}},
		{"(a) the callable of a function entry only", func(x *viewFixture, fns [3]string) {
			x.functionEntry("f-inner", inner)
			handler("f-inner", inner)(x, fns)
		}, [3]int{0, 0, 0}},
		{"(a) a callable that only ends where the callback ends", handler("r00", at("auth.js", 100, 500)), [3]int{0, 0, 0}},
		{"(b) the lines of a route name it", register(inner, ObjectTieNone, []string{"r00"}, nil), [3]int{0, 1, 1}},
		{"(b) the object ties it", register(inner, ObjectTieAll, nil, nil), [3]int{0, 1, 1}},
		{"(b) a model answer before the handler", register(inner, ObjectTieNone, nil, model(PlacementRunsBefore, "cannot_tell", nil)), [3]int{0, 1, 1}},
		{"(b) a model answer that settles nothing", register(inner, ObjectTieNone, nil, model(PlacementRunsInsideHandlers, "cannot_tell", nil)), [3]int{0, 0, 0}},
		{"(b) a row without a tie, as one of a driver's callback", register(inner, ObjectTieNone, nil, nil), [3]int{0, 0, 0}},
		{"(b) a tie of the innermost one", register(deep, ObjectTieAll, nil, nil), [3]int{0, 0, 2}},
		{"(c) returned", func(x *viewFixture, _ [3]string) { x.r.Functions[1].Returned = true }, [3]int{0, 1, 1}},
		{"(d) no function around it", func(x *viewFixture, _ [3]string) { x.r.Functions[1].ParentID = "" }, [3]int{0, 1, 1}},
	} {
		x, fns, s := build(tc.edit)
		x.r.SharedCode = s
		h := buildHomes(t, x.r)
		checkPartition(t, x.r, h)
		for n := range fns {
			if got, want := h.Of[2*n], (Home{HomeCard, CardID(fns[tc.roots[n]], "")}); got != want {
				t.Errorf("%s: function %d is on another card than function %d's", tc.name, n, tc.roots[n])
			}
		}
	}

	// own is the function auth with an operation in its callback, reached as function
	// entries by the function itself and by the callback, and by callers, each at a line of
	// its own.
	own := func(both bool, callers ...string) *SharedCodeReport {
		x := newViewFixture()
		auth := x.functionAt(outer, "auth")
		callback := x.callback(inner, auth, false)
		x.functionEntry("f-auth", outer)
		x.functionEntry("f-callback", inner)
		x.add("f-auth", op{file: "auth.js", line: 5, start: 50, end: 58, fn: auth}, "sql-injection", "needs_review")
		x.add("f-callback", op{file: "auth.js", line: 25, start: 250, end: 258, fn: callback}, "sql-injection", "needs_review")
		if both {
			x.add("f-auth", op{file: "auth.js", line: 25, start: 250, end: 258, fn: callback}, "sql-injection", "needs_review")
		}
		x.entries("http", callers...)
		for n, id := range callers {
			x.add(id, op{file: "auth.js", line: 10 + n, start: 100 + 10*n, end: 108 + 10*n, fn: auth}, "sql-injection", "needs_review")
		}
		return SharedCode(x.r)
	}
	if s := own(false); len(s.Cards) != 0 {
		t.Errorf("the function and its callback are its only entries: cards %+v", s.Cards)
	}
	if s := own(false, "r00"); len(s.Cards) != 0 {
		t.Errorf("one route reaches the function, beside its own entries: cards %+v", s.Cards)
	}
	if s := own(false, "r00", "r01"); len(s.Cards) != 1 || len(s.Cards[0].PlaceIDs) != 4 {
		t.Errorf("two routes reach the function: cards %+v", s.Cards)
	}
	// One operation that both reach is one problem with two entries: it needs a card.
	if s := own(true); len(s.Cards) != 1 || len(s.Cards[0].PlaceIDs) != 2 {
		t.Errorf("an operation that both entries of the function reach: cards %+v", s.Cards)
	}
}
