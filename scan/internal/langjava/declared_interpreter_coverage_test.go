package langjava

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/lang"
)

// TestJavaInterpreterCoverage checks that the exact spellings used in
// the reader tests are registered in the intended role and category.
func TestJavaInterpreterCoverage(t *testing.T) {
	count := 0
	for _, table := range analysispacks.DeclaredTables() {
		if table.Language == lang.Java && table.Row == "JavaInterpreter" {
			count++
			if table.Tag != "command" || !slices.Equal(table.Names, interpreterNames) {
				t.Errorf("unexpected registration %+v, want %q", table, interpreterNames)
			}
		}
	}
	if count != 1 {
		t.Errorf("want one interpreter table, got %d", count)
	}
}
