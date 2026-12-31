package langphp

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/lang"
)

// TestDoctrineBuilderCoverage requires a reader example for every
// method registered under the PHP builder role.
func TestDoctrineBuilderCoverage(t *testing.T) {
	var want []string
	for _, ex := range builderExamples {
		want = append(want, strings.Fields(ex.methods)...)
	}
	slices.Sort(want)
	n := 0
	for _, table := range analysispacks.DeclaredTables() {
		if table.Language == lang.PHP && table.Row == "PHPDoctrineBuilderText" {
			n++
			if table.Tag != "sql" || !slices.Equal(table.Names, want) {
				t.Errorf("unexpected registration %+v", table)
			}
		}
	}
	if n != 1 {
		t.Fatalf("got %d registrations", n)
	}
}
