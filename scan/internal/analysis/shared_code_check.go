package analysis

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
)

var sharedPlaceIDPattern = regexp.MustCompile(`^place:v[1-9][0-9]*:[0-9a-f]{64}$`)

// SharedRoleKnown reports whether this build knows a role.
func SharedRoleKnown(role string) bool {
	return role == SharedRoleOperation || role == SharedRoleValueStep || role == SharedRoleWrapper
}

// validateSavedSharedCode checks a saved shared_code object. For the rule
// version of this build it recomputes the object and requires equality; for
// another version it applies the shape checks and accepts unknown roles.
func validateSavedSharedCode(r *AnalysisReport) error {
	s := r.SharedCode
	if s == nil {
		return nil
	}
	if err := ValidateSharedCodeShape(r, s); err != nil {
		return err
	}
	if s.Version != SharedCodeRuleVersion {
		return nil
	}
	want, err := json.Marshal(SharedCode(r))
	if err != nil {
		return errors.New("shared_code: cannot recompute")
	}
	got, err := json.Marshal(s)
	if err != nil || !bytes.Equal(got, want) {
		return errors.New("shared_code: differs from the places this rule version computes from the report")
	}
	return nil
}

// ValidateSharedCodeShape applies the checks both readers share: well-formed
// unique IDs, known entries and uses, each use under its own entry, counts
// that match the uses' final statuses, known input_source_here values and
// sorted lists. It accepts a role it does not know.
func ValidateSharedCodeShape(r *AnalysisReport, s *SharedCodeReport) error {
	if s.Version < 1 {
		return errors.New("shared_code.version: expected a positive rule version")
	}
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
	ids := map[string]bool{}
	for i, p := range s.Places {
		at := fmt.Sprintf("shared_code.places[%d]", i)
		if !sharedPlaceIDPattern.MatchString(p.ID) || ids[p.ID] {
			return fmt.Errorf("%s.id: malformed or duplicate place ID", at)
		}
		ids[p.ID] = true
		if i > 0 && compareSharedPlaces(s.Places[i-1], p) >= 0 {
			return fmt.Errorf("%s: places are not in saved order", at)
		}
		if err := validateSharedPlace(p, entries, useEntry, status); err != nil {
			return fmt.Errorf("%s.%w", at, err)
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
	if len(p.Entries) < 2 {
		return errors.New("entries: a shared place lists at least two entries")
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
