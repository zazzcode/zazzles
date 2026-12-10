package report

import (
	"fmt"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestSummaryCutsWorkspaceMemberRowsToFit(t *testing.T) {
	const memberCount = 820
	const memberPrefix = "apps/independently-deployable-member-number-"
	d := digestFixture([]string{"zz-action"}, "zz-left", nil)
	for i := range memberCount {
		d.Header.Projects[0].Members = append(d.Header.Projects[0].Members, digest.MemberTotals{Dir: fmt.Sprintf("%s%03d", memberPrefix, i)})
	}
	f := model.Findings{Target: "workspace"}
	summary := summaryOf(t, f, d)
	shown := strings.Count(summary, "| `"+memberPrefix)
	if len(summary) > SummaryLimit || shown == 0 || shown >= memberCount {
		t.Fatalf("summary rendered %d members in %d bytes", shown, len(summary))
	}
	lastShown := fmt.Sprintf("| `%s%03d`", memberPrefix, shown-1)
	next := fmt.Sprintf("| `%s%03d`", memberPrefix, shown)
	if !strings.Contains(summary, lastShown) || strings.Contains(summary, next) ||
		!strings.Contains(summary, fmt.Sprintf("Omitted to fit 60,000 bytes: %d workspace member rows", memberCount-shown)) ||
		!strings.Contains(summary, "Full member tables are in `digest.md` and `report.html`.") ||
		!strings.Contains(summary, "| `zz-action` |") {
		t.Fatalf("summary should keep its decision row and a prefix of the table with an omission note")
	}

	last := fmt.Sprintf("%s%03d", memberPrefix, memberCount-1)
	body, _ := digest.Render(d.Header, d.Records)
	if !strings.Contains(string(body), "| `"+last+"`") || !strings.Contains(pageOf(t, f, d), "<td><code>"+last+"</code></td>") {
		t.Fatal("expected the complete member table in the digest and HTML")
	}
}
