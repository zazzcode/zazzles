package analysis

// This file gives every record of a report one home: the place where the
// report for people shows it and counts it. The home is decided by the
// record's own operation, in one order (BuildHomes): its setting group; else
// the page that includes its file; else the card of the function whose block
// holds it (functionBlocks), when two or more entries stand behind that
// function; else its own entry.
// An operation without a recorded function stands for itself. Nothing here
// is saved: homes, keys and orders are computed when a report is shown.

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/reportversion"
	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// OtherRuleError is the one message for a report whose shared code was saved
// under another rule than the one this build writes. Such a report is not
// read: no cards, view, notice or problem key is derived from it. The Agent's
// reader gives the same text (internal/reportversion).
type OtherRuleError = reportversion.OtherRuleError

// CheckSharedCodeRule returns an OtherRuleError for a report whose shared
// code was saved under another rule, and nil otherwise.
func CheckSharedCodeRule(r *AnalysisReport) error {
	if s := r.SharedCode; s != nil {
		return reportversion.CheckRule(s.Version)
	}
	return nil
}

// Kinds of a home.
const (
	HomeSetting = "setting"
	HomePage    = "page"
	HomeCard    = "card"
	HomeEntry   = "entry"
)

// fileMappingMechanism is the dispatch of an entry that a server opens by
// its file path. Only such an entry can be the direct way into an included
// file.
const fileMappingMechanism = "server_file_mapping"

// Outcome is the result of one record as people read it
// (internal/scanmeaning).
type Outcome = scanmeaning.Outcome

var (
	OutcomeConfirmed     = scanmeaning.OutcomeConfirmed
	OutcomeExposed       = scanmeaning.OutcomeExposed
	OutcomePoorPractice  = scanmeaning.OutcomePoorPractice
	OutcomeReview        = scanmeaning.OutcomeReview
	OutcomeProtected     = scanmeaning.OutcomeProtected
	OutcomeNotApplicable = scanmeaning.OutcomeNotApplicable
)

// OutcomeOf is the outcome of a record. Rows, cards, totals, text and the
// console line all read this one rule.
func OutcomeOf(f Finding) Outcome { return scanmeaning.OutcomeOf(f.RecordType, f.Status) }

// OutcomeCounts counts problems by the column of their worst outcome.
type OutcomeCounts struct {
	Vulnerable, Exposed, PoorPractice, Review, Protected, NotApplicable int
}

// Add counts one problem in the column of its outcome. A value outside the
// six adds to no column, as it has no key and no name (internal/scanmeaning):
// it is never counted as Not applicable, which the page hides until asked.
func (c *OutcomeCounts) Add(o Outcome) {
	switch o {
	case OutcomeConfirmed:
		c.Vulnerable++
	case OutcomeExposed:
		c.Exposed++
	case OutcomePoorPractice:
		c.PoorPractice++
	case OutcomeReview:
		c.Review++
	case OutcomeProtected:
		c.Protected++
	case OutcomeNotApplicable:
		c.NotApplicable++
	}
}

// Active is the number of problems to check: the three repair outcomes and
// Review.
func (c OutcomeCounts) Active() int { return c.Vulnerable + c.Exposed + c.PoorPractice + c.Review }

// Plus adds two counts.
func (c OutcomeCounts) Plus(o OutcomeCounts) OutcomeCounts {
	return OutcomeCounts{c.Vulnerable + o.Vulnerable, c.Exposed + o.Exposed, c.PoorPractice + o.PoorPractice,
		c.Review + o.Review, c.Protected + o.Protected, c.NotApplicable + o.NotApplicable}
}

// CardEligible is the one rule of a card: two or more distinct entries stand
// behind the function (operationSet.relations).
func CardEligible(entriesBehind int) bool { return entriesBehind >= 2 }

// ProblemKey is the identity of one problem, zazzlesProblem/v1
// (internal/scanmeaning).
func ProblemKey(file string, start, end int, primaryType string, target any) string {
	return scanmeaning.ProblemKey(file, start, end, primaryType, target)
}

// PrimaryType is the primary type of a record: its first finding type, else
// the kind of its declared check, else the kind of its use.
func PrimaryType(u *CandidateUse, f Finding) string {
	check := ""
	if u.Check != nil {
		check = u.Check.Kind
	}
	return scanmeaning.PrimaryType(f.TypeIDs, check, u.Kind)
}

// CardID derives the ID of a card: "card:v1:" and the SHA-256 of the compact
// JSON array ["card", function ID] for a function, or ["operation", place ID]
// for a line without a recorded function.
func CardID(functionID, placeID string) string {
	key := []string{"card", functionID}
	if functionID == "" {
		key = []string{"operation", placeID}
	}
	raw, _ := json.Marshal(key)
	sum := sha256.Sum256(raw)
	return "card:v1:" + hex.EncodeToString(sum[:])
}

// Home is where one record is shown and counted. ID is the setting group key,
// the owner entry of a page, the card ID or the entry ID.
type Home struct{ Kind, ID string }

// Operation is one operation of a card or page, with the records at it.
type Operation struct {
	File, SHA256                  string
	StartByte, EndByte, StartLine int
	// PlaceID is the place ID of the operation (SharedPlaceID).
	PlaceID string
	// Use is the index of the first use at the operation, for its text.
	Use     int
	Records []int
	Entries []string
}

// ProblemCaller is one entry behind a problem with its own worst outcome
// and its records there.
type ProblemCaller struct {
	EntryID string
	Worst   Outcome
	Records []int
}

// EvidenceGroup is one group of records of a problem that share their raw
// status, check and value origin. Every record gives its own reason and
// keeps its own evidence; readers show a later record against Records[0],
// the group's first record.
type EvidenceGroup struct {
	Status, Check, Origin string
	Records               []int
}

