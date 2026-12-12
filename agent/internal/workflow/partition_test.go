package workflow

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/agent/internal/nativecandidate"
)

func TestLosslessTargetDetails(t *testing.T) {
	for _, change := range []string{"", "parent", "missing", "duplicate", "side", "whole", "detail", "singleton", "other limit"} {
		t.Run("split/"+change, func(t *testing.T) {
			p, _, _ := comparisonFixture(t)
			p.Objective = filepath.Join(t.TempDir(), "objective.json")
			o := boundedObjective{Schema: "zazzles.audit.comparison-objective/v1", Kind: "bounded", Before: p.BeforeID, Scope: "prod", Projects: []auditSelection{{".", "npm", []string{"."}}}}
			for i := 108; i >= 0; i-- {
				o.Targets = append(o.Targets, auditTarget{".", "npm", "copy", fmt.Sprintf("c-%03d", i), "GHSA-test"})
			}
			raw, _ := json.Marshal(o)
			if err := os.WriteFile(p.Objective, raw, 0600); err != nil {
				t.Fatal(err)
			}
			pin, err := objectivePin(p.Objective)
			if err != nil {
				t.Fatal(err)
			}
			p.ObjectiveID, p.Targets = pin.ID, pin.Keys
			switch change {
			case "parent":
				p.ObjectiveID = "o-" + testDigest("wrong")
			case "missing":
				p.Targets = p.Targets[1:]
			case "duplicate":
				p.Targets[0] = p.Targets[1]
			}
			{
				p.After = t.TempDir()
				if err := os.WriteFile(filepath.Join(p.After, "findings.json"), []byte("{}"), 0600); err != nil {
					t.Fatal(err)
				}
				p.Before = t.TempDir()
				if err := os.Mkdir(filepath.Join(p.Before, "raw"), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(p.Before, "findings.json"), []byte("{}"), 0600); err != nil {
					t.Fatal(err)
				}
				manifest := []byte(`{"schema":"zazzles.audit.run/v1"}`)
				p.Manifest = hash(manifest)
				if err := os.WriteFile(filepath.Join(p.Before, "raw/run.json"), manifest, 0600); err != nil {
					t.Fatal(err)
				}
			}
			calls := 0
			compare := func(before, after, path string) ([]byte, error) {
				calls++
				if change == "" {
					if after == p.After {
						t.Fatal("comparison reopened mutable candidate")
					}
					if data, err := os.ReadFile(filepath.Join(after, "findings.json")); err != nil || string(data) != "{}" {
						t.Fatal("candidate snapshot changed")
					}
					if before == p.Before {
						t.Fatal("comparison reopened mutable baseline")
					}
					if calls == 1 {
						if err := os.WriteFile(filepath.Join(p.After, "findings.json"), []byte("changed"), 0600); err != nil {
							t.Fatal(err)
						}
						if err := os.WriteFile(filepath.Join(p.Before, "raw/run.json"), []byte("{}"), 0600); err != nil {
							t.Fatal(err)
						}
					}
				}
				child, err := readFile[boundedObjective](path)
				if err != nil {
					t.Fatal(err)
				}
				if child.Scope != o.Scope || child.Before != o.Before || !slices.Equal(child.Projects[0].Members, []string{"."}) {
					t.Fatal("scope changed")
				}
				if change == "other limit" {
					return nil, errors.New("comparison_limit")
				}
				if len(child.Targets) > 30 || change == "singleton" {
					return nil, nativecandidate.ErrSummaryOverflow
				}
				cp, err := objectivePin(path)
				if err != nil {
					t.Fatal(err)
				}
				_, s, _ := comparisonFixture(t)
				s["objective_id"] = cp.ID
				s["comparison_id"] = "x-" + testDigest(cp.ID)
				var targets []objectiveTarget
				var details []byte
				for _, key := range pin.Keys {
					id := "r-" + testDigest(key)
					row := map[string]any{"schema": comparisonSchema, "id": id, "kind": "advisory", "outcome": "cleared"}
					if slices.Contains(cp.Keys, key) {
						row["objective_keys"] = []string{key}
						targets = append(targets, objectiveTarget{key, id, "cleared"})
					} else if calls == 4 && change == "whole" {
						row["id"] = "r-" + testDigest("changed"+key)
					}
					b, _ := json.Marshal(row)
					details = append(append(details, b...), '\n')
				}
				s["objective_result"].(map[string]any)["targets"] = targets
				s["detail_count"] = len(pin.Keys)
				s["detail_sha256"] = hash(details)
				s["counts"].(map[string]any)["advisory_transitions"].(map[string]any)["whole"].(map[string]int)["cleared"] = len(pin.Keys)
				if calls == 4 && change == "side" {
					s["after_id"] = p.BeforeID
				}
				if calls == 4 && change == "detail" {
					details = nil
				}
				header, _ := json.Marshal(s)
				return append(append(header, '\n'), details...), nil
			}
			got, err := compareObjective(p, compare)
			if change != "" {
				if err == nil || got.Evidence != "" || len(got.Parts) > 0 {
					t.Fatalf("published partial result %v", err)
				}
				if change == "other limit" && calls != 1 {
					t.Fatal("retried unrelated failure")
				}
				return
			}
			if err != nil || len(got.Parts) != 4 || !slices.Equal(got.Targets, p.Targets) || got.Objective != p.ObjectiveID || calls != 7 {
				t.Fatalf("invalid receipt %v calls=%d parts=%d", err, calls, len(got.Parts))
			}
			if got.Relationships == nil || got.Relationships.Unmapped != 109 {
				t.Fatal("failed to verify the same graph-free manifest after source replacement")
			}
			if err := os.WriteFile(filepath.Join(p.Before, "raw/run.json"), []byte(`{"schema":"zazzles.audit.run/v1"}`), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(p.After, "findings.json"), []byte("{}"), 0600); err != nil {
				t.Fatal(err)
			}
			again, err := compareObjective(p, compare)
			if err != nil || again.Evidence != got.Evidence {
				t.Fatal("unstable replay")
			}
		})
	}
}

