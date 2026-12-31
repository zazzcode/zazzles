package langjs

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/lang"
)

// TestJSReceiverCoverage keeps registration checks separate so the parsed examples
// also run on the original reader.
func TestJSReceiverCoverage(t *testing.T) {
	var examples []string
	for _, group := range receiverExamples {
		if group.read {
			examples = append(examples, strings.Fields(group.names)...)
		}
	}
	slices.Sort(examples)
	// Read the registry so the same test binary sources also build before
	// this table exists. Run this registration check on the new reader.
	var names []string
	for _, table := range analysispacks.DeclaredTables() {
		if table.Language == lang.JavaScript && table.Tag == "receiver_read" && table.Row == "JSReceiverRead" {
			names = append(names, table.Names...)
		}
	}
	if !slices.Equal(examples, names) {
		t.Errorf("read examples %q, want registered names %q", examples, names)
	}
}
