package review

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/internal/codescan"
	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// TestCode holds the rule that untrusted text becomes one code span on one
// line, whatever backticks, spaces or line breaks it holds.
func TestCode(t *testing.T) {
	for in, want := range map[string]string{
		"plain":           "`plain`",
		"a `b` c":         "``a `b` c``",
		"`edge`":          "`` `edge` ``",
		"x ``` y":         "````x ``` y````",
		"two\nlines\r\nx": "`two lines x`",
		" padded":         "`  padded `",
		"":                "(none)",
	} {
		if got := code(in); got != want {
			t.Errorf("code(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestExposureReviewReport is R2: the owner's report lists an exposure right
// after the vulnerabilities, every final status has its own plain words, and a
// word the report does not know comes last, as it was written. The totals
// count an exposure as any item, and the history names the status an outcome
// was recorded under. TestExposureReviewHistory (agent/cli) holds the same on
// a log, with one mixed card of all six outcomes.
func TestExposureReviewReport(t *testing.T) {
	order := []string{"confirmed_vulnerability", "confirmed_data_exposure", "poor_practice", "needs_review", "needs_evidence",
		"supported_potential", "protected_for_claim", "not_applicable", "a_new_status"}
	words := []string{"confirmed vulnerability", "confirmed data exposure", "poor practice", "needs review", "inconclusive",
		"potential vulnerability", "protected", "not applicable", "`a_new_status`"}
	if got := append(scanmeaning.FinalStatuses(), "a_new_status"); !slices.Equal(got, order) {
		t.Fatalf("the report orders the statuses %q", got)
	}
	var rows []selected
	for n, status := range order {
		if got := statusText(status); got != words[n] {
			t.Errorf("%s reads %q, want %q", status, got, words[n])
		}
		// The words are the result words of the outcome. Review is the one
		// outcome with three statuses, each with its own precise words.
		if o, _, ok := scanmeaning.FinalStatus(status); ok && o != scanmeaning.OutcomeReview && statusText(status) != strings.ToLower(o.Words()) {
			t.Errorf("%s reads %q, its outcome %q", status, statusText(status), o.Words())
		}
		if got := statusRank(status); got != n {
			t.Errorf("%s has the rank %d, want %d", status, got, n)
		}
		rows = append([]selected{{p: codescan.SavedItem{Status: status}}}, rows...)
	}
	w, seen := &writer{}, []string{}
	(&state{}).section(w, "Order", "", rows, func(x selected) { seen = append(seen, x.p.Status) })
	if !slices.Equal(seen, order) {
		t.Errorf("the section lists %q", seen)
	}
	if text := w.b.String(); strings.Count(text, "confirmed data exposure") != 1 {
		t.Errorf("the section names the exposure %d times", strings.Count(text, "confirmed data exposure"))
	}
	// The totals count every row once, an exposure as any other status.
	for n := range rows {
		rows[n].cat = catNoResult
	}
	exposure := slices.IndexFunc(rows, func(x selected) bool { return x.p.Status == "confirmed_data_exposure" })
	rows[exposure].cat, rows[exposure].it = catRepaired, &itemState{ID: "item-1", Live: true, Outcome: &outcomeView{Status: "confirmed_vulnerability"}, Verified: &line{}}
	totals := &writer{}
	(&state{}).renderTotals(totals, rows)
	for _, want := range []string{"| Repaired | 1 | 1 |", "| No result yet (not started or still in progress) | 8 | - |", "| Total | 9 | - |"} {
		if !strings.Contains(totals.b.String(), want) {
			t.Errorf("the totals lack %q:\n%s", want, totals.b.String())
		}
	}
	// The history names the status an outcome was recorded under when the
	// scanner says another one now, and a word it does not know as written.
	for _, tc := range []struct{ before, now, want string }{
		{"confirmed_vulnerability", "confirmed_data_exposure", "Scanner status when its latest outcome was recorded: confirmed vulnerability."},
		{"confirmed_data_exposure", "confirmed_vulnerability", "Scanner status when its latest outcome was recorded: confirmed data exposure."},
		{"a_new_status", "confirmed_data_exposure", "Scanner status when its latest outcome was recorded: `a_new_status`."},
		{"confirmed_data_exposure", "confirmed_data_exposure", ""},
	} {
		b := &writer{}
		(&state{}).block(b, selected{p: codescan.SavedItem{Status: tc.now}, it: &itemState{ID: "item-1", Outcome: &outcomeView{Status: tc.before}}, matched: true})
		text := b.b.String()
		if !strings.Contains(text, "Scanner status: "+statusText(tc.now)+".") || tc.want != "" && !strings.Contains(text, tc.want) || tc.want == "" && strings.Contains(text, "was recorded") {
			t.Errorf("%s, now %s:\n%s", tc.before, tc.now, text)
		}
	}
}
