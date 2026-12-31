package langjava

import (
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/lang"
)

// TestJavaTypeCoverage compares registration with the simple-name
// fallback. The raw conversion accepts both spellings without resolving.
func TestJavaTypeCoverage(t *testing.T) {
	var count int
	for _, table := range analysispacks.DeclaredTables() {
		if table.Language == lang.Java && table.Row == "JavaImplicitType" {
			count++
			if table.Tag != "name_resolution" || len(table.Names) != 1 || table.Names[0] != "String" {
				t.Errorf("unexpected registration %+v", table)
			}
		}
	}
	if count != 1 {
		t.Errorf("want one implicit type table, got %d", count)
	}
	if len(fixedKinds) != 8 || fixedKinds["String"] != fixedString || fixedKinds["java.lang.String"] != fixedString {
		t.Error("unexpected raw string spellings", fixedKinds)
	}
}