// Problem is one operation and one primary type at one home, counted once by
// the worst outcome among its records.
type Problem struct {
	// Key is the problem key; "" for a record without a byte range, which is
	// a problem of its own.
	Key                           string
	Home                          Home
	File                          string
	StartByte, EndByte, StartLine int
	Type                          string
	Worst                         Outcome
	// Also are the member outcomes shown beside Worst (scanmeaning.Also):
	// Exposed beside a Vulnerable worst. Words, never a count.
	Also    []Outcome
	Records []int
	Callers []ProblemCaller
	Groups  []EvidenceGroup
	// Operation is the index of the problem's operation in its card's or
	// page's Operations, -1 elsewhere.
	Operation int
}

// Card is one function that two or more entries stand behind, with every
// problem inside it, or one operation when no function is recorded around it.
type Card struct {
	ID, FunctionID, FunctionName string
	Operations                   []Operation
	// Problems are indexes into Homes.Problems in display order: operation
	// by line, then worst outcome, then type.
	Problems []int
	// Entries are the distinct entries that reach its operations, sorted: the
	// roster. Each problem's own are its Callers.
	Entries       []string
	EntriesActive int
	Counts        OutcomeCounts
	Worst         Outcome
}

// SettingsGroup is one group of the settings part: one application, one
// scope, or one setting whose reach is not recorded.
type SettingsGroup struct {
	Key  string
	Home SettingHome
	// Members are the entries the group holds for; MembersKnown is false for
	// a reach without a recorded list.
	Members       []string
	MembersKnown  bool
	Problems      []int
	EntriesActive int
	Counts        OutcomeCounts
	Worst         Outcome
}

// IncludedPage is an operation in a file that one page includes and that one
// other entry opens directly. The page's entry owns every record there.
type IncludedPage struct {
	Operation     Operation
	Owner, Direct string
	Problems      []int
}

// ElsewhereLink is one home outside an entry that holds problems the entry
// reaches: a card, a page or a setting group.
type ElsewhereLink struct {
	Home     Home
	Problems []int
}

// EntryHomes is what one entry shows: its own problems, and the problems it
// reaches whose home is elsewhere.
type EntryHomes struct {
	Problems  []int
	Counts    OutcomeCounts
	Elsewhere []ElsewhereLink
	// ElsewhereCount is the number of distinct problems in Elsewhere.
	ElsewhereCount int
}

// HomeTotals are the figures of the report: problems by part and outcome,
// places and cards, and records.
type HomeTotals struct {
	Settings, Shared, Entries OutcomeCounts
	Places, Cards, Records    int
}

// Reasons a record stays at its entry: its place has a file but no byte
// range or digest the readers accept; its file was read in two versions at a
// place that two or more entries reach; or its entry is not in the report.
// Both readers print one line on such a record.
const (
	NoteNoRange      = "no_range"
	NoteTwoDigests   = "two_digests"
	NoteUnknownEntry = "unknown_entry"
)

// HomeNote names records that stay at their entry for a reason.
type HomeNote struct {
	Kind    string
	Records []int
}

// RankedHome is one home item in the repair order of the whole report
// (scanmeaning.RankRepairHomes): a setting group, a card, or an entry with
// problems of its own. Impact is impact_entries, nil when the item asks for
// no repair or its reach is not recorded; Total is the entries behind it,
// nil when not recorded. Affected are the entries the impact counts
// (scanmeaning.Affects) and Others the further entries behind the item,
// both in the order of the item's entries and both empty without an impact:
// together they are Total. Direct, of an entry only, are the entries that
// open directly a file whose problem at the item's top priority a page of
// the entry owns. They are no entry behind the item and outside Total and
// Impact; the repair is still to verify through them.
type RankedHome struct {
	Kind, ID         string
	Rank             int
	Worst            Outcome
	Impact, Total    *int
	Affected, Others []string
	Direct           []string
}

// Homes is the index of one report: the home of each record, its problems,
// the settings groups, cards and pages in their order, and each entry's
// own and linked problems. A record is a finding index.
type Homes struct {
	// Use is the use index of each finding, joined by use ID in report order.
	Use []int
	// Of and ProblemOf are, for each finding, its home and its problem.
	Of        []Home
	ProblemOf []int
	Problems  []Problem
	// Settings and Cards are in the order of repair_rank.
	Settings []SettingsGroup
	Cards    []Card
	// Repair is every home item in the order of repair_rank, from 1.
	Repair  []RankedHome
	Pages   []IncludedPage
	Entries map[string]*EntryHomes
	Totals  HomeTotals
	Notes   []HomeNote
	// Functions is false for a report written before the functions table:
	// every card is then one line.
	Functions bool

	cardIndex, settingIndex map[string]int
	rankIndex               map[[2]string]int
}

// CardOf returns the card with an ID.
func (h *Homes) CardOf(id string) *Card {
	if i, ok := h.cardIndex[id]; ok {
		return &h.Cards[i]
	}
	return nil
}

// SettingOf returns the setting group with a key.
func (h *Homes) SettingOf(key string) *SettingsGroup {
	if i, ok := h.settingIndex[key]; ok {
		return &h.Settings[i]
	}
	return nil
}

// NoteOf returns the kind of the note on a record, or "".
func (h *Homes) NoteOf(record int) string {
	for _, n := range h.Notes {
		if _, ok := slices.BinarySearch(n.Records, record); ok {
			return n.Kind
		}
	}
	return ""
}

// First is the item the report leads with ("Start here"): the item of
// rank 1 when it asks for a repair or an investigation, nil otherwise.
func (h *Homes) First() *RankedHome {
	if len(h.Repair) == 0 || scanmeaning.TierOf(h.Repair[0].Worst) == scanmeaning.TierContext {
		return nil
	}
	return &h.Repair[0]
}

// RankOf returns the ranked item of a kind (scanmeaning.HomeSetting,
// HomeCard or HomeRoute) and ID, nil for none.
func (h *Homes) RankOf(kind, id string) *RankedHome {
	if i, ok := h.rankIndex[[2]string{kind, id}]; ok {
		return &h.Repair[i]
	}
	return nil
}

// CallerOf returns an entry's caller row of a problem.
func (p *Problem) CallerOf(entry string) (ProblemCaller, bool) {
	i, ok := slices.BinarySearchFunc(p.Callers, entry, func(c ProblemCaller, id string) int { return strings.Compare(c.EntryID, id) })
	if !ok {
		return ProblemCaller{}, false
	}
	return p.Callers[i], true
}

