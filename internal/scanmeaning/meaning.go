// Package scanmeaning owns what the saved values of a Code Scan report mean
// to a reader: the outcome of a record, its primary type and problem key, how
// far a setting reaches and which group it stands in, what the saved answer
// of one check says, and which repair strategy a record's kind, answers and
// codes select (strategy.go). Code Scan defines each meaning here once, on the
// values as they are saved. Code Scan's reports and the remediation Agent
// both call it and neither restates it, so it imports neither of them.
package scanmeaning

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// Outcome is the result of one record as people read it. It is a struct, so
// the compiler refuses to order, convert or index one: Priority orders
// outcomes, Worst reduces them, CompareOutcomes sorts them, and two outcomes
// are only ever compared for equality. The zero value is Vulnerable.
type Outcome struct{ n uint8 }

// The six outcomes, in the order of the report's columns, which is no
// urgency. They are values and never assigned.
var (
	OutcomeConfirmed     = Outcome{0}
	OutcomeExposed       = Outcome{1}
	OutcomePoorPractice  = Outcome{2}
	OutcomeReview        = Outcome{3}
	OutcomeProtected     = Outcome{4}
	OutcomeNotApplicable = Outcome{5}
)

// Outcomes lists the six outcomes in column order.
func Outcomes() []Outcome {
	return []Outcome{OutcomeConfirmed, OutcomeExposed, OutcomePoorPractice, OutcomeReview, OutcomeProtected, OutcomeNotApplicable}
}

// OutcomeByKey is the outcome of a key (Outcome.Key); ok is false for a
// word that is no key. Every reader of a saved key asks here.
func OutcomeByKey(key string) (o Outcome, ok bool) {
	for _, o := range Outcomes() {
		if o.Key() == key {
			return o, true
		}
	}
	return OutcomeNotApplicable, false
}

// Saved record types.
const (
	recordFinding    = "finding"
	recordAnalysis   = "analysis"
	recordProtection = "protection"
)

// The final statuses, by name where a rule below reads one.
const (
	statusConfirmed     = "confirmed_vulnerability"
	statusExposure      = "confirmed_data_exposure"
	statusPoorPractice  = "poor_practice"
	statusNeedsEvidence = "needs_evidence"
	statusPotential     = "supported_potential"
	statusProtected     = "protected_for_claim"
	statusNotApplicable = "not_applicable"
)

// stateCompleted is the state of an assessment or path group whose request
// was answered.
const stateCompleted = "completed"

// finalStatuses is the closed list of final statuses, in the order a review
// lists them, each with its outcome and the record type that belongs to it.
var finalStatuses = []struct {
	status     string
	outcome    Outcome
	recordType string
}{
	{statusConfirmed, OutcomeConfirmed, recordFinding},
	{statusExposure, OutcomeExposed, recordFinding},
	{statusPoorPractice, OutcomePoorPractice, recordFinding},
	{"needs_review", OutcomeReview, recordAnalysis},
	{statusNeedsEvidence, OutcomeReview, recordAnalysis},
	{statusPotential, OutcomeReview, recordAnalysis},
	{statusProtected, OutcomeProtected, recordProtection},
	{statusNotApplicable, OutcomeNotApplicable, recordAnalysis},
}

// FinalStatuses lists the eight final statuses in review order.
func FinalStatuses() []string {
	out := make([]string, len(finalStatuses))
	for i, f := range finalStatuses {
		out[i] = f.status
	}
	return out
}

// FinalStatus is the outcome of a final status and the record type that
// belongs to it; ok is false for a status outside the list. A final status is
// no assessment word: the raw finding_status of an assessment is one of
// AssessmentStatuses, which each reader asks of AssessmentStatus.
func FinalStatus(status string) (o Outcome, recordType string, ok bool) {
	for _, f := range finalStatuses {
		if f.status == status {
			return f.outcome, f.recordType, true
		}
	}
	return OutcomeReview, "", false
}

// ValidRecord reports a final status beside its own record type.
func ValidRecord(recordType, status string) bool {
	_, want, ok := FinalStatus(status)
	return ok && recordType == want
}

// RepairStatus reports a final status that asks for a repair.
func RepairStatus(status string) bool {
	o, _, ok := FinalStatus(status)
	return ok && o.Repair()
}

