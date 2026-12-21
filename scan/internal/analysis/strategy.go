package analysis

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"slices"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// StrategyChoice names the repair pattern of a finding. Go chooses it from the
// finding kind, the final status, the saved answers and three closed scanner
// codes; the catalog lives in analysispacks. It is presentation: it changes no
// status, ID or request. Every member is always written, null where empty.
type StrategyChoice struct {
	Primary *string  `json:"primary"`
	Also    []string `json:"also"`
	// Established is true when the status asks for a repair
	// (scanmeaning.RepairStatus); otherwise the strategy is the pattern to
	// check.
	Established bool              `json:"established"`
	Basis       *string           `json:"basis"`
	Matched     map[string]string `json:"matched"`
	Reason      *string           `json:"reason"`
}

// Strategy basis and reason values.
const (
	StrategyBasisAnswer       = scanmeaning.StrategyBasisAnswer
	StrategyBasisFact         = scanmeaning.StrategyBasisFact
	StrategyBasisKind         = scanmeaning.StrategyBasisKind
	StrategyBasisPracticeRule = scanmeaning.StrategyBasisPracticeRule

	StrategyNoRepairForStatus = "no_repair_for_status"
	StrategyNoStrategyForKind = "no_strategy_for_kind"
)

// StrategyMaxAlso is the most strategies a choice lists beside the primary.
const StrategyMaxAlso = scanmeaning.StrategyMaxAlso

// strategyOtherTable ends each refusal of a choice that this build's selector
// table does not give for the record: it names the cause and the remedy.
const strategyOtherTable = "; a build with another selector table, or an edit, wrote this choice: scan the project again"

var strategyKeys = []string{"also", "basis", "established", "matched", "primary", "reason"}

// UnmarshalJSON requires every member, so a missing one is never read as
// null, and rejects a member it does not know.
func (s *StrategyChoice) UnmarshalJSON(data []byte) error {
	var members map[string]json.RawMessage
	if err := json.Unmarshal(data, &members); err != nil || members == nil {
		return errors.New("strategy: expected an object")
	}
	for _, key := range strategyKeys {
		if _, ok := members[key]; !ok {
			return errors.New("strategy." + key + ": required member is missing")
		}
	}
	for key := range members {
		if !slices.Contains(strategyKeys, key) {
			return errors.New("strategy: unknown member")
		}
	}
	type plain StrategyChoice
	d := json.NewDecoder(bytes.NewReader(data))
	return d.Decode((*plain)(s))
}

// StrategyEstablished reports whether a status is an established defect.
func StrategyEstablished(status string) bool {
	return scanmeaning.RepairStatus(status)
}

// StrategyNoRepair reports a status that gets no repair strategy.
func StrategyNoRepair(status string) bool {
	o, _, ok := scanmeaning.FinalStatus(status)
	return ok && !o.Active()
}

// ValidStrategyID accepts lowercase words joined by single hyphens, at most 64
// characters. A well-formed ID that this build does not know is accepted.
func ValidStrategyID(id string) bool {
	if id == "" || len(id) > 64 || id[0] == '-' || id[len(id)-1] == '-' {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		if c == '-' && id[i-1] == '-' || c != '-' && (c < 'a' || c > 'z') {
			return false
		}
	}
	return true
}

// StrategyCodes builds the closed codes of a use from facts already saved on
// it. The writer selects with them and ValidateStrategy checks with them.
func StrategyCodes(u CandidateUse) []string {
	interpolated := slices.ContainsFunc(u.Gaps, func(g Gap) bool { return g.Kind == "query_text_interpolated" })
	f := u.Authorization
	return scanmeaning.StrategyCodesFrom(interpolated, f != nil && len(f.ResponseFields) > 0, f != nil && slices.Contains(f.Facets, FacetDataExposure))
}

