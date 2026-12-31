package langjs

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// Keep this check separate so the parsed examples run on the original reader too.
func TestJSReceiverCoverage(t *testing.T) {
	var examples []string
	for _, group := range receiverExamples {
		if group.read {
			examples = append(examples, strings.Fields(group.names)...)
		}
	}
	slices.Sort(examples)
	if names := analysispacks.JSReceiverReads.Names(); !slices.Equal(examples, names) {
		t.Errorf("read examples %q, want registered names %q", examples, names)
	}
}
