package langphp

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/lang"
)

func TestInvocationCoverage(t *testing.T) {
	if !slices.Equal(phpInvokeMethods, invocationExamples) {
		t.Errorf("compiled order %v, want %v", phpInvokeMethods, invocationExamples)
	}
	keys := slices.Clone(invocationExamples)
	slices.Sort(keys)
	found := 0
	for _, table := range analysispacks.DeclaredTables() {
		if table.Row != "PHPInvocationMethod" {
			continue
		}
		found++
		if table.Language != lang.PHP || table.Tag != "name_resolution" || !slices.Equal(table.Names, keys) {
			t.Errorf("registered %+v, examples %v", table, keys)
		}
	}
	if found != 1 {
		t.Fatalf("got %d invocation tables", found)
	}
}
