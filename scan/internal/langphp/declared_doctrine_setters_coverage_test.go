package langphp

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/lang"
)

// TestDoctrineSetterCoverage compares the independent example set with
// the registered role. Every example must exercise both receivers.
func TestDoctrineSetterCoverage(t *testing.T) {
	n := 0
	for _, table := range analysispacks.DeclaredTables() {
		if table.Language == lang.PHP && table.Row == "PHPDoctrineFluentSetter" {
			n++
			if table.Tag != "sql" || !slices.Equal(table.Names, doctrineSetterNames) {
				t.Errorf("unexpected registration %+v", table)
			}
		}
	}
	if n != 1 {
		t.Fatalf("want one Doctrine setter registration, got %d", n)
	}
}