// BuildHomes gives every record of a report after Enrich one home. It reads
// saved fields only and never grouped_into, prose or names: it is a pure
// function of the report and gives equal output for shuffled records.
func BuildHomes(r *AnalysisReport) (*Homes, error) {
	if err := CheckSharedCodeRule(r); err != nil {
		return nil, err
	}
	h := &Homes{Functions: r.Functions != nil, Entries: map[string]*EntryHomes{}, cardIndex: map[string]int{}, settingIndex: map[string]int{},
		rankIndex: map[[2]string]int{}}
	if err := joinFindings(r, h); err != nil {
		return nil, err
	}
	n := len(r.Findings)
	h.Of, h.ProblemOf = make([]Home, n), make([]int, n)
	use := func(i int) *CandidateUse { return &r.Uses[h.Use[i]] }
	for _, e := range r.Entries {
		h.Entries[e.ID] = &EntryHomes{}
	}
	notes := map[string][]int{}
	// own names a setting problem without a range: its finding ID and its
	// occurrence among the records of that ID, ordered by their own fields,
	// never by their index in the report.
	own := rangelessSettingNames(r, h.Use)

	// 1. Settings beyond one entry.
	settings := PartitionSettings(r)
	settingHome := make([]*SettingHome, n)
	for i := range n {
		if s, ok := settings[use(i).ID]; ok && s.Kind != SettingEntry {
			settingHome[i] = &s
		}
	}

	// 2. Operations: every other record that is no setting, at a source span,
	// of a known entry, quiet ones included. Its card or page comes from the
	// saved index, or from the rule when no shared code is recorded.
	set := collectOperations(r, h.Use, notes)
	functions := map[string]EnclosingFunction{}
	for _, f := range r.Functions {
		functions[f.ID] = f
	}
	var relations map[string]operationRelation
	if r.SharedCode != nil {
		relations = savedRelations(r.SharedCode)
	} else {
		relations = set.relations(r, h.Use, functions)
	}
	cards := map[string]*Card{}
	// single marks the records on a card whose operation one entry reaches.
	single := make([]bool, n)
	for _, k := range set.order {
		o := set.ops[k]
		if len(o.records) == 0 {
			continue
		}
		if len(o.digests) > 1 {
			if CardEligible(len(o.entries)) {
				notes[NoteTwoDigests] = append(notes[NoteTwoDigests], o.records...)
			}
			continue
		}
		op := newOperation(r, h.Use, o)
		rel, ok := relations[op.PlaceID]
		if !ok {
			continue
		}
		if rel.owner != "" {
			h.Pages = append(h.Pages, IncludedPage{Operation: op, Owner: rel.owner, Direct: rel.direct})
			for _, i := range o.records {
				h.Of[i] = Home{HomePage, rel.owner}
			}
			continue
		}
		c := cards[rel.card]
		if c == nil {
			c = &Card{ID: rel.card, FunctionID: rel.function, FunctionName: functions[rel.function].Name}
			cards[rel.card] = c
		}
		c.Operations = append(c.Operations, op)
		c.Entries = append(c.Entries, op.Entries...)
		for _, i := range o.records {
			h.Of[i], single[i] = Home{HomeCard, rel.card}, len(op.Entries) == 1
		}
	}

	// 3. Everything else stays at its own entry. Keys and problems.
	type problemKey struct{ kind, id, key string }
	byKey := map[problemKey]int{}
	for i := range n {
		u, f := use(i), r.Findings[i]
		s := u.Sink.Span
		typ := PrimaryType(u, f)
		var target any
		switch {
		case settingHome[i] != nil:
			target = SettingTarget(*settingHome[i])
		case h.Of[i].Kind == "":
			h.Of[i] = Home{HomeEntry, u.EntryID}
			target = u.EntryID
		case h.Of[i].Kind == HomePage:
			target = h.Of[i].ID
		case single[i]:
			// The key names the operation and the one entry that reaches it, on a
			// card as at the entry: a card moves a problem and never renames it.
			target = u.EntryID
		}
		key := ""
		if scanmeaning.Located(s.File, s.StartByte, s.EndByte) {
			key = ProblemKey(s.File, s.StartByte, s.EndByte, typ, target)
		}
		if settingHome[i] != nil {
			name := key
			if name == "" {
				// A setting without a range is a problem and a group of its own.
				name = own[i]
			}
			h.Of[i] = Home{HomeSetting, SettingGroupKey(*settingHome[i], name)}
		}
		pk := problemKey{h.Of[i].Kind, h.Of[i].ID, key}
		p, seen := byKey[pk]
		if !seen || key == "" {
			p = len(h.Problems)
			byKey[pk] = p
			h.Problems = append(h.Problems, Problem{Key: key, Home: h.Of[i], File: s.File, StartByte: s.StartByte, EndByte: s.EndByte,
				StartLine: s.StartLine, Type: typ, Worst: OutcomeNotApplicable, Operation: -1})
		}
		h.Problems[p].Records = append(h.Problems[p].Records, i)
	}
	for p := range h.Problems {
		finishProblem(r, h, &h.Problems[p])
	}
	// Problems in one fixed order, independent of the order of records.
	order := make([]int, len(h.Problems))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int { return compareProblems(r, &h.Problems[a], &h.Problems[b]) })
	sorted := make([]Problem, len(order))
	for to, from := range order {
		sorted[to] = h.Problems[from]
		for _, i := range sorted[to].Records {
			h.ProblemOf[i] = to
		}
	}
	h.Problems = sorted

	// 4. Cards, pages and setting groups take their problems.
	for _, c := range cards {
		slices.SortFunc(c.Operations, compareOperations)
		slices.Sort(c.Entries)
		c.Entries = slices.Compact(c.Entries)
	}
	groups := map[string]*SettingsGroup{}
	for p := range h.Problems {
		pr := &h.Problems[p]
		switch pr.Home.Kind {
		case HomeCard:
			c := cards[pr.Home.ID]
			pr.Operation = operationIndex(c.Operations, pr)
			c.Problems = append(c.Problems, p)
		case HomePage:
			for x := range h.Pages {
				pg := &h.Pages[x]
				if pg.Owner == pr.Home.ID && pg.Operation.File == pr.File && pg.Operation.StartByte == pr.StartByte && pg.Operation.EndByte == pr.EndByte {
					pg.Problems = append(pg.Problems, p)
					pr.Operation = 0
				}
			}
		case HomeSetting:
			g := groups[pr.Home.ID]
			if g == nil {
				sh := *settingHome[pr.Records[0]]
				g = &SettingsGroup{Key: pr.Home.ID, Home: sh}
				g.Members, g.MembersKnown = settingMembers(r, sh)
				groups[pr.Home.ID] = g
			}
			g.Problems = append(g.Problems, p)
		}
	}
	for _, c := range cards {
		slices.SortStableFunc(c.Problems, func(a, b int) int {
			x, y := &h.Problems[a], &h.Problems[b]
			return cmp.Or(cmp.Compare(x.Operation, y.Operation), cmp.Compare(x.Worst.Priority(), y.Worst.Priority()), strings.Compare(x.Type, y.Type), strings.Compare(x.Key, y.Key))
		})
		c.Worst = OutcomeNotApplicable
		active := map[string]bool{}
		for _, p := range c.Problems {
			pr := &h.Problems[p]
			c.Counts.Add(pr.Worst)
			c.Worst = scanmeaning.Worst(c.Worst, pr.Worst)
			for _, caller := range pr.Callers {
				if caller.Worst.Active() {
					active[caller.EntryID] = true
				}
			}
		}
		c.EntriesActive = len(active)
		h.Cards = append(h.Cards, *c)
	}
	for _, g := range groups {
		slices.SortStableFunc(g.Problems, func(a, b int) int {
			x, y := &h.Problems[a], &h.Problems[b]
			return cmp.Or(cmp.Compare(x.Worst.Priority(), y.Worst.Priority()), strings.Compare(x.File, y.File), cmp.Compare(x.StartByte, y.StartByte), cmp.Compare(x.EndByte, y.EndByte), strings.Compare(x.Type, y.Type), strings.Compare(x.Key, y.Key))
		})
		g.Worst = OutcomeNotApplicable
		for _, p := range g.Problems {
			g.Counts.Add(h.Problems[p].Worst)
			g.Worst = scanmeaning.Worst(g.Worst, h.Problems[p].Worst)
		}
		if g.Counts.Active() > 0 {
			g.EntriesActive = len(g.Members)
		}
		h.Settings = append(h.Settings, *g)
	}
	if err := rankHomes(h); err != nil {
		return nil, err
	}
	slices.SortFunc(h.Pages, func(a, b IncludedPage) int {
		return cmp.Or(strings.Compare(a.Owner, b.Owner), compareOperations(a.Operation, b.Operation))
	})
	for i, c := range h.Cards {
		h.cardIndex[c.ID] = i
	}
	for i, g := range h.Settings {
		h.settingIndex[g.Key] = i
	}
	for i, it := range h.Repair {
		h.rankIndex[[2]string{it.Kind, it.ID}] = i
	}

	// 5. Entries: own problems, and links to what is shown elsewhere.
	entry := func(id string) *EntryHomes {
		e := h.Entries[id]
		if e == nil {
			e = &EntryHomes{}
			h.Entries[id] = e
		}
		return e
	}
	// Pages of one owner come together: an entry that opens several of its
	// included files directly has one link to that page.
	link := func(id string, home Home, problems []int) {
		e := entry(id)
		e.ElsewhereCount += len(problems)
		if n := len(e.Elsewhere); n > 0 && e.Elsewhere[n-1].Home == home {
			e.Elsewhere[n-1].Problems = append(slices.Clip(e.Elsewhere[n-1].Problems), problems...)
			return
		}
		e.Elsewhere = append(e.Elsewhere, ElsewhereLink{Home: home, Problems: problems})
	}
	for p := range h.Problems {
		pr := &h.Problems[p]
		switch pr.Home.Kind {
		case HomeEntry, HomePage:
			e := entry(pr.Home.ID)
			e.Problems = append(e.Problems, p)
			e.Counts.Add(pr.Worst)
			h.Totals.Entries.Add(pr.Worst)
		case HomeCard:
			h.Totals.Shared.Add(pr.Worst)
		case HomeSetting:
			h.Totals.Settings.Add(pr.Worst)
		}
	}
	for _, g := range h.Settings {
		for _, id := range g.Members {
			link(id, Home{HomeSetting, g.Key}, g.Problems)
		}
	}
	for _, c := range h.Cards {
		for _, id := range c.Entries {
			var reached []int
			for _, p := range c.Problems {
				if _, ok := h.Problems[p].CallerOf(id); ok {
					reached = append(reached, p)
				}
			}
			link(id, Home{HomeCard, c.ID}, reached)
		}
		h.Totals.Places += len(c.Operations)
	}
	for _, pg := range h.Pages {
		var reached []int
		for _, p := range pg.Problems {
			if _, ok := h.Problems[p].CallerOf(pg.Direct); ok {
				reached = append(reached, p)
			}
		}
		if len(reached) > 0 {
			link(pg.Direct, Home{HomePage, pg.Owner}, reached)
		}
	}
	h.Totals.Cards, h.Totals.Records = len(h.Cards), n
	for _, kind := range []string{NoteNoRange, NoteTwoDigests, NoteUnknownEntry} {
		if list := notes[kind]; len(list) > 0 {
			slices.Sort(list)
			h.Notes = append(h.Notes, HomeNote{Kind: kind, Records: slices.Compact(list)})
		}
	}
	return h, nil
}

