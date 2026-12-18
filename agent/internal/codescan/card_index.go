package codescan

// This file reads the saved cards of shared code rule 2: which shared
// operation places stand on one card, grouped by the function that holds
// them, and which stand on an included page. The rule is the scanner's,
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

// sharedCodeCardsVersion is the first rule version that saves cards and
// included pages.
const sharedCodeCardsVersion = 2

// fileMappingMechanism is the dispatch of a request path to a file of the
// project, the only dispatch that makes an included page.
const fileMappingMechanism = "server_file_mapping"

var savedCardIDPattern = regexp.MustCompile(`^card:v1:[0-9a-f]{64}$`)

// savedCard is one card: an operation place that several entries reach, or
// every such place of one function.
type savedCard struct {
	ID         string   `json:"id"`
	FunctionID *string  `json:"function_id"`
	PlaceIDs   []string `json:"place_ids"`
}

// savedIncludedPage is an operation place shown on the page that includes
// its file, owner, and not on a card.
type savedIncludedPage struct {
	PlaceID       string `json:"place_id"`
	OwnerEntryID  string `json:"owner_entry_id"`
	DirectEntryID string `json:"direct_entry_id"`
}

// cardIndex is the home of each shared operation place of a rule 2 report.
type cardIndex struct {
	cardByPlace map[string]string
	pageByPlace map[string]savedIncludedPage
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

// validateCardIndexShape checks that the index arrays fit the rule version:
// absent under rule 1, present and not null under rule 2, and checked where
// present under a newer rule.
func validateCardIndexShape(s *savedSharedCode) error {
	switch {
	case s.Version < sharedCodeCardsVersion && (s.Cards != nil || s.IncludedPages != nil):
		return errors.New("invalid_schema: rule 1 of shared code saves no cards")
	case s.Version == sharedCodeCardsVersion && (s.Cards == nil || s.IncludedPages == nil):
		return errors.New("invalid_schema: shared code rule 2 needs cards and included_pages arrays")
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

func (o *sharedOperation) eligible() bool {
	return len(o.uses) > 0 && len(o.digests) == 1 && len(o.entries) >= 2
}

// validateCardIndex checks the cards and included pages of a rule 2 report
// against its records:
//  1. the shape and order of both arrays, and each card ID;
//  2. every eligible operation, one file version and two or more entries
//     with a non-setting use, has its place row, which lists exactly the uses
//     at that span;
//  3. each eligible place stands in one card or one included page, and no
//     other place in either;
//  4. a card with a function holds every eligible place of that function
//     that is no page, and a card without one holds one place whose uses
//     name no function of the table;
//  5. an included page has exactly two entries, one opening the file
//     directly and the other a page registered in another file, as owner and
//     direct entry; a place that meets this stands on no card.
//
// A newer rule's arrays get the checks of step 1 only.
func validateCardIndex(r report, i reportIndex) (cardIndex, error) {
	s := r.SharedCode
	if s == nil || s.Version < sharedCodeCardsVersion {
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
	index := cardIndex{cardByPlace: map[string]string{}, pageByPlace: map[string]savedIncludedPage{}}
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
	if s.Version != sharedCodeCardsVersion {
		return index, nil
	}

	ops, order := sharedOperations(r, i)
	pages := newPageEvidence(r)
	seen := map[string]bool{}
	byFunction := map[string][]string{}
	for _, k := range order {
		o := ops[k]
		if !o.eligible() {
			continue
		}
		id := sharedPlaceID("operation", o.first.Sink.Span, o.first.Sink.SHA256)
		place := places[id]
		if place == nil || place.Role != "operation" || !slices.Equal(sharedPlaceUses(place), o.all()) {
			return cardIndex{}, referenceError("an eligible operation lacks its place, or its place lists other uses")
		}
		seen[id] = true
		if owner, direct, ok := pages.owner(o); ok {
			p, onPage := index.pageByPlace[id]
			if !onPage || p.OwnerEntryID != owner || p.DirectEntryID != direct {
				return cardIndex{}, referenceError("an included page differs from its dispatch facts")
			}
			continue
		}
		card, onCard := index.cardByPlace[id]
		if !onCard {
			return cardIndex{}, referenceError("an eligible place stands on no card")
		}
		fn := o.function
		if !functions[fn] {
			fn = ""
		}
		if cardFunction[card] != fn {
			return cardIndex{}, referenceError("a card's function differs from its uses")
		}
		if fn != "" {
			byFunction[card] = append(byFunction[card], id)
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
		if fn := cardFunction[c.ID]; fn != "" {
			got := byFunction[c.ID]
			slices.Sort(got)
			if !slices.Equal(got, c.PlaceIDs) {
				return cardIndex{}, referenceError("a function's card does not hold all of its places")
			}
		}
	}
	return index, nil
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

// owner returns the page that owns an operation reached by exactly two
// entries: one opens the operation's file directly (a file-mapping dispatch
// whose callable holds the operation at the same digest, registered in that
// file) and the other is a page registered in another file.
func (ev pageEvidence) owner(o *sharedOperation) (owner, direct string, ok bool) {
	if len(o.entries) != 2 {
		return "", "", false
	}
	var entries []string
	for e := range o.entries {
		entries = append(entries, e)
	}
	slices.Sort(entries)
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
