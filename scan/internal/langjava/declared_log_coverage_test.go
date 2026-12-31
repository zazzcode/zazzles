package langjava

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/lang"
)

// TestJavaLogCoverage keeps both independent lists complete. A factory
// spelling in the terminal list would make a field setup look like a use.
func TestJavaLogCoverage(t *testing.T) {
	expected := map[string][]string{
		"JavaLogMethod":     {"debug", "error", "fine", "info", "severe", "trace", "warn", "warning"},
		"JavaLoggerFactory": {"getLogger"},
	}
	for _, table := range analysispacks.DeclaredTables() {
		if table.Language != lang.Java {
			continue
		}
		if names, ok := expected[table.Row]; ok {
			if table.Tag != "logging" || !slices.Equal(table.Names, names) {
				t.Errorf("unexpected registration %+v", table)
			}
			delete(expected, table.Row)
		}
	}
	for row := range expected {
		t.Errorf("missing %s", row)
	}
}