// rangelessSettingNames names each setting record without a byte range by
// its saved fields (scanmeaning.SettingRecordName), so that the name does not
// change when the records are reordered.
func rangelessSettingNames(r *AnalysisReport, uses []int) map[int]string {
	var at []int
	var records []scanmeaning.SettingRecord
	for i, f := range r.Findings {
		u := &r.Uses[uses[i]]
		s := u.Sink.Span
		if u.Configuration != nil && !scanmeaning.Located(s.File, s.StartByte, s.EndByte) {
			at = append(at, i)
			records = append(records, scanmeaning.SettingRecord{FindingID: f.ID, UseID: u.ID, EntryID: u.EntryID,
				InvocationContextID: u.InvocationContextID, File: s.File, StartLine: s.StartLine, SinkText: u.Sink.Text})
		}
	}
	names := make(map[int]string, len(at))
	for n, name := range scanmeaning.SettingRecordName(records) {
		names[at[n]] = name
	}
	return names
}

// finishProblem sets a problem's worst outcome, its callers and its groups.
func finishProblem(r *AnalysisReport, h *Homes, p *Problem) {
	callers := map[string]*ProblemCaller{}
	type groupKey struct{ status, check, origin string }
	groups := map[groupKey]*EvidenceGroup{}
	for _, i := range p.Records {
		f, u := r.Findings[i], &r.Uses[h.Use[i]]
		o := OutcomeOf(f)
		p.Worst = scanmeaning.Worst(p.Worst, o)
		c := callers[u.EntryID]
		if c == nil {
			c = &ProblemCaller{EntryID: u.EntryID, Worst: o}
			callers[u.EntryID] = c
		}
		c.Worst = scanmeaning.Worst(c.Worst, o)
		c.Records = append(c.Records, i)
		k := groupKey{f.Status, recordCheck(u), originKey(u)}
		g := groups[k]
		if g == nil {
			g = &EvidenceGroup{Status: k.status, Check: k.check, Origin: k.origin}
			groups[k] = g
		}
		g.Records = append(g.Records, i)
	}
	byFinding := func(a, b int) int {
		return cmp.Or(strings.Compare(r.Findings[a].ID, r.Findings[b].ID), cmp.Compare(a, b))
	}
	slices.SortFunc(p.Records, byFinding)
	p.Also = p.Also[:0]
	for _, i := range p.Records {
		if o := OutcomeOf(r.Findings[i]); scanmeaning.Also(p.Worst, o) && !slices.Contains(p.Also, o) {
			p.Also = append(p.Also, o)
		}
	}
	slices.SortFunc(p.Also, scanmeaning.CompareOutcomes)
	p.Callers = p.Callers[:0]
	for _, c := range callers {
		slices.SortFunc(c.Records, byFinding)
		p.Callers = append(p.Callers, *c)
	}
	slices.SortFunc(p.Callers, func(a, b ProblemCaller) int { return strings.Compare(a.EntryID, b.EntryID) })
	p.Groups = p.Groups[:0]
	for _, g := range groups {
		slices.SortFunc(g.Records, byFinding)
		p.Groups = append(p.Groups, *g)
	}
	slices.SortFunc(p.Groups, func(a, b EvidenceGroup) int {
		return cmp.Or(scanmeaning.CompareOutcomes(OutcomeOf(r.Findings[a.Records[0]]), OutcomeOf(r.Findings[b.Records[0]])), strings.Compare(a.Status, b.Status),
			strings.Compare(a.Check, b.Check), strings.Compare(a.Origin, b.Origin), byFinding(a.Records[0], b.Records[0]))
	})
}

