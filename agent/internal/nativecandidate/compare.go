// Package nativecandidate consumes Audit's public comparisons for native
// dependency planning.
package nativecandidate

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
)

// AuditClient runs an operator-selected binary. Compare never needs a detector
// or credentials; it reads the two saved bundles and objective.
type AuditClient struct{ Binary string }

type AuditPair struct{ Before, After, Objective string }

var errAuditMovement = errors.New("bounded Audit verdict lacks explicit zero movement")

// ComparisonRef binds a planning decision to the exact response of the public
// Audit command. SummarySHA256 covers coverage and movement as well as counts.
type ComparisonRef struct {
	Schema        string   `json:"schema"`
	Algorithm     string   `json:"algorithm"`
	BeforeID      string   `json:"before_id"`
	AfterID       string   `json:"after_id"`
	ObjectiveID   string   `json:"objective_id"`
	ComparisonID  string   `json:"comparison_id"`
	SummarySHA256 string   `json:"summary_sha256"`
	DetailSHA256  string   `json:"detail_sha256"`
	Status        string   `json:"status"`
	Binding       string   `json:"binding"`
	Result        string   `json:"result"`
	Regressions   int      `json:"regressions"`
	Inconclusive  int      `json:"inconclusive"`
	Rows          []string `json:"rows"`
	Reasons       []string `json:"reasons"`
}

type auditSummary struct {
	Schema       string `json:"schema"`
	Kind         string `json:"kind"`
	Algorithm    string `json:"algorithm"`
	BeforeID     string `json:"before_id"`
	AfterID      string `json:"after_id"`
	ObjectiveID  string `json:"objective_id"`
	ComparisonID string `json:"comparison_id"`
	DetailSHA256 string `json:"detail_sha256"`
	Status       string `json:"status"`
	Binding      struct {
		Status  string   `json:"status"`
		Reasons []string `json:"reasons"`
	} `json:"binding"`
	Verdict *struct {
		Kind    string   `json:"kind"`
		Result  string   `json:"result"`
		Reasons []string `json:"reasons"`
		Targets []struct {
			RowID string `json:"row_id"`
		} `json:"targets"`
		Regressions *int `json:"regressions"`
		Collateral  *int `json:"collateral"`
	} `json:"objective_result"`
	Movement struct {
		Collateral   *int `json:"collateral"`
		Unattributed *int `json:"unattributed"`
	} `json:"movement_counts"`
	Counts struct {
		Transitions struct {
			Whole struct {
				Inconclusive *int `json:"inconclusive"`
			} `json:"whole"`
		} `json:"advisory_transitions"`
	} `json:"counts"`
}

