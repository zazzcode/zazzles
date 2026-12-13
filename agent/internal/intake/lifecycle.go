package intake

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// Runtime layer states. Required upgrades the runtime to a maintained line first, floor_only
// raises a stale declared floor that a measured supported release verifies, unverified measures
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
	CurrentBasis string          `json:"current_basis"`
	Observed     json.RawMessage `json:"observed"`
	Limits       []string        `json:"limits"`
}

// lifecycleRows groups the findings.runtimes summary rows by project ID, in summary order. A
// pre-19 findings file has no runtimes and gives no rows.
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

// layerFromPlan reads the runtime layer of a collected assessment. Without a runtime-upgrade
// action there is no layer. With one, an exact or line basis, or a measured release that is
// eol or ending, requires the upgrade; a floor that measured releases all show supported needs
// only the floor edit; anything else is measured first.
func layerFromPlan(plan *recommendedPlan, runtime json.RawMessage) runtimeLayer {
	var base runtimeBaseline
	if len(runtime) != 0 && string(runtime) != "null" {
		_ = json.Unmarshal(runtime, &base)
	}
	layer := runtimeLayer{State: runtimeNone, Basis: base.CurrentBasis, Observed: base.Observed}
	if layer.Basis == "" && len(runtime) != 0 && string(runtime) != "null" {
		layer.Basis = "unbound"
	}
	if plan == nil || !slices.ContainsFunc(plan.Actions, func(a recommendedAction) bool { return a.Action == "runtime-upgrade" }) {
		return layer
	}
	var observed []struct {
		Status string `json:"status"`
	}
	_ = json.Unmarshal(base.Observed, &observed)
	statuses := make([]string, 0, len(observed))
	for _, o := range observed {
		statuses = append(statuses, o.Status)
	}
	switch {
	case layer.Basis == "exact" || layer.Basis == "line" || slices.Contains(statuses, "eol") || slices.Contains(statuses, "ending"):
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

// layerFromRows reads the runtime layer from lifecycle rows alone, when no companion plan was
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
