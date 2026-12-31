package langjs

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/lang"
)

// TestJSCallbackCoverage ties registration to independent parsed examples and
// protects the overlap with the separate receiver decision.
func TestJSCallbackCoverage(t *testing.T) {
	var examples, common, names []string
	for _, group := range receiverExamples {
		if group.callback {
			examples = append(examples, strings.Fields(group.names)...)
			if group.read {
				common = append(common, strings.Fields(group.names)...)
			}
		}
	}
	slices.Sort(examples)
	for _, table := range analysispacks.DeclaredTables() {
		if table.Language == lang.JavaScript && table.Tag == "callback" && table.Row == "JSCallback" {
			names = append(names, table.Names...)
		}
	}
	if !slices.Equal(examples, names) {
		t.Errorf("callback examples %q, registered names %q", examples, names)
	}
	slices.Sort(common)
	if !slices.Equal(common, []string{"every", "filter", "find", "flatMap", "forEach", "map", "reduce", "some"}) {
		t.Errorf("shared examples %q", common)
	}
}
