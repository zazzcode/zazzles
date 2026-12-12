package workflow

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/agent/internal/nativecandidate"
)

const comparisonSchema = "zazzles.audit.comparison/v1"

type AuditTool struct {
	Path   string
	Digest string
}

type CompareRequest struct {
	Manifest    string   `json:"before_manifest_sha256,omitempty"`
	Before      string   `json:"before_bundle"`
	After       string   `json:"after_bundle"`
	Objective   string   `json:"objective_file"`
	BeforeID    string   `json:"before_id"`
	AfterID     string   `json:"after_id"`
	ObjectiveID string   `json:"objective_id"`
	Targets     []string `json:"expected_targets"`
}

type ComparisonReceipt struct {
	Relationships *RelationshipReport `json:"relationships,omitempty"`
	Parts         []ComparisonReceipt `json:"parts,omitempty"`
	whole         string
	Comparison    string   `json:"comparison_id"`
	Before        string   `json:"before_id"`
	After         string   `json:"after_id"`
	Objective     string   `json:"objective_id"`
	Targets       []string `json:"verified_targets"`
	Evidence      string   `json:"evidence"`
	Audit         string   `json:"audit_sha256"`
}

type objectiveTarget struct {
	Key     string `json:"key"`
	Row     string `json:"row_id"`
	Outcome string `json:"outcome"`
}

type comparisonSummary struct {
	Schema       string `json:"schema"`
	Kind         string `json:"kind"`
	Algorithm    string `json:"algorithm"`
	Before       string `json:"before_id"`
	After        string `json:"after_id"`
	Objective    string `json:"objective_id"`
	ID           string `json:"comparison_id"`
	Status       string `json:"status"`
	DetailDigest string `json:"detail_sha256"`
	DetailCount  *int   `json:"detail_count"`
	Binding      struct {
		Status string `json:"status"`
	} `json:"binding"`
	Verdict *struct {
		Kind        string            `json:"kind"`
		Result      string            `json:"result"`
		Regressions *int              `json:"regressions"`
		Targets     []objectiveTarget `json:"targets"`
	} `json:"objective_result"`
	Counts struct {
		Transitions struct {
			Whole map[string]*int `json:"whole"`
		} `json:"advisory_transitions"`
	} `json:"counts"`
}

// The public Audit CLI accepts either the bundle root or its raw child.
// Resolve the location before checking the executable against evidence roots.
func comparisonBundleRoot(dir string) string {
	dir = filepath.Clean(dir)
	if filepath.Base(dir) == "raw" {
		if info, err := os.Lstat(filepath.Join(dir, "raw", "run.json")); err == nil && info.Mode().IsRegular() {
			return dir
		}
		if info, err := os.Lstat(filepath.Join(dir, "run.json")); err == nil && info.Mode().IsRegular() {
			return filepath.Dir(dir)
		}
	}
	return dir
}

func VerifyComparison(ctx context.Context, tool AuditTool, request CompareRequest) (ComparisonReceipt, error) {
	request.Before, request.After = comparisonBundleRoot(request.Before), comparisonBundleRoot(request.After)
	if !filepath.IsAbs(tool.Path) || !filepath.IsAbs(request.Before) || !filepath.IsAbs(request.After) ||
		!filepath.IsAbs(request.Objective) || request.Before == request.After {
		return ComparisonReceipt{}, errors.New("comparison requires trusted Audit and distinct absolute evidence paths")
	}
	source := nativecandidate.AuditClient{Binary: tool.Path}
	receipt, err := compareObjective(request, func(before, after, path string) ([]byte, error) {
		client, err := source.VerifyBinary(tool.Digest, request.Before, request.After)
		if err != nil {
			return nil, err
		}
		return client.CompareDetails(ctx, nativecandidate.AuditPair{Before: before, After: after, Objective: path})
	})
	if err != nil {
		return ComparisonReceipt{}, err
	}
	if _, err := source.VerifyBinary(tool.Digest, request.Before, request.After); err != nil {
		return ComparisonReceipt{}, errors.New("Audit executable changed during comparison")
	}
	receipt.Audit = tool.Digest
	return receipt, nil
}

func taggedDigest(s, tag string) bool {
	value, ok := strings.CutPrefix(s, tag)
	return ok && isDigest(value)
}

func parseExternal(data []byte, dest any) error {
	if !json.Valid(data) {
		return errors.New("invalid external JSON")
	}
	if err := checkJSON(json.NewDecoder(bytes.NewReader(data)), 0); err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}

