package analysis

import (
	"fmt"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// pageFixture is an included file lib.php that page index.php includes and
// that entry direct opens through a file-mapping dispatch.
func pageFixture() *homeFixture {
	x := newHomeFixture()
	x.r.Entries = []EntryPoint{
		{ID: "page", Kind: "http", Location: Evidence{Span: Span{File: "index.php", StartLine: 1}}},
		{ID: "direct", Kind: "http", Location: Evidence{Span: Span{File: "inc/lib.php", StartLine: 1}}},
	}
	x.r.Registrations = []EntryRegistration{{ID: "reg-page", Origin: Evidence{Span: Span{File: "index.php"}}}, {ID: "reg-direct", Origin: Evidence{Span: Span{File: "inc/lib.php"}}}}
	x.r.Callables = []Callable{
		{ID: "call-page", Definition: Evidence{SHA256: homeDigest, Span: Span{File: "index.php", StartByte: 0, EndByte: 500}}},
		{ID: "call-direct", Definition: Evidence{SHA256: homeDigest, Span: Span{File: "inc/lib.php", StartByte: 0, EndByte: 500}}},
	}
	x.r.DispatchBindings = []DispatchBinding{
		{ID: "d-page", EntryID: "page", RegistrationID: "reg-page", CallableID: "call-page", Mechanism: fileMappingMechanism},
		{ID: "d-direct", EntryID: "direct", RegistrationID: "reg-direct", CallableID: "call-direct", Mechanism: fileMappingMechanism},
	}
	at := op{"inc/lib.php", 4, 100, 140, ""}
	x.add("page", at, "cross-site-scripting-reflected", "confirmed_vulnerability")
	x.add("direct", at, "cross-site-scripting-reflected", "needs_review")
	return x
}

// TestHomeDirectPage: a file that one page includes and that one entry opens
// directly belongs to the page, which shows both sets of records, and the
// direct entry links to it. Two including pages, an ambiguous or a missing
// dispatch keep a card.
func TestHomeDirectPage(t *testing.T) {
	x := pageFixture()
	h := buildHomes(t, x.r)
	checkPartition(t, x.r, h)
	if len(h.Cards) != 0 || len(h.Pages) != 1 || h.Pages[0].Owner != "page" || h.Pages[0].Direct != "direct" {
		t.Fatalf("pages %+v, cards %d", h.Pages, len(h.Cards))
	}
	if len(h.Entries["page"].Problems) != 1 || len(h.Problems[h.Entries["page"].Problems[0]].Records) != 2 {
		t.Fatal("the page does not show both sets of records")
	}
	// The page's item counts its owner once (total 1, impact 1, no
	// other entry behind it) and names the entry that opens the file
	// directly apart, still to verify.
	if it := h.RankOf(scanmeaning.HomeRoute, "page"); it == nil || *it.Total != 1 || *it.Impact != 1 || !slices.Equal(it.Affected, []string{"page"}) ||
		len(it.Others) != 0 || !slices.Equal(it.Direct, []string{"direct"}) {
		t.Fatalf("the page's item: %+v", it)
	}
	// Only a problem at the item's top priority names its direct entry: a
	// Poor practice in the included file beside a vulnerability of the page.
	z := pageFixture()
	z.r.Findings[0].Status, z.r.Findings[0].RecordType = "poor_practice", "finding"
	z.add("page", op{"index.php", 9, 300, 320, ""}, "sql-injection", "confirmed_vulnerability")
	if it := buildHomes(t, z.r).RankOf(scanmeaning.HomeRoute, "page"); it == nil || it.Worst != OutcomeConfirmed || *it.Impact != 1 || it.Direct != nil {
		t.Fatalf("the page's item with a lower problem in the included file: %+v", it)
	}
	if l := h.Entries["direct"].Elsewhere; len(l) != 1 || l[0].Home != (Home{HomePage, "page"}) || h.Entries["direct"].ElsewhereCount != 1 {
		t.Fatalf("direct access is not linked: %+v", l)
	}
	for name, change := range map[string]func(*homeFixture){
		"two including pages": func(x *homeFixture) {
			x.r.Entries = append(x.r.Entries, EntryPoint{ID: "page2", Kind: "http", Location: Evidence{Span: Span{File: "other.php", StartLine: 1}}})
			x.r.DispatchBindings = append(x.r.DispatchBindings, DispatchBinding{ID: "d-page2", EntryID: "page2", Mechanism: fileMappingMechanism})
			x.add("page2", op{"inc/lib.php", 4, 100, 140, ""}, "cross-site-scripting-reflected", "needs_review")
		},
		"missing dispatch": func(x *homeFixture) { x.r.DispatchBindings = x.r.DispatchBindings[:1] },
		"ambiguous": func(x *homeFixture) {
			x.r.Entries[0].Location.Span.File = "inc/lib.php"
			x.r.Registrations[0].Origin.Span.File = "inc/lib.php"
			x.r.Callables[0].Definition.Span.File = "inc/lib.php"
		},
	} {
		y := pageFixture()
		change(y)
		h := buildHomes(t, y.r)
		checkPartition(t, y.r, h)
		if len(h.Pages) != 0 || len(h.Cards) != 1 {
			t.Errorf("%s: pages %d, cards %d", name, len(h.Pages), len(h.Cards))
		}
	}
}

// TestHomeRegistrationOnly: 64 routes that a wrapper registers
// each keep their handler's records at their own entry, also when values
// pass through the wrapper; an operation inside the wrapper that three of
// them reach is a card.
func TestHomeRegistrationOnly(t *testing.T) {
	x := newHomeFixture()
	x.function("fn-wrap", "asyncHandler")
	routes := x.routes("r", 64)
	for i, id := range routes {
		for k := range 2 {
			x.add(id, op{fmt.Sprintf("routes/h%02d.js", i), 3 + k, 10 + 40*k, 30 + 40*k, ""}, "sql-injection", "needs_review", func(u *CandidateUse, _ *Finding) {
				u.Dependencies = []Dependency{{Source: Evidence{Kind: "input_source", Span: Span{File: "lib/wrap.js", StartByte: 0, EndByte: 3}},
					Transfers: []Evidence{{Kind: "return_value", SHA256: homeDigest, Span: Span{File: "lib/wrap.js", StartLine: 2, EndLine: 2, StartByte: 20, EndByte: 30}}}}}
			})
		}
	}
	for _, id := range routes[:3] {
		x.add(id, op{"lib/wrap.js", 5, 60, 80, "fn-wrap"}, "log-injection", "needs_review")
	}
	h := buildHomes(t, x.r)
	checkPartition(t, x.r, h)
	if len(h.Cards) != 1 || len(h.Cards[0].Entries) != 3 || h.Cards[0].FunctionName != "asyncHandler" {
		t.Fatalf("cards: %+v", h.Cards)
	}
	for i := range 128 {
		if h.Of[i].Kind != HomeEntry {
			t.Fatalf("handler record %d moved to %v", i, h.Of[i])
		}
	}
}

// TestHomeServiceMethods: two methods of one service reached by 20 and 10
// routes are two cards; two names of one definition share a card, and a line
// that one route reaches stands on it too; methods of one name in two
// services are two cards.
func TestHomeServiceMethods(t *testing.T) {
	x := newHomeFixture()
	routes := x.routes("r", 20)
	x.function("svc-find", "UserService.find")
	x.function("svc-save", "UserService.save")
	x.function("other-find", "OrderService.find")
	for i, id := range routes {
		x.add(id, op{"svc/user.js", 10, 100, 120, "svc-find"}, "sql-injection", "needs_review")
		if i < 10 {
			x.add(id, op{"svc/user.js", 30, 400, 420, "svc-save"}, "sql-injection", "needs_review")
		}
	}
	// An alias calls the same definition at another line of it.
	x.add("r00", op{"svc/user.js", 12, 140, 160, "svc-find"}, "log-injection", "needs_review")
	x.add("r01", op{"svc/user.js", 12, 140, 160, "svc-find"}, "log-injection", "needs_review")
	lone := x.add("r02", op{"svc/user.js", 14, 180, 190, "svc-find"}, "log-injection", "needs_review")
	x.add("r03", op{"svc/order.js", 10, 100, 120, "other-find"}, "sql-injection", "needs_review")
	x.add("r04", op{"svc/order.js", 10, 100, 120, "other-find"}, "sql-injection", "needs_review")
	h := buildHomes(t, x.r)
	checkPartition(t, x.r, h)
	entries := map[string]int{}
	for _, c := range h.Cards {
		entries[c.FunctionName] = len(c.Entries)
	}
	if len(h.Cards) != 3 || entries["UserService.find"] != 20 || entries["UserService.save"] != 10 || entries["OrderService.find"] != 2 {
		t.Fatalf("cards: %v", entries)
	}
	if find := h.CardOf(CardID("svc-find", "")); len(find.Operations) != 3 || h.Of[lone] != (Home{HomeCard, find.ID}) {
		t.Fatalf("find(): %d operations, lone line at %v", len(find.Operations), h.Of[lone])
	}
}

// TestHomeEntryKinds: a route and a function entry at one operation make a
// card, as two routes or two browser entries do; a closed function entry
// stays on the roster as quiet. The home does not read the entry kind.
func TestHomeEntryKinds(t *testing.T) {
	shape := ""
	for _, kinds := range [][2]string{{"http", "function"}, {"http", "http"}, {"browser", "browser"}, {"http", "browser"}} {
		x := newHomeFixture()
		x.entries(kinds[0], "a")
		x.entries(kinds[1], "b")
		at := op{"lib/q.js", 2, 10, 20, ""}
		x.add("a", at, "sql-injection", "confirmed_vulnerability")
		x.add("b", at, "sql-injection", "protected_for_claim")
		h := buildHomes(t, x.r)
		checkPartition(t, x.r, h)
		got := homeShape(x.r, h)
		if shape != "" && got != shape {
			t.Fatalf("%v changed the homes:\n%s", kinds, got)
		}
		shape = got
		p := &h.Problems[h.Cards[0].Problems[0]]
		if c, ok := p.CallerOf("b"); len(h.Cards) != 1 || !ok || c.Worst != OutcomeProtected {
			t.Fatalf("%v: the closed caller is not on the roster", kinds)
		}
	}
}
