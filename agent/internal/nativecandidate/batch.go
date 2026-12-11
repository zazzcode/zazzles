package nativecandidate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const batchSchema = "zazzles.native.batch-plan/v1"

var errBatchRejected = errors.New("isolated trial held")

type batchTarget struct {
	Dir       string `json:"dir"`
	Ecosystem string `json:"ecosystem"`
	UnitID    string `json:"unit_id"`
	Advisory  string `json:"advisory"`
}

func (target batchTarget) key() string {
	return strings.Join([]string{target.Dir, target.Ecosystem, target.UnitID, target.Advisory}, "|")
}

type batchGroup struct {
	ID        string        `json:"id"`
	Route     string        `json:"route"`
	Priority  int           `json:"priority"`
	Selectors []string      `json:"selectors"`
	Targets   []batchTarget `json:"targets"`
}

type batchState struct {
	Tree, Bundle, ID string
}

type batchBudget struct {
	Attempts     int `json:"attempts"`
	TotalSeconds int `json:"total_seconds"`
	FullSeconds  int `json:"full_seconds"`
	BatchSize    int `json:"batch_size"`
}

type batchAssessment struct {
	Retry     bool
	Reason    string
	Cleared   []string
	Remaining []batchResidual
}

type batchResidual struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
}

type batchCheck struct {
	Exit        int      `json:"exit"`
	Command     string   `json:"command"`
	Steps       []string `json:"steps"`
	StepExits   []int    `json:"step_exits"`
	Executed    int      `json:"executed"`
	InputSHA256 string   `json:"input_sha256,omitempty"`
}

type batchOps struct {
	Resolve        func(context.Context, batchState, []batchGroup) (batchState, error)
	Assess         func(context.Context, batchState, batchState, batchState) (batchState, batchAssessment, error)
	Check          func(context.Context, batchState, string) (batchCheck, error)
	Retain         func(context.Context, batchState, int) (string, error)
	Discard        func(batchState)
	LedgerIdentity batchLedgerEntry
	Remaining      []batchResidual
}

type batchPlan struct {
	Schema       string         `json:"schema"`
	Tree         string         `json:"tree"`
	StartBundle  string         `json:"start_bundle"`
	BaselineID   string         `json:"baseline_id"`
	Revision     string         `json:"baseline_revision"`
	AuditSHA     string         `json:"audit_sha256"`
	Snapshot     Receipt        `json:"snapshot"`
	Context      Receipt        `json:"context"`
	PriorLedger  *Receipt       `json:"prior_ledger,omitempty"`
	Image        string         `json:"image"`
	DriverSHA    string         `json:"driver_sha256"`
	Inputs       []Input        `json:"inputs"`
	AllowedPaths []string       `json:"allowed_paths"`
	Releases     []batchRelease `json:"releases"`
	MinAgeHours  int            `json:"minimum_release_age_hours"`
	Groups       []batchGroup   `json:"groups"`
	Budget       batchBudget    `json:"budget"`
	assessedAt   time.Time
}

func loadBatchPlan(filename, pin string) (batchPlan, string, error) {
	absolute, err := outputPath(filename)
	if err != nil {
		return batchPlan{}, "", err
	}
	dir := filepath.Dir(absolute)
	root, err := os.OpenRoot(dir)
	if err != nil {
		return batchPlan{}, "", err
	}
	defer root.Close()
	data, err := readReceipt(root, Receipt{filepath.Base(absolute), pin}, documentLimit)
	if err != nil {
		return batchPlan{}, "", err
	}
	var plan batchPlan
	if err := decodeDocument(bytes.NewReader(data), &plan); err != nil {
		return batchPlan{}, "", err
	}
	return plan, dir, plan.validate()
}

func (p batchPlan) validate() error {
	if p.Schema != batchSchema || !solveHandle(p.Tree) || !solveHandle(p.StartBundle) ||
		!hasDigest(p.BaselineID, "s-") || !parentID.MatchString(p.Revision) ||
		!hasDigest(p.AuditSHA, "") || !hasDigest(p.Image, "sha256:") || !hasDigest(p.DriverSHA, "") {
		return errors.New("invalid batch identity or isolation profile")
	}
	for _, receipt := range []*Receipt{&p.Snapshot, &p.Context, p.PriorLedger} {
		if receipt != nil && (!solveHandle(receipt.Path) || !hasDigest(receipt.SHA256, "")) {
			return errors.New("invalid batch receipt")
		}
	}
	if p.Context.Path == p.Snapshot.Path || filepath.Dir(p.Context.Path) != filepath.Dir(p.Snapshot.Path) {
		return errors.New("snapshot must be next to its context")
	}
	b := p.Budget
	if b.Attempts < 1 || b.Attempts > 128 || b.TotalSeconds < 2 || b.TotalSeconds > 7200 ||
		b.FullSeconds < 1 || b.FullSeconds >= b.TotalSeconds || b.BatchSize < 1 || b.BatchSize > 32 ||
		len(p.Inputs) < 1 || len(p.Inputs) > 8192 || len(p.Groups) < 1 || len(p.Groups) > 1024 {
		return errors.New("batch exceeds supported bounds")
	}
	seen := map[string]bool{}
	for _, input := range p.Inputs {
		if !solveHandle(input.Path) || !hasDigest(input.SHA256, "") || seen[input.Path] {
			return errors.New("invalid sealed file inventory")
		}
		seen[input.Path] = true
	}
	// The initial qualified driver accepts one root with lock-only writes.
	if !slices.Equal(p.AllowedPaths, []string{"package-lock.json"}) ||
		!seen["package-lock.json"] || !seen["package.json"] {
		return errors.New("invalid npm lockfile write scope")
	}
	if err := p.validateReleases(); err != nil {
		return err
	}
	return p.validateGroups()
}

func (p batchPlan) validateGroups() error {
	groups, units := map[string]bool{}, map[string]bool{}
	for _, group := range p.Groups {
		if groups[group.ID] || !label.MatchString(group.ID) || group.Priority < 0 || group.Priority > 5 ||
			!slices.Contains([]string{"refresh", "parent_patch_minor", "in_range_override"}, group.Route) ||
			len(group.Selectors) == 0 || len(group.Targets) == 0 {
			return errors.New("invalid approved action group")
		}
		groups[group.ID] = true
		for _, selector := range group.Selectors {
			if !npmName.MatchString(selector) {
				return errors.New("invalid approved npm package")
			}
		}
		for _, target := range group.Targets {
			if target.Dir != "." || target.Ecosystem != "npm" || !strings.HasPrefix(target.UnitID, "c-") ||
				!label.MatchString(target.UnitID) || len(target.Advisory) == 0 || len(target.Advisory) > 240 ||
				strings.ContainsAny(target.Advisory, "|\r\n\x00") || units[target.key()] {
				return errors.New("invalid or repeated approved Audit target")
			}
			units[target.key()] = true
		}
	}
	return nil
}

func batchOutput(outputDir string, result batchResult) error {
	var ledger bytes.Buffer
	encoder := json.NewEncoder(&ledger)
	for _, entry := range result.Ledger {
		if err := encoder.Encode(entry); err != nil {
			return err
		}
	}
	if err := writePrivate(outputDir, "ledger.jsonl", ledger.Bytes()); err != nil {
		return err
	}
	return writeDocument(outputDir, "result.json", result)
}