func hasDigest(s, prefix string) bool {
	d, ok := strings.CutPrefix(s, prefix)
	if !ok || len(d) != 64 || strings.ToLower(d) != d {
		return false
	}
	_, err := hex.DecodeString(d)
	return err == nil
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func (c AuditClient) Compare(ctx context.Context, pair AuditPair, beforeID string) (ComparisonRef, error) {
	data, err := c.output(ctx, pair, (16<<10)+1, "--format", "summary")
	if err != nil {
		return ComparisonRef{}, err
	}
	return decodeComparison(data, beforeID, false)
}

func decodeComparison(data []byte, beforeID string, requireZeroMovement bool) (ComparisonRef, error) {
	var s auditSummary
	if err := json.Unmarshal(data, &s); err != nil {
		return ComparisonRef{}, errors.New("invalid Audit summary")
	}
	if s.Schema != "zazzles.audit.comparison/v1" || s.Kind != "summary" || s.Algorithm != "audit-compare-1" ||
		!hasDigest(s.BeforeID, "s-") || s.BeforeID != beforeID || !hasDigest(s.AfterID, "s-") ||
		!hasDigest(s.ObjectiveID, "o-") || !hasDigest(s.ComparisonID, "x-") || !hasDigest(s.DetailSHA256, "") {
		return ComparisonRef{}, errors.New("unsupported or mismatched Audit identity")
	}
	v := s.Verdict
	undecided := s.Counts.Transitions.Whole.Inconclusive
	if v == nil || v.Kind != "bounded" || v.Regressions == nil || *v.Regressions < 0 || undecided == nil || *undecided < 0 ||
		!slices.Contains([]string{"met_in_compared_state", "open", "inconclusive"}, v.Result) {
		return ComparisonRef{}, errors.New("incomplete bounded Audit verdict")
	}
	ref := ComparisonRef{Schema: s.Schema, Algorithm: s.Algorithm, BeforeID: s.BeforeID, AfterID: s.AfterID, ObjectiveID: s.ObjectiveID,
		ComparisonID: s.ComparisonID, SummarySHA256: digest(data), DetailSHA256: s.DetailSHA256, Status: s.Status, Binding: s.Binding.Status,
		Result: v.Result, Regressions: *v.Regressions, Inconclusive: *undecided, Rows: []string{}, Reasons: append(slices.Clone(v.Reasons), s.Binding.Reasons...)}
	seen := make(map[string]bool)
	for _, t := range v.Targets {
		if t.RowID == "" && v.Result == "inconclusive" {
			continue
		}
		if !hasDigest(t.RowID, "r-") {
			return ComparisonRef{}, errors.New("invalid bounded target row ID")
		}
		if !seen[t.RowID] {
			ref.Rows = append(ref.Rows, t.RowID)
			seen[t.RowID] = true
		}
	}
	if requireZeroMovement {
		for _, count := range []*int{v.Collateral, s.Movement.Collateral, s.Movement.Unattributed} {
			if count == nil || *count != 0 {
				return ref, errAuditMovement
			}
		}
	}
	return ref, nil
}

func (c AuditClient) Verify(ctx context.Context, pair AuditPair, saved ComparisonRef) error {
	ref, err := c.Compare(ctx, pair, saved.BeforeID)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(ref, saved) {
		return errors.New("saved comparison differs from Audit replay")
	}
	return nil
}

// output discards diagnostic text, which may contain private target paths.
// Limit both the bytes retained and the time spent in the external command.
func (c AuditClient) output(parent context.Context, pair AuditPair, limit int64, extra ...string) ([]byte, error) {
	args := []string{"compare", "--before", pair.Before, "--after", pair.After, "--objective", pair.Objective}
	return c.runAudit(parent, limit, false, append(args, extra...))
}

// ValidateBundle uses the public Audit query command and returns its file verdicts.
func (c AuditClient) ValidateBundle(ctx context.Context, bundle string) ([]byte, error) {
	return c.runAudit(ctx, 4<<20, false, []string{"query", "validate", "--bundle", bundle, "--format", "jsonl"})
}

// ReplayBundle asks Audit to verify native exit and detector semantics offline.
// A saved report can contain failed projects or gate findings and still replay.
func (c AuditClient) ReplayBundle(ctx context.Context, bundle, output string) error {
	_, err := c.runAudit(ctx, 4<<20, true, []string{"ingest", "--raw", bundle, "--out", output})
	return err
}

func (c AuditClient) runAudit(parent context.Context, limit int64, savedRun bool, args []string) ([]byte, error) {
	if !filepath.IsAbs(c.Binary) {
		return nil, errors.New("Audit binary must have a trusted absolute path")
	}
	ctx, cancel := context.WithTimeout(parent, 2*time.Minute)
	defer cancel()

	cmd := exec.CommandContext(ctx, c.Binary, args...)
	cmd.Env = []string{}
	var diagnostic auditDiagnostic
	cmd.Stderr = &diagnostic
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, errors.New("could not start Audit")
	}
	data, readErr := io.ReadAll(io.LimitReader(stdout, limit+1))
	if readErr != nil || int64(len(data)) > limit {
		cancel()
	}
	err = cmd.Wait()
	if int64(len(data)) > limit {
		return nil, errors.New("Audit response exceeds published limit")
	}
	if readErr != nil {
		return nil, errors.New("could not read Audit response")
	}
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			if savedRun && (exit.ExitCode() == 1 || exit.ExitCode() == 3) && len(bytes.TrimSpace(data)) != 0 {
				return data, nil
			}
			if args[0] == "compare" && diagnostic.comparisonLimit() {
				if exit.ExitCode() == 3 && len(data) == 0 && diagnostic.summaryOverflow() {
					return nil, ErrSummaryOverflow
				}
				return nil, errors.New("Audit comparison_limit: the public comparison exceeded an evidence size limit")
			}
			return nil, fmt.Errorf("Audit %s exited %d", args[0], exit.ExitCode())
		}
		return nil, fmt.Errorf("Audit %s failed", args[0])
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, errors.New("empty Audit response")
	}
	return data, nil
}

