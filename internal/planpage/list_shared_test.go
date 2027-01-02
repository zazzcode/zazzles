package planpage

import (
	"bytes"
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// One real pull request can stand for several planned ones. Go and the script of the page take the same lists of this kind.
func TestListWithOnePullRequestForTwo(t *testing.T) {
	r := saved(t, "vuln-nextjs")
	doc := drawn(t, r)
	for name, c := range map[string]struct {
		change func(*plan.Request)
		taken  bool
	}{
		"the same":               {func(*plan.Request) {}, true},
		"a note of its own":      {func(l *plan.Request) { l.Note = "It is in the same pull request." }, true},
		"its number written":     {func(l *plan.Request) { l.Number = 123 }, true},
		"another state":          {func(l *plan.Request) { l.State = plan.WorkOpen }, false},
		"another result":         {func(l *plan.Request) { l.Tests = plan.TestsFailed }, false},
		"another number":         {func(l *plan.Request) { l.Number = 9 }, false},
		"a slash at the end":     {func(l *plan.Request) { l.URL += "/" }, false},
		"the number, no address": {func(l *plan.Request) { l.Number, l.URL = 123, "" }, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			page := changedList(t, doc, func(l []plan.Request) {
				for i := range l[:2] {
					l[i].State, l[i].URL, l[i].Tests = plan.WorkMerged, mergedOne, plan.TestsPassed
				}
				c.change(&l[1])
			})
			l, err := ReadList([]byte(page))
			if err == nil {
				err = WriteAgain(&bytes.Buffer{}, r, *l)
			}
			if (err == nil) != c.taken {
				t.Errorf("audit report says %v, want taken %t", err, c.taken)
			}
			seen := readByScript(t, page)
			if (seen.Alarm == "") != c.taken {
				t.Errorf("the page says %q, want taken %t", seen.Alarm, c.taken)
			}
			if c.taken && (!strings.Contains(seen.Boxes[0].Head, "PR #123 merged") || !strings.Contains(seen.Boxes[1].Head, "PR #123 merged")) {
				t.Errorf("the boxes show %q and %q", seen.Boxes[0].Head, seen.Boxes[1].Head)
			}
			if !c.taken && !strings.Contains(seen.Alarm, "give each entry the same url, state and tests") {
				t.Errorf("the page does not say what to do: %q", seen.Alarm)
			}
		})
	}
}
