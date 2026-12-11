package nativecandidate

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

const solvePlanSchema = "zazzles.native.solve-plan/v1"

type solvePlan struct {
	Schema              string                `json:"schema"`
	AuditSHA            string                `json:"audit_sha256"`
	FeedSHA             string                `json:"feed_sha256"`
	Baseline            solveSide             `json:"baseline"`
	RepairObjective     solveObjectiveReceipt `json:"repair_objective"`
	ProductionObjective solveObjectiveReceipt `json:"production_objective"`
	AllowedPaths        []string              `json:"allowed_paths"`
	RequiredChecks      []solveCheck          `json:"required_checks"`
	MaxAttempts         int                   `json:"max_attempts"`
	TotalSeconds        int                   `json:"total_seconds"`
	Slots               []solveSlot           `json:"slots"`
}

type solveObjectiveReceipt struct {
	Receipt
	ObjectiveID string `json:"objective_id"`
}

type solveSide struct {
	ID     string            `json:"id"`
	Bundle string            `json:"bundle"`
	Tree   string            `json:"tree"`
	Inputs map[string]string `json:"inputs"`
}

type solveSlot struct {
	ID        string          `json:"id"`
	Approval  string          `json:"approval"`
	BeforeID  string          `json:"before_id,omitempty"`
	Candidate *solveSide      `json:"candidate,omitempty"`
	Behavior  []solveBehavior `json:"behavior,omitempty"`
}

type solveCheck struct {
	ID            string `json:"id"`
	DefinitionSHA string `json:"definition_sha256"`
	SelectsTests  bool   `json:"selects_tests"`
}

type solveBehavior struct {
	ID            string              `json:"id"`
	DefinitionSHA string              `json:"definition_sha256"`
	Baseline      solveBehaviorResult `json:"baseline"`
	Candidate     solveBehaviorResult `json:"candidate"`
}

type solveBehaviorResult struct {
	InputsSHA string `json:"inputs_sha256"`
	Exit      int    `json:"exit"`
	StepExits []int  `json:"step_exits"`
	Executed  int    `json:"executed"`
}

func loadSolvePlan(path, hash string) (solvePlan, string, error) {
	absolute, err := outputPath(path)
	if err != nil {
		return solvePlan{}, "", err
	}
	rootPath := filepath.Dir(absolute)
	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return solvePlan{}, "", err
	}
	defer root.Close()
	data, err := readReceipt(root, Receipt{filepath.Base(absolute), hash}, documentLimit)
	if err != nil {
		return solvePlan{}, "", err
	}
	var plan solvePlan
	if err := decodeDocument(bytes.NewReader(data), &plan); err != nil {
		return solvePlan{}, "", err
	}
	return plan, rootPath, plan.validate()
}

func (p solvePlan) validate() error {
	budget := DefaultBudget()
	if p.Schema != solvePlanSchema || !hasDigest(p.AuditSHA, "") || !hasDigest(p.FeedSHA, "") ||
		p.MaxAttempts < 1 || p.MaxAttempts > budget.Attempts ||
		p.TotalSeconds < 1 || p.TotalSeconds > budget.TotalSeconds ||
		len(p.Slots) == 0 || len(p.Slots) > 128 || !p.Baseline.valid() {
		return errors.New("invalid solve plan")
	}
	receipts := []solveObjectiveReceipt{p.RepairObjective, p.ProductionObjective}
	for _, receipt := range receipts {
		if !solveHandle(receipt.Path) || !hasDigest(receipt.SHA256, "") || !hasDigest(receipt.ObjectiveID, "o-") {
			return errors.New("invalid objective receipt")
		}
	}
	if p.RepairObjective.Path == p.ProductionObjective.Path || len(p.AllowedPaths) == 0 {
		return errors.New("distinct objectives and an allowed write set are required")
	}
	allowed := make(map[string]bool)
	for _, path := range p.AllowedPaths {
		if p.Baseline.Inputs[path] == "" || allowed[path] {
			return errors.New("unobserved or duplicate approved change path")
		}
		allowed[path] = true
	}
	return p.validateSlots()
}

