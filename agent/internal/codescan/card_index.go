package codescan

// This file reads the saved cards of shared code: one card for each function
// that two or more entries stand behind, with every operation place inside
// it, and the places that stand on an included page. The rule is the scanner's,
// written again here because the Agent does not import the scanner. The
// reader checks the saved relations against the records; it does not rebuild
// the list. No response carries the index yet.

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// fileMappingMechanism is the dispatch of a request path to a file of the
// project, the only dispatch that makes an included page.
const fileMappingMechanism = "server_file_mapping"

var savedCardIDPattern = regexp.MustCompile(`^card:v1:[0-9a-f]{64}$`)

// savedCard is one card: every operation place of one function that several
// entries stand behind, or one such place without a function. It names the
// sources of the entries behind it (roster, ties, model) and the number of
// distinct entries from each.
type savedCard struct {
	ID              string         `json:"id"`
	FunctionID      *string        `json:"function_id"`
	PlaceIDs        []string       `json:"place_ids"`
	CountSources    []string       `json:"count_sources"`
	EntriesBySource map[string]int `json:"entries_by_source"`
}

// savedIncludedPage is an operation place shown on the page that includes
// its file, owner, and not on a card.
type savedIncludedPage struct {
	PlaceID       string `json:"place_id"`
	OwnerEntryID  string `json:"owner_entry_id"`
	DirectEntryID string `json:"direct_entry_id"`
}

// cardIndex is the home of each shared operation place of a report.
type cardIndex struct {
	cardByPlace map[string]string
	pageByPlace map[string]savedIncludedPage
	// single are the places on a card that one entry reaches.
	single map[string]bool
	// blocks gives the function whose block, and card, holds a callback.
	blocks savedBlocks
}

// sharedPlaceID is the scanner's place ID: "place:v1:" and the SHA-256 of
// role, file, start byte, end byte and file digest joined by NUL.
func sharedPlaceID(role string, s span, digest string) string {
	sum := sha256.Sum256([]byte(strings.Join([]string{role, s.File, strconv.Itoa(s.StartByte), strconv.Itoa(s.EndByte), digest}, "\x00")))
	return "place:v1:" + hex.EncodeToString(sum[:])
}

// savedCardID is "card:v1:" and the SHA-256 of the compact JSON array
// ["card", function ID], or ["operation", place ID] for a card without a
// function.
func savedCardID(function, place string) string {
	key := []string{"card", function}
	if function == "" {
		key = []string{"operation", place}
	}
	raw, _ := json.Marshal(key)
	sum := sha256.Sum256(raw)
	return "card:v1:" + hex.EncodeToString(sum[:])
}

// validateCardIndexShape checks that saved shared code has both index
// arrays, not null.
func validateCardIndexShape(s *savedSharedCode) error {
	if s.Cards == nil || s.IncludedPages == nil {
		return errors.New("invalid_schema: shared code needs cards and included_pages arrays")
	}
	return nil
}

// sharedOperation is the records at one operation: the non-setting uses with
// a finding whose entry is known, and the file digests of every use there,
// settings included.
type sharedOperation struct {
	file               string
	startByte, endByte int
	uses               []string
	settings           []string
	entries            map[string]bool
	digests            map[string]bool
	function           string
	first              scanUse
}

// behind gives the entries behind an operation by source (rule 5): the
// entries that reach it (roster), and the ties and the settled entries that
// stand behind it by a registration (ties, model).
func (o *sharedOperation) behind(c *registrationContext) map[string][]string {
	out := map[string][]string{"roster": sortedTrue(o.entries)}
	out["ties"], out["model"] = c.behindOperation(o.function, out["roster"])
	return out
}

// placeID is the place ID of the operation.
func (o *sharedOperation) placeID() string {
	return sharedPlaceID("operation", o.first.Sink.Span, o.first.Sink.SHA256)
}

// cardUnit is what a card is made of: one function with every operation of
// its block (savedBlocks), or one operation without a
// recorded function. An operation read in two file versions is in none.
type cardUnit struct {
	card, function string
	ops            []*sharedOperation
	// entries are the entries that reach the unit, without the function entries
	// of its own block.
	entries  map[string]bool
	bySource map[string]map[string]bool // the entries behind it by source
	inside   func(entry string) bool    // a function entry of its own block
}

// eligible reports a unit with a card: two or more distinct entries stand
// behind it, from all sources and over all of its operations, without the
// function entries of its own block; or two or more entries, whichever they
// are, reach one operation in it.
func (u *cardUnit) eligible() bool {
	all := map[string]bool{}
	for _, ids := range u.bySource {
		for id := range ids {
			if !u.inside(id) {
				all[id] = true
			}
		}
	}
	return len(all) >= 2 || slices.ContainsFunc(u.ops, func(o *sharedOperation) bool { return len(o.entries) >= 2 })
}