// recordCheck is the check a record answers: the setting check, the declared
// check, or none.
func recordCheck(u *CandidateUse) string {
	switch {
	case u.Configuration != nil:
		return u.Configuration.Check
	case u.Check != nil:
		return u.Check.ID
	}
	return ""
}

// originKey is the sorted set of a record's value origins: for each
// dependency its sink slot, source kind, file, digest and byte range. ""
// means the origin is not recorded.
func originKey(u *CandidateUse) string {
	var parts []string
	for _, d := range u.Dependencies {
		raw, _ := json.Marshal([]any{d.SinkSlot, d.Source.Kind, d.Source.Span.File, d.Source.SHA256, d.Source.Span.StartByte, d.Source.Span.EndByte})
		parts = append(parts, string(raw))
	}
	slices.Sort(parts)
	return strings.Join(slices.Compact(parts), ",")
}

var homeKindRank = map[string]int{HomeSetting: 0, HomeCard: 1, HomePage: 2, HomeEntry: 3}

func compareProblems(r *AnalysisReport, a, b *Problem) int {
	return cmp.Or(cmp.Compare(homeKindRank[a.Home.Kind], homeKindRank[b.Home.Kind]), strings.Compare(a.Home.ID, b.Home.ID),
		strings.Compare(a.File, b.File), cmp.Compare(a.StartByte, b.StartByte), cmp.Compare(a.EndByte, b.EndByte),
		strings.Compare(a.Type, b.Type), strings.Compare(a.Key, b.Key), strings.Compare(r.Findings[a.Records[0]].ID, r.Findings[b.Records[0]].ID))
}

func compareOperationKeys(a, b OperationKey) int {
	return cmp.Or(strings.Compare(a.File, b.File), cmp.Compare(a.StartByte, b.StartByte), cmp.Compare(a.EndByte, b.EndByte))
}

func compareOperations(a, b Operation) int {
	return cmp.Or(strings.Compare(a.File, b.File), cmp.Compare(a.StartLine, b.StartLine), cmp.Compare(a.StartByte, b.StartByte), cmp.Compare(a.EndByte, b.EndByte))
}

func operationIndex(ops []Operation, p *Problem) int {
	for i, o := range ops {
		if o.File == p.File && o.StartByte == p.StartByte && o.EndByte == p.EndByte {
			return i
		}
	}
	return -1
}