func (p solvePlan) validateSlots() error {
	if len(p.RequiredChecks) == 0 || len(p.RequiredChecks) > 64 {
		return errors.New("a bounded set of behavior checks is required")
	}
	checks := make(map[string]bool)
	for _, check := range p.RequiredChecks {
		if !label.MatchString(check.ID) || !hasDigest(check.DefinitionSHA, "") || checks[check.ID] {
			return errors.New("invalid or repeated deciding check")
		}
		checks[check.ID] = true
	}
	slots := make(map[string]bool)
	for _, slot := range p.Slots {
		if !label.MatchString(slot.ID) || slots[slot.ID] {
			return errors.New("invalid or repeated slot ID")
		}
		slots[slot.ID] = true
		switch slot.Approval {
		case "owner_required":
			if slot.Candidate != nil || slot.BeforeID != "" || len(slot.Behavior) != 0 {
				return errors.New("an owner-required slot contains trial observations")
			}
		case "approved":
			if slot.BeforeID != p.Baseline.ID || slot.Candidate == nil || !slot.Candidate.valid() ||
				slot.Candidate.ID == p.Baseline.ID || len(slot.Behavior) > len(p.RequiredChecks) {
				return errors.New("approved slot lacks an isolated baseline-bound trial")
			}
			for _, from := range []string{p.Baseline.Bundle, p.Baseline.Tree} {
				for _, to := range []string{slot.Candidate.Bundle, slot.Candidate.Tree} {
					if inside(from, to) || inside(to, from) {
						return errors.New("candidate paths overlap the baseline")
					}
				}
			}
		default:
			return errors.New("invalid slot approval status")
		}
	}
	return nil
}

func (s solveSide) valid() bool {
	if !hasDigest(s.ID, "s-") || !solveHandle(s.Bundle) || !solveHandle(s.Tree) ||
		inside(s.Bundle, s.Tree) || inside(s.Tree, s.Bundle) ||
		len(s.Inputs) == 0 || len(s.Inputs) > 2048 {
		return false
	}
	for path, hash := range s.Inputs {
		if !solveHandle(path) || !hasDigest(hash, "") {
			return false
		}
	}
	return true
}

func solveHandle(path string) bool {
	return path != "." && validPath(path)
}

func solveInputDigest(inputs map[string]string) string {
	raw, _ := json.Marshal(inputs)
	return digest(raw)
}

// verifySolveBehavior distinguishes insufficient evidence from an observed
// candidate failure. A failed baseline is insufficient for a parity claim.
func verifySolveBehavior(checks []solveCheck, observed []solveBehavior, before, after string) (failed []string, err error) {
	if len(checks) != len(observed) {
		return nil, errors.New("missing behavior observations")
	}
	byID := make(map[string]solveBehavior, len(observed))
	for _, behavior := range observed {
		byID[behavior.ID] = behavior
	}
	for _, check := range checks {
		seen, ok := byID[check.ID]
		if !ok || seen.DefinitionSHA != check.DefinitionSHA ||
			!seen.Baseline.valid(before, check.SelectsTests) || !seen.Candidate.valid(after, check.SelectsTests) ||
			len(seen.Baseline.StepExits) != len(seen.Candidate.StepExits) || !seen.Baseline.passed() {
			return nil, errors.New("unbound or failed baseline behavior evidence")
		}
		if !seen.Candidate.passed() {
			failed = append(failed, check.ID)
		}
	}
	return failed, nil
}

func (b solveBehaviorResult) valid(inputSHA string, selectsTests bool) bool {
	return b.InputsSHA == inputSHA && b.Exit >= 0 && b.Exit <= 255 &&
		b.Executed >= 0 && (!selectsTests || b.Executed > 0) &&
		len(b.StepExits) > 0 && len(b.StepExits) <= 64 &&
		!slices.ContainsFunc(b.StepExits, func(code int) bool { return code < 0 || code > 255 })
}

func (b solveBehaviorResult) passed() bool {
	return b.Exit == 0 && !slices.ContainsFunc(b.StepExits, func(code int) bool { return code != 0 })
}

type solveObjective struct {
	Kind     string                  `json:"kind"`
	BeforeID string                  `json:"before_id"`
	Scope    string                  `json:"scope"`
	Projects []solveObjectiveProject `json:"projects"`
}

type solveObjectiveProject struct {
	Dir       string   `json:"dir"`
	Ecosystem string   `json:"ecosystem"`
	Members   []string `json:"members"`
}

func validateSolveObjective(raw []byte, beforeID, kind string, whole map[string][]string) error {
	var objective solveObjective
	if json.Unmarshal(raw, &objective) != nil || objective.Kind != kind || objective.BeforeID != beforeID {
		return errors.New("objective type or baseline differs")
	}
	if kind != "threshold" {
		return nil
	}
	requested := make(map[string][]string, len(objective.Projects))
	for _, project := range objective.Projects {
		requested[project.Ecosystem+":"+project.Dir] = slices.Sorted(slices.Values(project.Members))
	}
	if objective.Scope != "prod" || len(requested) != len(objective.Projects) ||
		!maps.EqualFunc(requested, whole, slices.Equal[[]string]) {
		return errors.New("production threshold does not cover the whole baseline")
	}
	return nil
}
