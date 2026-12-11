package nativecandidate

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestCandidateAuditContractQualifiedMovement(t *testing.T) {
	const schema = "zazzles.audit.comparison/v1"
	ref := ComparisonRef{Schema: schema, Rows: []string{"r-" + strings.Repeat("a", 64)}}
	req := fixtureRequest()
	for _, tc := range []struct {
		name string
		edit func(*AuditRow, *AuditRow)
		held bool
	}{
		{"named movement", func(_, _ *AuditRow) {}, false},
		{"unrelated objective movement", func(_, movement *AuditRow) {
			movement.Subject = "unrelated"
		}, true},
		{"policy changed", func(_, movement *AuditRow) {
			movement.Kind, movement.Subject = "policy", "release_age"
		}, true},
		{"unselected workspace shares the copy", func(target, _ *AuditRow) {
			target.Before.Units[0].Members = []string{".:prod", "apps/other:prod"}
		}, true},
		{"same package moved in a second location", func(_, movement *AuditRow) {
			movement.After.Units[0].Location = "node_modules/elsewhere/node_modules/lib"
		}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target := AuditRow{Schema: schema, ID: ref.Rows[0], Kind: "advisory", Subject: "lib",
				Precision: "copy", Outcome: "cleared", Association: "objective", MatchBasis: "anchor+frozen_source",
				Before: auditRowState{Units: []auditRowUnit{{Name: "lib", Version: "1.0.0", Scope: "prod", Location: "node_modules/lib", Members: []string{".:prod"}}}},
				After:  auditRowState{Units: []auditRowUnit{{Name: "lib", Version: "1.0.1", Scope: "prod", Location: "node_modules/lib", Members: []string{".:prod"}}}}}
			target.Project.Dir, target.Project.Ecosystem = req.Project, req.Ecosystem
			movement := target
			movement.ID, movement.Kind = "r-"+strings.Repeat("b", 64), "movement"
			movement.Before.Units = append([]auditRowUnit(nil), target.Before.Units...)
			movement.After.Units = append([]auditRowUnit(nil), target.After.Units...)
			tc.edit(&target, &movement)
			var stream bytes.Buffer
			encoder := json.NewEncoder(&stream)
			for _, row := range []AuditRow{target, movement} {
				if err := encoder.Encode(row); err != nil {
					t.Fatal(err)
				}
			}
			qualified, err := checkPlannedMovement(stream.Bytes(), ref, req, nil)
			if tc.held && !errors.Is(err, errCandidateIneligible) || !tc.held && (err != nil || len(qualified) != 1) {
				t.Fatalf("qualified %d targets, disposition %v", len(qualified), err)
			}
		})
	}
}
