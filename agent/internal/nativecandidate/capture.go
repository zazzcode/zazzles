package nativecandidate

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
	"time"
)

// checkCapture reads the public comparison-context capture. Audit itself
// verifies the capture against the bundle when it computes the comparison.
// The helper additionally binds the captured inputs to its sealed inventory.
func checkCapture(bundle string, req Request) error {
	root, err := os.OpenRoot(bundle)
	if err != nil {
		return err
	}
	defer root.Close()
	data, err := readAt(root, "raw/comparison-context.json", 4<<20)
	if err != nil {
		return err
	}
	var c struct {
		Schema   string `json:"schema"`
		Kind     string `json:"kind"`
		Declared struct {
			Lineage string                               `json:"lineage"`
			Origin  map[string]any                       `json:"evidence_origin"`
			Runtime []struct{ Runtime, Platform string } `json:"runtime"`
		} `json:"declared"`
		Observed struct {
			AssessedAt string `json:"assessed_at"`
			Scope      string `json:"scope"`
			Stable     bool   `json:"inputs_stable"`
			Projects   []struct {
				Dir, Ecosystem string
				Passes         []struct {
					Scope string `json:"scope"`
				} `json:"passes"`
				Inputs []struct{ Path, State, SHA256 string }
			} `json:"projects"`
		} `json:"observed"`
	}
	if err := json.Unmarshal(data, &c); err != nil {
		return errors.New("invalid public comparison capture")
	}
	if c.Schema != "zazzles.audit.comparison-context/v1" || c.Kind != "capture" || !c.Observed.Stable ||
		c.Observed.Scope != "all" || c.Declared.Lineage != req.Lineage {
		return errors.New("capture scope, lineage or stability mismatch")
	}
	assessed, err := time.Parse(time.RFC3339, c.Observed.AssessedAt)
	requested, requestErr := time.Parse(time.RFC3339, req.AssessmentTime)
	if err != nil || requestErr != nil || !assessed.Equal(requested) {
		return errors.New("assessment instant differs from captured baseline")
	}
	policy, err := json.Marshal(c.Declared.Origin)
	if err != nil || c.Declared.Origin == nil || digest(policy) != req.PolicyID {
		return errors.New("capture source policy mismatch")
	}
	runtimeMatch := false
	for _, r := range c.Declared.Runtime {
		if r.Runtime == req.Runtime && r.Platform == req.Platform {
			runtimeMatch = true
		}
	}
	if !runtimeMatch {
		return errors.New("runtime declaration mismatch")
	}
	inventory := make(map[string]string, len(req.Inputs))
	for _, in := range req.Inputs {
		inventory[in.Path] = in.SHA256
	}
	observed := make(map[string]bool)
	selected := false
	for _, p := range c.Observed.Projects {
		if p.Dir != req.Project || p.Ecosystem != req.Ecosystem {
			continue
		}
		selected = true
		groups := make([]string, 0, len(p.Passes))
		for _, pass := range p.Passes {
			groups = append(groups, pass.Scope)
		}
		slices.Sort(groups)
		if !slices.Equal(slices.Compact(groups), slices.Sorted(slices.Values(req.Groups))) {
			return errors.New("requested groups differ from captured detector scopes")
		}
		for _, in := range p.Inputs {
			switch in.State {
			case "absent":
				if _, ok := inventory[in.Path]; ok {
					return errors.New("captured input was absent")
				}
			case "present":
				if inventory[in.Path] != in.SHA256 || !hasDigest(in.SHA256, "") {
					return errors.New("captured input differs from snapshot")
				}
				observed[in.Path] = true
			default:
				return errors.New("capture contains unsupported inputs")
			}
		}
	}
	if !selected {
		return errors.New("selected project missing from capture")
	}
	for _, p := range req.AllowedPaths {
		if !observed[p] {
			return errors.New("writable path has no Audit observation")
		}
	}
	return nil
}