// AssessmentStatuses lists the seven words that a raw assessment or one of
// its path groups may say as finding_status: the final statuses without
// confirmed_data_exposure, in the same order. Only the scanner decides that
// a claim is a disclosure, so no assessment says it.
func AssessmentStatuses() []string {
	out := make([]string, 0, len(finalStatuses)-1)
	for _, f := range finalStatuses {
		if f.status != statusExposure {
			out = append(out, f.status)
		}
	}
	return out
}

// AssessmentStatus reports one of the seven words of AssessmentStatuses.
func AssessmentStatus(word string) bool {
	_, _, ok := FinalStatus(word)
	return ok && word != statusExposure
}

// PracticeRuleStatus reports a final status that a scanner rule may set,
// with the strategy basis practice_rule: Poor practice, or a Confirmed data
// exposure that a rule proved.
func PracticeRuleStatus(final string) bool {
	o, _, ok := FinalStatus(final)
	return ok && (o == OutcomePoorPractice || o == OutcomeExposed)
}

// PathGroup is one path group of an assessment as it is saved, each field
// named after its saved key.
type PathGroup struct {
	SavedStatus        string // "status": the state of the group's request, not_run, failed or completed
	SavedFindingStatus string // "finding_status": the raw word the group answered
}

// AnsweredPathGroup is the index of the path group whose answers the scanner
// kept on the assessment: the first completed group that says
// confirmed_vulnerability, else the first completed group, else -1. It reads
// the raw word, not the outcome, so a group that says poor_practice never
// wins over the first completed one.
func AnsweredPathGroup(groups []PathGroup) int {
	first := -1
	for i, g := range groups {
		if g.SavedStatus != stateCompleted {
			continue
		}
		if g.SavedFindingStatus == statusConfirmed {
			return i
		}
		if first < 0 {
			first = i
		}
	}
	return first
}

// Basis is what a reader proved about the assessment of one record, each
// fact by its own code. The rules that read it are here; the proofs stay in
// each reader. The two words are named after their saved keys.
type Basis struct {
	SavedStatus        string // "status" of the assessment: the state of its request, not_run, failed or completed
	SavedFindingStatus string // "finding_status" of the assessment: its raw word
	Blocked            bool   // the assessment has a blocking gap
	Practice           bool   // the record carries the recorded basis of a practice rule
	RuledOut           bool   // the record carries a recorded basis for Not applicable other than the assessment's word
}

// Support says whether a final status has the assessment it needs, and if
// not, which test failed first. Readers choose their message by it. Only
// Supported accepts: a reader refuses every other value, the zero value and
// one it does not name included.
type Support uint8

// The answers of FinalSupport, in the order of its tests. The zero value is
// none of them.
const (
	// Supported: the final status has the assessment it needs.
	Supported Support = iota + 1
	// UnsupportedByAssessment: a Confirmed vulnerability or a Supported
	// potential without a completed assessment that says it, or a Confirmed
	// vulnerability beside a blocking gap.
	UnsupportedByAssessment
	// NoPracticeBasis: a Poor practice without a settled assessment that says
	// it and without the basis of a practice rule.
	NoPracticeBasis
	// NoExposureBasis: a Confirmed data exposure that its assessment did not
	// set (StatusFromAssessment) and no practice rule proved.
	NoExposureBasis
	// NoRuledOutBasis: Not applicable that neither the assessment says nor a
	// recorded basis rules out.
	NoRuledOutBasis
	// ConflictsWithConfirmation: a settled assessment says
	// confirmed_vulnerability and the final status is another, which only an
	// exposure may be.
	ConflictsWithConfirmation
)

// FinalSupport is the rule that pairs a final status with its assessment.
// Settled means completed, saying that word, without a blocking gap. A
// Confirmed vulnerability needs a completed assessment that says it without a
// blocking gap, a Supported potential a completed one that says it. Poor
// practice needs a settled one or the basis of a practice rule. A Confirmed
// data exposure needs StatusFromAssessment or that basis. Not applicable needs
// the assessment's own word or a recorded basis. Whatever the status, a
// settled Confirmed vulnerability is kept, or becomes an exposure.
func FinalSupport(final string, b Basis) Support {
	settled := func(status string) bool {
		return b.SavedStatus == stateCompleted && b.SavedFindingStatus == status && !b.Blocked
	}
	switch final {
	case statusConfirmed, statusPotential:
		if b.SavedStatus != stateCompleted || b.SavedFindingStatus != final || final == statusConfirmed && b.Blocked {
			return UnsupportedByAssessment
		}
	case statusPoorPractice:
		if !settled(final) && !b.Practice {
			return NoPracticeBasis
		}
	case statusExposure:
		if !StatusFromAssessment(final, b.SavedStatus, b.SavedFindingStatus, b.Blocked) && !b.Practice {
			return NoExposureBasis
		}
	case statusNotApplicable:
		if b.SavedFindingStatus != final && !b.RuledOut {
			return NoRuledOutBasis
		}
	}
	if settled(statusConfirmed) && final != b.SavedFindingStatus && final != statusExposure {
		return ConflictsWithConfirmation
	}
	return Supported
}

