package comparison

import (
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestObjectivePin(t *testing.T) {
	before := "s-" + strings.Repeat("a", 64)
	file := filepath.Join(t.TempDir(), "objective.json")
	input := `{"schema":"zazzles.audit.comparison-objective/v1","kind":"bounded","before_id":"` + before + `","projects":[{"dir":".","ecosystem":"npm","members":["packages/b","."]}],"scope":"all","targets":[{"dir":".","ecosystem":"npm","unit":"copy","id":"c-b","advisory":"A"},{"dir":".","ecosystem":"npm","unit":"copy","id":"c-a","advisory":"A"}]}`
	if err := os.WriteFile(file, []byte(input), 0600); err != nil {
		t.Fatal(err)
	}
	pin, err := PinObjective(file)
	if err != nil || pin.BeforeID != before || !slices.Equal(pin.ExpectedTargets, []string{"copy|npm:.|c-a|A", "copy|npm:.|c-b|A"}) {
		t.Fatalf("pin = %+v, %v", pin, err)
	}
	flipped := strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(input, "c-a", "other"), "c-b", "c-a"), "other", "c-b")
	if err := os.WriteFile(file, []byte(flipped), 0600); err != nil {
		t.Fatal(err)
	}
	again, err := PinObjective(file)
	if err != nil || pin.ObjectiveID != again.ObjectiveID {
		t.Fatalf("permuted pin = %+v, %v", again, err)
	}
	if err := os.WriteFile(file, []byte(strings.Replace(input, `"scope":"all"`, `"scope":"prod","scope":"all"`, 1)), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := PinObjective(file); err == nil {
		t.Fatal("duplicate JSON key accepted")
	}
}

func TestSavedLargeComparison(t *testing.T) {
	file := os.Getenv("ZAZZLES_COMPARISON_REHEARSAL")
	if file == "" {
		t.Skip("preserved rehearsal path not provided")
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var req Request
	if err := json.Unmarshal(data, &req); err != nil {
		t.Fatal(err)
	}
	r, err := Compare(req)
	if err != nil {
		t.Fatal(err)
	}
	if r.Qualified || len(r.Parts) != 2 || len(r.Cleared) != 109 || len(r.Holds) == 0 {
		t.Fatalf("qualified=%v parts=%d clears=%d holds=%v", r.Qualified, len(r.Parts), len(r.Cleared), r.Holds)
	}
	sizes := []int{len(r.Parts[0].Targets), len(r.Parts[1].Targets)}
	slices.Sort(sizes)
	if !slices.Equal(sizes, []int{49, 60}) {
		t.Fatalf("partition sizes = %v", sizes)
	}
	rr, err := Relations(RelationRequest{req.BeforeBundle, req.ObjectiveFile, req.BeforeID, req.ObjectiveID, req.ExpectedTargets})
	if err != nil {
		t.Fatal(err)
	}
	if len(rr.UnmappedTargets) != 0 || len(rr.Parents) != 6 {
		t.Fatalf("parents=%d unmapped=%v", len(rr.Parents), rr.UnmappedTargets)
	}
	families := map[string]string{}
	for _, parent := range rr.Parents {
		family := path.Dir(parent.Manifest)
		for _, key := range parent.ReachableTargets {
			if known := families[key]; known != "" && family != known {
				t.Fatalf("rehearsal target %s reaches %s and %s", key, known, family)
			}
			families[key] = family
		}
		if parent.Name == "next" {
			want := [2]int{46, 41}
			if family != "." {
				want = [2]int{49, 45}
			}
			if parent.RecommendationID == "" || [2]int{len(parent.ReachableTargets), len(parent.ProjectedTargets)} != want {
				t.Fatalf("next controller %s reachable %d projected %d recommendation %q", family, len(parent.ReachableTargets), len(parent.ProjectedTargets), parent.RecommendationID)
			}
		}
	}
	selected := map[string]int{}
	for _, part := range r.Parts {
		family := families[part.Targets[0].Key]
		for _, outcome := range part.Targets {
			if families[outcome.Key] != family {
				t.Fatalf("part %s split workspace families", part.ObjectiveID)
			}
		}
		selected[family] = len(part.Targets)
	}
	if selected["."] != 60 || selected["targets/react2shell"] != 49 {
		t.Fatalf("actual workspace partition %v", selected)
	}
	t.Logf("id %s before findings %s manifest %s after findings %s manifest %s holds %v", r.ComparisonID, r.BeforeFindingsSHA256, r.BeforeManifestSHA256, r.AfterFindingsSHA256, r.AfterManifestSHA256, r.Holds)
}

func TestPartitionRelationshipBoundaries(t *testing.T) {
	mk := func(id, advisory string) target { return target{".", "npm", "copy", id, advisory} }
	a, a2, b, c, other := mk("a", "A"), mk("a", "B"), mk("b", "A"), mk("c", "A"), mk("d", "A")
	shuffled := []target{a2, c, other, b, a}
	tests := []struct {
		name         string
		hints        relationships
		needTogether []target
	}{
		{"shared workspace manifests", relationships{byTarget: map[string]relationLabels{
			a.key(): {workspace: []string{"root"}}, a2.key(): {workspace: []string{"root"}},
			b.key(): {workspace: []string{"root", "sub"}}, c.key(): {workspace: []string{"sub"}},
			other.key(): {workspace: []string{"different"}},
		}}, []target{a, a2, b, c}},
		{"connected declarations", relationships{byTarget: map[string]relationLabels{
			a.key(): {parent: []string{"root|decl"}}, a2.key(): {parent: []string{"root|decl"}},
			b.key(): {parent: []string{"root|decl", "root|peer"}}, c.key(): {parent: []string{"root|peer"}},
			other.key(): {parent: []string{"different|decl"}},
		}}, []target{a, a2, b, c}},
		{"shared candidates", relationships{byTarget: map[string]relationLabels{
			a.key(): {candidate: []string{"r"}}, a2.key(): {candidate: []string{"r"}},
			b.key(): {candidate: []string{"r", "s"}}, c.key(): {candidate: []string{"s"}},
			other.key(): {candidate: []string{"t"}},
		}}, []target{a, a2, b, c}},
		{"multiple advisories per installed copy", relationships{}, []target{a, a2}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			left, right := partition(shuffled, tc.hints)
			if !(containsEvery(left, tc.needTogether) || containsEvery(right, tc.needTogether)) {
				t.Fatalf("relationship split: left %v right %v", left, right)
			}
			permuted := slices.Clone(shuffled)
			slices.Reverse(permuted)
			l, r := partition(permuted, tc.hints)
			if !slices.Equal(left, l) || !slices.Equal(right, r) {
				t.Fatal("input order changed partition")
			}
		})
	}
}

func containsEvery(group, expected []target) bool {
	for _, x := range expected {
		if !slices.Contains(group, x) {
			return false
		}
	}
	return true
}

func TestRawCompanionBinding(t *testing.T) {
	dir := t.TempDir()
	data := []byte(`{"schema":"zazzles.audit.remediation/v1"}`)
	if err := os.Mkdir(filepath.Join(dir, "raw"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "raw", "remediation.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	s := snapshot{dir: dir, digests: map[string]string{"raw/remediation.json": sum(data)}}
	ref := &fileRef{"remediation.json", sum(data)}
	if _, err := s.reference(ref, 1024); err != nil {
		t.Fatal(err)
	}
	s.digests["remediation.json"] = sum(nil)
	if _, err := s.reference(ref, 1024); err == nil {
		t.Fatal("ambiguous companion")
	}
}
