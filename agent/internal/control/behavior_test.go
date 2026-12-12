package control

import "testing"

func measured(commit, good, bad string) Run {
	zero := 0
	return Run{Commit: commit, Harness: h("1"), Runner: h("2"), Exit: &zero, Setup: h("3"), Teardown: h("4"), Log: h("5"), Executed: 2, Actual: map[string]string{"good": good, "bad": bad}, Control: map[string]string{"good": "500", "bad": "200"}}
}
func TestBehaviorRequiresRealChecks(t *testing.T) {
	for _, bad := range []string{"", "empty", "masked", "skipped", "missing", "control", "wrong", "setup", "runner", "intended", "exit-absent"} {
		t.Run(bad, func(t *testing.T) {
			p := testCase()
			pair := Pair{Baseline: measured(oid("1"), "200", "404"), Candidate: measured(oid("2"), "200", "404")}
			r := &pair.Candidate
			switch bad {
			case "empty":
				r.Executed = 0
			case "masked":
				*r.Exit = 1
			case "exit-absent":
				r.Exit = nil
			case "skipped":
				r.Skipped = 1
			case "missing":
				delete(pair.Baseline.Actual, "bad")
			case "control":
				r.Control["good"] = "200"
			case "wrong":
				r.Actual["bad"] = "200"
			case "setup":
				r.Setup = ""
			case "runner":
				r.Runner = h("a")
			case "intended":
				p.Cases[1].After = "403"
				r.Actual["bad"] = "403"
			}
			err := pair.validate(p, oid("1"), oid("2"))
			if (err != nil) != (bad != "") {
				t.Fatalf("%v", err)
			}
		})
	}
}
