package nativecandidate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
)

// Audit can associate a shared change with an objective if any selected
// member reaches it. A qualified whole-owner trial must see the same member
// universe on both sides. Selective plans need stronger ownership evidence.
func checkQualifiedMemberScope(bundle string, req Request) error {
	root, err := os.OpenRoot(bundle)
	if err != nil {
		return err
	}
	defer root.Close()
	raw, err := readAt(root, "raw/run.json", 4<<20)
	var run struct {
		Projects []struct {
			Project struct {
				Dir, Ecosystem string
				Workspaces     []string
			}
		}
	}
	if err != nil || json.Unmarshal(raw, &run) != nil {
		return errors.New("captured workspace inventory unavailable")
	}
	for _, entry := range run.Projects {
		p := entry.Project
		if p.Dir != req.Project || p.Ecosystem != req.Ecosystem {
			continue
		}
		members := p.Workspaces
		if len(members) == 0 {
			members = []string{"."}
		}
		if !slices.Equal(slices.Sorted(slices.Values(members)), slices.Sorted(slices.Values(req.Members))) {
			return errCandidateIneligible
		}
		return nil
	}
	return errors.New("captured project unavailable")
}

// Verify the deciding movement from the public detail stream. Audit counts
// report associations, so a collateral zero alone cannot rule out unrelated
// package movement or effective policy drift.
func (c AuditClient) readQualificationComparison(ctx context.Context, pair AuditPair, beforeID string) (ComparisonRef, []byte, error) {
	const detailBudget = 8 << 20
	data, err := c.output(ctx, pair, detailBudget, "--format", "jsonl")
	if err != nil {
		return ComparisonRef{}, nil, err
	}
	first, details, ok := bytes.Cut(data, []byte{'\n'})
	if !ok {
		return ComparisonRef{}, nil, errors.New("Audit detail stream has no summary")
	}
	ref, err := decodeComparison(data[:len(first)+1], beforeID, true)
	if err != nil && !errors.Is(err, errAuditMovement) {
		return ComparisonRef{}, nil, err
	}
	if digest(details) != ref.DetailSHA256 {
		return ComparisonRef{}, nil, errors.New("Audit detail stream differs from the deciding summary")
	}
	return ref, details, err
}

func checkPlannedMovement(details []byte, ref ComparisonRef, req Request, changes []Change) ([]AuditRow, error) {
	var deciding, movements []AuditRow
	seen := make(map[string]bool)
	for len(details) > 0 {
		line, rest, ok := bytes.Cut(details, []byte{'\n'})
		if !ok {
			return nil, errors.New("truncated Audit detail")
		}
		details = rest
		var row AuditRow
		if json.Unmarshal(line, &row) != nil || row.Schema != ref.Schema || !hasDigest(row.ID, "r-") || seen[row.ID] {
			return nil, errors.New("unrecognized or repeated Audit detail")
		}
		seen[row.ID] = true
		if row.Kind == "policy" {
			return nil, errCandidateIneligible
		}
		if row.Kind == "movement" {
			movements = append(movements, row)
		}
		if slices.Contains(ref.Rows, row.ID) {
			if !qualifyingRow(row, req) {
				return nil, errCandidateIneligible
			}
			deciding = append(deciding, row)
		}
	}
	if len(deciding) != len(ref.Rows) {
		return nil, errors.New("Audit detail omitted a deciding row")
	}
	for _, move := range movements {
		if !qualifiedMovement(move, deciding, changes) {
			return nil, errCandidateIneligible
		}
	}
	return deciding, nil
}

func qualifyingRow(row AuditRow, req Request) bool {
	if row.Kind != "advisory" || row.Outcome != "cleared" || row.Project.Dir != req.Project ||
		row.Project.Ecosystem != req.Ecosystem || !slices.Contains([]string{"copy", "record"}, row.Precision) ||
		!(strings.HasSuffix(row.MatchBasis, "+frozen_source") || strings.HasSuffix(row.MatchBasis, "+common_predicate")) {
		return false
	}
	for _, unit := range slices.Concat(row.Before.Units, row.After.Units) {
		for _, reach := range unit.Members {
			member, scope, ok := strings.Cut(reach, ":")
			if !ok || (scope != "prod" && scope != "dev") || !slices.Contains(req.Members, member) {
				return false
			}
		}
	}
	return true
}

func qualifiedMovement(move AuditRow, deciding []AuditRow, changes []Change) bool {
	if strings.HasPrefix(move.Subject, "input:") {
		return slices.ContainsFunc(changes, func(change Change) bool {
			return move.Subject == "input:"+change.Path+"|"+change.Kind &&
				move.Before.Value == change.Before && move.After.Value == change.After
		})
	}
	if move.Association != "objective" || len(move.Before.Units)+len(move.After.Units) == 0 {
		return false
	}
	return slices.ContainsFunc(deciding, func(target AuditRow) bool {
		return target.Project == move.Project && target.Subject == move.Subject &&
			movementUnitsCovered(move.Before.Units, target.Before.Units, target.Precision) &&
			movementUnitsCovered(move.After.Units, target.After.Units, target.Precision)
	})
}

func movementUnitsCovered(actual, decided []auditRowUnit, precision string) bool {
	for _, unit := range actual {
		if !slices.ContainsFunc(decided, func(other auditRowUnit) bool {
			return other.Name == unit.Name && other.Version == unit.Version && other.Scope == unit.Scope &&
				(precision == "record" || other.Location == unit.Location)
		}) {
			return false
		}
	}
	return true
}