// cardUnits groups the operations of a report by function, in the order of
// their first operation.
func cardUnits(ops map[sharedOperationKey]*sharedOperation, order []sharedOperationKey, functions map[string]bool, c *registrationContext) []*cardUnit {
	byCard := map[string]*cardUnit{}
	var units []*cardUnit
	for _, k := range order {
		o := ops[k]
		if len(o.uses) == 0 || len(o.digests) != 1 {
			continue
		}
		fn := o.function
		if !functions[fn] {
			fn = ""
		}
		fn = c.blocks.block(fn)
		id := savedCardID(fn, o.placeID())
		u := byCard[id]
		if u == nil {
			u = &cardUnit{card: id, function: fn, entries: map[string]bool{}, bySource: map[string]map[string]bool{},
				inside: func(entry string) bool { return c.blocks.inside(entry, fn) }}
			byCard[id] = u
			units = append(units, u)
		}
		u.ops = append(u.ops, o)
		for id := range o.entries {
			if !u.inside(id) {
				u.entries[id] = true
			}
		}
		for source, ids := range o.behind(c) {
			if u.bySource[source] == nil {
				u.bySource[source] = map[string]bool{}
			}
			for _, id := range ids {
				u.bySource[source][id] = true
			}
		}
	}
	return units
}

func sortedTrue(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for id, ok := range set {
		if ok {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out
}

// validateCardIndex checks the cards and included pages of a report against
// its records:
//  1. the shape and order of both arrays, and each card ID;
//  2. every operation of one file version inside a function that two or more
//     entries stand behind (the entries with a non-setting use in the
//     function's block, joined with the ties and settled entries behind it,
//     without the block's own function entries, rule 5), or with an operation
//     that two or more entries reach, has its
//     place row, which lists exactly the uses at that span; an operation
//     without a recorded function counts for itself; an operation place that
//     one entry reaches stands on a card;
//  3. each such place stands on the one card of its function or on one
//     included page, and no other place on either;
//  4. a card with a function holds every place of that function, and a card
//     without one holds one place whose uses name no function of the table;
//  5. a function that exactly two entries reach, one opening its file
//     directly and the other a page registered in another file, is on no
//     card: the places that both reach are on the included page, with these
//     as owner and direct entry, and the others at their own entry;
//  6. each card names the sources of the entries behind its function and the
//     number of distinct entries from each.
func validateCardIndex(r report, i reportIndex) (cardIndex, error) {
	s := r.SharedCode
	if s == nil {
		return cardIndex{}, nil
	}
	places := make(map[string]*savedSharedPlace, len(s.Places))
	for n := range s.Places {
		places[s.Places[n].ID] = &s.Places[n]
	}
	functions := make(map[string]bool, len(r.Functions))
	for _, f := range r.Functions {
		functions[f.ID] = true
	}
	index := cardIndex{cardByPlace: map[string]string{}, pageByPlace: map[string]savedIncludedPage{}, single: map[string]bool{}}
	cardFunction := map[string]string{}
	for n, c := range s.Cards {
		if !savedCardIDPattern.MatchString(c.ID) || n > 0 && s.Cards[n-1].ID >= c.ID {
			return cardIndex{}, referenceError("malformed, duplicate or unsorted card ID")
		}
		fn := str(c.FunctionID)
		if c.FunctionID != nil && (fn == "" || !functions[fn]) {
			return cardIndex{}, referenceError("a card names no function of the table")
		}
		if len(c.PlaceIDs) == 0 || fn == "" && len(c.PlaceIDs) != 1 {
			return cardIndex{}, errors.New("invalid_schema: a card holds its function's places, or one place")
		}
		for k, id := range c.PlaceIDs {
			p := places[id]
			if p == nil || p.Role != "operation" || k > 0 && c.PlaceIDs[k-1] >= id {
				return cardIndex{}, referenceError("a card lists an unknown, repeated or unsorted operation place")
			}
			if _, seen := index.cardByPlace[id]; seen {
				return cardIndex{}, referenceError("a place stands on two cards")
			}
			index.cardByPlace[id] = c.ID
		}
		if c.ID != savedCardID(fn, c.PlaceIDs[0]) {
			return cardIndex{}, referenceError("card ID differs from its function or place")
		}
		cardFunction[c.ID] = fn
	}
	for n, p := range s.IncludedPages {
		place := places[p.PlaceID]
		if place == nil || place.Role != "operation" || n > 0 && s.IncludedPages[n-1].PlaceID >= p.PlaceID {
			return cardIndex{}, referenceError("an included page lists an unknown, repeated or unsorted operation place")
		}
		if _, card := index.cardByPlace[p.PlaceID]; card {
			return cardIndex{}, referenceError("a place stands on a card and an included page")
		}
		if p.OwnerEntryID == p.DirectEntryID || !sharedPlaceListsEntry(place, p.OwnerEntryID) || !sharedPlaceListsEntry(place, p.DirectEntryID) {
			return cardIndex{}, referenceError("an included page needs two entries of its place")
		}
		index.pageByPlace[p.PlaceID] = p
	}

	ops, order := sharedOperations(r, i)
	pages := newPageEvidence(r)
	context := buildRegistrationContext(r)
	index.blocks = context.blocks
	seen := map[string]bool{}
	units := map[string]*cardUnit{}
	for _, u := range cardUnits(ops, order, functions, context) {
		owner, direct, paged := pages.owns(u)
		if !paged && !u.eligible() {
			continue
		}
		if !paged {
			units[u.card] = u
		}
		for _, o := range u.ops {
			if paged && len(o.entries) != 2 {
				continue // one of the page's two entries reaches it: it stays there
			}
			id := o.placeID()
			place := places[id]
			if place == nil || place.Role != "operation" || !slices.Equal(sharedPlaceUses(place), o.all()) {
				return cardIndex{}, referenceError("an eligible operation lacks its place, or its place lists other uses")
			}
			seen[id] = true
			if paged {
				if p, onPage := index.pageByPlace[id]; !onPage || p.OwnerEntryID != owner || p.DirectEntryID != direct {
					return cardIndex{}, referenceError("an included page differs from its dispatch facts")
				}
				continue
			}
			card, onCard := index.cardByPlace[id]
			if !onCard {
				return cardIndex{}, referenceError("an eligible place stands on no card")
			}
			if card != u.card || cardFunction[card] != u.function {
				return cardIndex{}, referenceError("a card's function differs from its uses")
			}
			index.single[id] = len(o.entries) == 1
		}
	}
	for id, p := range places {
		if p.Role == "operation" && len(p.Entries) == 1 && index.cardByPlace[id] == "" {
			return cardIndex{}, referenceError("an operation that one entry reaches stands on no card")
		}
	}
	for id := range index.cardByPlace {
		if !seen[id] {
			return cardIndex{}, referenceError("a card lists a place that is not eligible")
		}
	}
	for id := range index.pageByPlace {
		if !seen[id] {
			return cardIndex{}, referenceError("an included page lists a place that is not eligible")
		}
	}
	for _, c := range s.Cards {
		u := units[c.ID]
		if u == nil || len(u.ops) != len(c.PlaceIDs) {
			return cardIndex{}, referenceError("a function's card does not hold all of its places")
		}
		if err := validateCardSources(c, u.bySource); err != nil {
			return cardIndex{}, err
		}
	}
	return index, nil
}

// validateCardSources checks a card's sources against the entries behind its
// function (rule 5): the sorted sources that hold an entry, and the number of
// distinct entries from each.
func validateCardSources(c savedCard, behind map[string]map[string]bool) error {
	if c.CountSources == nil || c.EntriesBySource == nil {
		return errors.New("invalid_schema: a card needs count_sources and entries_by_source")
	}
	var sources []string
	counts := map[string]int{}
	for _, source := range []string{"model", "roster", "ties"} {
		if n := len(behind[source]); n > 0 {
			sources = append(sources, source)
			counts[source] = n
		}
	}
	if !slices.Equal(c.CountSources, sources) {
		return referenceError("a card's count_sources differ from the entries behind its places")
	}
	if len(c.EntriesBySource) != len(counts) {
		return referenceError("a card's entries_by_source differ from the entries behind its places")
	}
	for source, n := range counts {
		if got, ok := c.EntriesBySource[source]; !ok || got != n {
			return referenceError("a card's entries_by_source differ from the entries behind its places")
		}
	}
	return nil
}

func sharedPlaceListsEntry(p *savedSharedPlace, entry string) bool {
	return slices.ContainsFunc(p.Entries, func(e savedSharedEntry) bool { return e.EntryID == entry })
}

// sharedPlaceUses is the sorted use IDs a place row lists.
func sharedPlaceUses(p *savedSharedPlace) []string {
	var out []string
	for _, e := range p.Entries {
		out = append(out, e.UseIDs...)
	}
	slices.Sort(out)
	return out
}

// all is the sorted IDs of every use at the operation, settings included, as
// its place row lists them.
func (o *sharedOperation) all() []string {
	out := slices.Concat(o.uses, o.settings)
	slices.Sort(out)
	return out
}

type sharedOperationKey struct {
	file               string
	startByte, endByte int
}

// sharedOperations collects the records of a report by operation in finding
// order: a use with a source span and digest whose entry is known.
func sharedOperations(r report, i reportIndex) (map[sharedOperationKey]*sharedOperation, []sharedOperationKey) {
	ops := map[sharedOperationKey]*sharedOperation{}
	var order []sharedOperationKey
	for _, f := range r.Findings {
		u, ok := i.uses[f.UseID]
		if !ok || !sharedSourceBacked(u.Sink) {
			continue
		}
		if _, known := i.entries[u.EntryID]; !known {
			continue
		}
		s := u.Sink.Span
		k := sharedOperationKey{s.File, s.StartByte, s.EndByte}
		o := ops[k]
		if o == nil {
			o = &sharedOperation{file: s.File, startByte: s.StartByte, endByte: s.EndByte, entries: map[string]bool{}, digests: map[string]bool{}, first: u}
			ops[k] = o
			order = append(order, k)
		}
		o.digests[u.Sink.SHA256] = true
		if u.Configuration != nil {
			o.settings = append(o.settings, u.ID)
			continue
		}
		if len(o.uses) == 0 {
			// The place row takes the first use of a record, not of a setting.
			o.first = u
		}
		o.uses = append(o.uses, u.ID)
		o.entries[u.EntryID] = true
		if o.function == "" {
			o.function = str(u.FunctionID)
		}
	}
	slices.SortFunc(order, func(a, b sharedOperationKey) int {
		return cmp.Or(strings.Compare(a.file, b.file), cmp.Compare(a.startByte, b.startByte), cmp.Compare(a.endByte, b.endByte))
	})
	return ops, order
}

// sharedSourceBacked is the scanner's place span: a source span with a file
// digest and an evidence kind that is a label.
func sharedSourceBacked(e evidence) bool {
	s := e.Span
	return s.File != "" && s.EndByte > s.StartByte && s.StartByte >= 0 && utf8.ValidString(s.File) && safePath(s.File) &&
		s.StartLine > 0 && s.EndLine >= s.StartLine && isHex(e.SHA256, 64) && sharedLabel(e.Kind)
}

// pageEvidence is the saved dispatch facts of included pages.
type pageEvidence struct {
	mapped map[string][]evidence // entry -> callables of its file-mapping dispatch
	files  map[string]string     // entry -> file of its location
	pages  map[string]bool       // entries with a file-mapping dispatch
}

func newPageEvidence(r report) pageEvidence {
	callables := make(map[string]evidence, len(r.Callables))
	for _, c := range r.Callables {
		callables[c.ID] = c.Definition
	}
	origins := make(map[string]string, len(r.Registrations))
	for _, reg := range r.Registrations {
		origins[reg.ID] = reg.Origin.Span.File
	}
	ev := pageEvidence{mapped: map[string][]evidence{}, files: map[string]string{}, pages: map[string]bool{}}
	for _, e := range r.Entries {
		if _, seen := ev.files[e.ID]; !seen {
			ev.files[e.ID] = e.Location.Span.File
		}
	}
	for _, b := range r.Dispatch {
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

// owns returns the page that owns every operation of a unit, by the two
// entries that reach the unit. No other entry reaches an operation together
// with another one.
func (ev pageEvidence) owns(u *cardUnit) (owner, direct string, ok bool) {
	for n, o := range u.ops {
		if len(o.entries) > 1 && (len(o.entries) != len(u.entries) || slices.ContainsFunc(sortedTrue(o.entries), u.inside)) {
			return "", "", false
		}
		a, b, held := ev.owner(o, u.entries)
		if !held || n > 0 && (a != owner || b != direct) {
			return "", "", false
		}
		owner, direct = a, b
	}
	return owner, direct, true
}

// owner returns the page that owns an operation reached by exactly two
// entries: one opens the operation's file directly (a file-mapping dispatch
// whose callable holds the operation at the same digest, registered in that
// file) and the other is a page registered in another file. reached are the
// entries that reach the operation, or the function that holds it.
func (ev pageEvidence) owner(o *sharedOperation, reached map[string]bool) (owner, direct string, ok bool) {
	entries := sortedTrue(reached)
	if len(entries) != 2 {
		return "", "", false
	}
	digest := o.first.Sink.SHA256
	found := 0
	for x := range 2 {
		d, other := entries[x], entries[1-x]
		holds := slices.ContainsFunc(ev.mapped[d], func(c evidence) bool {
			return c.Span.File == o.file && c.SHA256 == digest && c.Span.StartByte <= o.startByte && o.endByte <= c.Span.EndByte
		})
		if holds && ev.pages[other] && ev.files[other] != o.file {
			owner, direct = other, d
			found++
		}
	}
	return owner, direct, found == 1
}
