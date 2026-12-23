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

	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

var sharedPlaceIDPattern = regexp.MustCompile(`^place:v[1-9][0-9]*:[0-9a-f]{64}$`)

// savedSharedCode is the scanner's list of places in the code that several
// entries reach. Sharing is a fact; it does not say that one repair is
// enough. Absent in a report from a build before shared code.
type savedSharedCode struct {
	Version int                `json:"version"`
	Places  []savedSharedPlace `json:"places"`
	// Cards and IncludedPages are the card index (card_index.go).
	Cards         []savedCard         `json:"cards"`
	IncludedPages []savedIncludedPage `json:"included_pages"`
	// Registrations and Objects are the registered functions of rule 4
	// (wire_registrations.go); FileDigests the digests of the files of their
	// locations that files does not list.
	Registrations       []savedRegistration `json:"registrations"`
	Objects             []savedObject       `json:"objects"`
	FileDigests         []savedFileDigest   `json:"file_digests"`
	UntiedLeftOut       int                 `json:"untied_left_out"`
	UntiedWithoutObject int                 `json:"untied_without_object"`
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

// savedSharedCounts counts the place's entries, the entries with a use that
// asks for a repair, and the listed uses by outcome.
type savedSharedCounts struct {
	Entries         int `json:"entries"`
	EntriesToRepair int `json:"entries_to_repair"`
	Vulnerable      int `json:"vulnerable"`
	Exposed         int `json:"exposed"`
	PoorPractice    int `json:"poor_practice"`
	Review          int `json:"review"`
	Protected       int `json:"protected"`
	NotApplicable   int `json:"not_applicable"`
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

// compareSharedPlaces is the saved order of places: Vulnerable and Exposed
// uses together, then Poor practice uses, Review uses and entries, each
// descending, then the ID.
func compareSharedPlaces(a, b savedSharedPlace) int {
	x, y := a.Counts, b.Counts
	return cmp.Or(cmp.Compare(y.Vulnerable+y.Exposed, x.Vulnerable+x.Exposed), cmp.Compare(y.PoorPractice, x.PoorPractice),
		cmp.Compare(y.Review, x.Review), cmp.Compare(y.Entries, x.Entries), cmp.Compare(a.ID, b.ID))
}

// add counts one listed use by the outcome of its final status, and reports
// whether it asks for a repair. A status outside the list adds to no outcome.
func (c *savedSharedCounts) add(status string) bool {
	o, _, ok := scanmeaning.FinalStatus(status)
	if !ok {
		return false
	}
	switch o {
	case scanmeaning.OutcomeConfirmed:
		c.Vulnerable++
	case scanmeaning.OutcomeExposed:
		c.Exposed++
	case scanmeaning.OutcomePoorPractice:
		c.PoorPractice++
	case scanmeaning.OutcomeReview:
		c.Review++
	case scanmeaning.OutcomeProtected:
		c.Protected++
	case scanmeaning.OutcomeNotApplicable:
		c.NotApplicable++
	}
	return o.Repair()
}

// validateSharedCode applies the scanner's shape checks to a saved list: well
// formed unique IDs, known entries and uses, each use under its own entry,
// counts that match the uses' final statuses, known roles and
// input_source_here values, and sorted lists. The rule version was checked
// when the report was decoded.
func validateSharedCode(s *savedSharedCode, i reportIndex) error {
	if s == nil {
		return nil
	}
	if s.Places == nil {
		return errors.New("invalid_schema: shared code needs a places array")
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
		if !sharedRoleKnown(p.Role) {
			return errors.New("invalid_schema: unknown shared place role for this rule version")
		}
		if err := validateSharedPlace(p, i); err != nil {
			return err
		}
	}
	return nil
}

func validateSharedPlace(p savedSharedPlace, i reportIndex) error {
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
	if p.Entries == nil || p.SiblingsWithout == nil || len(p.Entries) < 2 && (p.Role != "operation" || len(p.Entries) == 0) {
		// From rule 5 an operation that one entry reaches is listed when it
		// stands on a card; validateCardIndex checks that it does.
		return errors.New("invalid_schema: a shared place lists at least two entries, an operation on a card one, and a siblings array")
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
		repair := false
		for k, id := range e.UseIDs {
			u, ok := i.uses[id]
			if !ok || u.EntryID != e.EntryID || k > 0 && e.UseIDs[k-1] >= id {
				return referenceError("unknown, unsorted or another entry's use in a shared place")
			}
			status := i.byUse[id].Status
			if !slices.Contains(statuses, status) {
				statuses = append(statuses, status)
			}
			repair = counts.add(status) || repair
		}
		if repair {
			counts.EntriesToRepair++
		}
		slices.Sort(statuses)
		if !slices.Equal(statuses, e.Statuses) {
			return errors.New("invalid_schema: shared place statuses differ from the listed uses")
		}
		if v := e.InputSourceHere; v != nil && !oneOf(*v, "inside", "outside", "mixed") ||
			(p.Role == "value_step") != (v != nil) {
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
	if p.Role != "wrapper" && len(p.SiblingsWithout) > 0 {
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