// ValidateStrategy checks a saved choice against its finding's final status
// and its use: the kind, the closed codes and the saved assessment, whose
// answers count only when it completed. The basis and the matched answers
// must be the ones that the selector table of scanmeaning selects for the
// use, and so must each saved strategy that the table names: the primary as
// primary, another as one of also. A well-formed ID that the table does not
// name is accepted, so it needs no catalog. The Agent reader applies the
// same rules with its own wire types.
func ValidateStrategy(s *StrategyChoice, u CandidateUse, status string) error {
	if s == nil {
		return nil
	}
	a := u.Assessment
	answers := map[string]string{}
	if a.Status == "completed" {
		answers = a.Answers
	}
	selected, hasStrategy := scanmeaning.SelectStrategy(u.Kind, answers, StrategyCodes(u))
	if s.Also == nil || s.Matched == nil {
		return errors.New("strategy: also and matched are required lists")
	}
	if s.Established != StrategyEstablished(status) {
		return errors.New("strategy.established: does not fit the status")
	}
	if s.Primary == nil {
		reason := StrategyNoStrategyForKind
		if StrategyNoRepair(status) {
			reason = StrategyNoRepairForStatus
		}
		if s.Reason == nil || *s.Reason != reason || s.Basis != nil || len(s.Also) > 0 || len(s.Matched) > 0 {
			return errors.New("strategy.reason: a choice without a primary needs its reason and nothing else")
		}
		if reason == StrategyNoStrategyForKind && hasStrategy {
			return errors.New("strategy.reason: this kind has a strategy" + strategyOtherTable)
		}
		return nil
	}
	if s.Reason != nil || StrategyNoRepair(status) {
		return errors.New("strategy.reason: a primary strategy has no reason and needs a repairable status")
	}
	if !ValidStrategyID(*s.Primary) {
		return errors.New("strategy.primary: invalid strategy ID")
	}
	if len(s.Also) > StrategyMaxAlso {
		return errors.New("strategy.also: more than two strategies")
	}
	for i, id := range s.Also {
		if !ValidStrategyID(id) || id == *s.Primary || slices.Contains(s.Also[:i], id) {
			return errors.New("strategy.also: invalid or repeated strategy ID")
		}
	}
	if !hasStrategy {
		return errors.New("strategy.primary: this kind has no strategy" + strategyOtherTable)
	}
	// A strategy that this build's table names is the one the selection
	// gives. An ID the table does not name is another build's.
	if scanmeaning.StrategyNamed(*s.Primary) && *s.Primary != selected.Primary {
		return errors.New("strategy.primary: not the strategy that the answers, codes and kind select" + strategyOtherTable)
	}
	for _, id := range s.Also {
		if scanmeaning.StrategyNamed(id) && !slices.Contains(selected.Also, id) {
			return errors.New("strategy.also: a strategy that the answers and codes do not select beside the primary" + strategyOtherTable)
		}
	}
	// The matched answers are the saved answers that the primary's selector
	// names, under every basis.
	if !maps.Equal(s.Matched, selected.Matched) {
		return errors.New("strategy.matched: not the answers that select the strategy" + strategyOtherTable)
	}
	if s.Basis == nil {
		return errors.New("strategy.basis: required with a primary")
	}
	// The writer names a practice rule exactly when the status asks for a
	// repair and the assessment did not set it. Both directions are checked.
	byRule := scanmeaning.RepairStatus(status) && !scanmeaning.StatusFromAssessment(status, a.Status, a.FindingStatus, len(a.BlockingGaps) > 0)
	switch {
	case *s.Basis == StrategyBasisPracticeRule && status != "poor_practice" && status != "confirmed_data_exposure":
		return errors.New("strategy.basis: a practice rule sets only poor practice or a data exposure")
	case *s.Basis == StrategyBasisPracticeRule && !byRule:
		return errors.New("strategy.basis: the assessment, not a practice rule, set the status")
	case *s.Basis != StrategyBasisPracticeRule && byRule:
		return errors.New("strategy.basis: a scanner rule, not the assessment, set the status")
	case *s.Basis != StrategyBasisPracticeRule && *s.Basis != selected.Basis:
		return errors.New("strategy.basis: not the basis of the selecting answers, code or kind" + strategyOtherTable)
	}
	return nil
}
