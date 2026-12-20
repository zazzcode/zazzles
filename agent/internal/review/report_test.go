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
// word the report does not know comes last, as it was written.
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
}
