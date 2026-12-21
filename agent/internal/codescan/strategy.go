package codescan

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"maps"
	"slices"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// strategies.json is written from the scanner's Go catalog by
// go test ./scan/internal/analysispacks -run TestStrategyCatalogFiles -update.
//
//go:embed strategies.json
var strategyCatalogJSON []byte

type strategyEntry struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Pattern string `json:"pattern"`
}

var strategyCatalog = func() map[string]strategyEntry {
	var entries []strategyEntry
	d := json.NewDecoder(bytes.NewReader(strategyCatalogJSON))
	d.DisallowUnknownFields()
	if err := d.Decode(&entries); err != nil {
		panic("codescan: invalid embedded strategies.json: " + err.Error())
	}
	out := make(map[string]strategyEntry, len(entries))
	for _, e := range entries {
		out[e.ID] = e
	}
	return out
}()

// savedStrategy is the scanner's saved choice of a repair strategy. The
// scanner's analysis.ValidateStrategy applies the same rules, and both
// compare the choice with the selector table of scanmeaning.
type savedStrategy struct {
	Primary     *string           `json:"primary"`
	Also        []string          `json:"also"`
	Established bool              `json:"established"`
	Basis       *string           `json:"basis"`
	Matched     map[string]string `json:"matched"`
	Reason      *string           `json:"reason"`
}

// UnmarshalJSON requires every member, so a missing one is never read as
// null, and rejects a member it does not know.
func (s *savedStrategy) UnmarshalJSON(data []byte) error {
	var members map[string]json.RawMessage
	if err := json.Unmarshal(data, &members); err != nil || members == nil {
		return errors.New("invalid_schema: strategy must be an object")
	}
	keys := []string{"also", "basis", "established", "matched", "primary", "reason"}
	for _, key := range keys {
		if _, ok := members[key]; !ok {
			return errors.New("invalid_schema: strategy member is missing")
		}
	}
	for key := range members {
		if !slices.Contains(keys, key) {
			return errors.New("invalid_schema: unknown strategy member")
		}
	}
	type plain savedStrategy
	return json.Unmarshal(data, (*plain)(s))
}

const strategyMaxAlso = scanmeaning.StrategyMaxAlso

func validStrategyID(id string) bool {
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

func strategyEstablished(status string) bool {
	return scanmeaning.RepairStatus(status)
}

// validSavedStrategy checks a finding's saved strategy against its final
// status and its use: the kind, the closed codes and the saved assessment,
// whose answers count only when it completed. An absent strategy is an older
// report. A well-formed ID that this build's selector table does not name is
// accepted; one that it names must be the one the selection gives.
func validSavedStrategy(s *savedStrategy, u scanUse, status string) bool {
	if s == nil {
		return true
	}
	a := u.Assessment
	if s.Also == nil || s.Matched == nil || s.Established != strategyEstablished(status) {
		return false
	}
	answers := map[string]string{}
	if a.Status == "completed" {
		answers = a.Answers
	}
	selected, hasStrategy := scanmeaning.SelectStrategy(u.Kind, answers, strategyCodes(u))
	outcome, _, ok := scanmeaning.FinalStatus(status)
	noRepair := ok && !outcome.Active()
	if s.Primary == nil {
		reason := "no_strategy_for_kind"
		if noRepair {
			reason = "no_repair_for_status"
		}
		return s.Reason != nil && *s.Reason == reason && s.Basis == nil && len(s.Also) == 0 && len(s.Matched) == 0 && (noRepair || !hasStrategy)
	}
	if s.Reason != nil || noRepair || !validStrategyID(*s.Primary) || len(s.Also) > strategyMaxAlso || s.Basis == nil {
		return false
	}
	for i, id := range s.Also {
		if !validStrategyID(id) || id == *s.Primary || slices.Contains(s.Also[:i], id) {
			return false
		}
	}
	// The matched answers are the saved answers that the primary's selector
	// names, under every basis.
	if !hasStrategy || !maps.Equal(s.Matched, selected.Matched) {
		return false
	}
	// A strategy that this build's table names is the one the selection
	// gives: the primary as primary, another as one of also.
	if scanmeaning.StrategyNamed(*s.Primary) && *s.Primary != selected.Primary {
		return false
	}
	for _, id := range s.Also {
		if scanmeaning.StrategyNamed(id) && !slices.Contains(selected.Also, id) {
			return false
		}
	}
	// The writer names a practice rule exactly when the status asks for a
	// repair and the assessment did not set it. Both directions are checked.
	// Otherwise the basis is the selected one.
	byRule := scanmeaning.RepairStatus(status) && !scanmeaning.StatusFromAssessment(status, a.Status, a.FindingStatus, len(a.Blocking) > 0)
	if *s.Basis == scanmeaning.StrategyBasisPracticeRule {
		return oneOf(status, "poor_practice", "confirmed_data_exposure") && byRule
	}
	return !byRule && *s.Basis == selected.Basis
}

// strategyCodes builds the closed codes of a use from facts already saved on
// it, as the Agent's own wire types read them.
func strategyCodes(u scanUse) []string {
	f := u.Authorization
	return scanmeaning.StrategyCodesFrom(hasGap(u, "query_text_interpolated"), f != nil && len(f.ResponseFields) > 0, f != nil && slices.Contains(f.Facets, "data_exposure"))
}

// packetStrategy is the saved strategy with the installed card of the
// primary and of each also. The card files are installed with the skill.
type packetStrategy struct {
	savedStrategy
	Cards []packetStrategyCard `json:"cards"`
}

type packetStrategyCard struct {
	ID    string  `json:"id"`
	Title *string `json:"title"`
	Path  *string `json:"path"`
}

// strategyCardDir is relative to the installed skill directory and the same
// in both installed copies.
const strategyCardDir = "references/strategies/"

// packetStrategyOf is null for an older report without a strategy.
func packetStrategyOf(s *savedStrategy) *packetStrategy {
	if s == nil {
		return nil
	}
	p := &packetStrategy{savedStrategy: *s, Cards: []packetStrategyCard{}}
	ids := s.Also
	if s.Primary != nil {
		ids = append([]string{*s.Primary}, s.Also...)
	}
	for _, id := range ids {
		card := packetStrategyCard{ID: id}
		if e, ok := strategyCatalog[id]; ok {
			title, path := e.Title, strategyCardDir+id+".md"
			card.Title, card.Path = &title, &path
		}
		p.Cards = append(p.Cards, card)
	}
	return p
}