// rankHomes ranks every setting group, card and entry with problems of its
// own over the whole report (scanmeaning.RankRepairHomes), the same items
// and the same rule as the Agent's repair_order, and puts the settings and
// the cards in that order. An entry's own problems are those of its entry
// home and of the pages it owns.
func rankHomes(h *Homes) error {
	var items []RankedHome
	// add ranks one item. entries are the entries behind it (not recorded
	// when known is false) and own gives each its worst outcome there.
	add := func(kind, id string, worst Outcome, entries []string, known bool, own func(entry string) (Outcome, bool)) error {
		it := RankedHome{Kind: kind, ID: id, Worst: worst}
		if !known {
			items = append(items, it)
			return nil
		}
		total := len(entries)
		it.Total = &total
		outcomes := make([]Outcome, len(entries))
		for n, entry := range entries {
			o, ok := own(entry)
			if !ok {
				return errors.New("an entry behind a " + kind + " has no outcome there")
			}
			outcomes[n] = o
		}
		if n, ok := scanmeaning.ImpactEntries(worst, true, slices.Values(outcomes)); ok {
			it.Impact = &n
			for k, entry := range entries {
				if scanmeaning.Affects(worst, outcomes[k]) {
					it.Affected = append(it.Affected, entry)
				} else {
					it.Others = append(it.Others, entry)
				}
			}
		}
		items = append(items, it)
		return nil
	}
	for _, g := range h.Settings {
		// A setting holds for all of its members alike.
		if err := add(scanmeaning.HomeSetting, g.Key, g.Worst, g.Members, g.MembersKnown, func(string) (Outcome, bool) { return g.Worst, true }); err != nil {
			return err
		}
	}
	for _, c := range h.Cards {
		worst := map[string]Outcome{}
		for _, p := range c.Problems {
			for _, caller := range h.Problems[p].Callers {
				if o, ok := worst[caller.EntryID]; ok {
					caller.Worst = scanmeaning.Worst(o, caller.Worst)
				}
				worst[caller.EntryID] = caller.Worst
			}
		}
		if err := add(scanmeaning.HomeCard, c.ID, c.Worst, c.Entries, true, func(entry string) (Outcome, bool) { o, ok := worst[entry]; return o, ok }); err != nil {
			return err
		}
	}
	own := map[string]Outcome{}
	for _, p := range h.Problems {
		if p.Home.Kind == HomeEntry || p.Home.Kind == HomePage {
			o, ok := own[p.Home.ID]
			if !ok {
				o = OutcomeNotApplicable
			}
			own[p.Home.ID] = scanmeaning.Worst(o, p.Worst)
		}
	}
	for id, worst := range own {
		if err := add(scanmeaning.HomeRoute, id, worst, []string{id}, true, func(string) (Outcome, bool) { return worst, true }); err != nil {
			return err
		}
		if it := &items[len(items)-1]; it.Impact != nil {
			for _, pg := range h.Pages {
				if pg.Owner == id && !slices.Contains(it.Direct, pg.Direct) &&
					slices.ContainsFunc(pg.Problems, func(p int) bool { return scanmeaning.Affects(worst, h.Problems[p].Worst) }) {
					it.Direct = append(it.Direct, pg.Direct)
				}
			}
			slices.Sort(it.Direct)
		}
	}
	homes := make([]scanmeaning.RepairHome, len(items))
	for n, it := range items {
		homes[n] = scanmeaning.RepairHome{Kind: it.Kind, ID: it.ID, Worst: it.Worst, ImpactKnown: it.Impact != nil}
		if it.Impact != nil {
			homes[n].Impact = *it.Impact
		}
	}
	ranks, err := scanmeaning.RankRepairHomes(homes)
	if err != nil {
		return err
	}
	for n := range items {
		items[n].Rank = ranks[n]
	}
	slices.SortFunc(items, func(a, b RankedHome) int { return cmp.Compare(a.Rank, b.Rank) })
	h.Repair = items
	// The settings and the cards take the order of their ranks; no second
	// comparator decides it.
	settings, cards := map[string]SettingsGroup{}, map[string]Card{}
	for _, g := range h.Settings {
		settings[g.Key] = g
	}
	for _, c := range h.Cards {
		cards[c.ID] = c
	}
	h.Settings, h.Cards = h.Settings[:0], h.Cards[:0]
	for _, it := range items {
		switch it.Kind {
		case scanmeaning.HomeSetting:
			h.Settings = append(h.Settings, settings[it.ID])
		case scanmeaning.HomeCard:
			h.Cards = append(h.Cards, cards[it.ID])
		}
	}
	return nil
}

