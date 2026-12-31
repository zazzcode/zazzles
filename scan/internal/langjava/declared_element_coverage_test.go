package langjava

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/lang"
)

// TestJavaElementCoverage checks every registered key against the
// independent examples, including the default accepted at all four sites.
func TestJavaElementCoverage(t *testing.T) {
	names := []string{"name", "path", "urlPatterns", "value"}
	count := 0
	for _, table := range analysispacks.DeclaredTables() {
		if table.Language == lang.Java && table.Row == "JavaAnnotationElement" {
			count++
			if table.Tag != "setting" || !slices.Equal(table.Names, names) {
				t.Errorf("unexpected registration %+v", table)
			}
		}
	}
	if count != 1 {
		t.Errorf("want one Java annotation element table, found %d", count)
	}
}
