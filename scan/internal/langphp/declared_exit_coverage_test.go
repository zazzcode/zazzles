package langphp

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/lang"
)

// Keep the original reader examples runnable without the new table.
func TestPHPExitCoverage(t *testing.T) {
	for _, table := range analysispacks.DeclaredTables() {
		if table.Language == lang.PHP && table.Row == "PHPExitCall" {
			if !slices.Equal(table.Names, phpExitExamples) {
				t.Errorf("table names %q, examples %q", table.Names, phpExitExamples)
			}
			return
		}
	}
	t.Error("missing PHP exit table")
}
