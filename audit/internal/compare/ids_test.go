package compare

import (
	"encoding/json"
	"os"
	"testing"
)

// TestCompareIDVectors checks the identity rules against vectors computed by an independent
// implementation (audit/testdata/compare/vectors.json), so that a consumer can recompute IDs.
func TestCompareIDVectors(t *testing.T) {
	data, err := os.ReadFile("../../testdata/compare/vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Side []struct {
			Provenance     string     `json:"provenance"`
			ManifestSHA256 string     `json:"manifest_sha256"`
			Evidence       []Evidence `json:"evidence"`
			ID             string     `json:"id"`
		} `json:"side"`
		Row struct {
			Kind, Project, ID string
			Keys              []string
		} `json:"row"`
		Objective struct {
			Text, Canonical, ID string
		} `json:"objective"`
		Comparison struct {
			BeforeID      string   `json:"before_id"`
			AfterID       string   `json:"after_id"`
			RowDigests    []string `json:"row_digests"`
			ObjectiveID   string   `json:"objective_id"`
			DescriptiveID string   `json:"descriptive_id"`
		} `json:"comparison"`
	}
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatal(err)
	}
	for _, s := range v.Side {
		if got := SideID(s.Provenance, s.ManifestSHA256, s.Evidence); got != s.ID {
			t.Errorf("side %s = %s, want %s", s.Provenance, got, s.ID)
		}
	}
	if got := RowID(v.Row.Kind, v.Row.Project, v.Row.Keys); got != v.Row.ID {
		t.Errorf("row = %s, want %s", got, v.Row.ID)
	}
	_, canonical, err := ParseObjective([]byte(v.Objective.Text))
	if err != nil {
		t.Fatal(err)
	}
	if string(canonical) != v.Objective.Canonical || ObjectiveID(canonical) != v.Objective.ID {
		t.Errorf("objective = %s %s, want %s %s", canonical, ObjectiveID(canonical), v.Objective.Canonical, v.Objective.ID)
	}
	c := v.Comparison
	if got := ComparisonID(c.BeforeID, c.AfterID, canonical, c.RowDigests); got != c.ObjectiveID {
		t.Errorf("comparison = %s, want %s", got, c.ObjectiveID)
	}
	if got := ComparisonID(c.BeforeID, c.AfterID, []byte(WholeScope), c.RowDigests); got != c.DescriptiveID {
		t.Errorf("descriptive comparison = %s, want %s", got, c.DescriptiveID)
	}
}
