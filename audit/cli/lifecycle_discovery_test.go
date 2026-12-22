package cli

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestLifecycleDiscoverySharedLocations(t *testing.T) {
	parallel(t)
	tests := []struct {
		name, file, input string
		check             func(*testing.T, model.Findings)
	}{
		{"colocated projects", "requirements.txt", "zz-dep==1.0.0\n", func(t *testing.T, f model.Findings) {
			for _, runtime := range []string{"node", "python"} {
				if !slices.ContainsFunc(f.Runtimes.Summary, func(r model.RuntimeRow) bool {
					return r.Project == "." && r.Runtime == runtime && r.Environment == "local"
				}) {
					t.Errorf("no local %s row at the shared project directory", runtime)
				}
			}
		}},
		{"flow-style compose", "compose.yml", "services: {web: {image: 'node:20'}, worker: {image: 'node:24'}}\n", func(t *testing.T, f model.Findings) {
			for _, sr := range []struct{ service, line string }{{"web", "20"}, {"worker", "24"}} {
				row := runtimeRow(t, f, ".", "runtime", "compose.yml#"+sr.service)
				if !slices.Equal(rowLines(row), []string{sr.line}) {
					t.Errorf("%s: lines %v", sr.service, rowLines(row))
				}
			}
		}},
		{"flow-style setup steps", ".github/workflows/ci.yml", "on: push\njobs:\n  check:\n    runs-on: ubuntu-latest\n    steps: [{uses: actions/setup-node@v4, with: {node-version: '20'}}, {uses: actions/setup-node@v4, with: {node-version: '24'}}]\n", func(t *testing.T, f model.Findings) {
			row := runtimeRow(t, f, ".", "ci", ".github/workflows/ci.yml#check")
			if !row.Conflict || len(row.Declarations) != 2 || !slices.Equal(rowLines(row), []string{"20", "24"}) {
				t.Errorf("same-line steps: %+v", row)
			}
		}},
		{"long stage chain", "Dockerfile", longStageChain(), func(t *testing.T, f model.Findings) {
			row := runtimeRow(t, f, ".", "runtime", "Dockerfile")
			if !slices.Equal(rowLines(row), []string{"20"}) || len(row.Declarations) != 1 {
				t.Errorf("last stage: %+v", row)
			}
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fakeTools(t, "npm", "pnpm")
			pythonTool(t, "pip-audit", "2.10.1", "", get(t, "../testdata/pip-audit/outputs/clean.json"), 0)
			dir := t.TempDir()
			target := cloneFixture(t, dir, "runtime/eol-node")
			put(t, filepath.Join(target, tc.file), []byte(tc.input))
			if tc.file == "requirements.txt" {
				put(t, filepath.Join(target, ".python-version"), []byte("3.12.1\n"))
			}
			out := filepath.Join(dir, "out")
			expect(t, 0, lifecycleEnv(), "run", "--target", target, "--out", out, "--no-input")
			tc.check(t, findings(t, out))
			for _, command := range []string{"runtime", "validate"} {
				if got := queryRun(t, command, "--bundle", out); got.code != 0 {
					t.Errorf("%s = %d: %s", command, got.code, got.stderr)
				}
			}
		})
	}
}

func longStageChain() string {
	var out strings.Builder
	out.WriteString("FROM node:20 AS step0\n")
	for i := 1; i <= 64; i++ {
		fmt.Fprintf(&out, "FROM step%d AS step%d\n", i-1, i)
	}
	return out.String()
}
