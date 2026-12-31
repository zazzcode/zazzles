package langphp

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/lang"
)

// TestDoctrineDBALCoverage matches the independent receiver examples
// to the complete registration.
func TestDoctrineDBALCoverage(t *testing.T) {
	var want []string
	for _, ex := range dbalExamples {
		want = append(want, ex.method)
	}
	slices.Sort(want)
	n := 0
	for _, reg := range analysispacks.DeclaredTables() {
		if reg.Language == lang.PHP && reg.Row == "PHPDoctrineDBALMethod" {
			n++
			if reg.Tag != "sql" || !slices.Equal(want, reg.Names) {
				t.Errorf("unexpected registration %+v", reg)
			}
		}
	}
	if n != 1 {
		t.Fatalf("got %d DBAL registrations", n)
	}
}
