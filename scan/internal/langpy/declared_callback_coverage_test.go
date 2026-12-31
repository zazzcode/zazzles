package langpy

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/lang"
)

// Keep the positive examples usable on the original reader without these tables.
func TestPythonCallbackCoverage(t *testing.T) {
	examples := map[string][]string{"PythonCallback": slices.Clone(callbackNames), "PythonCallbackMethod": slices.Clone(callbackMethods)}
	for _, table := range analysispacks.DeclaredTables() {
		if table.Language != lang.Python || table.Tag != "callback" {
			continue
		}
		names, ok := examples[table.Row]
		if !ok {
			continue
		}
		slices.Sort(names)
		if !slices.Equal(names, table.Names) {
			t.Errorf("%s examples %v, want %v", table.Row, names, table.Names)
		}
		delete(examples, table.Row)
	}
	if len(examples) > 0 {
		t.Errorf("missing callback tables %v", examples)
	}
}
