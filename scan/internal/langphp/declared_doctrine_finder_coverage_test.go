package langphp

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/lang"
)

// TestDoctrineFinderCoverage checks the compiled prefix choices and
// independent direct examples against both complete registrations.
func TestDoctrineFinderCoverage(t *testing.T) {
	want := map[string][]string{
		"PHPDoctrineFinder":      {"count", "find", "findall", "findby", "findoneby"},
		"PHPDoctrineMagicFinder": {"findby", "findoneby"},
	}
	for _, reg := range analysispacks.DeclaredTables() {
		if reg.Language != lang.PHP || reg.Row != "PHPDoctrineFinder" && reg.Row != "PHPDoctrineMagicFinder" {
			continue
		}
		names, ok := want[reg.Row]
		if !ok || reg.Tag != "sql" || !slices.Equal(names, reg.Names) {
			t.Fatalf("unexpected registration %+v", reg)
		}
		delete(want, reg.Row)
		magic := reg.Row == "PHPDoctrineMagicFinder"
		for _, key := range names {
			name := key
			if magic {
				name += "x"
			}
			if !slices.ContainsFunc(finderNames, func(ex finderExample) bool { return ex.name == name && ex.accepted }) {
				t.Fatalf("missing example for %s", name)
			}
			got := doctrineFinderName(name)
			if got.Operation == 0 || magic && got.suffix != len(key) || !magic && got.suffix != 0 {
				t.Fatalf("wrong split for %s", name)
			}
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing %v", want)
	}
	if n := testing.AllocsPerRun(100, func() {
		for _, ex := range finderNames {
			if finderAccepted(ex.name) != ex.accepted {
				t.Fatalf("wrong answer for %s", ex.name)
			}
		}
	}); n != 0 {
		t.Fatalf("finder allocations %g", n)
	}
}
