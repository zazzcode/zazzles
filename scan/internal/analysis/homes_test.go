package analysis

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// homeFixture builds reports for the home rule: entries, functions, and
// records at operations, each a use and its finding in the same order.
type homeFixture struct{ r *AnalysisReport }

func newHomeFixture() *homeFixture {
	return &homeFixture{r: &AnalysisReport{Functions: []EnclosingFunction{}}}
}

func (x *homeFixture) entries(kind string, ids ...string) {
	for _, id := range ids {
		x.r.Entries = append(x.r.Entries, EntryPoint{ID: id, Kind: kind, Location: Evidence{Span: Span{File: "routes/" + id + ".js", StartLine: 1}}})
	}
}

func (x *homeFixture) routes(prefix string, n int) []string {
	var ids []string
	for i := range n {
		ids = append(ids, fmt.Sprintf("%s%02d", prefix, i))
	}
	x.entries("http", ids...)
	return ids
}

func (x *homeFixture) function(id, name string) {
	x.r.Functions = append(x.r.Functions, EnclosingFunction{ID: id, Name: name})
}

// functionAt adds the function at a range, under the ID that a registration of it has.
func (x *homeFixture) functionAt(def Location, name string) string {
	id := FunctionID(def.Span.File, def.SHA256, def.Span.StartByte, def.Span.EndByte)
	x.r.Functions = append(x.r.Functions, EnclosingFunction{ID: id, Name: name, Span: def.Span, SHA256: def.SHA256})
	return id
}

// callback adds a function without a name inside the function parent.
func (x *homeFixture) callback(def Location, parent string, returned bool) string {
	id := x.functionAt(def, UnnamedFunctionLabel(def.Span))
	f := &x.r.Functions[len(x.r.Functions)-1]
	f.ParentID, f.Returned = parent, returned
	return id
}

// op is an operation: its file, line and byte range, and the function that
// holds it ("" for none).
type op struct {
	file             string
	line, start, end int
	fn               string
}

var homeDigest = strings.Repeat("a", 64)

// add records one use and its finding at an operation and returns its index.
func (x *homeFixture) add(entry string, at op, typ, status string, edit ...func(*CandidateUse, *Finding)) int {
	n := len(x.r.Uses)
	u := CandidateUse{ID: fmt.Sprintf("use-%03d", n), EntryID: entry, Kind: "sql_query_candidate", FunctionID: at.fn,
		Sink: Evidence{Kind: "operation", Text: "operation()", SHA256: homeDigest, Span: Span{File: at.file, StartLine: at.line, EndLine: at.line, StartByte: at.start, EndByte: at.end}}}
	_, kind, _ := scanmeaning.FinalStatus(status)
	f := Finding{ID: "finding-" + u.ID, UseID: u.ID, EntryID: entry, Status: status, RecordType: kind, TypeIDs: []string{typ}}
	for _, e := range edit {
		e(&u, &f)
	}
	x.r.Uses = append(x.r.Uses, u)
	x.r.Findings = append(x.r.Findings, f)
	return n
}

// source sets one value origin of a record.
func source(file string) func(*CandidateUse, *Finding) {
	return func(u *CandidateUse, _ *Finding) {
		u.Dependencies = []Dependency{{Source: Evidence{Kind: "input_source", SHA256: homeDigest, Span: Span{File: file, StartLine: 1, EndLine: 1, StartByte: 0, EndByte: 5}}}}
	}
}

// setting makes a record a setting of an application.
func setting(app, check string) func(*CandidateUse, *Finding) {
	return func(u *CandidateUse, _ *Finding) {
		u.Kind = "configuration_candidate"
		u.Configuration = &ConfigurationFacts{Check: check, Scope: "project"}
		u.SettingScope = &SettingScope{Kind: SettingApplication, ApplicationID: app}
	}
}

