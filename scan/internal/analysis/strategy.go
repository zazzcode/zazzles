package analysis

import (
	"bytes"
	"encoding/json"
	"errors"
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
	StrategyBasisAnswer       = "answer"
	StrategyBasisFact         = "fact"
	StrategyBasisKind         = "kind"
	StrategyBasisPracticeRule = "practice_rule"

	StrategyNoRepairForStatus = "no_repair_for_status"
	StrategyNoStrategyForKind = "no_strategy_for_kind"
)

// StrategyMaxAlso is the most strategies a choice lists beside the primary.
const StrategyMaxAlso = 2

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

// ValidateStrategy checks a saved choice against its finding's final status
// and saved assessment, whose answers count only when it completed. It needs
// no catalog. The Agent reader applies the same rules.
func ValidateStrategy(s *StrategyChoice, status string, a Assessment) error {
	if s == nil {
		return nil
	}
	answers := map[string]string{}
	if a.Status == "completed" {
		answers = a.Answers
	}
	if s.Also == nil || s.Matched == nil {
		return errors.New("strategy: also and matched are required lists")
	}
	if s.Established != StrategyEstablished(status) {
		return errors.New("strategy.established: does not fit the status")
	}
	for k, v := range s.Matched {
		if answers[k] == "" || answers[k] != v {
			return errors.New("strategy.matched: differs from the saved answer")
		}
	}
	if s.Primary == nil {
		reason := StrategyNoStrategyForKind
		if StrategyNoRepair(status) {
			reason = StrategyNoRepairForStatus
		}
		if s.Reason == nil || *s.Reason != reason || s.Basis != nil || len(s.Also) > 0 || len(s.Matched) > 0 {
			return errors.New("strategy.reason: a choice without a primary needs its reason and nothing else")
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
	if s.Basis == nil {
		return errors.New("strategy.basis: required with a primary")
	}
	switch *s.Basis {
	case StrategyBasisAnswer:
		if len(s.Matched) == 0 {
			return errors.New("strategy.matched: an answer basis names its answers")
		}
	case StrategyBasisFact, StrategyBasisKind:
		if len(s.Matched) > 0 {
			return errors.New("strategy.matched: only an answer selects with answers")
		}
	case StrategyBasisPracticeRule:
		if status != "poor_practice" && status != "confirmed_data_exposure" {
			return errors.New("strategy.basis: a practice rule sets only poor practice or a data exposure")
		}
	default:
		return errors.New("strategy.basis: outside the list")
	}
	// The writer names a practice rule exactly when the status asks for a
	// repair and the assessment did not set it. Both directions are checked.
	byRule := scanmeaning.RepairStatus(status) && !scanmeaning.StatusFromAssessment(status, a.Status, a.FindingStatus, len(a.BlockingGaps) > 0)
	switch {
	case *s.Basis == StrategyBasisPracticeRule && !byRule:
		return errors.New("strategy.basis: the assessment, not a practice rule, set the status")
	case *s.Basis != StrategyBasisPracticeRule && byRule:
		return errors.New("strategy.basis: a scanner rule, not the assessment, set the status")
	}
	return nil
}