// ProtectionFacts is what a reader proved about the protection of one record.
// The three are named, so a call cannot give one in the place of another.
type ProtectionFacts struct {
	Supported    bool // the reader proved the protection for the record's claim
	WouldPresent bool // a rule of the scanner would present the protection without a model
	Downgraded   bool // an explicit missing input or blocking gap withheld the protection
}

// ProtectedClaimHolds reports whether a Protected word may stand on a record.
// Without the reader's proof (Supported), the final status may not be
// Protected; a raw Protected assessment may stay only beside Needs evidence
// after a downgrade; and a rule that would present it must have been
// downgraded.
func ProtectedClaimHolds(final string, b Basis, p ProtectionFacts) bool {
	return p.Supported || final != statusProtected &&
		(b.SavedFindingStatus != statusProtected || final == statusNeedsEvidence && p.Downgraded) &&
		(!p.WouldPresent || p.Downgraded)
}

// StatusFromAssessment reports whether the completed assessment of a record
// is the basis of its final status, so the model's answers set it. That
// holds when the assessment says the same status. A confirmed data exposure
// is no word of an assessment: the scanner alone decides which claim is a
// disclosure, so its basis is a completed assessment that established a
// confirmed vulnerability or a poor practice without a blocking gap.
// Otherwise a scanner rule set the status: an exposure then holds only by
// the recorded support of that rule, which each reader checks on its own
// records. assessmentState and assessmentStatus are the saved status and
// finding_status of the assessment; blocked says that it has a blocking gap.
func StatusFromAssessment(status, assessmentState, assessmentStatus string, blocked bool) bool {
	if assessmentState != stateCompleted {
		return false
	}
	if assessmentStatus == status {
		return true
	}
	return status == statusExposure && !blocked && (assessmentStatus == statusConfirmed || assessmentStatus == statusPoorPractice)
}

// ValidationSetsStatus reports whether the answer of a record's validation
// question set its final status, so its validation is decided: sufficient
// sets Protected, insufficient sets Poor practice, each only from a completed
// assessment without a blocking gap. Otherwise the validation stays open, as
// Review, whatever the record's own status. The reader proves that the
// question is the record's own validation claim. assessmentState is the saved
// status of the assessment, answer its saved validation answer.
func ValidationSetsStatus(final, assessmentState, answer string, blocked bool) bool {
	if assessmentState != stateCompleted || blocked {
		return false
	}
	return answer == "sufficient" && final == statusProtected || answer == "insufficient" && final == statusPoorPractice
}

// OutcomeOf is the outcome of a record by its saved record_type and status.
// Not applicable holds beside any record type. Any other status outside the
// list, or beside a record type that is not its own, is Review: it is never a
// repair and never a protection.
func OutcomeOf(recordType, status string) Outcome {
	o, want, _ := FinalStatus(status)
	if o == OutcomeNotApplicable || recordType == want {
		return o
	}
	return OutcomeReview
}

// Repair reports an outcome that asks for a repair: Vulnerable, Exposed or
// Poor practice.
func (o Outcome) Repair() bool {
	return o == OutcomeConfirmed || o == OutcomeExposed || o == OutcomePoorPractice
}

// Active reports an outcome that still asks for work: a repair or Review.
func (o Outcome) Active() bool { return o.Repair() || o == OutcomeReview }

// Priority is the urgency of an outcome, 0 first: Vulnerable and Exposed
// alike, then Poor practice, Review, Protected and Not applicable. A value
// outside the six comes last.
func (o Outcome) Priority() int {
	switch o {
	case OutcomeConfirmed, OutcomeExposed:
		return 0
	case OutcomePoorPractice:
		return 1
	case OutcomeReview:
		return 2
	case OutcomeProtected:
		return 3
	case OutcomeNotApplicable:
		return 4
	}
	return 5
}

// Highest reports an outcome of the first priority: Vulnerable or Exposed.
func (o Outcome) Highest() bool { return o.Priority() == 0 }

