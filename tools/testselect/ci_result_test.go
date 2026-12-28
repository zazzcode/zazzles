package main

import (
	"os"
	"os/exec"
	"slices"
	"testing"

	"gopkg.in/yaml.v3"
)

// GitHub evaluates the job condition. Exercise the real gate script locally
// for runs that have not been cancelled, including failed dependencies.
func TestCIResult(t *testing.T) {
	data, err := os.ReadFile("../../.github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct {
		Jobs struct {
			Result struct {
				If    string
				Needs []string
				Steps []struct{ Run string }
			}
		}
	}
	if err := yaml.Unmarshal(data, &workflow); err != nil {
		t.Fatal(err)
	}
	job := workflow.Jobs.Result
	if job.If != "${{ !cancelled() }}" {
		t.Errorf("result must run after failures but stop on workflow cancellation, got %q", job.If)
	}
	if !slices.Equal(job.Needs, []string{"check", "build", "test"}) {
		t.Fatalf("unexpected result dependencies %v", job.Needs)
	}
	if len(job.Steps) != 1 || job.Steps[0].Run == "" {
		t.Fatal("expected a single result script")
	}
	for _, tc := range []struct {
		name, docs, areas, check, build, test string
		wantExit                              int
	}{
		{"documentation", "true", "", "success", "skipped", "skipped", 0},
		{"build only", "false", "", "success", "success", "skipped", 0},
		{"selected tests", "false", "tools", "success", "success", "success", 0},
		{"check failed", "true", "", "failure", "skipped", "skipped", 1},
		{"build failed", "false", "", "success", "failure", "skipped", 1},
		{"test failed", "false", "tools", "success", "success", "failure", 1},
		{"test cancelled", "false", "tools", "success", "success", "cancelled", 1},
		{"test skipped", "false", "tools", "success", "success", "skipped", 1},
		{"missing plan", "", "", "success", "skipped", "skipped", 1},
		{"unexpected selection", "true", "tools", "success", "skipped", "skipped", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command("bash", "-e", "-c", job.Steps[0].Run)
			cmd.Dir = t.TempDir()
			cmd.Env = []string{"DOCS_ONLY=" + tc.docs, "AREAS=" + tc.areas,
				"CHECK=" + tc.check, "BUILD=" + tc.build, "TEST=" + tc.test}
			out, err := cmd.CombinedOutput()
			if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != tc.wantExit {
				t.Fatalf("want exit %d, got %v (%v)\n%s", tc.wantExit, cmd.ProcessState, err, out)
			}
		})
	}
}
