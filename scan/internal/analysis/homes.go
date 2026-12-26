package analysis

import (
	"cmp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// This file gives every record of a report one home: the place where the
// report for people shows it and counts it. The home is decided by the
// record's own operation, in one order (BuildHomes): its setting group; else
// the page that includes its file; else the card of the function whose block
// holds it (functionBlocks), when two or more entries reach that function;
// else its own entry.
// An operation without a recorded function stands for itself. Nothing here
// is saved: homes, keys and orders are computed when a report is shown.

// fileMappingMechanism is the dispatch of an entry that a server opens by
// its file path. Only such an entry can be the direct way into an included
// file.
const fileMappingMechanism = "server_file_mapping"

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
// function, or an included page with its owner and direct entry.
type operationRelation struct {
	card, function string
	owner, direct  string
}

// functionGroup is the operations of one function's block, the unit of a card,
// or one operation without a recorded function. roster are the entries that
// reach it, without the function entries of the block itself: a function and its
// callbacks are no caller of it.
type functionGroup struct {
	function string
	ops      []Operation
	roster   map[string]bool
}

// eligible reports a group with a card: two or more entries that reach the
// function, or an operation in it that two or more entries reach, whichever
// they are, since the one problem there has no single entry to stay at.
func (g *functionGroup) eligible() bool {
	return CardEligible(len(g.roster)) || slices.ContainsFunc(g.ops, func(op Operation) bool { return CardEligible(len(op.Entries)) })
}

// relations decides, once, the home of each operation of a report that does
// not stay at its entry, keyed by place ID.
//
// The unit is the function whose block holds the operation (functionBlocks):
// Two or more distinct
// entries that reach the function, joined over all of its operations, put every
// operation inside it on its one card. An operation without a recorded
// function is a unit of its own. Only an entry that tracing finds counts: a
// registration row gives an entry to no card, whatever ties or places it.
//
// A function reached by exactly the two entries of an included page is on no
// card: the page owns the operations that both reach, and an operation that
// one of them reaches stays at that entry.
func (set operationSet) relations(r *AnalysisReport, uses []int, functions map[string]EnclosingFunction) map[string]operationRelation {
	pages := pageIndex(r)
	blocks := newFunctionBlocks(r, BuildRegistrationView(r))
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
		fn = blocks.root(fn)
		card := CardID(fn, op.PlaceID)
		g := groups[card]
		if g == nil {
			g = &functionGroup{function: fn, roster: map[string]bool{}}
			groups[card] = g
			order = append(order, card)
		}
		g.ops = append(g.ops, op)
		for _, id := range op.Entries {
			if !blocks.own(id, fn) {
				g.roster[id] = true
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
		for _, op := range g.ops {
			out[op.PlaceID] = operationRelation{card: card, function: g.function}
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

// saved serializes the index: cards by ID, each with its places by ID, and
// included pages by place ID. Both are arrays, possibly empty.
func (rel sharedRelationSet) saved() ([]SharedCard, []SharedIncludedPage) {
	cards, pages := []SharedCard{}, []SharedIncludedPage{}
	byID := map[string]int{}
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
		}
		cards[n].PlaceIDs = append(cards[n].PlaceIDs, place)
	}
	for i := range cards {
		slices.Sort(cards[i].PlaceIDs)
	}
	slices.SortFunc(cards, func(a, b SharedCard) int { return strings.Compare(a.ID, b.ID) })
	slices.SortFunc(pages, func(a, b SharedIncludedPage) int { return strings.Compare(a.PlaceID, b.PlaceID) })
	return cards, pages
}