// Worst is the outcome of the two that comes first by CompareOutcomes, so a
// reduction does not depend on the order of its members. Not applicable is
// its neutral start.
func Worst(a, b Outcome) Outcome {
	if CompareOutcomes(b, a) < 0 {
		return b
	}
	return a
}

// CompareOutcomes orders outcomes by Priority. Vulnerable and Exposed share a
// priority; where one of the two must stand first, it is Vulnerable, the
// first column.
func CompareOutcomes(a, b Outcome) int {
	return cmp.Or(cmp.Compare(a.Priority(), b.Priority()), cmp.Compare(a.n, b.n))
}

// Words names an outcome as the result of something: of a record, a problem,
// a caller or a member of a SARIF result. Column names the same outcome where
// records or problems are counted. A value outside the six has no name.
func (o Outcome) Words() string {
	switch o {
	case OutcomeConfirmed:
		return "Confirmed vulnerability"
	case OutcomeExposed:
		return "Confirmed data exposure"
	case OutcomePoorPractice:
		return "Poor practice"
	case OutcomeReview:
		return "Review"
	case OutcomeProtected:
		return "Protected"
	case OutcomeNotApplicable:
		return "Not applicable"
	}
	return ""
}

// Column names an outcome as a column: in a table header, a count, a
// category, a sort or a filter. Only the two highest outcomes have a column
// word of their own. A value outside the six has no name.
func (o Outcome) Column() string {
	switch o {
	case OutcomeConfirmed:
		return "Vulnerable"
	case OutcomeExposed:
		return "Exposed"
	}
	return o.Words()
}

// Key is the count key of an outcome: the name of its column in the results of
// a query. A value outside the six has no key.
func (o Outcome) Key() string {
	switch o {
	case OutcomeConfirmed:
		return "vulnerable"
	case OutcomeExposed:
		return "exposed"
	case OutcomePoorPractice:
		return "poor_practice"
	case OutcomeReview:
		return "review"
	case OutcomeProtected:
		return "protected"
	case OutcomeNotApplicable:
		return "not_applicable"
	}
	return ""
}

// The answer of one check in front of an operation, for the record's own
// claim.
const (
	answerProtects       = "protects"
	answerDoesNotProtect = "does_not_protect"
	answerNotJudged      = "not_judged"
)

// ProtectionAnswer is what the saved assessment of one record says about its
// check, and who said it: model, without_model_request, or empty when nobody
// answered. The status of the assessment is read before the saved word, so a
// word beside a failed or never sent request claims nothing. A word this
// function does not know reads as not judged and is never an error; the
// caller keeps it as saved.
func ProtectionAnswer(assessmentStatus, savedProtection string, outcome Outcome) (answer, source string) {
	switch assessmentStatus {
	case "not_run":
		if outcome == OutcomeProtected {
			return answerProtects, "without_model_request"
		}
	case stateCompleted:
		switch savedProtection {
		case "sufficient", "protected":
			return answerProtects, "model"
		case "insufficient", "vulnerable":
			return answerDoesNotProtect, "model"
		}
		return answerNotJudged, "model"
	}
	return answerNotJudged, ""
}

// AnswerWords is the words of an answer, and whether the record's status and
// its reason or limit must be printed with them. The answer is about the
// operation and the status is the record's outcome; where the two differ in
// meaning, the answer alone would mislead. An answer that is not judged
// claims nothing.
func AnswerWords(answer string, outcome Outcome) (words string, withStatus bool) {
	switch answer {
	case answerProtects:
		return "protects", outcome != OutcomeProtected
	case answerDoesNotProtect:
		return "does not protect", !outcome.Active()
	}
	return "not judged", false
}

// PrimaryType is the primary type of a record: its first finding type, else
// the kind of its declared check, else the kind of its use.
func PrimaryType(typeIDs []string, checkKind, useKind string) string {
	switch {
	case len(typeIDs) > 0:
		return typeIDs[0]
	case checkKind != "":
		return checkKind
	}
	return useKind
}

// Located reports a saved operation with a file and a byte range. Only such
// an operation has a problem key; a record without one is a problem of its
// own.
func Located(file string, start, end int) bool {
	return file != "" && end > start && start >= 0
}

// ProblemKey is the identity of one problem, zazzlesProblem/v1: the
// lowercase hexadecimal SHA-256 of the compact JSON array [file, start byte,
// end byte, primary type], as encoding/json writes it, with one more member
// when the problem has a target: the setting target (SettingTarget) for a
// setting, or the owner entry ID for a problem at one entry or page. A
// problem on a card has no target.
func ProblemKey(file string, start, end int, primaryType string, target any) string {
	key := []any{file, start, end, primaryType}
	if target != nil {
		key = append(key, target)
	}
	return hashJSON(key)
}

