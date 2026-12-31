package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"uuid"

	"github.com/zazzcode/zazzles/audit/cli"
)

// TestProgramNamesItsRuns runs the command with the environment of the program: a program that forgets the maker of
// IDs would write runs without one, and no other test would see it.
func TestProgramNamesItsRuns(t *testing.T) {
	target, last := t.TempDir(), uuid.Nil()
	for i := range 3 {
		out := filepath.Join(t.TempDir(), "out")
		var stdout, stderr bytes.Buffer
		code := cli.Run([]string{"run", "--target", target, "--out", out, "--offline", "--no-cache", "--no-input"}, environment(t.Context()), &stdout, &stderr)
		for _, name := range []string{"findings.json", "raw/run.json"} {
			data, err := os.ReadFile(filepath.Join(out, name))
			if err != nil {
				t.Fatalf("exit %d: %v\n%s", code, err, stderr.String())
			}
			var saved struct {
				Run struct{ ID, Worktree string } `json:"run"`
			}
			if err := json.Unmarshal(data, &saved); err != nil {
				t.Fatal(err)
			}
			id, err := uuid.Parse(saved.Run.ID)
			if err != nil || id[6]>>4 != 7 || saved.Run.Worktree == "" {
				t.Fatalf("%s: ID %q, state %q: %v", name, saved.Run.ID, saved.Run.Worktree, err)
			}
			if name == "findings.json" {
				if id.Compare(last) <= 0 {
					t.Errorf("run %d has the ID %s, which is not after %s", i, id, last)
				}
				last = id
			} else if id != last {
				t.Errorf("%s has the ID %s, and findings.json %s", name, id, last)
			}
		}
	}
}