func buildHomes(t *testing.T, r *AnalysisReport) *Homes {
	t.Helper()
	h, err := BuildHomes(r)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// checkPartition asserts that every record has exactly one home and stands in
// exactly one problem of that home, and that each problem is listed by its
// home once.
func checkPartition(t *testing.T, r *AnalysisReport, h *Homes) {
	t.Helper()
	seen := make([]int, len(r.Findings))
	for p := range h.Problems {
		for _, i := range h.Problems[p].Records {
			seen[i]++
			if h.Of[i] != h.Problems[p].Home || h.ProblemOf[i] != p {
				t.Fatalf("record %d: home %v, problem home %v", i, h.Of[i], h.Problems[p].Home)
			}
		}
	}
	for i, n := range seen {
		if n != 1 {
			t.Fatalf("record %d (%s) stands in %d problems", i, r.Findings[i].ID, n)
		}
	}
	listed := make([]int, len(h.Problems))
	for _, c := range h.Cards {
		for _, p := range c.Problems {
			listed[p]++
		}
	}
	for _, g := range h.Settings {
		for _, p := range g.Problems {
			listed[p]++
		}
	}
	for _, e := range h.Entries {
		for _, p := range e.Problems {
			listed[p]++
		}
	}
	for p, n := range listed {
		if n != 1 {
			t.Fatalf("problem %d listed %d times", p, n)
		}
	}
	if h.Totals.Records != len(r.Findings) {
		t.Fatalf("records %d, want %d", h.Totals.Records, len(r.Findings))
	}
}

// homeShape describes the homes in input-independent words: card IDs with
// their problem keys and entries, setting groups, entry problems.
func homeShape(r *AnalysisReport, h *Homes) string {
	var b strings.Builder
	ids := func(list []int) []string {
		var out []string
		for _, i := range list {
			out = append(out, r.Findings[i].ID)
		}
		slices.Sort(out)
		return out
	}
	for _, c := range h.Cards {
		fmt.Fprintf(&b, "card %s %v %d\n", c.ID, c.Entries, c.EntriesActive)
		for _, p := range c.Problems {
			pr := &h.Problems[p]
			fmt.Fprintf(&b, "  %s %d %v\n", pr.Key, pr.Worst, ids(pr.Records))
			for _, g := range pr.Groups {
				fmt.Fprintf(&b, "    group %s %s %v\n", g.Status, g.Check, ids(g.Records))
			}
		}
	}
	for _, g := range h.Settings {
		fmt.Fprintf(&b, "settings %s %v\n", g.Key, g.Members)
		for _, p := range g.Problems {
			fmt.Fprintf(&b, "  %s %v\n", h.Problems[p].Key, ids(h.Problems[p].Records))
		}
	}
	var entries []string
	for id := range h.Entries {
		entries = append(entries, id)
	}
	slices.Sort(entries)
	for _, id := range entries {
		e := h.Entries[id]
		fmt.Fprintf(&b, "entry %s %+v %d\n", id, e.Counts, e.ElsewhereCount)
		for _, p := range e.Problems {
			fmt.Fprintf(&b, "  %s %v\n", h.Problems[p].Key, ids(h.Problems[p].Records))
		}
		for _, l := range e.Elsewhere {
			fmt.Fprintf(&b, "  elsewhere %v %d\n", l.Home, len(l.Problems))
		}
	}
	for _, n := range h.Notes {
		fmt.Fprintf(&b, "note %s %v\n", n.Kind, ids(n.Records))
	}
	return b.String()
}

// shuffled returns a copy of a report with uses and findings permuted
// together and entries reordered.
func shuffled(r *AnalysisReport, seed uint64) *AnalysisReport {
	c := *r
	rng := rand.New(rand.NewPCG(seed, seed))
	order := rng.Perm(len(r.Uses))
	c.Uses, c.Findings = make([]CandidateUse, len(r.Uses)), make([]Finding, len(r.Findings))
	for to, from := range order {
		c.Uses[to], c.Findings[to] = r.Uses[from], r.Findings[from]
	}
	c.Entries = slices.Clone(r.Entries)
	rng.Shuffle(len(c.Entries), func(i, j int) { c.Entries[i], c.Entries[j] = c.Entries[j], c.Entries[i] })
	return &c
}

// TestHomePartition: every record of a messy report has one home, quiet,
// mixed, entries without work, a record without a
// range, a record of an unknown entry, two digests at one place and one
// entry repeating one operation. A saved fold across homes moves no outcome.
// Shuffled input gives the same homes.
func TestHomePartition(t *testing.T) {
	x := newHomeFixture()
	x.entries("http", "e1", "e2", "e3", "e4", "idle")
	shared := op{"lib/a.js", 3, 10, 20, ""}
	x.add("e1", shared, "sql-injection", "confirmed_vulnerability")
	x.add("e2", shared, "sql-injection", "needs_review")
	x.add("e2", shared, "sql-injection", "not_applicable") // quiet, same entry
	one := op{"lib/b.js", 5, 40, 50, ""}
	local := x.add("e3", one, "sql-injection", "needs_review")
	x.add("e3", one, "sql-injection", "needs_review") // one entry twice: local
	x.add("e4", op{"", 0, 0, 0, ""}, "sql-injection", "needs_review")
	ghost := x.add("ghost", shared, "sql-injection", "needs_review")
	two := op{"lib/c.js", 7, 70, 80, ""}
	x.add("e1", two, "sql-injection", "needs_review")
	x.add("e2", two, "sql-injection", "needs_review", func(u *CandidateUse, _ *Finding) { u.Sink.SHA256 = strings.Repeat("b", 64) })
	// Two more entries at the shared operation.
	for _, e := range []string{"e3", "e4"} {
		x.add(e, shared, "sql-injection", "poor_practice")
	}
	x.add("e1", op{"config/app.yml", 1, 0, 9, ""}, "insecure-configuration", "needs_review", setting("app1", "debug_enabled"))
	x.r.Applications = []Application{{ID: "app1", Root: ".", EntryIDs: []string{"e1", "e2", "e3", "e4", "idle"}}}
	// Settings without a byte range whose scope is not recorded: each is a
	// group of its own, keyed by its finding ID and occurrence, never by
	// its index, so the shuffles below keep their keys.
	var rangeless []int
	for _, e := range []string{"e1", "e2", "e1"} {
		rangeless = append(rangeless, x.add(e, op{"", 0, 0, 0, ""}, "insecure-configuration", "needs_review", func(u *CandidateUse, _ *Finding) {
			u.Kind = "configuration_candidate"
			u.Configuration = &ConfigurationFacts{Check: "debug_enabled", Scope: "somewhere"}
		}))
	}
	// A record whose place has a file but no byte range stays at its entry
	// with a note; a record without any place, or a setting, gets none.
	norange := x.add("e4", op{"lib/d.js", 4, 0, 0, ""}, "sql-injection", "needs_review")
	// A saved fold of the local record into a record on the card.
	x.r.Findings[local].GroupedInto = x.r.Findings[0].ID
	r := x.r
	h := buildHomes(t, r)
	checkPartition(t, r, h)
	if len(h.Cards) != 1 || len(h.Cards[0].Entries) != 4 || h.Cards[0].Problems == nil {
		t.Fatalf("cards: %+v", h.Cards)
	}
	if h.Of[local] != (Home{HomeEntry, "e3"}) || h.Entries["e3"].Counts != (OutcomeCounts{Review: 1}) {
		t.Fatalf("the folded local record took another home or outcome: %v %+v", h.Of[local], h.Entries["e3"].Counts)
	}
	if h.Entries["idle"] == nil || len(h.Entries["idle"].Problems) != 0 || h.Entries["idle"].ElsewhereCount != 1 {
		t.Fatalf("an entry without work: %+v", h.Entries["idle"])
	}
	kinds := map[string][]int{}
	for _, n := range h.Notes {
		kinds[n.Kind] = n.Records
	}
	if !slices.Contains(kinds[NoteUnknownEntry], ghost) || len(kinds[NoteTwoDigests]) != 2 || !slices.Equal(kinds[NoteNoRange], []int{norange}) || h.NoteOf(norange) != NoteNoRange || h.NoteOf(local) != "" {
		t.Fatalf("notes: %v", kinds)
	}
	for _, i := range rangeless {
		if h.Of[i].Kind != HomeSetting || h.SettingOf(h.Of[i].ID) == nil || len(h.SettingOf(h.Of[i].ID).Problems) != 1 {
			t.Fatalf("a setting without a range is not a group of its own: %v", h.Of[i])
		}
	}
	want := homeShape(r, h)
	for seed := range uint64(5) {
		s := shuffled(r, seed)
		if got := homeShape(s, buildHomes(t, s)); got != want {
			t.Fatalf("seed %d changed the homes:\n%s\nwant:\n%s", seed, got, want)
		}
	}
}

// TestRankedEntryOutcome: an entry listed behind a card that is no caller of
// its problems has no outcome there. It is an error, never counted as
// affected by the zero outcome, which is Vulnerable.
func TestRankedEntryOutcome(t *testing.T) {
	h := &Homes{Cards: []Card{{ID: "card", Entries: []string{"ghost"}, Worst: OutcomeConfirmed}}}
	if err := rankHomes(h); err == nil || err.Error() != "an entry behind a card has no outcome there" {
		t.Fatalf("an entry without an outcome at its card gives %v, %+v", err, h.Repair)
	}
}

// TestHomeStart: "Start here" is the item of repair rank 1 across the
// settings, the shared code and the entries: the highest priority, then the
// most affected entries, then setting, card and entry; the problems of an
// including page belong to its owner entry; a page without an active problem
// has none.
func TestHomeStart(t *testing.T) {
	x := newHomeFixture()
	routes := x.routes("r", 4)
	for _, id := range routes {
		x.add(id, op{"lib/wide.js", 1, 0, 10, ""}, "sql-injection", "needs_review")
	}
	x.r.Applications = []Application{{ID: "app1", Root: ".", EntryIDs: routes}}
	x.add("r00", op{"config/app.yml", 1, 0, 9, ""}, "insecure-configuration", "poor_practice", setting("app1", "debug_enabled"))
	local := x.add("r03", op{"routes/r03.js", 7, 70, 80, ""}, "sql-injection", "confirmed_vulnerability")
	for seed := range uint64(4) {
		r := x.r
		if seed > 0 {
			r = shuffled(x.r, seed)
		}
		h := buildHomes(t, r)
		if f := h.First(); f == nil || f.Kind != scanmeaning.HomeRoute || f.ID != "r03" || f.Rank != 1 || f.Worst != OutcomeConfirmed || *f.Impact != 1 ||
			!slices.Equal(f.Affected, []string{"r03"}) || len(f.Others) != 0 {
			t.Fatalf("seed %d: the Confirmed vulnerability entry does not lead before a broader Poor practice setting: %+v", seed, f)
		}
	}
	// Equal outcomes: the setting reaches four entries, the card two, the
	// entry one.
	x.r.Findings[local].Status, x.r.Findings[local].RecordType = "poor_practice", "finding"
	for _, i := range []int{0, 1} {
		x.r.Findings[i].Status, x.r.Findings[i].RecordType = "poor_practice", "finding"
	}
	h := buildHomes(t, x.r)
	var order []string
	for _, it := range h.Repair {
		order = append(order, fmt.Sprintf("%s %d %d %v %v", it.Kind, it.Rank, *it.Impact, it.Affected, it.Others))
		// The entries that are named are the entries that are counted.
		if len(it.Affected) != *it.Impact || len(it.Affected)+len(it.Others) != *it.Total || it.Direct != nil {
			t.Errorf("%s: impact %d of %d, affected %v, others %v", it.Kind, *it.Impact, *it.Total, it.Affected, it.Others)
		}
	}
	if !slices.Equal(order[:3], []string{"setting 1 4 [r00 r01 r02 r03] []", "card 2 2 [r00 r01] [r02 r03]", "route 3 1 [r03] []"}) {
		t.Fatalf("items of the same outcome are in the order %q", order)
	}
	// Two Review items: the card leads the entry.
	y := newHomeFixture()
	y.routes("r", 2)
	y.add("r00", op{"lib/wide.js", 1, 0, 10, ""}, "sql-injection", "needs_review")
	y.add("r01", op{"lib/wide.js", 1, 0, 10, ""}, "sql-injection", "needs_review")
	y.add("r01", op{"routes/r01.js", 7, 70, 80, ""}, "sql-injection", "needs_review")
	if h := buildHomes(t, y.r); h.First() == nil || h.First().Kind != scanmeaning.HomeCard || h.First().Impact != nil || h.First().Affected != nil || h.First().Others != nil {
		t.Fatal("a Review card does not lead a Review entry, or has an impact or affected entries")
	}
	// A problem at a page that includes its file belongs to the page's
	// owner entry.
	pg := pageFixture()
	if h := buildHomes(t, pg.r); h.First() == nil || h.First().Kind != scanmeaning.HomeRoute || h.First().ID != "page" {
		t.Fatal("a problem at an including page does not lead with its owner entry")
	}
	// Nothing active: no start.
	z := newHomeFixture()
	z.routes("r", 1)
	z.add("r00", op{"routes/r00.js", 7, 70, 80, ""}, "sql-injection", "protected_for_claim")
	if h := buildHomes(t, z.r); h.First() != nil || len(h.Repair) != 1 {
		t.Fatal("a page without an active problem has a start")
	}
}

// TestHomeMixedStatuses (example 1): one method that twelve routes reach, at
// one line: eleven Confirmed vulnerability and one Review with its own status are one
// problem in two evidence groups, counted once as a finding.
func TestHomeMixedStatuses(t *testing.T) {
	x := newHomeFixture()
	x.function("fn-pref", "UserPref::getFromCookie")
	at := op{"lib/UserPref.php", 36, 900, 960, "fn-pref"}
	routes := x.routes("r", 12)
	for i, id := range routes {
		status := "confirmed_vulnerability"
		if i == 11 {
			status = "needs_evidence"
		}
		x.add(id, at, "deserialization", status, source("lib/UserPref.php"))
	}
	h := buildHomes(t, x.r)
	checkPartition(t, x.r, h)
	if len(h.Cards) != 1 || h.Cards[0].FunctionName != "UserPref::getFromCookie" || len(h.Cards[0].Problems) != 1 {
		t.Fatalf("cards: %+v", h.Cards)
	}
	c, p := h.Cards[0], &h.Problems[h.Cards[0].Problems[0]]
	if c.Counts != (OutcomeCounts{Vulnerable: 1}) || p.Worst != OutcomeConfirmed || len(p.Groups) != 2 || len(p.Callers) != 12 {
		t.Fatalf("problem: worst %d, groups %d, callers %d, counts %+v", p.Worst, len(p.Groups), len(p.Callers), c.Counts)
	}
	if caller, _ := p.CallerOf(routes[11]); caller.Worst != OutcomeReview || p.Groups[1].Status != "needs_evidence" || len(p.Groups[1].Records) != 1 {
		t.Fatalf("the Review caller lost its own result: %+v", caller)
	}

	// Entry A has an exposure and a poor practice, entry B a vulnerability:
	// one problem to repair, with each entry's own worst outcome and every
	// status, whatever the order of the records.
	y := newHomeFixture()
	entries := y.routes("m", 2)
	log := op{"lib/audit.js", 9, 90, 120, ""}
	for _, rec := range []struct{ entry, status string }{{entries[0], "confirmed_data_exposure"}, {entries[0], "poor_practice"}, {entries[1], "confirmed_vulnerability"}} {
		y.add(rec.entry, log, "sensitive-data-logging", rec.status)
	}
	for seed := range uint64(6) {
		r := shuffled(y.r, seed)
		h := buildHomes(t, r)
		checkPartition(t, r, h)
		c, p := h.Cards[0], &h.Problems[h.Cards[0].Problems[0]]
		if f := h.First(); len(h.Problems) != 1 || c.Counts != (OutcomeCounts{Vulnerable: 1}) || c.EntriesActive != 2 || c.Worst != OutcomeConfirmed || p.Worst != OutcomeConfirmed ||
			f == nil || f.ID != c.ID || *f.Impact != 2 {
			t.Fatalf("seed %d: %d problems, card %+v, worst %s, start %+v", seed, len(h.Problems), c.Counts, p.Worst.Words(), f)
		}
		a, _ := p.CallerOf(entries[0])
		b, _ := p.CallerOf(entries[1])
		var groups []string
		for _, g := range p.Groups {
			groups = append(groups, g.Status)
		}
		if a.Worst != OutcomeExposed || len(a.Records) != 2 || b.Worst != OutcomeConfirmed || !slices.Equal(groups, []string{"confirmed_vulnerability", "confirmed_data_exposure", "poor_practice"}) {
			t.Fatalf("seed %d: callers %s and %s, groups %q", seed, a.Worst.Words(), b.Worst.Words(), groups)
		}
	}
}

// TestHomeExposurePriority is 350.5 for the home index: an exposure and a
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

// TestHomeExposureTie is 350.5 at the two orders of the home index that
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

// TestHomeFunctionRoster (examples 2 and 19): notify() is one card with two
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

// TestHomeOrigins (example 3): reflected and stored XSS at one line are two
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
	// The page's item counts its owner once (G6: total 1, impact 1, no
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

// TestHomeRegistrationOnly (example 6): 64 routes that a wrapper registers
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

// TestHomeImpact: cards follow the repair rank (350 P1: the vulnerability
// of two routes before the Review of five, then the protected place),
// settings groups the rank and their rows worst outcome, file and offset, also on shuffled
// input; two checks of different statuses at one place of one application
// are one problem counted by its worst.
func TestHomeImpact(t *testing.T) {
	x := newHomeFixture()
	routes := x.routes("r", 6)
	for _, id := range routes[:2] {
		x.add(id, op{"lib/small.js", 1, 0, 10, ""}, "sql-injection", "confirmed_vulnerability")
	}
	for _, id := range routes[:5] {
		x.add(id, op{"lib/wide.js", 1, 0, 10, ""}, "sql-injection", "needs_review")
	}
	for _, id := range routes {
		x.add(id, op{"lib/quiet.js", 1, 0, 10, ""}, "sql-injection", "protected_for_claim")
	}
	x.r.Applications = []Application{{ID: "app1", Root: ".", EntryIDs: routes}, {ID: "app2", Root: "admin", EntryIDs: routes[:2]}}
	cookie := op{"config/session.yml", 2, 10, 30, ""}
	x.add("r00", cookie, "insecure-configuration", "poor_practice", setting("app1", "session_cookie_script_readable"))
	x.add("r00", cookie, "insecure-configuration", "needs_review", setting("app1", "session_cookie_insecure_transport"))
	x.add("r01", op{"config/app.yml", 1, 0, 9, ""}, "insecure-configuration", "needs_review", setting("app1", "debug_enabled"))
	x.add("r01", op{"admin/app.yml", 1, 0, 9, ""}, "insecure-configuration", "poor_practice", setting("app2", "debug_enabled"))
	want := ""
	for seed := range uint64(6) {
		r := x.r
		if seed > 0 {
			r = shuffled(x.r, seed)
		}
		h := buildHomes(t, r)
		checkPartition(t, r, h)
		var cards []string
		for _, c := range h.Cards {
			cards = append(cards, h.Problems[c.Problems[0]].File)
		}
		if !slices.Equal(cards, []string{"lib/small.js", "lib/wide.js", "lib/quiet.js"}) {
			t.Fatalf("card order: %v", cards)
		}
		if len(h.Settings) != 2 || h.Settings[0].Home.ApplicationID != "app1" || len(h.Settings[0].Problems) != 2 {
			t.Fatalf("setting groups: %+v", h.Settings)
		}
		first := &h.Problems[h.Settings[0].Problems[0]]
		if first.File != "config/session.yml" || first.Worst != OutcomePoorPractice || len(first.Groups) != 2 || h.Settings[0].Counts != (OutcomeCounts{PoorPractice: 1, Review: 1}) {
			t.Fatalf("two checks at one place: %+v", first)
		}
		if got := homeShape(r, h); want == "" {
			want = got
		} else if got != want {
			t.Fatalf("seed %d changed the homes", seed)
		}
	}
}

// TestHomeTotalsAddUp: the three parts' counts sum to the totals; an entry
// counts only its own problems, and Shown elsewhere counts each problem
// whose home is elsewhere once: four application settings show 4.
func TestHomeTotalsAddUp(t *testing.T) {
	x := newHomeFixture()
	routes := x.routes("r", 3)
	x.r.Applications = []Application{{ID: "app1", Root: ".", EntryIDs: routes}}
	for k, check := range []string{"csrf_disabled", "debug_enabled", "session_cookie_script_readable", "session_cookie_insecure_transport"} {
		x.add("r00", op{"config/app.yml", k + 1, 20 * k, 20*k + 10, ""}, "insecure-configuration", "needs_review", setting("app1", check))
	}
	for _, id := range routes[:2] {
		x.add(id, op{"lib/q.js", 2, 10, 20, ""}, "sql-injection", "confirmed_vulnerability")
		x.add(id, op{"lib/q.js", 2, 10, 20, ""}, "sql-injection", "needs_review")
	}
	x.add("r02", op{"routes/r02.js", 4, 40, 50, ""}, "sql-injection", "needs_review")
	h := buildHomes(t, x.r)
	checkPartition(t, x.r, h)
	var settings, shared, entries OutcomeCounts
	for _, g := range h.Settings {
		settings = settings.Plus(g.Counts)
	}
	for _, c := range h.Cards {
		shared = shared.Plus(c.Counts)
	}
	for _, e := range h.Entries {
		entries = entries.Plus(e.Counts)
	}
	if settings != h.Totals.Settings || shared != h.Totals.Shared || entries != h.Totals.Entries {
		t.Fatalf("totals %+v, parts %+v %+v %+v", h.Totals, settings, shared, entries)
	}
	if h.Totals.Settings.Active() != 4 || h.Totals.Shared.Active() != 1 || h.Totals.Entries.Active() != 1 {
		t.Fatalf("totals: %+v", h.Totals)
	}
	if e := h.Entries["r00"]; e.ElsewhereCount != 5 || len(e.Problems) != 0 {
		t.Fatalf("r00: %d elsewhere, %d own", e.ElsewhereCount, len(e.Problems))
	}
	if e := h.Entries["r02"]; e.ElsewhereCount != 4 || e.Counts != (OutcomeCounts{Review: 1}) {
		t.Fatalf("r02: %d elsewhere, %+v own", e.ElsewhereCount, e.Counts)
	}
}

// TestHomeProtectedCaller: one problem with a Confirmed vulnerability and a Protected
// caller counts once in Findings and not in Protected, each caller keeping
// its own result; a place whose every caller is Protected counts in
// Protected only.
func TestHomeProtectedCaller(t *testing.T) {
	x := newHomeFixture()
	x.routes("r", 4)
	x.add("r00", op{"lib/q.js", 2, 10, 20, ""}, "sql-injection", "confirmed_vulnerability")
	x.add("r01", op{"lib/q.js", 2, 10, 20, ""}, "sql-injection", "protected_for_claim")
	x.add("r02", op{"lib/safe.js", 2, 10, 20, ""}, "sql-injection", "protected_for_claim")
	x.add("r03", op{"lib/safe.js", 2, 10, 20, ""}, "sql-injection", "protected_for_claim")
	h := buildHomes(t, x.r)
	checkPartition(t, x.r, h)
	counts := map[string]OutcomeCounts{}
	for _, c := range h.Cards {
		counts[h.Problems[c.Problems[0]].File] = c.Counts
	}
	if counts["lib/q.js"] != (OutcomeCounts{Vulnerable: 1}) || counts["lib/safe.js"] != (OutcomeCounts{Protected: 1}) {
		t.Fatalf("counts: %+v", counts)
	}
	p := &h.Problems[h.Cards[0].Problems[0]]
	a, _ := p.CallerOf("r00")
	b, _ := p.CallerOf("r01")
	if a.Worst != OutcomeConfirmed || b.Worst != OutcomeProtected {
		t.Fatalf("callers: %+v %+v", a, b)
	}
}

// TestHomesRefuseRepeatedUseID: a report built in memory with a repeated use
// ID gets no homes. A report of this build never repeats one (ValidateUses and
// the saved report's reader refuse it first).
func TestHomesRefuseRepeatedUseID(t *testing.T) {
	x := newHomeFixture()
	x.entries("http", "e1", "e2")
	at := op{"lib/a.js", 3, 10, 20, ""}
	x.add("e1", at, "sql-injection", "needs_review")
	x.add("e2", at, "sql-injection", "needs_review", func(u *CandidateUse, _ *Finding) { u.ID = "use-000" })
	if _, err := BuildHomes(x.r); err == nil || !strings.Contains(err.Error(), "a use ID is repeated") {
		t.Fatalf("BuildHomes error = %v, want a use ID is repeated", err)
	}
}

// TestOutcomeCountsAdd: each of the six outcomes adds one to its own column
// and to no other. A value outside the six adds to no column, as it has no
// key and no name (internal/scanmeaning): it is never counted as Not
// applicable, which the page hides until asked.
func TestOutcomeCountsAdd(t *testing.T) {
	column := func(c OutcomeCounts) map[string]int {
		return map[string]int{"vulnerable": c.Vulnerable, "exposed": c.Exposed, "poor_practice": c.PoorPractice,
			"review": c.Review, "protected": c.Protected, "not_applicable": c.NotApplicable}
	}
	for _, o := range scanmeaning.Outcomes() {
		var c OutcomeCounts
		c.Add(o)
		for key, n := range column(c) {
			if want := map[bool]int{true: 1}[key == o.Key()]; n != want {
				t.Errorf("%s: column %s holds %d, want %d", o.Words(), key, n, want)
			}
		}
	}
	// No code outside scanmeaning can write such a value; the test forges one.
	var outside Outcome
	*(*uint8)(unsafe.Pointer(&outside)) = 6
	if outside.Key() != "" {
		t.Fatal("the forged value is one of the six")
	}
	var c OutcomeCounts
	c.Add(outside)
	if c != (OutcomeCounts{}) {
		t.Errorf("a value outside the six was counted: %+v", c)
	}
}

// TestProblemAlso is the mixed problem of contract section 4: entry A
// Exposed and Poor practice, entry B Vulnerable, one problem. Its worst is
// Vulnerable, and Exposed stays beside it as Also, in either record order;
// a Poor practice or a protected member never does, and a problem of one
// outcome has none.
func TestProblemAlso(t *testing.T) {
	for _, seed := range []uint64{1, 2, 3} {
		x := newHomeFixture()
		x.function("fn", "send")
		at := op{"lib/send.js", 5, 100, 140, "fn"}
		ids := x.routes("r", 3)
		x.add(ids[0], at, "sqli", "confirmed_data_exposure")
		x.add(ids[0], at, "sqli", "poor_practice")
		x.add(ids[1], at, "sqli", "confirmed_vulnerability")
		x.add(ids[2], at, "sqli", "protected_for_claim")
		x.add(ids[0], at, "log", "poor_practice")
		x.add(ids[1], at, "log", "protected_for_claim")
		h := buildHomes(t, shuffled(x.r, seed))
		got := map[string]string{}
		for _, p := range h.Problems {
			var also []string
			for _, o := range p.Also {
				also = append(also, o.Key())
			}
			got[p.Type] = p.Worst.Key() + " also " + strings.Join(also, ",")
		}
		if got["sqli"] != "vulnerable also exposed" || got["log"] != "poor_practice also " {
			t.Errorf("seed %d: %v", seed, got)
		}
	}
}

// TestRule5Cards is 07.12 on the writer: rule 5 saves a card for every function that two or
// more entries stand behind, the entries that reach it joined with the ties and the settled
// entries of the smallest registered definition that holds it, and no other card. Every
// card names its sources.
func TestRule5Cards(t *testing.T) {
	card := func(s *SharedCodeReport, fn string) *SharedCard {
		for i := range s.Cards {
			if s.Cards[i].FunctionID == fn {
				return &s.Cards[i]
			}
		}
		return nil
	}
	place := func(s *SharedCodeReport, file string, start int) *SharedPlace {
		for i := range s.Places {
			if p := &s.Places[i]; p.Role == SharedRoleOperation && p.Location.File == file && p.Location.StartByte == start {
				return p
			}
		}
		return nil
	}
	t.Run("a registration adds the ties to a function's card and keeps its ID", func(t *testing.T) {
		var role string
		build := func(registered bool) *SharedCodeReport {
			x := newViewFixture()
			routes := x.routes("r", 9)
			def := at("auth.js", 0, 400)
			role = x.functionAt(def, "requireRole")
			if registered {
				x.row(10, def, "", ObjectTieNone, routes, nil)
			}
			ten := op{file: "auth.js", line: 10, start: 100, end: 110, fn: role}
			x.add(routes[0], ten, "sql_injection", "needs_review")
			x.add(routes[1], ten, "sql_injection", "needs_review")
			x.add(routes[2], op{file: "auth.js", line: 20, start: 200, end: 210, fn: role}, "sql_injection", "confirmed_vulnerability")
			return SharedCode(x.r)
		}
		before, after := build(false), build(true)
		c, d := card(before, role), card(after, role)
		if c == nil || d == nil || c.ID != d.ID || len(c.PlaceIDs) != 2 || !slices.Equal(d.PlaceIDs, c.PlaceIDs) {
			t.Fatalf("cards before %+v, after %+v", c, d)
		}
		if !slices.Equal(c.CountSources, []string{CountSourceRoster}) || c.EntriesBySource[CountSourceRoster] != 3 {
			t.Errorf("roster card sources %v %v", c.CountSources, c.EntriesBySource)
		}
		if !slices.Equal(d.CountSources, []string{CountSourceRoster, CountSourceTies}) || d.EntriesBySource[CountSourceRoster] != 3 || d.EntriesBySource[CountSourceTies] != 9 {
			t.Errorf("mixed card sources %v %v", d.CountSources, d.EntriesBySource)
		}
		if p := place(after, "auth.js", 200); p == nil || len(p.Entries) != 1 || place(before, "auth.js", 200) == nil {
			t.Errorf("the place of line 20: %+v", p)
		}
	})
	// settled is a function that one route reaches, registered on an object of five routes
	// by the same object, with a placement.
	scope := at("scope.js", 0, 300)
	scoped := FunctionID("scope.js", homeDigest, 0, 300)
	settled := func(t *testing.T, placement *RegistrationPlacement) *SharedCodeReport {
		t.Helper()
		x := newViewFixture()
		routes := x.routes("r", 5)
		x.routes("s", 3) // three routes on no object, which only the folder group reaches
		x.functionAt(scope, "publicScope")
		def := scope
		x.row(10, def, x.object("app", 500, routes...), ObjectTieAll, nil, placement)
		x.add(routes[0], op{file: "scope.js", line: 10, start: 100, end: 110, fn: scoped}, "sql_injection", "needs_review")
		return SharedCode(x.r)
	}
	t.Run("a tie by the same object alone counts for no home", func(t *testing.T) {
		for _, p := range []*RegistrationPlacement{nil, model("not_for_requests", PlacementReachTheseEntries, nil),
			model(PlacementRunsInsideHandlers, PlacementReachTheseEntries, nil), model(PlacementRunsUnmatched, PlacementReachTheseEntries, nil),
			model(PlacementRunsBefore, "cannot_tell", nil)} {
			if s := settled(t, p); len(s.Cards) != 0 || len(s.Places) != 0 {
				t.Errorf("placement %+v: %d cards, %d places", p, len(s.Cards), len(s.Places))
			}
		}
	})
	t.Run("a model answer with these entries settles the object's routes", func(t *testing.T) {
		s := settled(t, model(PlacementRunsBefore, PlacementReachTheseEntries, nil))
		c := card(s, scoped)
		if c == nil || !slices.Equal(c.CountSources, []string{CountSourceModel, CountSourceRoster}) || c.EntriesBySource[CountSourceModel] != 5 || c.EntriesBySource[CountSourceRoster] != 1 {
			t.Fatalf("card %+v", c)
		}
		if p := place(s, "scope.js", 100); p == nil || len(p.Entries) != 1 {
			t.Errorf("place %+v", p)
		}
	})
	t.Run("a model group settles its members", func(t *testing.T) {
		root := "."
		s := settled(t, model(PlacementRunsAfter, PlacementReachGroup, &PlacementGroup{By: PlacementGroupFolder, Path: &root, Kind: "http"}))
		if c := card(s, scoped); c == nil || !slices.Equal(c.CountSources, []string{CountSourceModel, CountSourceRoster}) || c.EntriesBySource[CountSourceModel] != 8 {
			t.Fatalf("card %+v", c)
		}
	})
	t.Run("a card without registrations names the roster only", func(t *testing.T) {
		x := newHomeFixture()
		routes := x.routes("r", 3)
		for _, id := range routes {
			x.add(id, op{file: "db.js", line: 1, start: 0, end: 9}, "sql_injection", "needs_review")
		}
		s := SharedCode(x.r)
		if len(s.Cards) != 1 || !slices.Equal(s.Cards[0].CountSources, []string{CountSourceRoster}) || s.Cards[0].EntriesBySource[CountSourceRoster] != 3 {
			t.Fatalf("cards %+v", s.Cards)
		}
	})
}

// TestRule5OneCardPerFunction is 07.15 on the writer: a card is a function. Two or more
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
	saved := func(t *testing.T, r *AnalysisReport, fn string, want map[string]int) SharedCard {
		t.Helper()
		s := SharedCode(r)
		n := slices.IndexFunc(s.Cards, func(c SharedCard) bool { return c.FunctionID == fn })
		if n < 0 {
			t.Fatalf("no saved card of %s: %+v", fn, s.Cards)
		}
		if c := s.Cards[n]; !maps.Equal(c.EntriesBySource, want) {
			t.Errorf("saved card of %s counts %v, want %v", fn, c.EntriesBySource, want)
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
		if s := saved(t, x.r, "fn", map[string]int{CountSourceRoster: 5}); len(s.PlaceIDs) != 2 {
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
	t.Run("a function that one entry stands behind", func(t *testing.T) {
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
	t.Run("a registered class gives its entries to none of its methods", func(t *testing.T) {
		// Two routes hand the class over; two others hand over the method use itself. The code does not say which method runs for the class: the method that is
		// handed over has its own routes only, and one that nothing else reaches has none.
		x := newViewFixture()
		routes := x.routes("r", 4)
		class, handed := at("guard.js", 0, 900), at("guard.js", 100, 300)
		use := x.functionAt(handed, "Guard.use")
		log := x.functionAt(at("guard.js", 400, 600), "Guard.log")
		x.functionEntry("f-use", handed)
		x.functionEntry("f-log", at("guard.js", 400, 600))
		x.row(10, class, "", ObjectTieNone, routes[:2], nil)
		x.row(20, handed, "", ObjectTieNone, routes[2:], nil)
		own := x.add("f-use", line("guard.js", 15, use), "sql-injection", "needs_review")
		other := x.add("f-log", line("guard.js", 45, log), "log-injection", "needs_review")
		// A helper that both methods call: the entries of the class stand behind neither.
		x.function("fn-helper", "readSession")
		helper := []int{x.add("f-use", line("session.js", 10, "fn-helper"), "sql-injection", "needs_review"),
			x.add("f-log", line("session.js", 10, "fn-helper"), "sql-injection", "needs_review")}
		s := SharedCode(x.r)
		h := buildHomes(t, &AnalysisReport{Entries: x.r.Entries, Uses: x.r.Uses, Findings: x.r.Findings, Functions: x.r.Functions, SharedCode: s})
		on(t, x.r, h, use, own)
		on(t, x.r, h, "fn-helper", helper...)
		saved(t, x.r, use, map[string]int{CountSourceRoster: 1, CountSourceTies: 2})
		saved(t, x.r, "fn-helper", map[string]int{CountSourceRoster: 2, CountSourceTies: 2})
		if h.Of[other] != (Home{HomeEntry, "f-log"}) || len(s.Cards) != 2 {
			t.Errorf("the method that no line hands over is at %v; cards %+v", h.Of[other], s.Cards)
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
	t.Run("a helper that a middleware function calls", func(t *testing.T) {
		x := newViewFixture()
		routes := x.routes("r", 9)
		x.function("fn-check", "checkToken")
		x.function("fn-helper", "readSession")
		check := at("auth.js", 0, 200)
		x.functionEntry("f-check", check)
		x.functionEntry("f-script", at("scripts/import.js", 0, 100))
		x.row(10, check, "", ObjectTieNone, routes, nil)
		own := x.add("f-check", line("auth.js", 10, "fn-check"), "log-injection", "needs_review")
		sql := x.add("f-check", line("session.js", 10, "fn-helper"), "sql-injection", "confirmed_vulnerability")
		s := saved(t, x.r, "fn-helper", map[string]int{CountSourceRoster: 1, CountSourceTies: 9})
		if len(s.PlaceIDs) != 1 {
			t.Errorf("places %v", s.PlaceIDs)
		}
		saved(t, x.r, "fn-check", map[string]int{CountSourceRoster: 1, CountSourceTies: 9})
		h := buildHomes(t, &AnalysisReport{Entries: x.r.Entries, Uses: x.r.Uses, Findings: x.r.Findings, Functions: x.r.Functions, SharedCode: SharedCode(x.r)})
		on(t, x.r, h, "fn-helper", sql)
		on(t, x.r, h, "fn-check", own)
		// A function entry that no line registers brings no entry but itself.
		y := newViewFixture()
		y.function("fn-helper", "readSession")
		y.functionEntry("f-script", at("scripts/import.js", 0, 100))
		y.add("f-script", line("session.js", 10, "fn-helper"), "sql-injection", "confirmed_vulnerability")
		if s := SharedCode(y.r); len(s.Cards) != 0 {
			t.Errorf("a helper of a script has a card: %+v", s.Cards)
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
	})
}

// TestRule5FunctionBlock is 07.16 on the writer: which function's card holds the operations of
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
	// entries by the function itself and by the callback, and by callers.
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
		if len(callers) > 0 {
			for _, id := range callers {
				if strings.HasPrefix(id, "r") {
					x.entries("http", id)
				}
			}
			x.row(10, outer, "", ObjectTieNone, callers, nil)
		}
		return SharedCode(x.r)
	}
	if s := own(false); len(s.Cards) != 0 {
		t.Errorf("the function and its callback are its only entries: cards %+v", s.Cards)
	}
	if s := own(false, "r00"); len(s.Cards) != 0 {
		t.Errorf("one route behind the function, beside its own entries: cards %+v", s.Cards)
	}
	if s := own(false, "r00", "f-callback"); len(s.Cards) != 0 {
		t.Errorf("the callback's own entry in the registration, beside one route: cards %+v", s.Cards)
	}
	if s := own(false, "r00", "r01"); len(s.Cards) != 1 || len(s.Cards[0].PlaceIDs) != 2 || !maps.Equal(s.Cards[0].EntriesBySource, map[string]int{CountSourceRoster: 2, CountSourceTies: 2}) {
		t.Errorf("two routes behind the function: cards %+v", s.Cards)
	}
	// One operation that both reach is one problem with two entries: it needs a card.
	if s := own(true); len(s.Cards) != 1 || len(s.Cards[0].PlaceIDs) != 2 {
		t.Errorf("an operation that both entries of the function reach: cards %+v", s.Cards)
	}

	// A helper's own function entry is no caller of it either when it stands in the
	// registration of the one caller.
	x := newViewFixture()
	helper := at("db.js", 0, 100)
	x.functionAt(outer, "auth")
	x.functionEntry("f-auth", outer)
	x.functionEntry("f-helper", helper)
	x.row(10, outer, "", ObjectTieNone, []string{"f-helper"}, nil)
	x.add("f-auth", op{file: "db.js", line: 1, start: 10, end: 18, fn: x.functionAt(helper, "find")}, "sql-injection", "needs_review")
	if s := SharedCode(x.r); len(s.Cards) != 0 {
		t.Errorf("a helper with one caller beside its own entry: cards %+v", s.Cards)
	}

	// One function handed over itself by one row and, by two others, the result of a call of it.
	// The function that it returns has the entries of the rows with result_handed, with its
	// helper. Its own code and the helper of that code have none: of the first row neither,
	// since the saved rows do not say whether a request runs a handed-over function or the one
	// that it returns, as a mark and a middleware differ in it; of the others neither, since the
	// own code ran once. When the returned function returns a further one, the same doubt
	// stands one step further in, and no function has an entry of a row.
	t.Run("the result handed over", func(t *testing.T) {
		cards := func(deeper, value bool) map[string]map[string]int {
			x := newViewFixture()
			routes := x.routes("r", 6)
			factory := x.functionAt(outer, "limiter")
			returned := x.callback(inner, factory, true)
			x.functionEntry("f-factory", outer)
			x.functionEntry("f-returned", inner)
			uses := []struct{ entry, fn, helper string }{{"f-factory", "factory", "fn-0"}, {"f-returned", "returned", "fn-1"}}
			ids := map[string]string{"factory": factory, "returned": returned}
			if deeper {
				ids["further"] = x.callback(deep, returned, true)
				x.functionEntry("f-further", deep)
				uses = append(uses, struct{ entry, fn, helper string }{"f-further", "further", "fn-2"})
			}
			x.row(10, outer, "", ObjectTieNone, routes[:2], nil)
			x.row(20, outer, "", ObjectTieNone, routes[2:4], nil)
			x.row(30, outer, x.object("app", 500, routes[4:]...), ObjectTieAll, nil, model(PlacementRunsBefore, PlacementReachTheseEntries, nil))
			for i := range x.r.SharedCode.Registrations {
				x.r.SharedCode.Registrations[i].ResultHanded = i > 0 && !value
			}
			for n, f := range uses {
				line := []int{5, 25, 35}[n]
				x.function(f.helper, "help")
				x.add(f.entry, op{file: "auth.js", line: line, start: line * 10, end: line*10 + 8, fn: ids[f.fn]}, "sql-injection", "needs_review")
				x.add(f.entry, op{file: "db.js", line: n + 1, start: n * 10, end: n*10 + 8, fn: f.helper}, "sql-injection", "needs_review")
			}
			got := map[string]map[string]int{}
			for _, c := range SharedCode(x.r).Cards {
				name := c.FunctionID
				for k, id := range ids {
					if id == c.FunctionID {
						name = k
					}
				}
				got[name] = c.EntriesBySource
			}
			return got
		}
		result := map[string]int{CountSourceRoster: 1, CountSourceTies: 2, CountSourceModel: 2}
		if got, want := cards(false, false), map[string]map[string]int{"returned": result, "fn-1": result}; !maps.EqualFunc(got, want, maps.Equal) {
			t.Errorf("a function that returns one, by its result: cards %v, want %v", got, want)
		}
		if got := cards(true, false); len(got) != 0 {
			t.Errorf("the returned function returns a further one: cards %v, want none", got)
		}
		if got := cards(false, true); len(got) != 0 {
			t.Errorf("a function that returns one, handed over itself: cards %v, want none", got)
		}
	})

	// A callback in the own code of a called one that is a function of its own, here by a row
	// that ties it to a route, is not what the called one returns: it has none of the routes
	// that get the result.
	t.Run("a function of its own in the code of a called one", func(t *testing.T) {
		x := newViewFixture()
		routes := x.routes("r", 3)
		factory := x.functionAt(outer, "limiter")
		handler := x.callback(inner, factory, false)
		x.functionEntry("f-handler", inner)
		x.row(10, outer, "", ObjectTieNone, routes[:2], nil)
		x.r.SharedCode.Registrations[0].ResultHanded = true
		x.row(20, inner, "", ObjectTieNone, routes[2:], nil)
		x.add("f-handler", op{file: "auth.js", line: 25, start: 250, end: 258, fn: handler}, "sql-injection", "needs_review")
		if s := SharedCode(x.r); len(s.Cards) != 0 {
			t.Errorf("cards %+v, want none: one route is behind the callback", s.Cards)
		}
	})

	// A row with result_handed counts for the function that the called one returns, with the
	// callback in it and its helper, and for no function that is only written inside the called one.
	t.Run("returned", func(t *testing.T) {
		x := newViewFixture()
		routes := x.routes("r", 2)
		factory := x.functionAt(outer, "limiter")
		returned := x.callback(inner, factory, true)
		callback := x.callback(deep, returned, false)
		stop := x.functionAt(at("auth.js", 750, 800), "onStop")
		x.functionEntry("f-returned", inner)
		x.functionEntry("f-callback", deep)
		x.functionEntry("f-stop", at("auth.js", 750, 800))
		x.row(10, outer, "", ObjectTieNone, routes, nil)
		x.r.SharedCode.Registrations[0].ResultHanded = true
		x.add("f-callback", op{file: "auth.js", line: 35, start: 350, end: 358, fn: callback}, "sql-injection", "needs_review")
		x.add("f-stop", op{file: "auth.js", line: 76, start: 760, end: 768, fn: stop}, "sql-injection", "needs_review")
		// A helper that the callback calls, and one that onStop calls.
		x.function("fn-count", "count")
		x.function("fn-close", "close")
		x.add("f-callback", op{file: "db.js", line: 1, start: 10, end: 18, fn: "fn-count"}, "sql-injection", "needs_review")
		x.add("f-stop", op{file: "db.js", line: 5, start: 50, end: 58, fn: "fn-close"}, "sql-injection", "needs_review")
		got := map[string]map[string]int{}
		for _, c := range SharedCode(x.r).Cards {
			got[c.FunctionID] = c.EntriesBySource
		}
		want := map[string]int{CountSourceRoster: 1, CountSourceTies: 2}
		if len(got) != 2 || !maps.Equal(got[returned], want) || !maps.Equal(got["fn-count"], want) {
			t.Errorf("cards %v, want the returned function and its helper", got)
		}
	})
}
