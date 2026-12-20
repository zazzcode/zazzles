package codescan

// This file gives every record of a report its one home, counts the problems
// at each home and puts the homes in repair order. It follows the saved cards
// and included pages and never builds one; what a saved value means comes
// from internal/scanmeaning. The packet, repair_order and scan-index all read
// this one index.

import (
	"cmp"
	"encoding/json"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// Item kinds of repair_order, in the order of repair_rank.
const (
	repairSetting = "setting"
	repairCard    = "card"
	repairRoute   = "route"
)

var repairKindRank = map[string]int{repairSetting: 0, repairCard: 1, repairRoute: 2}

// recordHome is where one record is counted and worked on: the repair item
// kind and ID, the entry that opens an included page directly, and whether
// the report lacks the cards that would decide it.
type recordHome struct {
	item, id string
	direct   string
	unknown  bool
}

// MarshalJSON writes the keys that belong to the kind of home.
func (h recordHome) MarshalJSON() ([]byte, error) {
	switch {
	case h.item == repairSetting:
		return json.Marshal(map[string]any{"kind": "settings", "setting_id": h.id})
	case h.item == repairCard:
		return json.Marshal(map[string]any{"kind": "shared", "card_id": h.id})
	case h.unknown:
		return json.Marshal(map[string]any{"kind": "unknown", "entry_id": h.id, "reason": "cards_not_recorded"})
	}
	return json.Marshal(map[string]any{"kind": "route", "entry_id": h.id, "direct_entry_id": nonempty(h.direct)})
}

// homeRecord is one record of the report with what the saved fields say
// about it.
type homeRecord struct {
	home    recordHome
	setting *scanmeaning.SettingHome
	outcome scanmeaning.Outcome
	typ     string
	problem int
}

// homeProblem is one operation and one primary type at one home, counted
// once by the worst outcome among its records.
type homeProblem struct {
	// key is the problem key, empty for a record without a byte range, which
	// is a problem of its own.
	key     string
	at      evidence
	typ     string
	worst   scanmeaning.Outcome
	records []int
	callers map[string]scanmeaning.Outcome
}

// repairItem is one thing to repair: a setting group, a card or an entry's
// own problems, with every record whose home it is.
type repairItem struct {
	kind, id   string
	functionID string
	setting    scanmeaning.SettingHome
	rank       int
	worst      scanmeaning.Outcome
	// entries are the distinct entries behind the item, sorted; known is
	// false for a setting whose reach is not recorded.
	entries []string
	known   bool
	active  int
	// outcomes counts the entries by their worst outcome at the item.
	outcomes map[string]int
	problems []int
	records  []int
}

// homeIndex is the homes of one capture. Records are indexes into its items.
type homeIndex struct {
	recorded bool
	records  []homeRecord
	problems []homeProblem
	// repair is every item of the report in repair order.
	repair []repairItem
	items  map[recordHome]int
}

// itemOf is the repair item of a record.
func (h *homeIndex) itemOf(record int) *repairItem {
	return &h.repair[h.items[itemKey(h.records[record].home)]]
}

// itemKey drops what does not tell two items apart.
func itemKey(h recordHome) recordHome { return recordHome{item: h.item, id: h.id} }

func newHomeIndex(c capture, prose map[string]packetProse) *homeIndex {
	h := &homeIndex{recorded: c.report.SharedCode != nil, records: make([]homeRecord, len(c.items)), items: map[recordHome]int{}}
	unnamed := rangelessSettings(c)
	type problemKey struct {
		home recordHome
		key  string
	}
	seen := map[problemKey]int{}
	for n, item := range c.items {
		u, f := c.index.uses[item.UseID], c.index.findings[item.FindingID]
		check := ""
		if u.Check != nil {
			check = u.Check.Kind
		}
		r := homeRecord{outcome: scanmeaning.OutcomeOf(f.RecordType, f.Status),
			typ: scanmeaning.PrimaryType(proseList(prose[item.FindingID].TypeIDs), check, u.Kind)}
		var target any
		r.setting = settingHome(u)
		grouped := r.setting != nil && r.setting.Kind != scanmeaning.SettingEntry
		if grouped {
			target = scanmeaning.SettingTarget(*r.setting)
		} else {
			r.home = h.operationHome(c.index, u)
			if r.home.item == repairRoute {
				target = r.home.id
			}
		}
		key := ""
		if s := u.Sink.Span; scanmeaning.Located(s.File, s.StartByte, s.EndByte) {
			key = scanmeaning.ProblemKey(s.File, s.StartByte, s.EndByte, r.typ, target)
		}
		if grouped {
			r.home = recordHome{item: repairSetting, id: scanmeaning.SettingGroupKey(*r.setting, cmp.Or(key, unnamed[n]))}
		}
		pk := problemKey{r.home, key}
		p, ok := seen[pk]
		if !ok || key == "" {
			p = len(h.problems)
			seen[pk] = p
			h.problems = append(h.problems, homeProblem{key: key, at: u.Sink, typ: r.typ, worst: scanmeaning.OutcomeNotApplicable,
				callers: map[string]scanmeaning.Outcome{}})
		}
		r.problem = p
		h.records[n] = r
		h.problems[p].add(n, item.EntryID, r.outcome)
	}
	h.collect(c)
	return h
}

func (p *homeProblem) add(record int, entry string, o scanmeaning.Outcome) {
	p.records = append(p.records, record)
	p.worst = scanmeaning.Worst(p.worst, o)
	if worst, ok := p.callers[entry]; ok {
		o = scanmeaning.Worst(worst, o)
	}
	p.callers[entry] = o
}

// settingHome is the reach of a setting, nil for any other record. A setting
// of one registration stands in no setting group: it stays at its entry and
// never on a card.
func settingHome(u scanUse) *scanmeaning.SettingHome {
	if u.Configuration == nil {
		return nil
	}
	var scope *scanmeaning.SettingScope
	if s := u.SettingScope; s != nil {
		scope = &scanmeaning.SettingScope{Kind: s.Kind, ApplicationID: s.ApplicationID, Qualifier: s.Qualifier, EntryIDs: s.EntryIDs}
	}
	home := scanmeaning.SettingHomeOf(scope, u.Configuration.Scope)
	return &home
}

// operationHome is the home of a record that stands in no setting group: the
// page that owns its included file, the card of its place, or its own entry.
func (h *homeIndex) operationHome(i reportIndex, u scanUse) recordHome {
	own := recordHome{item: repairRoute, id: u.EntryID}
	if u.Configuration != nil {
		return own
	}
	if !h.recorded {
		own.unknown = true
		return own
	}
	if _, known := i.entries[u.EntryID]; !known || !sharedSourceBacked(u.Sink) {
		return own
	}
	place := sharedPlaceID("operation", u.Sink.Span, u.Sink.SHA256)
	if page, ok := i.cards.pageByPlace[place]; ok {
		return recordHome{item: repairRoute, id: page.OwnerEntryID, direct: page.DirectEntryID}
	}
	if card, ok := i.cards.cardByPlace[place]; ok {
		return recordHome{item: repairCard, id: card}
	}
	return own
}

// rangelessSettings names each setting record whose operation has no range.
func rangelessSettings(c capture) map[int]string {
	var at []int
	var records []scanmeaning.SettingRecord
	for n, item := range c.items {
		u := c.index.uses[item.UseID]
		s := u.Sink.Span
		if u.Configuration != nil && !scanmeaning.Located(s.File, s.StartByte, s.EndByte) {
			at = append(at, n)
			records = append(records, scanmeaning.SettingRecord{FindingID: item.FindingID, UseID: u.ID, EntryID: u.EntryID,
				InvocationContextID: u.InvocationID, File: s.File, StartLine: s.StartLine, SinkText: u.Sink.Text})
		}
	}
	names := make(map[int]string, len(at))
	for n, name := range scanmeaning.SettingRecordName(records) {
		names[at[n]] = name
	}
	return names
}

// collect builds the items from the problems and puts them in repair order.
func (h *homeIndex) collect(c capture) {
	applications := make(map[string][]string, len(c.report.Applications))
	for _, a := range c.report.Applications {
		applications[a.ID] = a.EntryIDs
	}
	functions := map[string]string{}
	if c.report.SharedCode != nil {
		for _, card := range c.report.SharedCode.Cards {
			functions[card.ID] = str(card.FunctionID)
		}
	}
	for p := range h.problems {
		first := h.records[h.problems[p].records[0]]
		key := itemKey(first.home)
		n, ok := h.items[key]
		if !ok {
			n = len(h.repair)
			h.items[key] = n
			it := repairItem{kind: key.item, id: key.id, known: true, worst: scanmeaning.OutcomeNotApplicable, outcomes: map[string]int{}}
			switch key.item {
			case repairSetting:
				it.setting = *first.setting
				it.entries, it.known = settingMembersOf(it.setting, applications)
			case repairCard:
				it.functionID = functions[key.id]
			case repairRoute:
				it.entries = []string{key.id}
			}
			h.repair = append(h.repair, it)
		}
		it := &h.repair[n]
		it.problems = append(it.problems, p)
		it.records = append(it.records, h.problems[p].records...)
		it.worst = scanmeaning.Worst(it.worst, h.problems[p].worst)
	}
	for n := range h.repair {
		h.finish(&h.repair[n])
	}
	slices.SortFunc(h.repair, compareRepair)
	for n := range h.repair {
		h.repair[n].rank = n + 1
		h.items[recordHome{item: h.repair[n].kind, id: h.repair[n].id}] = n
	}
}

// settingMembersOf lists the entries a setting group holds for: the members
// of its application or the listed members of a group. Any other reach is
// not recorded.
func settingMembersOf(s scanmeaning.SettingHome, applications map[string][]string) ([]string, bool) {
	switch {
	case s.Kind == scanmeaning.SettingApplication && s.ApplicationID != "":
		members, ok := applications[s.ApplicationID]
		return members, ok
	case s.Kind == scanmeaning.SettingGroup && len(s.EntryIDs) > 0:
		return s.EntryIDs, true
	}
	return nil, false
}

// finish orders an item's problems and counts its entries by outcome. A
// setting holds for all of its members alike; an entry behind a card counts
// by its own worst outcome there.
func (h *homeIndex) finish(it *repairItem) {
	slices.Sort(it.records)
	slices.SortFunc(it.problems, func(a, b int) int { return compareProblems(it.kind, &h.problems[a], &h.problems[b]) })
	if it.kind != repairCard {
		if it.worst.Active() {
			it.active = len(it.entries)
		}
		if len(it.entries) > 0 {
			it.outcomes[it.worst.Key()] = len(it.entries)
		}
		return
	}
	worst := map[string]scanmeaning.Outcome{}
	for _, p := range it.problems {
		for entry, o := range h.problems[p].callers {
			if known, ok := worst[entry]; ok {
				o = scanmeaning.Worst(known, o)
			}
			worst[entry] = o
		}
	}
	for entry, o := range worst {
		it.entries = append(it.entries, entry)
		it.outcomes[o.Key()]++
		if o.Active() {
			it.active++
		}
	}
	slices.Sort(it.entries)
}

// compareProblems is the order of the problems of one item: by operation on
// a card, by worst outcome first elsewhere.
func compareProblems(kind string, a, b *homeProblem) int {
	s, t := a.at.Span, b.at.Span
	place := cmp.Or(strings.Compare(s.File, t.File), cmp.Compare(s.StartLine, t.StartLine), cmp.Compare(s.StartByte, t.StartByte), cmp.Compare(s.EndByte, t.EndByte))
	worst := cmp.Compare(a.worst.Priority(), b.worst.Priority())
	if kind != repairCard {
		place, worst = worst, place
	}
	return cmp.Or(place, worst, strings.Compare(a.typ, b.typ), strings.Compare(a.key, b.key), cmp.Compare(a.records[0], b.records[0]))
}

// compareRepair is the order of repair_rank: settings, cards, then routes;
// within a kind a recorded reach before an unknown one, entries with an
// active outcome and all entries, each descending, the worst outcome, the ID.
func compareRepair(a, b repairItem) int {
	unknown := func(it repairItem) int {
		if it.known {
			return 0
		}
		return 1
	}
	return cmp.Or(cmp.Compare(repairKindRank[a.kind], repairKindRank[b.kind]), cmp.Compare(unknown(a), unknown(b)), cmp.Compare(b.active, a.active),
		cmp.Compare(len(b.entries), len(a.entries)), cmp.Compare(a.worst.Priority(), b.worst.Priority()), strings.Compare(a.id, b.id))
}
