package digest

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// savedInput is the input of a saved bundle as far as findings.json and remediation.json give it.
func savedInput(t *testing.T, dir string) Input {
	t.Helper()
	var in Input
	var companion struct {
		Projects   []facts.ProjectCopies     `json:"projects"`
		Candidates []facts.ProjectCandidates `json:"candidates"`
	}
	for name, into := range map[string]any{"findings.json": &in.Findings, "remediation.json": &companion} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err == nil {
			err = json.Unmarshal(data, into)
		}
		if err != nil {
			t.Fatalf("%s: %v", dir, err)
		}
	}
	in.Copies, in.Candidates = companion.Projects, companion.Candidates
	in.Projects = make([]ProjectInput, len(in.Findings.Projects))
	return in
}

// sameAsHeader compares AffectedCopies with the header of a digest that was built, project by
// project, and returns how many projects have copies and how many have none.
func sameAsHeader(t *testing.T, name string, in Input) (computed, without int) {
	t.Helper()
	result := Build(in)
	if result.Unbalanced != "" {
		t.Fatalf("%s: the digest was not built: %s", name, result.Unbalanced)
	}
	for _, h := range result.Header.Projects {
		n, ok := AffectedCopies(in, in.Findings.Projects[h.index])
		if n != h.Affected || ok != h.CopiesComputed {
			t.Errorf("%s, project %s: %d copies, computed %v; the header has %d, %v", name, h.Dir, n, ok, h.Affected, h.CopiesComputed)
		}
		if ok {
			computed++
		} else {
			without++
		}
	}
	return computed, without
}

func TestAffectedCopiesEqualTheHeader(t *testing.T) {
	var folders []string
	computed, without := 0, 0
	err := filepath.WalkDir(filepath.Join("..", "..", "testdata"), func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.Name() != "digest.md" {
			return err
		}
		dir := filepath.Dir(name)
		if _, err := os.Stat(filepath.Join(dir, "findings.json")); err != nil {
			return nil // A golden of the digest alone, without the evidence that it was made from.
		}
		folders = append(folders, dir)
		c, w := sameAsHeader(t, dir, savedInput(t, dir))
		computed, without = computed+c, without+w
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(folders) < 9 || computed == 0 || without == 0 {
		t.Fatalf("%d folders with %d projects that have copies and %d without: %v", len(folders), computed, without, folders)
	}

	// Every state that the digest gives a project, each made from a real bundle.
	bundle := filepath.Join("..", "..", "testdata", "agent-intake", "node-ordering")
	for _, tc := range []struct {
		name     string
		change   func(in *Input)
		computed bool
	}{
		{"as it was saved", func(*Input) {}, true},
		{"without candidates", func(in *Input) { in.Candidates = nil }, true},
		{"with a copy that was not judged", func(in *Input) {
			unknown := in.Copies[0].Copies[0]
			unknown.Location, unknown.ID, unknown.Status = "node_modules/zz-other", "c-0000000000", "unknown"
			in.Copies[0].Copies = append(in.Copies[0].Copies, unknown)
		}, true},
		{"with nothing affected", func(in *Input) {
			in.Findings.Projects[0].Libraries, in.Candidates[0].Plan = nil, nil
			for i := range in.Copies[0].Copies {
				in.Copies[0].Copies[i].Status = "clear"
			}
		}, true},
		{"without a companion", func(in *Input) { in.Copies, in.Candidates = nil, nil }, false},
		{"nothing asked for", func(in *Input) { in.Copies, in.Candidates, in.Findings.Remediation = nil, nil, nil }, false},
		{"excluded", func(in *Input) { in.Findings.Projects[0].Status = "excluded" }, false},
		{"a companion over its limit", func(in *Input) { in.Findings.Remediation.Projects[0].Reasons = []string{"companion_limit"} }, false},
		{"unsupported", func(in *Input) { in.Copies[0].Status = "unsupported" }, false},
		{"not requested", func(in *Input) { in.Copies[0].Status = "not_requested" }, false},
		{"no lockfile", func(in *Input) { in.Copies[0].Reasons = []string{"lockfile_unavailable"} }, false},
		{"no graph", func(in *Input) { in.Copies[0].Reasons = []string{"lockfile_graph_unavailable"} }, false},
	} {
		in := savedInput(t, bundle)
		tc.change(&in)
		if c, _ := sameAsHeader(t, tc.name, in); (c == 1) != tc.computed {
			t.Errorf("%s: copies computed in %d projects", tc.name, c)
		}
	}
}

// The header has neither the flag nor the count of a project that the digest could not balance, nor
// of one that comes after it. The saved copies have both.
func TestAffectedCopiesWithoutADigest(t *testing.T) {
	in := savedInput(t, filepath.Join("..", "..", "testdata", "agent-intake", "node-ordering"))
	first := in.Findings.Projects[0]
	want := 0
	for _, c := range in.Copies[0].Copies {
		if c.Status == "affected" {
			want++
		}
	}
	// A second project like the first, whose plan covers a copy that no action of it clears.
	second := first
	second.Dir = "second"
	in.Findings.Projects = append(slices.Clone(in.Findings.Projects), second)
	in.Projects = append(in.Projects, ProjectInput{})
	copies, candidates := in.Copies[0], in.Candidates[0]
	copies.Dir, candidates.Dir = "second", "second"
	in.Copies, in.Candidates = append(in.Copies, copies), append(in.Candidates, candidates)
	plan := *in.Candidates[0].Plan
	plan.Actions = nil
	in.Candidates[0].Plan = &plan

	result := Build(in)
	if result.Unbalanced == "" {
		t.Fatal("the digest was balanced")
	}
	for i, h := range result.Header.Projects {
		if h.CopiesComputed || h.Affected != 0 {
			t.Errorf("the header has the copies of %s, so this test shows nothing", h.Dir)
		}
		if n, ok := AffectedCopies(in, in.Findings.Projects[i]); !ok || n != want || n == 0 {
			t.Errorf("project %s: %d copies, computed %v; want %d", in.Findings.Projects[i].Dir, n, ok, want)
		}
	}
}
