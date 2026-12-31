package langjs

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/lang"
)

// The original reader has no registrations. Keep the examples independent
// so the same cases can run against either version.
func TestJSExitCoverage(t *testing.T) {
	var node, exits, destinations []string
	for _, tc := range nodeExitExamples {
		if tc.key != "" {
			node = append(node, tc.key)
		}
	}
	for _, tc := range navigationExamples {
		if tc.exits {
			exits = append(exits, tc.export)
		}
		if tc.destination {
			destinations = append(destinations, tc.export)
		}
	}
	examples := map[string][]string{
		"NodeProcessExit":          node,
		"JSNextNavigationExit":     exits,
		"JSNextNavigationRedirect": destinations,
	}
	for _, table := range analysispacks.DeclaredTables() {
		keys, ok := examples[table.Row]
		if !ok || table.Language != lang.JavaScript {
			continue
		}
		slices.Sort(keys)
		if got := slices.Compact(keys); !slices.Equal(got, table.Names) {
			t.Errorf("%s positive examples %q, want %q", table.Row, got, table.Names)
		}
		delete(examples, table.Row)
	}
	for row := range examples {
		t.Errorf("missing JavaScript table %s", row)
	}
}
