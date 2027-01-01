package scanplan

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// PhasesSchema is the schema identifier of remediation-phases.json.
const PhasesSchema = "zazzles.scan.plan-phases/v1"

// PhasesFileName is the canonical filename for saved phase assignments.
const PhasesFileName = "remediation-phases.json"

// Phases holds the owner's phase assignments saved by the plan page.
type Phases struct {
	Schema      string       `json:"schema"`
	Application string       `json:"application"`
	PlanSHA256  string       `json:"plan_sha256"`
	Phases      []PhaseGroup `json:"phases"`
}

// PhaseGroup assigns a list of item IDs to one numbered phase.
type PhaseGroup struct {
	Phase int      `json:"phase"`
	Items []string `json:"items"`
}

// MarshalPhases encodes Phases as deterministic, indented JSON.
func MarshalPhases(p Phases) ([]byte, error) {
	return marshalIndentedJSON(p)
}

// DecodePhases strictly decodes remediation-phases.json bytes.
func DecodePhases(data []byte) (Phases, error) {
	var p Phases
	if err := decodeStrictJSON(data, &p); err != nil {
		return Phases{}, err
	}
	if p.Schema != PhasesSchema {
		return Phases{}, fmt.Errorf("phases schema is %q, want %q", p.Schema, PhasesSchema)
	}
	if p.Phases == nil {
		return Phases{}, errors.New("phases list is missing")
	}
	return p, nil
}

// LoadOptionalPhases reads remediation-phases.json from plansDir when present.
// When the file does not exist, ok is false and err is nil.
func LoadOptionalPhases(plansDir string) (Phases, []byte, bool, error) {
	path := filepath.Join(plansDir, PhasesFileName)
	data, err := readRegularFile(path)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, os.ErrNotExist) {
		return Phases{}, nil, false, nil
	}
	if err != nil {
		return Phases{}, nil, false, err
	}
	p, err := DecodePhases(data)
	if err != nil {
		return Phases{}, nil, false, err
	}
	return p, data, true, nil
}

// CheckPhases validates phases against plan and planBytes, returning every
// mismatch as a standalone plain-English error message.
func CheckPhases(plan Plan, planBytes []byte, phases Phases) []string {
	var errs []string
	if phases.Schema != PhasesSchema {
		errs = append(errs, fmt.Sprintf("phases schema is %q, want %q", phases.Schema, PhasesSchema))
	}
	wantSHA := SHA256(planBytes)
	if !remediationplan.ValidSHA256(phases.PlanSHA256) {
		errs = append(errs, "phases plan_sha256 is not a lowercase 64-hex SHA-256")
	} else if phases.PlanSHA256 != wantSHA {
		errs = append(errs, fmt.Sprintf("phases belong to plan %s, but remediation-plan.json is %s", phases.PlanSHA256[:12], wantSHA[:12]))
	}

	knownItems := make(map[string]bool, len(plan.Items))
	for _, it := range plan.Items {
		knownItems[it.ID] = true
	}

	seenPhase := map[int]bool{}
	itemPhase := map[string]int{}
	for _, g := range phases.Phases {
		if g.Phase < 1 {
			errs = append(errs, fmt.Sprintf("phase %d must be at least 1", g.Phase))
		} else if seenPhase[g.Phase] {
			errs = append(errs, fmt.Sprintf("phase %d is given twice", g.Phase))
		} else {
			seenPhase[g.Phase] = true
		}
		if g.Items == nil {
			errs = append(errs, fmt.Sprintf("phase %d has no items list", g.Phase))
			continue
		}
		for _, id := range g.Items {
			if !knownItems[id] {
				errs = append(errs, fmt.Sprintf("phase %d names unknown item %q", g.Phase, id))
				continue
			}
			if prev, dup := itemPhase[id]; dup {
				errs = append(errs, fmt.Sprintf("item %q is in two phases (%d and %d)", id, prev, g.Phase))
				continue
			}
			itemPhase[id] = g.Phase
		}
	}
	return errs
}

// PhaseByItem maps each assigned item ID to its phase number.
func PhaseByItem(phases *Phases) map[string]int {
	out := map[string]int{}
	if phases == nil {
		return out
	}
	for _, g := range phases.Phases {
		for _, id := range g.Items {
			out[id] = g.Phase
		}
	}
	return out
}

// UnphasedItems returns the IDs of non-protection plan items not assigned to any phase.
func UnphasedItems(plan Plan, phases *Phases) []string {
	assigned := PhaseByItem(phases)
	var out []string
	for _, it := range plan.Items {
		if it.Kind == KindProtection {
			continue
		}
		if assigned[it.ID] == 0 {
			out = append(out, it.ID)
		}
	}
	return out
}

// ActiveProtections returns the map from covered entry item ID to sorted active
// protection item IDs (protection items placed into any phase).
func ActiveProtections(plan Plan, phases *Phases) map[string][]string {
	assigned := PhaseByItem(phases)
	out := map[string][]string{}
	for _, it := range plan.Items {
		if it.Kind != KindProtection || assigned[it.ID] == 0 {
			continue
		}
		for _, covered := range it.Covers {
			out[covered] = append(out[covered], it.ID)
		}
	}
	for k := range out {
		slices.Sort(out[k])
	}
	return out
}
