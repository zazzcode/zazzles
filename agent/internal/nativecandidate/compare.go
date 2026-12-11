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
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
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
	DetailCount  *int   `json:"detail_count"`
	Status       string `json:"status"`
	Binding      struct {
		Status           string   `json:"status"`
		Reasons          []string `json:"reasons"`
		BeforeProvenance string   `json:"before_provenance"`
		AfterProvenance  string   `json:"after_provenance"`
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
				New          *int `json:"new"`
				Cleared      *int `json:"cleared"`
				Remaining    *int `json:"remaining"`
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
	data, _, code, err := c.comparisonOutput(parent, pair, limit, 0, extra...)
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return nil, fmt.Errorf("Audit compare exited %d", code)
	}
	return data, nil
}

// comparisonOutput retains bounded streams and the actual exit code. Only the
// gate interprets exit 4 and consumes the diagnostic.
func (c AuditClient) comparisonOutput(parent context.Context, pair AuditPair, limit int64, diagnosticLimit int64, extra ...string) ([]byte, []byte, int, error) {
	if !filepath.IsAbs(c.Binary) {
		return nil, nil, 0, errors.New("Audit binary must have a trusted absolute path")
	}
	ctx, cancel := context.WithTimeout(parent, 2*time.Minute)
	defer cancel()
	args := []string{"compare", "--before", pair.Before, "--after", pair.After}
	if pair.Objective != "" {
		args = append(args, "--objective", pair.Objective)
	}
	cmd := exec.CommandContext(ctx, c.Binary, append(args, extra...)...)
	cmd.Env = []string{}
	cmd.WaitDelay = time.Second
	stdout := auditOutputBuffer{limit: limit, cancel: cancel}
	stderr := auditOutputBuffer{limit: diagnosticLimit, cancel: cancel}
	cmd.Stdout = &stdout
	if diagnosticLimit > 0 {
		cmd.Stderr = &stderr
	}
	err := cmd.Run()
	if stdout.exceeded || stderr.exceeded {
		return nil, nil, 0, errors.New("Audit response exceeds published limit")
	}
	if ctx.Err() != nil {
		return nil, nil, 0, ctx.Err()
	}
	var code int
	if err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			return nil, nil, 0, errors.New("Audit compare failed")
		}
		code = exit.ExitCode()
	}
	if code == 0 && len(bytes.TrimSpace(stdout.buffer.Bytes())) == 0 {
		return nil, nil, 0, errors.New("empty Audit response")
	}
	return stdout.buffer.Bytes(), stderr.buffer.Bytes(), code, nil
}

type auditOutputBuffer struct {
	buffer   bytes.Buffer
	limit    int64
	cancel   context.CancelFunc
	exceeded bool
}

func (b *auditOutputBuffer) Write(p []byte) (int, error) {
	if int64(len(p)) > b.limit-int64(b.buffer.Len()) {
		b.exceeded = true
		b.cancel()
		return 0, errors.New("Audit output limit exceeded")
	}
	return b.buffer.Write(p)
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
