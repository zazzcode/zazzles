package analysis

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
)

var (
	sharedPlaceIDPattern = regexp.MustCompile(`^place:v[1-9][0-9]*:[0-9a-f]{64}$`)
	sharedCardIDPattern  = regexp.MustCompile(`^card:v1:[0-9a-f]{64}$`)
)

// SharedRoleKnown reports whether this build knows a role.
func SharedRoleKnown(role string) bool {
	return role == SharedRoleOperation || role == SharedRoleValueStep || role == SharedRoleWrapper
}

// validateSavedSharedCode checks a saved shared_code object of the rule this
// build writes (ValidateSaved refuses another rule first): after the shape
// checks it recomputes the object, with its cards and included pages, and
// requires equality. That one comparison refuses every missing, doubled,
// split, moved, extra, forged and reordered relation.
func validateSavedSharedCode(r *AnalysisReport) error {
	s := r.SharedCode
	if s == nil {
		return nil
	}
	if err := validateSharedCodeShape(r, s); err != nil {
		return err
	}
	if err := validateSavedRegistrations(r, s); err != nil {
		return err
	}
	// The registrations are facts of the scan that no reader can compute again from the
	// report: the recompute takes them as saved, checked above.
	recomputed := SharedCode(r)
	recomputed.Registrations, recomputed.Objects, recomputed.FileDigests = s.Registrations, s.Objects, s.FileDigests
	recomputed.UntiedLeftOut, recomputed.UntiedWithoutObject = s.UntiedLeftOut, s.UntiedWithoutObject
	want, err := json.Marshal(recomputed)
	if err != nil {
		return errors.New("shared_code: cannot recompute")
	}
	got, err := json.Marshal(s)
	if err != nil || !bytes.Equal(got, want) {
		return errors.New("shared_code: differs from the places this rule version computes from the report")
	}
	return nil
}

// validateSharedCodeShape names the first broken part of a saved object
// before the recompute: well-formed unique IDs, known entries and uses, each
// use under its own entry, counts that match the uses' final statuses, known
// input_source_here values and sorted lists. A role this build does not know
// passes here; the recompute refuses it.
func validateSharedCodeShape(r *AnalysisReport, s *SharedCodeReport) error {
	if s.Places == nil {
		return errors.New("shared_code.places: non-null array is required")
	}
	entries := map[string]bool{}
	for _, e := range r.Entries {
		entries[e.ID] = true
	}
	useEntry, status := map[string]string{}, map[string]string{}
	for _, u := range r.Uses {
		useEntry[u.ID] = u.EntryID
	}
	for _, f := range r.Findings {
		status[f.UseID] = f.Status
	}
	ids := map[string]*SharedPlace{}
	for i, p := range s.Places {
		at := fmt.Sprintf("shared_code.places[%d]", i)
		if !sharedPlaceIDPattern.MatchString(p.ID) || ids[p.ID] != nil {
			return fmt.Errorf("%s.id: malformed or duplicate place ID", at)
		}
		ids[p.ID] = &s.Places[i]
		if i > 0 && compareSharedPlaces(s.Places[i-1], p) >= 0 {
			return fmt.Errorf("%s: places are not in saved order", at)
		}
		if err := validateSharedPlace(p, entries, useEntry, status); err != nil {
			return fmt.Errorf("%s.%w", at, err)
		}
	}
	return validateSharedIndexShape(r, s, ids, entries)
}

// validateSharedIndexShape checks the cards and included pages: non-null
// arrays; IDs well formed, sorted and unique; every place an operation place
// of the list, on one card or one page at most; a card's ID derived from its
// function or its one place; a function of the table; an owner and a direct
// entry that are two listed entries of the place.
func validateSharedIndexShape(r *AnalysisReport, s *SharedCodeReport, places map[string]*SharedPlace, entries map[string]bool) error {
	if s.Cards == nil || s.IncludedPages == nil {
		return errors.New("shared_code.cards: non-null cards and included_pages arrays are required")
	}
	functions := make(map[string]bool, len(r.Functions))
	for _, f := range r.Functions {
		functions[f.ID] = true
	}
	placed := map[string]bool{}
	operation := func(id string) bool {
		p := places[id]
		return p != nil && p.Role == SharedRoleOperation
	}
	for i, c := range s.Cards {
		at := fmt.Sprintf("shared_code.cards[%d]", i)
		if !sharedCardIDPattern.MatchString(c.ID) || i > 0 && s.Cards[i-1].ID >= c.ID {
			return fmt.Errorf("%s.id: malformed, duplicate or unsorted card ID", at)
		}
		if len(c.PlaceIDs) == 0 || c.FunctionID == "" && len(c.PlaceIDs) != 1 {
			return fmt.Errorf("%s.place_ids: a card holds its function's places, or one place without a function", at)
		}
		if c.FunctionID != "" && !functions[c.FunctionID] {
			return fmt.Errorf("%s.function_id: names no row of functions", at)
		}
		for j, id := range c.PlaceIDs {
			if !operation(id) || placed[id] || j > 0 && c.PlaceIDs[j-1] >= id {
				return fmt.Errorf("%s.place_ids[%d]: unknown, repeated, unsorted or no operation place", at, j)
			}
			placed[id] = true
		}
		if c.ID != CardID(c.FunctionID, c.PlaceIDs[0]) {
			return fmt.Errorf("%s.id: differs from the ID of its function or place", at)
		}
		if err := validateCardSources(c); err != nil {
			return fmt.Errorf("%s.%w", at, err)
		}
	}
	for id, p := range places {
		if p.Role == SharedRoleOperation && len(p.Entries) == 1 && !placed[id] {
			return fmt.Errorf("shared_code.places: the operation %s that one entry reaches stands on no card", id)
		}
	}
	for i, p := range s.IncludedPages {
		at := fmt.Sprintf("shared_code.included_pages[%d]", i)
		if !operation(p.PlaceID) || placed[p.PlaceID] || i > 0 && s.IncludedPages[i-1].PlaceID >= p.PlaceID {
			return fmt.Errorf("%s.place_id: unknown, repeated, unsorted or no operation place", at)
		}
		placed[p.PlaceID] = true
		listed := map[string]bool{}
		for _, e := range places[p.PlaceID].Entries {
			listed[e.EntryID] = true
		}
		if !entries[p.OwnerEntryID] || !entries[p.DirectEntryID] || p.OwnerEntryID == p.DirectEntryID ||
			!listed[p.OwnerEntryID] || !listed[p.DirectEntryID] {
			return fmt.Errorf("%s: owner and direct entry are two entries of the place", at)
		}
	}
	return nil
}