// ErrSummaryOverflow identifies only a v1 summary that cannot fit after trimming.
var ErrSummaryOverflow = errors.New("Audit comparison_limit: reconciled summary exceeds 16384 bytes")

func (d *auditDiagnostic) summaryOverflow() bool {
	var failure struct{ Error, Message string }
	if json.Unmarshal(d.Bytes(), &failure) != nil || failure.Error != "comparison_limit" {
		return false
	}
	size, err := strconv.Atoi(strings.SplitN(strings.TrimPrefix(failure.Message, "the reconciled summary is "), " ", 2)[0])
	return err == nil && size > 16<<10 && failure.Message == fmt.Sprintf("the reconciled summary is %d bytes, over its 16384-byte cap", size)
}

// CompareDetails replays the public, bounded Audit detail stream.
func (c AuditClient) CompareDetails(ctx context.Context, pair AuditPair) ([]byte, error) {
	return c.output(ctx, pair, (64<<20)+(16<<10)+1, "--format", "jsonl")
}

// Keep only a bounded diagnostic prefix. Never pass through saved bundle
// paths or untrusted detector text as a control message.
type auditDiagnostic struct{ bytes.Buffer }

func (d *auditDiagnostic) Write(p []byte) (int, error) {
	const limit = 4096
	if remaining := limit - d.Len(); remaining > 0 {
		_, _ = d.Buffer.Write(p[:min(len(p), remaining)])
	}
	return len(p), nil
}

func (d *auditDiagnostic) comparisonLimit() bool {
	var failure struct {
		Error string `json:"error"`
	}
	return json.Unmarshal(d.Bytes(), &failure) == nil && failure.Error == "comparison_limit"
}

// AuditRow is the bounded subset of a detail row used in planning.
type AuditRow struct {
	Subject string `json:"subject"`
	Project struct {
		Dir       string `json:"dir"`
		Ecosystem string `json:"ecosystem"`
	} `json:"project"`
	Advisory struct {
		Before struct {
			Band string `json:"band"`
		} `json:"before"`
	} `json:"advisory"`
	ID          string        `json:"id"`
	Schema      string        `json:"schema"`
	Kind        string        `json:"kind"`
	Precision   string        `json:"precision"`
	Association string        `json:"association"`
	Outcome     string        `json:"outcome"`
	MatchBasis  string        `json:"match_basis"`
	Reasons     []string      `json:"reasons"`
	Before      auditRowState `json:"before"`
	After       auditRowState `json:"after"`
}

type auditRowState struct {
	Units []auditRowUnit `json:"units"`
	Value string         `json:"value"`
}

type auditRowUnit struct {
	Name     string   `json:"name"`
	Version  string   `json:"version"`
	Scope    string   `json:"scope"`
	Location string   `json:"location"`
	Members  []string `json:"members"`
}

func (c AuditClient) Row(ctx context.Context, pair AuditPair, id string) (AuditRow, error) {
	if !hasDigest(id, "r-") {
		return AuditRow{}, errors.New("invalid Audit row ID")
	}
	data, err := c.output(ctx, pair, (1<<20)+1, "--row", id)
	if err != nil {
		return AuditRow{}, err
	}
	var row AuditRow
	if err := json.Unmarshal(data, &row); err != nil || row.Schema != "zazzles.audit.comparison/v1" || row.ID != id {
		return AuditRow{}, errors.New("Audit row identity mismatch")
	}
	return row, nil
}

// BaselineSummary resolves the public side ID without requiring a candidate or
// asking Audit to serialize the bounded objective.
func (c AuditClient) BaselineSummary(ctx context.Context, bundle string) ([]byte, error) {
	return c.runAudit(ctx, (16<<10)+1, false, []string{"compare", "--before", bundle, "--after", bundle, "--format", "summary"})
}
