package codescan

import (
	"cmp"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// sharedCodeReaderVersion is the newest shared code rule version this reader
// knows. The scanner's analysis.SharedCodeRuleVersion writes it.
const sharedCodeReaderVersion = 2

// sharedNewerVersionNote is shown for a list of a newer rule version. Places
// of the roles this reader knows are shown; places of other roles are not.
const sharedNewerVersionNote = "These places were recorded by a newer rule version than this build knows. " +
	"Places of a role this build does not know are not shown."

var sharedPlaceIDPattern = regexp.MustCompile(`^place:v[1-9][0-9]*:[0-9a-f]{64}$`)

// savedSharedCode is the scanner's list of places in the code that several
// entries reach. Sharing is a fact; it does not say that one repair is
// enough. Absent in a report from a build before shared code.
type savedSharedCode struct {
	Version int                `json:"version"`
	Places  []savedSharedPlace `json:"places"`
	// Cards and IncludedPages are saved from rule 2 (card_index.go).
	Cards         []savedCard         `json:"cards"`
	IncludedPages []savedIncludedPage `json:"included_pages"`
}

type savedSharedPlace struct {
	ID              string             `json:"id"`
	Role            string             `json:"role"`
	EvidenceKind    string             `json:"evidence_kind"`
	Location        span               `json:"location"`
	SHA256          string             `json:"sha256"`
	Title           string             `json:"title"`
	Counts          savedSharedCounts  `json:"counts"`
	Entries         []savedSharedEntry `json:"entries"`
	SiblingsWithout []string           `json:"siblings_without"`
}

type savedSharedCounts struct {
	Entries            int `json:"entries"`
	EntriesWithFinding int `json:"entries_with_finding"`
	Findings           int `json:"findings"`
	Review             int `json:"review"`
	Protected          int `json:"protected"`
	NotApplicable      int `json:"not_applicable"`
}

type savedSharedEntry struct {
	EntryID         string   `json:"entry_id"`
	UseIDs          []string `json:"use_ids"`
	Statuses        []string `json:"statuses"`
	InputSourceHere *string  `json:"input_source_here"`
}

// UnmarshalJSON requires input_source_here to be present; it is null for
// every role but a value step.
func (e *savedSharedEntry) UnmarshalJSON(data []byte) error {
	var members map[string]json.RawMessage
	if err := json.Unmarshal(data, &members); err != nil || members == nil {
		return errors.New("invalid_schema: shared place entry must be an object")
	}
	if _, ok := members["input_source_here"]; !ok {
		return errors.New("invalid_schema: shared place entry lacks input_source_here")
	}
	type plain savedSharedEntry
	return json.Unmarshal(data, (*plain)(e))
}

func sharedRoleKnown(role string) bool {
	return oneOf(role, "operation", "value_step", "wrapper")
}

// knownSharedPlaces returns the places of roles this reader knows and
// whether places of a newer rule version were left out.
func knownSharedPlaces(s *savedSharedCode) ([]savedSharedPlace, bool) {
	if s == nil {
		return nil, false
	}
	out := make([]savedSharedPlace, 0, len(s.Places))
	skipped := false
	for _, p := range s.Places {
		if sharedRoleKnown(p.Role) {
			out = append(out, p)
		} else {
			skipped = true
		}
	}
	return out, skipped
}

func sharedStatusGroup(status string) string {
	switch status {
	case "confirmed_vulnerability", "poor_practice":
		return "findings"
	case "needs_review", "needs_evidence", "supported_potential":
		return "review"
	case "protected_for_claim":
		return "protected"
	case "not_applicable":
		return "not_applicable"
	}
	return ""
}

func compareSharedPlaces(a, b savedSharedPlace) int {
	if c := cmp.Compare(b.Counts.Findings, a.Counts.Findings); c != 0 {
		return c
	}
	if c := cmp.Compare(b.Counts.Review, a.Counts.Review); c != 0 {
		return c
	}
	if c := cmp.Compare(b.Counts.Entries, a.Counts.Entries); c != 0 {
		return c
	}
	return cmp.Compare(a.ID, b.ID)
}

// validateSharedCode applies the scanner's shape checks to a saved list: well
// formed unique IDs, known entries and uses, each use under its own entry,
// counts that match the uses' final statuses, known input_source_here values
// and sorted lists. A role this reader does not know is accepted only from a
// newer rule version, which later readers skip.
func validateSharedCode(s *savedSharedCode, i reportIndex) error {
	if s == nil {
		return nil
	}
	if s.Version < 1 || s.Places == nil {
		return errors.New("invalid_schema: shared code needs a rule version and a places array")
	}
	if err := validateCardIndexShape(s); err != nil {
		return err
	}
	ids := map[string]bool{}
	for n, p := range s.Places {
		if !sharedPlaceIDPattern.MatchString(p.ID) || ids[p.ID] {
			return referenceError("malformed or duplicate shared place ID")
		}
		ids[p.ID] = true
		if n > 0 && compareSharedPlaces(s.Places[n-1], p) >= 0 {
			return errors.New("invalid_schema: shared places are not in saved order")
		}
		known := sharedRoleKnown(p.Role)
		if !known && s.Version <= sharedCodeReaderVersion {
			return errors.New("invalid_schema: unknown shared place role for this rule version")
		}
		if err := validateSharedPlace(p, known, i); err != nil {
			return err
		}
	}
	return nil
}

func validateSharedPlace(p savedSharedPlace, known bool, i reportIndex) error {
	if !sharedLabel(p.Role) || !sharedLabel(p.EvidenceKind) {
		return errors.New("invalid_schema: shared place role and evidence kind must be labels")
	}
	s := p.Location
	if !safePath(s.File) || s.StartLine < 1 || s.EndLine < s.StartLine || s.StartByte < 0 || s.EndByte <= s.StartByte || !isHex(p.SHA256, 64) {
		return errors.New("invalid_schema: shared place needs a source span and digest")
	}
	if !utf8.ValidString(p.Title) || utf8.RuneCountInString(p.Title) > 120 || strings.ContainsFunc(p.Title, func(r rune) bool {
		return unicode.IsControl(r) || r == 0x2028 || r == 0x2029
	}) {
		return errors.New("invalid_schema: shared place title is one line of at most 120 characters")
	}
	if p.Entries == nil || p.SiblingsWithout == nil || len(p.Entries) < 2 {
		return errors.New("invalid_schema: a shared place lists at least two entries and a siblings array")
	}
	listed := map[string]bool{}
	counts := savedSharedCounts{Entries: len(p.Entries)}
	for n, e := range p.Entries {
		if _, ok := i.entries[e.EntryID]; !ok || n > 0 && p.Entries[n-1].EntryID >= e.EntryID {
			return referenceError("unknown, duplicate or unsorted shared place entry")
		}
		listed[e.EntryID] = true
		if e.UseIDs == nil || e.Statuses == nil {
			return errors.New("invalid_schema: shared place entry needs use and status arrays")
		}
		var statuses []string
		finding := false
		for k, id := range e.UseIDs {
			u, ok := i.uses[id]
			if !ok || u.EntryID != e.EntryID || k > 0 && e.UseIDs[k-1] >= id {
				return referenceError("unknown, unsorted or another entry's use in a shared place")
			}
			status := i.byUse[id].Status
			if !slices.Contains(statuses, status) {
				statuses = append(statuses, status)
			}
			switch sharedStatusGroup(status) {
			case "findings":
				counts.Findings++
				finding = true
			case "review":
				counts.Review++
			case "protected":
				counts.Protected++
			case "not_applicable":
				counts.NotApplicable++
			}
		}
		if finding {
			counts.EntriesWithFinding++
		}
		slices.Sort(statuses)
		if !slices.Equal(statuses, e.Statuses) {
			return errors.New("invalid_schema: shared place statuses differ from the listed uses")
		}
		if v := e.InputSourceHere; v != nil && !oneOf(*v, "inside", "outside", "mixed") ||
			known && (p.Role == "value_step") != (v != nil) {
			return errors.New("invalid_schema: input_source_here is set for value steps only, to inside, outside or mixed")
		}
	}
	if counts != p.Counts {
		return errors.New("invalid_schema: shared place counts differ from the listed uses")
	}
	for n, id := range p.SiblingsWithout {
		if _, ok := i.entries[id]; !ok || listed[id] || n > 0 && p.SiblingsWithout[n-1] >= id {
			return referenceError("unknown, listed or unsorted sibling entry")
		}
	}
	if known && p.Role != "wrapper" && len(p.SiblingsWithout) > 0 {
		return errors.New("invalid_schema: only a wrapper lists siblings")
	}
	return nil
}

func sharedLabel(s string) bool {
	if s == "" || len(s) > 64 {
		return false
	}
	for k := 0; k < len(s); k++ {
		if c := s[k]; !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.') {
			return false
		}
	}
	return true
}