// settingMembers lists the entries a setting group holds for: the members of
// its application, or the listed members of a group. Any other reach has no
// recorded list.
func settingMembers(r *AnalysisReport, s SettingHome) ([]string, bool) {
	switch {
	case s.Kind == SettingApplication && s.ApplicationID != "":
		for _, a := range r.Applications {
			if a.ID == s.ApplicationID {
				return slices.Clone(a.EntryIDs), true
			}
		}
	case s.Kind == SettingGroup && len(s.EntryIDs) > 0:
		ids := slices.Clone(s.EntryIDs)
		slices.Sort(ids)
		return ids, true
	}
	return nil, false
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// pageEvidence indexes the entries that a server opens by their file: the
// files each one maps, with the digest and range of its callable, and the
// file it is registered in.
type pageEvidence struct {
	mapped map[string][]Evidence // entry -> callables of its file-mapping dispatch
	files  map[string]string     // entry -> file of its registration
	pages  map[string]bool       // entries with a file-mapping dispatch
}

func pageIndex(r *AnalysisReport) pageEvidence {
	callables := make(map[string]Evidence, len(r.Callables))
	for _, c := range r.Callables {
		callables[c.ID] = c.Definition
	}
	origins := make(map[string]string, len(r.Registrations))
	for _, reg := range r.Registrations {
		origins[reg.ID] = reg.Origin.Span.File
	}
	ev := pageEvidence{mapped: map[string][]Evidence{}, files: map[string]string{}, pages: map[string]bool{}}
	for _, e := range r.Entries {
		if _, seen := ev.files[e.ID]; !seen {
			ev.files[e.ID] = e.Location.Span.File
		}
	}
	for _, b := range r.DispatchBindings {
		if b.Mechanism != fileMappingMechanism {
			continue
		}
		ev.pages[b.EntryID] = true
		if c, ok := callables[b.CallableID]; ok && origins[b.RegistrationID] == c.Span.File {
			ev.mapped[b.EntryID] = append(ev.mapped[b.EntryID], c)
		}
	}
	return ev
}

// owner returns the page that owns an operation reached by exactly two
// entries: one entry opens the operation's file directly (a file-mapping
// dispatch whose callable holds the operation at the same digest, registered
// in that file) and the other is a page registered in another file. Any other
// case has no owner and stays a card.
func (ev pageEvidence) owner(op Operation) (owner, direct string, ok bool) {
	if len(op.Entries) != 2 {
		return "", "", false
	}
	found := 0
	for x := range 2 {
		d, o := op.Entries[x], op.Entries[1-x]
		holds := slices.ContainsFunc(ev.mapped[d], func(c Evidence) bool {
			return c.Span.File == op.File && c.SHA256 == op.SHA256 && c.Span.StartByte <= op.StartByte && op.EndByte <= c.Span.EndByte
		})
		if holds && ev.pages[o] && ev.files[o] != op.File {
			owner, direct = o, d
			found++
		}
	}
	return owner, direct, found == 1
}

// joinFindings joins each finding to its use by use ID. A use ID is unique
// in a report: ValidateUses refuses a repeated one in a fresh report and the
// saved report's reader in a saved one; a report built otherwise gets no
// homes.
func joinFindings(r *AnalysisReport, h *Homes) error {
	h.Use = make([]int, len(r.Findings))
	uses := make(map[string]int, len(r.Uses))
	for i := range r.Uses {
		if _, repeated := uses[r.Uses[i].ID]; repeated {
			return errors.New("a use ID is repeated")
		}
		uses[r.Uses[i].ID] = i
	}
	for i := range r.Findings {
		u, ok := uses[r.Findings[i].UseID]
		if !ok {
			return errors.New("finding lacks its contextual use")
		}
		h.Use[i] = u
	}
	return nil
}

// operationRecords are the records of one operation that are no setting and
// whose entry is known. Digests holds the file digest of every record at the
// operation, settings included: an operation read in two versions has no
// home of its own.
type operationRecords struct {
	key     OperationKey
	records []int
	entries map[string]bool
	digests map[string]bool
	fn      string
}

// operationSet is every operation of a report in file and byte order.
type operationSet struct {
	ops   map[OperationKey]*operationRecords
	order []OperationKey
}

// collectOperations collects the operations of a report's records: the one
// collector of the homes (BuildHomes) and of the saved index (SharedCode).
// A record of an unknown entry or with a file but no range the readers
// accept is noted when notes is not nil.
func collectOperations(r *AnalysisReport, uses []int, notes map[string][]int) operationSet {
	known := make(map[string]bool, len(r.Entries))
	for _, e := range r.Entries {
		known[e.ID] = true
	}
	set := operationSet{ops: map[OperationKey]*operationRecords{}}
	at := func(k OperationKey) *operationRecords {
		o := set.ops[k]
		if o == nil {
			o = &operationRecords{key: k, entries: map[string]bool{}, digests: map[string]bool{}}
			set.ops[k] = o
			set.order = append(set.order, k)
		}
		return o
	}
	note := func(kind string, i int) {
		if notes != nil {
			notes[kind] = append(notes[kind], i)
		}
	}
	for i := range r.Findings {
		u := &r.Uses[uses[i]]
		k, ok := OperationOf(u)
		if u.Configuration != nil {
			// A setting is no member of an operation; its digest still
			// names the version of the file read at that place.
			if ok && known[u.EntryID] {
				at(k).digests[u.Sink.SHA256] = true
			}
			continue
		}
		if !known[u.EntryID] {
			note(NoteUnknownEntry, i)
			continue
		}
		if !ok {
			// A record whose place has a file but no range or digest the
			// readers accept cannot be shared: it stays at its entry.
			if u.Sink.Span.File != "" {
				note(NoteNoRange, i)
			}
			continue
		}
		o := at(k)
		o.records = append(o.records, i)
		o.entries[u.EntryID] = true
		o.digests[u.Sink.SHA256] = true
		if o.fn == "" && u.FunctionID != "" {
			o.fn = u.FunctionID
		}
	}
	slices.SortFunc(set.order, compareOperationKeys)
	return set
}

// newOperation is the operation of a group of records, described by its
// first use in report order.
func newOperation(r *AnalysisReport, uses []int, o *operationRecords) Operation {
	first := slices.MinFunc(o.records, func(a, b int) int { return cmp.Compare(uses[a], uses[b]) })
	s := r.Uses[uses[first]].Sink
	return Operation{File: s.Span.File, SHA256: s.SHA256, StartByte: s.Span.StartByte, EndByte: s.Span.EndByte, StartLine: s.Span.StartLine,
		PlaceID: SharedPlaceID(SharedRoleOperation, s.Span, s.SHA256), Use: uses[first], Records: slices.Clone(o.records), Entries: sortedKeys(o.entries)}
}

// operationRelation is the home of one operation place: a card and its
// function, or an included page with its owner and direct entry. A card's
// place also keeps the entries behind it by source (rule 5): the entries that
// reach it (roster), and the ties and the settled entries that stand behind it
// (RegistrationView.BehindOperation).
type operationRelation struct {
	card, function      string
	owner, direct       string
	roster, ties, model []string
}

// functionGroup is the operations of one function's block, the unit of a card,
// or one operation without a recorded function. roster and behind are the
// entries that reach it and all entries behind it, both without the function
// entries of the block itself: a function and its callbacks are no caller of it.
type functionGroup struct {
	function string
	ops      []Operation
	places   []operationRelation
	roster   map[string]bool
	behind   map[string]bool
}

// eligible reports a group with a card: two or more entries behind the
// function, or an operation in it that two or more entries reach, whichever
// they are, since the one problem there has no single entry to stay at.
func (g *functionGroup) eligible() bool {
	return CardEligible(len(g.behind)) || slices.ContainsFunc(g.ops, func(op Operation) bool { return CardEligible(len(op.Entries)) })
}

// relations decides, once, the home of each operation of a report that does
// not stay at its entry, keyed by place ID.
//
// The unit is the function whose block holds the operation (functionBlocks; 07
// section 4, "One card per function"): two or more distinct
// entries behind the function, joined over all of its operations, put every
// operation inside it on its one card. An operation without a recorded
// function is a unit of its own. The entries behind an operation are those
// that reach it and those that stand behind it by a registration
// (BehindOperation). A tie by the same object alone counts for no home.
//
// A function reached by exactly the two entries of an included page is on no
// card: the page owns the operations that both reach, and an operation that
// one of them reaches stays at that entry. This reads the entries that reach
// the function only.
func (set operationSet) relations(r *AnalysisReport, uses []int, functions map[string]EnclosingFunction) map[string]operationRelation {
	pages := pageIndex(r)
	view := BuildRegistrationView(r)
	blocks := view.blocks
	groups := map[string]*functionGroup{}
	var order []string
	for _, k := range set.order {
		o := set.ops[k]
		if len(o.records) == 0 || len(o.digests) != 1 {
			continue
		}
		op := newOperation(r, uses, o)
		fn := o.fn
		if _, ok := functions[fn]; !ok {
			fn = ""
		}
		inner := fn
		fn = blocks.root(fn)
		card := CardID(fn, op.PlaceID)
		g := groups[card]
		if g == nil {
			g = &functionGroup{function: fn, roster: map[string]bool{}, behind: map[string]bool{}}
			groups[card] = g
			order = append(order, card)
		}
		place := operationRelation{card: card, function: fn, roster: op.Entries}
		place.ties, place.model = view.BehindOperation(inner, op.Entries)
		g.ops, g.places = append(g.ops, op), append(g.places, place)
		for _, id := range op.Entries {
			if !blocks.own(id, fn) {
				g.roster[id], g.behind[id] = true, true
			}
		}
		for _, id := range slices.Concat(place.ties, place.model) {
			if !blocks.own(id, fn) {
				g.behind[id] = true
			}
		}
	}
	out := map[string]operationRelation{}
	for _, card := range order {
		g := groups[card]
		if owner, direct, ok := pages.owns(g); ok {
			for _, op := range g.ops {
				if len(op.Entries) == 2 {
					out[op.PlaceID] = operationRelation{owner: owner, direct: direct}
				}
			}
			continue
		}
		if !g.eligible() {
			continue
		}
		for n, op := range g.ops {
			out[op.PlaceID] = g.places[n]
		}
	}
	return out
}

// owns returns the page that owns every operation of a function (owner), read
// with the entries that reach the function. Its two entries are the only ones
// that reach an operation together.
func (ev pageEvidence) owns(g *functionGroup) (owner, direct string, ok bool) {
	roster := sortedKeys(g.roster)
	for n, op := range g.ops {
		if len(op.Entries) > 1 && !slices.Equal(op.Entries, roster) {
			return "", "", false
		}
		op.Entries = roster
		o, d, held := ev.owner(op)
		if !held || n > 0 && (o != owner || d != direct) {
			return "", "", false
		}
		owner, direct = o, d
	}
	return owner, direct, true
}

// cardSources gives the sources of a card that hold an entry, sorted, and the
// number of distinct entries from each (design 2.5): every card names the
// roster, and a card inside a registered definition also its ties and the
// entries a model answer settles.
func cardSources(behind map[string]map[string]bool) ([]string, map[string]int) {
	sources, counts := []string{}, map[string]int{}
	for _, source := range []string{CountSourceModel, CountSourceRoster, CountSourceTies} {
		if n := len(behind[source]); n > 0 {
			sources = append(sources, source)
			counts[source] = n
		}
	}
	return sources, counts
}

// savedRelations reads the homes of a saved index, keyed by place ID.
func savedRelations(s *SharedCodeReport) map[string]operationRelation {
	out := make(map[string]operationRelation, len(s.IncludedPages))
	for _, c := range s.Cards {
		for _, id := range c.PlaceIDs {
			out[id] = operationRelation{card: c.ID, function: c.FunctionID}
		}
	}
	for _, p := range s.IncludedPages {
		out[p.PlaceID] = operationRelation{owner: p.OwnerEntryID, direct: p.DirectEntryID}
	}
	return out
}

// sharedRelationSet is the card index of a report: its relations by place.
type sharedRelationSet map[string]operationRelation

// sharedRelations computes the card index of a report from its records.
func sharedRelations(r *AnalysisReport) sharedRelationSet {
	h := &Homes{}
	if r == nil || joinFindings(r, h) != nil {
		return nil
	}
	functions := make(map[string]EnclosingFunction, len(r.Functions))
	for _, f := range r.Functions {
		functions[f.ID] = f
	}
	return collectOperations(r, h.Use, nil).relations(r, h.Use, functions)
}

// saved serializes the index: cards by ID, each with its places by ID and the
// entries behind it by source, and included pages by place ID. Both are
// arrays, possibly empty.
func (rel sharedRelationSet) saved() ([]SharedCard, []SharedIncludedPage) {
	cards, pages := []SharedCard{}, []SharedIncludedPage{}
	byID := map[string]int{}
	var behind []map[string]map[string]bool
	for place, x := range rel {
		if x.owner != "" {
			pages = append(pages, SharedIncludedPage{PlaceID: place, OwnerEntryID: x.owner, DirectEntryID: x.direct})
			continue
		}
		n, ok := byID[x.card]
		if !ok {
			n = len(cards)
			byID[x.card] = n
			cards = append(cards, SharedCard{ID: x.card, FunctionID: x.function, PlaceIDs: []string{}})
			behind = append(behind, map[string]map[string]bool{CountSourceModel: {}, CountSourceRoster: {}, CountSourceTies: {}})
		}
		cards[n].PlaceIDs = append(cards[n].PlaceIDs, place)
		for source, ids := range map[string][]string{CountSourceModel: x.model, CountSourceRoster: x.roster, CountSourceTies: x.ties} {
			for _, id := range ids {
				behind[n][source][id] = true
			}
		}
	}
	for i := range cards {
		slices.Sort(cards[i].PlaceIDs)
		cards[i].CountSources, cards[i].EntriesBySource = cardSources(behind[i])
	}
	slices.SortFunc(cards, func(a, b SharedCard) int { return strings.Compare(a.ID, b.ID) })
	slices.SortFunc(pages, func(a, b SharedIncludedPage) int { return strings.Compare(a.PlaceID, b.PlaceID) })
	return cards, pages
}
