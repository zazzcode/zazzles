package langjava

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/lang"
)

// TestJavaObjectMethodCoverage uses the registry so the same examples
// compile on the original reader before the table exists.
func TestJavaObjectMethodCoverage(t *testing.T) {
	var names []string
	for _, table := range analysispacks.DeclaredTables() {
		if table.Language == lang.Java && table.Tag == "name_resolution" && table.Row == "JavaObjectMethod" {
			names = append(names, table.Names...)
		}
	}
	if !slices.Equal(names, objectMethodNames) {
		t.Errorf("registered names %q, want the tested names %q", names, objectMethodNames)
	}
}