func hashJSON(v any) string {
	raw, _ := json.Marshal(v)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// Kinds of a setting's reach, as saved in setting_scope.
const (
	// SettingApplication is a project or deployment setting: it holds for
	// the whole application, wherever the scanner recorded it.
	SettingApplication = "application"
	// SettingGroup is a setting for a bounded part of an application: a
	// directory, a path prefix or another common registration.
	SettingGroup = "group"
	// SettingEntry is a setting written for one registration.
	SettingEntry = "entry"
	// SettingUnknown is a setting whose reach is missing, contradictory or
	// unresolved.
	SettingUnknown = "unknown"
)

// SettingScope is the saved setting_scope of a setting.
type SettingScope struct {
	Kind          string
	ApplicationID string
	Qualifier     string
	EntryIDs      []string
}

// SettingHome is where a setting is shown: its kind, the application that
// a proven root names, the qualifier that applies, the exact members of a
// group or entry, and whether the reach was recorded.
type SettingHome struct {
	Kind          string
	ApplicationID string
	Qualifier     string
	EntryIDs      []string
	Recorded      bool
}

// SettingHomeOf returns the home of a setting from its saved setting_scope,
// nil when none is saved, and the scope of its configuration, which is only
// the qualifier when setting_scope has none. Nothing is read out of the scope
// text: a setting without a saved setting_scope has an unknown reach.
func SettingHomeOf(scope *SettingScope, configurationScope string) SettingHome {
	if scope == nil {
		return SettingHome{Kind: SettingUnknown, Qualifier: configurationScope}
	}
	return SettingHome{Kind: scope.Kind, ApplicationID: scope.ApplicationID, Qualifier: cmp.Or(scope.Qualifier, configurationScope),
		EntryIDs: scope.EntryIDs, Recorded: true}
}

// SettingTarget is what a setting holds for, as one value of the problem key
// (ProblemKey): its kind, the application, the qualifier and the exact
// members, each null when it has none. Two records of one check at one place
// with the same target are one setting problem.
func SettingTarget(h SettingHome) []any {
	target := []any{h.Kind, nil, nil, nil}
	if h.ApplicationID != "" {
		target[1] = h.ApplicationID
	}
	if h.Qualifier != "" {
		target[2] = h.Qualifier
	}
	if len(h.EntryIDs) > 0 {
		ids := slices.Clone(h.EntryIDs)
		slices.Sort(ids)
		target[3] = ids
	}
	return target
}

// SettingGroupKey names the group of the settings part that a setting home
// belongs to: one application, one scope (its qualifier and its members), or,
// for a reach that is not recorded, the setting problem alone. problem is the
// setting's problem key, or its SettingRecordName when it has none.
func SettingGroupKey(h SettingHome, problem string) string {
	key := []any{SettingUnknown, problem}
	switch h.Kind {
	case SettingApplication:
		key = []any{SettingApplication, h.ApplicationID}
	case SettingGroup:
		target := SettingTarget(h)
		key = []any{SettingGroup, target[2], target[3]}
	}
	return "setting:" + hashJSON(key)
}

// SettingRecord is the saved fields that name a setting record whose
// operation is not Located.
type SettingRecord struct {
	FindingID           string
	UseID               string
	EntryID             string
	InvocationContextID string
	File                string
	StartLine           int
	SinkText            string
}

// SettingRecordName names each of the given records, in their order, by its
// finding ID and its occurrence among the records of that ID. The occurrence
// follows the records' own fields, so a name does not change when the records
// are reordered.
func SettingRecordName(records []SettingRecord) []string {
	byID := map[string][]int{}
	for i, r := range records {
		byID[r.FindingID] = append(byID[r.FindingID], i)
	}
	names := make([]string, len(records))
	for id, list := range byID {
		slices.SortStableFunc(list, func(a, b int) int {
			x, y := records[a], records[b]
			return cmp.Or(strings.Compare(x.UseID, y.UseID), strings.Compare(x.EntryID, y.EntryID), strings.Compare(x.InvocationContextID, y.InvocationContextID),
				strings.Compare(x.File, y.File), cmp.Compare(x.StartLine, y.StartLine), strings.Compare(x.SinkText, y.SinkText))
		})
		for n, i := range list {
			names[i] = fmt.Sprintf("record %s %d", id, n)
		}
	}
	return names
}
