package intake

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// Runtime layer states. Required upgrades the runtime to the Audit target first, floor_only
// raises a stale declared floor that a measured release with support verifies, unverified measures
// the release before choosing between the two, and none has no runtime layer.
const (
	runtimeRequired   = "required"
	runtimeFloorOnly  = "floor_only"
	runtimeUnverified = "unverified"
	runtimeNone       = "none"
)

// limitBelowLockedMinimum is the baseline limit that intake keeps among the reasons.
const limitBelowLockedMinimum = "recommended_below_locked_minimum"

// runtimeLayer is intake's reading of the runtime move. Basis and Observed copy the companion
// baseline's current_basis and observed[]; both are absent without a baseline.
type runtimeLayer struct {
	State    string          `json:"state"`
	Basis    string          `json:"basis,omitempty"`
	Observed json.RawMessage `json:"observed,omitempty"`
}

// lifecycleRow holds the findings.runtimes summary fields intake reads. The row itself is
// reported as saved.
type lifecycleRow struct {
	Project     string `json:"project"`
	Ecosystem   string `json:"ecosystem"`
	Environment string `json:"environment"`
	Status      string `json:"status"`
	Governing   string `json:"governing"`
}

// runtimeBaseline holds the companion baseline fields the runtime layer reads.
type runtimeBaseline struct {
	Current      string          `json:"current"`
	Evaluated    string          `json:"evaluated"`
	CurrentBasis string          `json:"current_basis"`
	Observed     json.RawMessage `json:"observed"`
	Limits       []string        `json:"limits"`
	StatedBy     struct {
		Place string `json:"place"`
	} `json:"stated_by"`
}

// readBaseline decodes the companion's runtime baseline once. It returns nil when the companion
// has none; a baseline it cannot decode reads as one without fields, so its basis is unbound.
func readBaseline(runtime json.RawMessage) *runtimeBaseline {
	if len(runtime) == 0 || string(runtime) == "null" {
		return nil
	}
	var base runtimeBaseline
	_ = json.Unmarshal(runtime, &base)
	return &base
}

// lifecycleRows groups the findings.runtimes summary rows by project ID, in summary order. A
// findings file written before lifecycle evidence has no runtimes and gives no rows.
func lifecycleRows(runtimes json.RawMessage) (map[string][]json.RawMessage, error) {
	out := map[string][]json.RawMessage{}
	if len(runtimes) == 0 || string(runtimes) == "null" {
		return out, nil
	}
	var doc struct {
		Summary []json.RawMessage `json:"summary"`
	}
	if err := json.Unmarshal(runtimes, &doc); err != nil {
		return nil, fmt.Errorf("decode findings runtimes: %w", err)
	}
	for _, raw := range doc.Summary {
		var row lifecycleRow
		if err := json.Unmarshal(raw, &row); err != nil {
			return nil, fmt.Errorf("decode findings runtime row: %w", err)
		}
		id := row.Ecosystem + ":" + row.Project
		out[id] = append(out[id], raw)
	}
	return out, nil
}

// readRuntimeLayer reads the runtime layer state. With a companion baseline the state comes from
// Audit's runtime move; without one, from the lifecycle rows. Either way an eol row bound by an
// exact or line declaration, in any environment, requires the upgrade, so no layer state hides an
// end-of-life pin.
func readRuntimeLayer(plan *recommendedPlan, base *runtimeBaseline, rows []json.RawMessage) runtimeLayer {
	var layer runtimeLayer
	if base != nil {
		layer = layerFromBaseline(plan, *base, rows)
	} else {
		layer = layerFromRows(rows)
	}
	if layer.State != runtimeRequired && slices.ContainsFunc(rows, pinnedEOL) {
		layer.State = runtimeRequired
	}
	return layer
}

