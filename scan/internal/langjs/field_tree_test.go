package langjs

import (
	"fmt"
	"testing"
	"time"
)

// TestFieldThatHoldsItsObject: o.a = wrap(o.a) puts the object into its own field. The
// tree stays small, and the dangerous call below still has its record.
func TestFieldThatHoldsItsObject(t *testing.T) {
	skipUnderRace(t)
	source := "const { exec } = require('node:child_process');\nfunction wrap(x) { return function () { return x.apply(this, arguments); }; }\nmodule.exports = patch;\nfunction patch(o) {\n"
	for i := range 30 {
		source += fmt.Sprintf("  o.f%d = wrap(o.f%[1]d);\n", i)
	}
	source += "  if (o.a) { o.b = 1; }\n  exec(o.cmd);\n}\n"
	start := time.Now()
	report := scanAll(t, map[string]string{"lib.js": source})
	found := false
	for _, u := range report.Uses {
		found = found || u.Kind == "command_execution_candidate"
	}
	if !found {
		t.Error("no record of the command")
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("the scan took %s", took)
	}
}
