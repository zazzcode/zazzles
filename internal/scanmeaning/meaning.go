// Package scanmeaning owns what the saved values of a Code Scan report mean
// to a reader: the outcome of a record, its primary type and problem key, how
// far a setting reaches and which group it stands in, and what the saved
// answer of one check says. Code Scan defines each meaning here once, on the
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

// Outcome is the result of one record as people read it. The order is the
// order of severity: a lower value is worse.
type Outcome int

const (
	OutcomeConfirmed Outcome = iota
	OutcomePoorPractice
	OutcomeReview
	OutcomeProtected
	OutcomeNotApplicable
)

// OutcomeOf is the outcome of a record by its saved record_type and status:
// Not applicable by its status; a finding is Confirmed or Poor practice by
// its status; a protection record is Protected; any other record is Review.
func OutcomeOf(recordType, status string) Outcome {
	switch {
	case status == "not_applicable":
		return OutcomeNotApplicable
	case recordType == "finding" && status == "confirmed_vulnerability":
		return OutcomeConfirmed
	case recordType == "finding":
		return OutcomePoorPractice
	case recordType == "protection":
		return OutcomeProtected
	}
	return OutcomeReview
}

// Active reports an outcome that still asks for work: Confirmed, Poor
// practice or Review.
func (o Outcome) Active() bool { return o <= OutcomeReview }

// Words names an outcome for people.
func (o Outcome) Words() string {
	switch o {
	case OutcomeConfirmed:
		return "Confirmed"
	case OutcomePoorPractice:
		return "Poor practice"
	case OutcomeReview:
		return "Review"
	case OutcomeProtected:
		return "Protected"
	}
	return "Not applicable"
}

// Key is the count key of an outcome: the name of its column in the results of
// a query.
func (o Outcome) Key() string {
	switch o {
	case OutcomeConfirmed:
		return "vulnerable"
	case OutcomePoorPractice:
		return "poor_practice"
	case OutcomeReview:
		return "review"
	case OutcomeProtected:
		return "protected"
	}
	return "not_applicable"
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
	case "completed":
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