// layerFromBaseline reads the runtime layer of a collected assessment. A measured release that is eol
// requires the upgrade, unless a file states a newer version already: then that one has to be deployed. A runtime
// move exists when the plan holds a runtime-upgrade action or the baseline was evaluated on another line than the
// current one, as Audit's own move rule reads it. With
// a move, an exact or line basis, or a measured release that is ending, requires the upgrade; a floor
// that measured releases all show supported needs only the floor edit; anything else is measured
// first. Without a move there is one thing left to do: when Audit takes the measured release as the
// version of today, an eol floor of the project is raised.
func layerFromBaseline(plan *recommendedPlan, base runtimeBaseline, rows []json.RawMessage) runtimeLayer {
	layer := runtimeLayer{State: runtimeNone, Basis: base.CurrentBasis, Observed: base.Observed}
	if layer.Basis == "" {
		layer.Basis = "unbound"
	}
	var observed []struct {
		Status string `json:"status"`
	}
	_ = json.Unmarshal(base.Observed, &observed)
	statuses := make([]string, 0, len(observed))
	for _, o := range observed {
		statuses = append(statuses, o.Status)
	}
	moved := base.Evaluated != "" && base.Evaluated != base.Current ||
		plan != nil && slices.ContainsFunc(plan.Actions, func(a recommendedAction) bool { return a.Action == "runtime-upgrade" })
	// Audit goes by the files beside a measured release only when they are ahead of it, or when nobody knows which release counts.
	filesCount := !moved && base.StatedBy.Place != "" && base.StatedBy.Place != "measured"
	switch {
	case slices.Contains(statuses, "eol") && !filesCount:
		layer.State = runtimeRequired
	case !moved:
		if base.StatedBy.Place == "measured" && slices.ContainsFunc(rows, floorEOL) {
			layer.State = runtimeFloorOnly
		}
	case layer.Basis == "exact" || layer.Basis == "line" || slices.Contains(statuses, "ending"):
		layer.State = runtimeRequired
	case layer.Basis == "floor" && len(statuses) > 0 && !slices.ContainsFunc(statuses, func(s string) bool { return s != "supported" }):
		layer.State = runtimeFloorOnly
	default:
		// A floor or unbound basis without a measured release, or one the measurements leave
		// open: measure before choosing, and keep dependent actions held.
		layer.State = runtimeUnverified
	}
	return layer
}

// floorEOL reports an eol row of the lowest version that the project itself declares.
func floorEOL(raw json.RawMessage) bool {
	var row lifecycleRow
	return json.Unmarshal(raw, &row) == nil && row.Environment == "project" && row.Governing == "floor" && row.Status == "eol"
}

// pinnedEOL reports an eol row governed by an exact or line declaration (Audit's "exact"
// governing covers both). The detector's own interpreter is never project evidence, and a measured release is no
// declaration: the baseline has it.
func pinnedEOL(raw json.RawMessage) bool {
	var row lifecycleRow
	return json.Unmarshal(raw, &row) == nil && row.Environment != "audit_tool" && !strings.HasPrefix(row.Environment, "observed:") &&
		row.Governing == "exact" && row.Status == "eol"
}

// layerFromRows reads the runtime layer from lifecycle rows alone, when no companion baseline was
// read. An eol or ending row governed by an exact or line declaration, or measured, requires
// the upgrade; any other eol, ending or unknown row is measured first. The detector's own
// interpreter is never project evidence.
func layerFromRows(rows []json.RawMessage) runtimeLayer {
	layer := runtimeLayer{State: runtimeNone}
	for _, raw := range rows {
		var row lifecycleRow
		if json.Unmarshal(raw, &row) != nil || row.Environment == "audit_tool" {
			continue
		}
		attention := row.Status == "eol" || row.Status == "ending"
		switch {
		case attention && (row.Governing == "exact" || strings.HasPrefix(row.Environment, "observed:")):
			return runtimeLayer{State: runtimeRequired}
		case attention || row.Status == "unknown":
			layer.State = runtimeUnverified
		}
	}
	return layer
}
