package langpy

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/lang"
)

// New declarations need a positive example in each reader. The examples themselves
// run unchanged on the original reader, which has no registered exit calls.
func TestPythonExitCoverage(t *testing.T) {
	var statements, imports []string
	for _, tc := range exitStatements {
		if tc.key != "" && tc.exits && tc.shadow == "" {
			statements = append(statements, tc.key)
		}
	}
	for _, tc := range exitImports {
		if tc.key != "" && len(tc.roots) == 1 && tc.shadow == "" {
			imports = append(imports, tc.key)
		}
	}
	slices.Sort(statements)
	slices.Sort(imports)
	for _, table := range analysispacks.DeclaredTables() {
		if table.Language != lang.Python || table.Tag != "control_flow" || table.Row != "PythonExitCall" {
			continue
		}
		if !slices.Equal(statements, table.Names) {
			t.Errorf("statement examples %q, want %q", statements, table.Names)
		}
		if !slices.Equal(imports, table.Names) {
			t.Errorf("import examples %q, want %q", imports, table.Names)
		}
		return
	}
	t.Fatal("no registered Python exit calls")
}