// Audit v1 comparison has a bounded header and a digested JSONL detail stream.
// These checks carry forward the row integrity and whole comparison controls
// from the #115 and #116 candidate gate references.
func qualifyComparison(r CompareRequest, data []byte) (ComparisonReceipt, error) {
	var summary comparisonSummary
	header, details, ok := bytes.Cut(data, []byte{'\n'})
	if !ok || len(header) > 16<<10 || parseExternal(header, &summary) != nil ||
		summary.Schema != comparisonSchema || summary.Kind != "summary" || summary.Algorithm != "audit-compare-1" ||
		!taggedDigest(summary.Before, "s-") || !taggedDigest(summary.After, "s-") || summary.Before == summary.After ||
		!taggedDigest(summary.Objective, "o-") || !taggedDigest(summary.ID, "x-") ||
		summary.Before != r.BeforeID || summary.After != r.AfterID || summary.Objective != r.ObjectiveID {
		return ComparisonReceipt{}, errors.New("comparison identity mismatch")
	}
	if summary.Status != "complete" || summary.Binding.Status != "bound" {
		return ComparisonReceipt{}, errors.New("comparison coverage or binding is incomplete")
	}
	verdict := summary.Verdict
	if verdict == nil || verdict.Kind != "bounded" || verdict.Result != "met_in_compared_state" ||
		verdict.Regressions == nil || *verdict.Regressions != 0 || !unique(r.Targets) || len(r.Targets) == 0 ||
		len(r.Targets) != len(verdict.Targets) {
		return ComparisonReceipt{}, errors.New("target objective is unresolved or has regressions")
	}
	if summary.DetailCount == nil || *summary.DetailCount < 1 || *summary.DetailCount > 100_000 ||
		hash(details) != summary.DetailDigest {
		return ComparisonReceipt{}, errors.New("comparison detail digest or count mismatch")
	}
	targets := make(map[string]objectiveTarget, len(verdict.Targets))
	for _, target := range verdict.Targets {
		if targets[target.Key].Key != "" || !slices.Contains(r.Targets, target.Key) ||
			target.Outcome != "cleared" || !taggedDigest(target.Row, "r-") {
			return ComparisonReceipt{}, errors.New("target set is incomplete, foreign or open")
		}
		targets[target.Key] = target
	}

	seen := make(map[string]bool, *summary.DetailCount)
	represented := make(map[string]bool, len(targets))
	counts := map[string]int{}
	// Audit v1 projects objective keys onto the same ordered delta. Only the
	// associations may vary between partitions of a single pinned comparison.
	whole := sha256.New()
	for len(details) > 0 {
		line, rest, complete := bytes.Cut(details, []byte{'\n'})
		if !complete || len(line) > 1<<20 || len(seen) >= *summary.DetailCount {
			return ComparisonReceipt{}, errors.New("comparison detail record is truncated or oversized")
		}
		details = rest
		var row struct {
			Schema  string   `json:"schema"`
			ID      string   `json:"id"`
			Kind    string   `json:"kind"`
			Outcome string   `json:"outcome"`
			Keys    []string `json:"objective_keys"`
		}
		if parseExternal(line, &row) != nil || row.Schema != comparisonSchema || !taggedDigest(row.ID, "r-") ||
			seen[row.ID] || !slices.Contains([]string{"advisory", "coverage", "movement", "scope", "policy", "source"}, row.Kind) {
			return ComparisonReceipt{}, errors.New("invalid or duplicate comparison detail row")
		}
		seen[row.ID] = true
		whole.Write([]byte(row.ID + "|" + row.Kind + "|" + row.Outcome + "\n"))
		if row.Kind != "advisory" {
			continue
		}
		if !slices.Contains([]string{"cleared", "remaining", "new", "inconclusive"}, row.Outcome) {
			return ComparisonReceipt{}, errors.New("unknown advisory transition")
		}
		counts[row.Outcome]++
		for _, key := range row.Keys {
			target := targets[key]
			if target.Key == "" || target.Outcome != row.Outcome {
				return ComparisonReceipt{}, errors.New("target detail reference does not match the objective")
			}
			if target.Row == row.ID {
				represented[key] = true
			}
		}
	}
	if len(seen) != *summary.DetailCount || len(represented) != len(targets) {
		return ComparisonReceipt{}, errors.New("comparison detail omits declared rows or targets")
	}
	for _, outcome := range []string{"cleared", "remaining", "new", "inconclusive"} {
		value := summary.Counts.Transitions.Whole[outcome]
		if value == nil || *value != counts[outcome] {
			return ComparisonReceipt{}, errors.New("regression and outcome counts do not reconcile")
		}
	}
	if counts["new"] != 0 || counts["inconclusive"] != 0 {
		return ComparisonReceipt{}, errors.New("comparison contains regressions or inconclusive transitions")
	}
	verified := slices.Clone(r.Targets)
	slices.Sort(verified)
	return ComparisonReceipt{Comparison: summary.ID, Before: summary.Before, After: summary.After, Objective: summary.Objective,
		Targets: verified, Evidence: hash(data), whole: hex.EncodeToString(whole.Sum(nil))}, nil
}
