package agent

import (
	"os/exec"
	"strings"
	"testing"
)

func TestPlanLintBatchObjective(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("Python 3 is required by the optional bounded comparison verifier")
	}
	const doc = "plan/phases/06-final-verification.md"
	const reviewed = ".zazzles/runs/2026-12-09-1/plan/phases/06-objective.json"
	const pin = "d076ce30d9bda365d3a73d09a2195946d1b51e679a28d574d3a67dfd46cd23ea"
	const command = "python3 /installed/scripts/compare-batches.py --audit /tools/audit --before BEFORE --after AFTER --objective " + reviewed + " --objective-sha256 " + pin + " --before-id \"$BEFORE_ID\" --out BATCH_DIR"
	for _, tc := range []struct {
		name, row, command string
		pass               bool
	}{
		{"bounded", "Effect objective", command, true},
		{"quoted paths", "Effect objective", strings.NewReplacer("/installed/scripts/compare-batches.py", `"/opt/Installed Skills/scripts/compare-batches.py"`, "/tools/audit", `"/trusted tools/audit"`).Replace(command), true},
		{"portable helper", "Effect objective", strings.NewReplacer("/installed/scripts/compare-batches.py", `"$ZAZZLES_COMPARE_BATCHES"`, "/tools/audit", `"$ZAZZLES_AUDIT"`).Replace(command), true},
		{"literal helper", "Effect objective", strings.Replace(command, "/installed/scripts/compare-batches.py", `'$ZAZZLES_COMPARE_BATCHES'`, 1), false},
		{"literal audit", "Effect objective", strings.Replace(command, "/tools/audit", `'$ZAZZLES_AUDIT'`, 1), false},
		{"escaped helper", "Effect objective", strings.Replace(command, "/installed/scripts/compare-batches.py", `"\$ZAZZLES_COMPARE_BATCHES"`, 1), false},
		{"different pin", "Effect objective", strings.Replace(command, pin, strings.Repeat("0", 64), 1), false},
		{"child objective", "Effect objective", strings.Replace(command, reviewed, "batch-1.json", 1), false},
		{"missing parent", "Effect objective", strings.Replace(command, "--before-id \"$BEFORE_ID\"", "", 1), false},
		{"threshold", "Effect threshold", command, false},
		{"secondary command with bad pin", "Bind objective", strings.Replace(command, pin, "pending", 1), false},
		{"relative helper", "Effect objective", strings.Replace(command, "/installed/scripts", ".", 1), false},
		{"duplicate flag", "Effect objective", strings.Replace(command, "--after", "--before", 1), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := copyExample(t)
			edit(t, dir, doc, func(text string) string {
				lines := strings.Split(text, "\n")
				for i, line := range lines {
					if strings.HasPrefix(line, "| "+tc.row+" |") {
						lines[i] = "| " + tc.row + " | `" + tc.command + "` | verify the receipt |"
					}
				}
				return strings.Join(lines, "\n")
			})
			out, code := lintRun(t, dir)
			if tc.pass && code != 0 || !tc.pass && (code == 0 || !strings.Contains(out, "effect-check")) {
				t.Fatalf("lint exit %d: %s", code, out)
			}
		})
	}
}
