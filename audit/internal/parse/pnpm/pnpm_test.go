package pnpm_test

import (
	"flag"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
)

// The CLI package owns the golden files. Accept its flag in the module-wide test command.
var _ = flag.Bool("update", false, "regenerate audit golden outputs")

func TestPNPMReader(t *testing.T) {
	data, err := os.ReadFile("../../../testdata/pnpm/vuln-nextjs/prod.json")
	if err != nil {
		t.Fatal(err)
	}
	libraries, limits, err := pnpm.Read(data)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(libraries); got != 6 {
		t.Fatalf("records = %d, want 6", got)
	}
	if len(limits) != 0 || model.Count(libraries) != (model.Counts{Critical: 6, High: 24, Moderate: 30, Low: 7, Libraries: 6}) {
		t.Fatalf("counts=%+v limits=%v", model.Count(libraries), limits)
	}
	targets := []string{"15.5.29", "15.5.29", "8.5.23", "8.5.23", "0.35.5", "4.6.6"}
	changes := []string{"major", "minor", "minor", "minor", "major", "major"}
	rows := []int{39, 42, 5, 4, 3, 2}
	for i, l := range libraries {
		if l.Fix.Target != targets[i] || l.Fix.Change != changes[i] || len(l.Fix.Unresolved) != 0 || len(l.Advisories) != rows[i] {
			t.Errorf("record %d: %+v, %d advisories", i, l.Fix, len(l.Advisories))
		}
	}
	if libraries[0].Paths[0].Workspace != "." || libraries[1].Paths[0].Workspace != "targets/react2shell" {
		t.Fatal("workspace root did not round-trip")
	}
	ids := make(map[string]bool)
	var gotCWE, gotEmptyCWE bool
	for _, library := range libraries {
		for _, advisory := range library.Advisories {
			if advisory.CVSS != nil || len(advisory.IDs) != 2 || !strings.HasPrefix(advisory.IDs[0], "GHSA-") {
				t.Fatalf("unexpected advisory fields: %+v", advisory)
			}
			gotCWE = gotCWE || slices.Equal(advisory.CWE, []string{"CWE-400", "CWE-502", "CWE-1395"})
			gotEmptyCWE = gotEmptyCWE || len(advisory.CWE) == 0
			for _, id := range advisory.IDs {
				if strings.HasPrefix(id, "npm-advisory:") {
					ids[id] = true
				}
			}
		}
	}
	if got := len(ids); got != 67 {
		t.Fatalf("distinct advisories = %d, want 67", got)
	}
	if !gotCWE || !gotEmptyCWE {
		t.Fatal("missing CWE mapping coverage")
	}
	all, err := os.ReadFile("../../../testdata/pnpm/vuln-nextjs/all.json")
	if err != nil {
		t.Fatal(err)
	}
	expanded, limits, err := pnpm.Read(all)
	if err != nil || len(limits) != 0 || len(expanded) != 7 || expanded[0].Name != "minimatch" || expanded[0].Version != "9.0.3" || len(expanded[0].Advisories) != 4 {
		t.Fatalf("all pass: %d %v %v", len(expanded), limits, err)
	}
	changed := strings.Replace(string(data), ">=4.6.6", "^4.6.6", 1)
	trimmed, _, err := pnpm.Read([]byte(changed))
	if err != nil || len(trimmed[5].Fix.Unresolved) != 1 {
		t.Fatalf("missing unresolved advisory: %v", err)
	}
}

func TestPNPMRejectsMalformedEvidence(t *testing.T) {
	data, err := os.ReadFile("../../../testdata/pnpm/vuln-nextjs/prod.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, replaced := range []string{
		strings.Replace(string(data), `"version": "13.4.19"`, `"version": "/private/user/project"`, 1),
		strings.Replace(string(data), `"1094729": {`, `"alternate": {`, 1),
	} {
		if _, _, err := pnpm.Read([]byte(replaced)); err == nil {
			t.Fatal("malformed evidence passed shape validation")
		}
	}
}