// validateCardSources checks the sources of a card (rule 5): a sorted list of
// known sources that names the roster, and for each one source of the list a
// count of one or more.
func validateCardSources(c SharedCard) error {
	known := []string{CountSourceModel, CountSourceRoster, CountSourceTies}
	if c.CountSources == nil || !slices.Contains(c.CountSources, CountSourceRoster) {
		return errors.New("count_sources: a card names the roster among its sources")
	}
	for j, source := range c.CountSources {
		if !slices.Contains(known, source) || j > 0 && c.CountSources[j-1] >= source {
			return fmt.Errorf("count_sources[%d]: unknown, repeated or unsorted source", j)
		}
	}
	if len(c.EntriesBySource) != len(c.CountSources) {
		return errors.New("entries_by_source: one count for each of count_sources")
	}
	for _, source := range c.CountSources {
		if n, ok := c.EntriesBySource[source]; !ok || n < 1 {
			return fmt.Errorf("entries_by_source.%s: a count of one or more for each of count_sources", source)
		}
	}
	return nil
}

func validateSharedPlace(p SharedPlace, entries map[string]bool, useEntry, status map[string]string) error {
	known := SharedRoleKnown(p.Role)
	if !sharedLabel(p.Role) || !sharedLabel(p.EvidenceKind) {
		return errors.New("role: role and evidence kind must be labels of letters, digits, underscores, hyphens and periods")
	}
	if !sharedSpanValid(p.Location) || !sharedPathSafe(p.Location.File) || p.Location.StartLine < 1 || p.Location.EndLine < p.Location.StartLine ||
		!validSavedDigest(p.SHA256) {
		return errors.New("location: invalid source span or digest")
	}
	if !SharedTitleValid(p.Title) {
		return errors.New("title: expected one line of at most 120 characters without control characters")
	}
	if p.Entries == nil || p.SiblingsWithout == nil {
		return errors.New("entries: non-null arrays are required")
	}
	listed := map[string]bool{}
	for j, e := range p.Entries {
		if !entries[e.EntryID] || j > 0 && p.Entries[j-1].EntryID >= e.EntryID {
			return fmt.Errorf("entries[%d].entry_id: unknown, duplicate or unsorted entry", j)
		}
		listed[e.EntryID] = true
		if e.UseIDs == nil || e.Statuses == nil {
			return fmt.Errorf("entries[%d]: non-null use_ids and statuses are required", j)
		}
		var statuses []string
		for k, id := range e.UseIDs {
			owner, ok := useEntry[id]
			if !ok || owner != e.EntryID || k > 0 && e.UseIDs[k-1] >= id {
				return fmt.Errorf("entries[%d].use_ids[%d]: unknown, unsorted or another entry's use", j, k)
			}
			if !slices.Contains(statuses, status[id]) {
				statuses = append(statuses, status[id])
			}
		}
		slices.Sort(statuses)
		if !slices.Equal(statuses, e.Statuses) {
			return fmt.Errorf("entries[%d].statuses: differ from the final statuses of the listed uses", j)
		}
		if err := validateInputSourceHere(p.Role, known, e.InputSourceHere); err != nil {
			return fmt.Errorf("entries[%d].%w", j, err)
		}
	}
	if len(p.Entries) < 2 && (p.Role != SharedRoleOperation || len(p.Entries) == 0) {
		return errors.New("entries: a shared place lists at least two entries, an operation on a card one")
	}
	if p.Counts != SharedCountsOf(p.Entries, status) {
		return errors.New("counts: differ from the listed entries and statuses")
	}
	for j, id := range p.SiblingsWithout {
		if !entries[id] || listed[id] || j > 0 && p.SiblingsWithout[j-1] >= id {
			return fmt.Errorf("siblings_without[%d]: unknown, listed, duplicate or unsorted entry", j)
		}
	}
	if known && p.Role != SharedRoleWrapper && len(p.SiblingsWithout) != 0 {
		return errors.New("siblings_without: only a wrapper lists siblings")
	}
	return nil
}

func validateInputSourceHere(role string, known bool, value *string) error {
	if value != nil && *value != InputSourceInside && *value != InputSourceOutside && *value != InputSourceMixed {
		return errors.New("input_source_here: unknown value")
	}
	if known && (role == SharedRoleValueStep) != (value != nil) {
		return errors.New("input_source_here: set for value steps only")
	}
	return nil
}

func sharedLabel(s string) bool {
	if s == "" || len(s) > 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if c := s[i]; !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.') {
			return false
		}
	}
	return true
}
