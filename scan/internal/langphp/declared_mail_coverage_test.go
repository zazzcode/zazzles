package langphp

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/lang"
)

func TestMailArgumentCoverage(t *testing.T) {
	var expected []string
	for _, ex := range mailExamples {
		if ex.list != "" {
			expected = append(expected, strings.ToLower(ex.method))
		}
	}
	slices.Sort(expected)
	found := 0
	for _, table := range analysispacks.DeclaredTables() {
		if table.Row != "PHPMailMethod" {
			continue
		}
		found++
		if table.Language != lang.PHP || table.Tag != "account" || !slices.Equal(table.Names, expected) {
			t.Errorf("registered %+v, examples %v", table, expected)
		}
	}
	if found != 1 {
		t.Fatalf("got %d mail argument tables", found)
	}
}
