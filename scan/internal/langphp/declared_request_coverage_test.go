package langphp

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/lang"
)

func TestRequestPropertyCoverage(t *testing.T) {
	var tested []string
	for _, tc := range requestPropertyExamples {
		tested = append(tested, tc.name)
	}
	slices.Sort(tested)
	found := 0
	for _, table := range analysispacks.DeclaredTables() {
		if table.Row != "PHPSymfonyRequestProperty" {
			continue
		}
		found++
		if table.Language != lang.PHP || table.Tag != "input" || !slices.Equal(table.Names, tested) {
			t.Errorf("tested %q, registered %+v", tested, table)
		}
	}
	if found != 1 {
		t.Fatalf("got %d request property tables", found)
	}
}