// Exercise the public CLI against the independent Audit v1 identity vector.
func TestAuditObjectivePin(t *testing.T) {
	raw, err := os.ReadFile("../../../audit/testdata/compare/vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var vector struct{ Objective struct{ Text, ID string } }
	if err := json.Unmarshal(raw, &vector); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "objective.json")
	if err := os.WriteFile(path, []byte(vector.Objective.Text), 0600); err != nil {
		t.Fatal(err)
	}
	var out, diag bytes.Buffer
	if Run(t.Context(), []string{"audit-objective", "--input", path}, &out, &diag) != 0 {
		t.Fatal(diag.String())
	}
	got, err := Decode[objectiveIdentity](out.Bytes())
	if err != nil || got.ID != vector.Objective.ID || !slices.Equal(got.Keys, []string{"copy|npm:.|c-b28e7c700a|GHSA-aaaa-aaaa-aaaa@npm/vuln"}) {
		t.Fatalf("objective mismatch %+v %v", got, err)
	}
}

func TestRejectInvalidObjectivePins(t *testing.T) {
	for _, change := range []string{"project", "members", "duplicate member", "unsafe", "unit", "foreign", "empty", "oversize"} {
		t.Run(change, func(t *testing.T) {
			o := boundedObjective{Schema: "zazzles.audit.comparison-objective/v1", Kind: "bounded", Before: "s-" + testDigest("before"), Scope: "all", Projects: []auditSelection{{".", "npm", []string{"."}}}, Targets: []auditTarget{{".", "npm", "copy", "c-123", "GHSA-test"}}}
			switch change {
			case "project":
				o.Projects = append(o.Projects, o.Projects[0])
			case "members":
				o.Projects[0].Members = nil
			case "duplicate member":
				o.Projects[0].Members = []string{".", "."}
			case "unsafe":
				o.Projects[0].Members = []string{"../secret"}
			case "unit":
				o.Targets[0].Unit = "unknown"
			case "foreign":
				o.Targets[0].Dir = "elsewhere"
			case "empty":
				o.Targets[0].Advisory = ""
			}
			data, _ := json.Marshal(o)
			if change == "oversize" {
				data = append(data, bytes.Repeat([]byte(" "), 1<<20)...)
			}
			path := filepath.Join(t.TempDir(), "objective.json")
			if err := os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := objectivePin(path); err == nil {
				t.Fatal("issued invalid pin")
			}
		})
	}
}

func TestOverflowUsesComparedSnapshot(t *testing.T) {
	r, _, _ := comparisonFixture(t)
	r.Objective = filepath.Join(t.TempDir(), "objective.json")
	o := boundedObjective{Schema: "zazzles.audit.comparison-objective/v1", Kind: "bounded", Before: r.BeforeID, Scope: "all", Projects: []auditSelection{{".", "npm", []string{"."}}}, Targets: []auditTarget{{".", "npm", "copy", "c-123", "GHSA-test"}, {".", "npm", "copy", "c-456", "GHSA-test"}}}
	pin, replacement := o.identity()
	r.ObjectiveID, r.Targets = pin.ID, pin.Keys
	o.Scope = "prod"
	_, original := o.identity()
	if err := os.WriteFile(r.Objective, original, 0600); err != nil {
		t.Fatal(err)
	}
	calls := 0
	_, err := compareObjective(r, func(_, _ string, path string) ([]byte, error) {
		calls++
		if calls > 1 {
			t.Fatal("partitioned a replacement objective")
		}
		data, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(data, original) {
			t.Fatal("wrong input")
		}
		if err := os.WriteFile(r.Objective, replacement, 0600); err != nil {
			t.Fatal(err)
		}
		return nil, nativecandidate.ErrSummaryOverflow
	})
	if err == nil || calls != 1 {
		t.Fatal("expected a pin mismatch")
	}
}
