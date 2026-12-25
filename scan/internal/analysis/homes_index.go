package analysis

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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

// CardEligible is the one rule of a card: two or more distinct entries reach
// the function (operationSet.relations).
func CardEligible(entries int) bool { return entries >= 2 }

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

// Card is one function that two or more entries reach, with every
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
