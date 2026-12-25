package analysis

import (
	"fmt"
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

// TestHomeMixedStatuses: one method that twelve routes reach, at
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

// TestHomeImpact: cards follow the repair rank (the vulnerability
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

// TestProblemAlso covers a mixed problem: entry A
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
